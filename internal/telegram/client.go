package telegram

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/rs/zerolog/log"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
)

// Client wraps gotd/td Telegram client with lazy connection.
type Client struct {
	mu        sync.Mutex // protects setup only (not held during wait)
	cfg       *config.Manager
	client    *telegram.Client
	api       atomic.Pointer[tg.Client]
	connected atomic.Bool
	cancel    context.CancelFunc
	done      chan struct{}
	peers     *peerCache
}

func NewClient(cfg *config.Manager) *Client {
	return &Client{
		cfg:   cfg,
		done:  make(chan struct{}),
		peers: newPeerCache(),
	}
}

// Connect establishes connection to Telegram. Must be called before API operations.
func (c *Client) Connect(ctx context.Context) error {
	c.mu.Lock()

	if c.connected.Load() {
		c.mu.Unlock()
		return nil
	}

	cfg := c.cfg.Get()
	if cfg.Telegram.APIID == 0 || cfg.Telegram.APIHash == "" {
		c.mu.Unlock()
		return fmt.Errorf("telegram api_id and api_hash are required — run 'mcp-my-tg web' to configure")
	}

	sessionStorage := &session.FileStorage{
		Path: c.cfg.SessionPath(),
	}

	c.client = telegram.NewClient(cfg.Telegram.APIID, cfg.Telegram.APIHash, telegram.Options{
		SessionStorage: sessionStorage,
	})

	runCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel
	done := c.done

	// Unlock before waiting — let IsConnected() and other reads proceed.
	c.mu.Unlock()

	errCh := make(chan error, 1)
	go func() {
		errCh <- c.client.Run(runCtx, func(ctx context.Context) error {
			api := c.client.API()
			c.api.Store(api)
			c.connected.Store(true)

			log.Info().Msg("telegram client connected")
			close(done)

			<-ctx.Done()
			return ctx.Err()
		})
	}()

	// Wait for connection or error.
	select {
	case <-done:
		return nil
	case err := <-errCh:
		cancel()
		return fmt.Errorf("telegram connect failed: %w", err)
	case <-ctx.Done():
		cancel()
		return ctx.Err()
	}
}

// API returns the raw Telegram API client. Panics if not connected.
func (c *Client) API() *tg.Client {
	api := c.api.Load()
	if api == nil {
		panic("telegram client not connected — call Connect() first")
	}
	return api
}

// RawClient returns the underlying gotd/td client (for auth flows).
func (c *Client) RawClient() *telegram.Client {
	return c.client
}

// IsConnected reports whether the client is currently connected.
func (c *Client) IsConnected() bool {
	return c.connected.Load()
}

// Disconnect gracefully shuts down the Telegram connection.
func (c *Client) Disconnect() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
	c.connected.Store(false)
	c.api.Store(nil)
	c.done = make(chan struct{})

	log.Info().Msg("telegram client disconnected")
}
