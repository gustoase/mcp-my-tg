package telegram

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/rs/zerolog/log"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
)

// AuthService handles Telegram authentication.
type AuthService struct {
	cfg    *config.Manager
	client *Client // optional: reuse existing connected client
}

func NewAuthService(cfg *config.Manager) *AuthService {
	return &AuthService{cfg: cfg}
}

// SetClient sets a shared client for fast auth checks.
func (s *AuthService) SetClient(c *Client) {
	s.client = c
}

// AuthState represents the current authentication state.
type AuthState struct {
	Authenticated bool   `json:"authenticated"`
	Phone         string `json:"phone,omitempty"`
	SetupComplete bool   `json:"setup_complete"`
}

// CheckAuth checks if there's a valid session.
// Uses the shared client if connected (fast), otherwise checks session file existence.
func (s *AuthService) CheckAuth(ctx context.Context) (*AuthState, error) {
	cfg := s.cfg.Get()
	state := &AuthState{
		SetupComplete: cfg.SetupDone,
	}

	if cfg.Telegram.APIID == 0 || cfg.Telegram.APIHash == "" {
		return state, nil
	}

	// Fast path: if shared client is connected, we're authenticated.
	if s.client != nil && s.client.IsConnected() {
		state.Authenticated = true
		return state, nil
	}

	// Fallback: check if session file exists (non-blocking).
	sessionPath := s.cfg.SessionPath()
	info, err := os.Stat(sessionPath)
	if err == nil && info.Size() > 0 {
		state.Authenticated = true // session file exists = was authenticated before
	}

	return state, nil
}

// WebAuthFlow manages step-by-step auth for Web UI.
// Uses channels to bridge HTTP requests with gotd/td's auth.Flow.
type WebAuthFlow struct {
	cfg    *config.Manager
	mu     sync.Mutex
	cancel context.CancelFunc

	// Channels for HTTP ↔ auth.Flow communication.
	phoneCh    chan string
	codeCh     chan string
	passwordCh chan string

	// Result channels signaling what happened after each step.
	codeSentCh chan error  // signals that code was sent (or error)
	authResult chan error  // signals final auth result
	need2FA    chan struct{} // signals 2FA is needed
}

func NewWebAuthFlow(cfg *config.Manager) *WebAuthFlow {
	return &WebAuthFlow{
		cfg:        cfg,
		phoneCh:    make(chan string, 1),
		codeCh:     make(chan string, 1),
		passwordCh: make(chan string, 1),
		codeSentCh: make(chan error, 1),
		authResult: make(chan error, 1),
		need2FA:    make(chan struct{}, 1),
	}
}

// Start begins the auth flow in background. Must be called before SendCode.
func (f *WebAuthFlow) Start(parentCtx context.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()

	ctx, cancel := context.WithCancel(parentCtx)
	f.cancel = cancel

	cfg := f.cfg.Get()
	sessionStorage := &session.FileStorage{
		Path: f.cfg.SessionPath(),
	}

	client := telegram.NewClient(cfg.Telegram.APIID, cfg.Telegram.APIHash, telegram.Options{
		SessionStorage: sessionStorage,
	})

	go func() {
		err := client.Run(ctx, func(ctx context.Context) error {
			// Check if already authorized.
			status, err := client.Auth().Status(ctx)
			if err != nil {
				return err
			}
			if status.Authorized {
				log.Info().Msg("already authenticated")
				f.codeSentCh <- fmt.Errorf("already authenticated")
				return nil
			}

			// Run auth flow with our channel-based authenticator.
			flow := auth.NewFlow(
				&channelAuth{
					phoneCh:    f.phoneCh,
					codeCh:     f.codeCh,
					passwordCh: f.passwordCh,
					codeSentCh: f.codeSentCh,
					need2FA:    f.need2FA,
				},
				auth.SendCodeOptions{},
			)

			if err := flow.Run(ctx, client.Auth()); err != nil {
				return err
			}

			log.Info().Msg("telegram auth successful")
			return nil
		})

		f.authResult <- err
	}()
}

// SendCode sends the phone number and waits for code to be dispatched by Telegram.
func (f *WebAuthFlow) SendCode(ctx context.Context, phone string) error {
	// Send phone to the auth flow goroutine.
	select {
	case f.phoneCh <- phone:
	case <-ctx.Done():
		return ctx.Err()
	}

	// Wait for code to be sent by Telegram (or error).
	select {
	case err := <-f.codeSentCh:
		return err
	case err := <-f.authResult:
		// Auth completed (already authenticated or error).
		if err != nil {
			return err
		}
		return fmt.Errorf("already authenticated")
	case <-ctx.Done():
		return ctx.Err()
	}
}

// VerifyCode sends the verification code. Returns true if 2FA is needed.
func (f *WebAuthFlow) VerifyCode(ctx context.Context, code string) (need2FA bool, err error) {
	// Send code to the auth flow goroutine.
	select {
	case f.codeCh <- code:
	case <-ctx.Done():
		return false, ctx.Err()
	}

	// Wait for result: either auth success, 2FA needed, or error.
	select {
	case <-f.need2FA:
		return true, nil
	case err := <-f.authResult:
		return false, err // nil = success, non-nil = error
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// VerifyPassword sends the 2FA password and waits for auth result.
func (f *WebAuthFlow) VerifyPassword(ctx context.Context, password string) error {
	select {
	case f.passwordCh <- password:
	case <-ctx.Done():
		return ctx.Err()
	}

	// Wait for final result.
	select {
	case err := <-f.authResult:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Cancel cancels the ongoing auth flow.
func (f *WebAuthFlow) Cancel() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cancel != nil {
		f.cancel()
	}
}

// channelAuth implements auth.UserAuthenticator using channels.
type channelAuth struct {
	phoneCh    chan string
	codeCh     chan string
	passwordCh chan string
	codeSentCh chan error
	need2FA    chan struct{}
}

func (a *channelAuth) Phone(ctx context.Context) (string, error) {
	select {
	case phone := <-a.phoneCh:
		return phone, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (a *channelAuth) Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
	// Signal that code was sent successfully.
	log.Info().Msg("verification code sent by Telegram")
	a.codeSentCh <- nil

	// Wait for code from HTTP handler.
	select {
	case code := <-a.codeCh:
		return code, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (a *channelAuth) Password(ctx context.Context) (string, error) {
	// Signal that 2FA is needed.
	log.Info().Msg("2FA password required")
	a.need2FA <- struct{}{}

	// Wait for password from HTTP handler.
	select {
	case password := <-a.passwordCh:
		return password, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (a *channelAuth) AcceptTermsOfService(ctx context.Context, tos tg.HelpTermsOfService) error {
	return nil // auto-accept
}

func (a *channelAuth) SignUp(ctx context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("sign up not supported — use an existing Telegram account")
}

func maskPhone(phone string) string {
	if len(phone) < 4 {
		return "***"
	}
	return "***" + phone[len(phone)-4:]
}
