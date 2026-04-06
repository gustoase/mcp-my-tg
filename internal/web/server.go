package web

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog/log"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
	"github.com/a-drozdov/mcp-my-tg/internal/media"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
	"github.com/a-drozdov/mcp-my-tg/internal/web/handlers"
)

//go:embed frontend/*
var frontendFS embed.FS

// Server is the Web UI HTTP server.
type Server struct {
	cfg         *config.Manager
	client      *tgclient.Client
	authService *tgclient.AuthService
	cache       *media.Cache
	httpServer  *http.Server
}

func NewServer(
	cfg *config.Manager,
	client *tgclient.Client,
	authService *tgclient.AuthService,
	cache *media.Cache,
) *Server {
	return &Server{
		cfg:         cfg,
		client:      client,
		authService: authService,
		cache:       cache,
	}
}

// Start starts the web server and optionally opens a browser.
func (s *Server) Start(ctx context.Context, port int, openBrowser bool) error {
	// Connect Telegram client in background (non-blocking).
	cfg := s.cfg.Get()
	if cfg.Telegram.APIID != 0 && cfg.Telegram.APIHash != "" {
		go func() {
			if err := s.client.Connect(ctx); err != nil {
				log.Warn().Err(err).Msg("telegram auto-connect failed (auth may be needed)")
			}
		}()
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// API routes.
	h := handlers.New(s.cfg, s.client, s.authService, s.cache)
	r.Route("/api", func(r chi.Router) {
		r.Get("/status", h.Status)

		r.Post("/auth/credentials", h.AuthCredentials)
		r.Post("/auth/phone", h.AuthPhone)
		r.Post("/auth/code", h.AuthCode)
		r.Post("/auth/2fa", h.Auth2FA)
		r.Get("/auth/status", h.AuthStatus)

		r.Get("/folders", h.FoldersList)
		r.Get("/chats", h.ChatsList)

		r.Get("/config", h.ConfigGet)
		r.Put("/config", h.ConfigUpdate)
		r.Get("/config/media", h.ConfigMediaGet)
		r.Put("/config/media", h.ConfigMediaUpdate)

		r.Post("/media/test-transcribe", h.TestTranscribe)
		r.Post("/media/cache/clear", h.CacheClear)
		r.Get("/media/cache/stats", h.CacheStats)

		r.Post("/setup/complete", h.SetupComplete)
	})

	// Serve embedded frontend.
	frontendContent, err := fs.Sub(frontendFS, "frontend")
	if err != nil {
		return fmt.Errorf("embed frontend: %w", err)
	}
	r.Handle("/*", http.FileServer(http.FS(frontendContent)))

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: r,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	url := fmt.Sprintf("http://%s", addr)
	log.Info().Str("url", url).Msg("web UI started")

	if openBrowser {
		go openURL(url)
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.httpServer.Shutdown(shutdownCtx)
	}()

	if err := s.httpServer.Serve(ln); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}

func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}
