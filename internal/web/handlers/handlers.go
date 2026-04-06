package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
	"github.com/a-drozdov/mcp-my-tg/internal/media"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

// Handler holds all HTTP handler dependencies.
type Handler struct {
	cfg         *config.Manager
	client      *tgclient.Client
	authService *tgclient.AuthService
	authFlow    *tgclient.WebAuthFlow
	cache       *media.Cache
}

func New(
	cfg *config.Manager,
	client *tgclient.Client,
	authService *tgclient.AuthService,
	cache *media.Cache,
) *Handler {
	return &Handler{
		cfg:         cfg,
		client:      client,
		authService: authService,
		cache:       cache,
	}
}

// Status returns overall system status.
func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	cfg := h.cfg.Get()
	writeJSON(w, map[string]any{
		"connected":   h.client.IsConnected(),
		"mode":        cfg.Access.Mode,
		"setup_done":  cfg.SetupDone,
		"folders":     len(cfg.Access.Folders),
		"chats":       len(cfg.Access.Chats),
	})
}

// AuthCredentials saves Telegram API credentials.
func (h *Handler) AuthCredentials(w http.ResponseWriter, r *http.Request) {
	var req struct {
		APIID   int    `json:"api_id"`
		APIHash string `json:"api_hash"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.APIID == 0 || req.APIHash == "" {
		writeError(w, http.StatusBadRequest, "api_id and api_hash are required")
		return
	}

	if err := h.cfg.Update(func(c *config.Config) {
		c.Telegram.APIID = req.APIID
		c.Telegram.APIHash = req.APIHash
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save: "+err.Error())
		return
	}

	writeJSON(w, map[string]any{"status": "saved"})
}

// AuthPhone starts the authentication by sending a code.
func (h *Handler) AuthPhone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Phone == "" {
		writeError(w, http.StatusBadRequest, "phone is required")
		return
	}

	// Cancel any previous auth flow.
	if h.authFlow != nil {
		h.authFlow.Cancel()
	}

	h.authFlow = tgclient.NewWebAuthFlow(h.cfg)

	// Start the background auth flow (connects to Telegram).
	h.authFlow.Start(context.Background())

	// Send phone number and wait for code to be dispatched.
	if err := h.authFlow.SendCode(r.Context(), req.Phone); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to send code: "+err.Error())
		return
	}

	writeJSON(w, map[string]any{"status": "code_sent"})
}

// AuthCode verifies the SMS/Telegram code.
func (h *Handler) AuthCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if h.authFlow == nil {
		writeError(w, http.StatusBadRequest, "start auth with /api/auth/phone first")
		return
	}

	needPassword, err := h.authFlow.VerifyCode(r.Context(), req.Code)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "code verification failed: "+err.Error())
		return
	}

	if needPassword {
		writeJSON(w, map[string]any{"status": "need_2fa"})
		return
	}

	writeJSON(w, map[string]any{"status": "authenticated"})
}

// Auth2FA verifies the 2FA password.
func (h *Handler) Auth2FA(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if h.authFlow == nil {
		writeError(w, http.StatusBadRequest, "start auth with /api/auth/phone first")
		return
	}

	if err := h.authFlow.VerifyPassword(r.Context(), req.Password); err != nil {
		writeError(w, http.StatusUnauthorized, "2FA failed: "+err.Error())
		return
	}

	writeJSON(w, map[string]any{"status": "authenticated"})
}

// AuthStatus returns current auth state.
func (h *Handler) AuthStatus(w http.ResponseWriter, r *http.Request) {
	state, err := h.authService.CheckAuth(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "auth check failed: "+err.Error())
		return
	}
	writeJSON(w, state)
}

// FoldersList returns all Telegram folders with their chat IDs.
func (h *Handler) FoldersList(w http.ResponseWriter, r *http.Request) {
	if !h.client.IsConnected() {
		writeError(w, http.StatusServiceUnavailable, "telegram not connected")
		return
	}

	folders, err := h.client.GetFolders(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get folders: "+err.Error())
		return
	}

	cfg := h.cfg.Get()
	allowedMap := make(map[string]bool)
	for _, f := range cfg.Access.Folders {
		allowedMap[f] = true
	}

	type folderWithMeta struct {
		tgclient.Folder
		Enabled bool    `json:"enabled"`
		ChatIDs []int64 `json:"chat_ids"`
	}

	result := make([]folderWithMeta, 0, len(folders))
	for _, f := range folders {
		enabled := (!cfg.Access.Configured && len(cfg.Access.Folders) == 0) || allowedMap[f.Title]
		chatIDs, _ := h.client.GetFolderChatIDs(r.Context(), f.ID)
		if chatIDs == nil {
			chatIDs = []int64{}
		}
		result = append(result, folderWithMeta{Folder: f, Enabled: enabled, ChatIDs: chatIDs})
	}

	writeJSON(w, result)
}

// ChatsList returns chats, optionally filtered by folder.
func (h *Handler) ChatsList(w http.ResponseWriter, r *http.Request) {
	if !h.client.IsConnected() {
		writeError(w, http.StatusServiceUnavailable, "telegram not connected")
		return
	}

	var folderID *int
	if fid := r.URL.Query().Get("folder_id"); fid != "" {
		v, err := strconv.Atoi(fid)
		if err == nil {
			folderID = &v
		}
	}

	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}

	query := r.URL.Query().Get("query")

	chats, err := h.client.GetChats(r.Context(), folderID, limit, query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get chats: "+err.Error())
		return
	}

	cfg := h.cfg.Get()
	allowedMap := make(map[string]bool)
	for _, c := range cfg.Access.Chats {
		allowedMap[c] = true
	}

	type chatWithEnabled struct {
		tgclient.Chat
		Enabled bool `json:"enabled"`
	}

	result := make([]chatWithEnabled, 0, len(chats))
	for _, c := range chats {
		enabled := (!cfg.Access.Configured && len(cfg.Access.Chats) == 0) || allowedMap[strconv.FormatInt(c.ID, 10)]
		result = append(result, chatWithEnabled{Chat: c, Enabled: enabled})
	}

	writeJSON(w, result)
}

// ConfigGet returns safe config (no secrets).
func (h *Handler) ConfigGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.cfg.SafeConfig())
}

// ConfigUpdate updates access config.
func (h *Handler) ConfigUpdate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Folders []string `json:"folders,omitempty"`
		Chats   []string `json:"chats,omitempty"`
		Mode    string   `json:"mode,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.cfg.Update(func(c *config.Config) {
		if req.Folders != nil {
			c.Access.Folders = req.Folders
			c.Access.Configured = true
		}
		if req.Chats != nil {
			c.Access.Chats = req.Chats
			c.Access.Configured = true
		}
		if req.Mode != "" {
			c.Access.Mode = req.Mode
		}
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save: "+err.Error())
		return
	}

	writeJSON(w, map[string]any{"status": "saved"})
}

// ConfigMediaGet returns media config.
func (h *Handler) ConfigMediaGet(w http.ResponseWriter, r *http.Request) {
	cfg := h.cfg.Get()
	writeJSON(w, map[string]any{
		"cache_dir":             cfg.Media.CacheDir,
		"cache_max_size":        cfg.Media.CacheMaxSize,
		"auto_transcribe_voice": cfg.Media.AutoTranscribeVoice,
		"max_file_download_size": cfg.Media.MaxFileDownloadSize,
		"transcription": map[string]any{
			"enabled":     cfg.Media.Transcription.Enabled,
			"base_url":    cfg.Media.Transcription.BaseURL,
			"has_api_key": cfg.Media.Transcription.APIKey != "",
			"model":       cfg.Media.Transcription.Model,
		},
	})
}

// ConfigMediaUpdate updates media/transcription config.
func (h *Handler) ConfigMediaUpdate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AutoTranscribeVoice *bool   `json:"auto_transcribe_voice,omitempty"`
		CacheMaxSize        string  `json:"cache_max_size,omitempty"`
		MaxFileDownloadSize string  `json:"max_file_download_size,omitempty"`
		Transcription       *struct {
			Enabled *bool  `json:"enabled,omitempty"`
			BaseURL string `json:"base_url,omitempty"`
			APIKey  string `json:"api_key,omitempty"`
			Model   string `json:"model,omitempty"`
		} `json:"transcription,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.cfg.Update(func(c *config.Config) {
		if req.AutoTranscribeVoice != nil {
			c.Media.AutoTranscribeVoice = *req.AutoTranscribeVoice
		}
		if req.CacheMaxSize != "" {
			c.Media.CacheMaxSize = req.CacheMaxSize
		}
		if req.MaxFileDownloadSize != "" {
			c.Media.MaxFileDownloadSize = req.MaxFileDownloadSize
		}
		if req.Transcription != nil {
			if req.Transcription.Enabled != nil {
				c.Media.Transcription.Enabled = *req.Transcription.Enabled
			}
			if req.Transcription.BaseURL != "" {
				c.Media.Transcription.BaseURL = req.Transcription.BaseURL
			}
			if req.Transcription.APIKey != "" {
				c.Media.Transcription.APIKey = req.Transcription.APIKey
			}
			if req.Transcription.Model != "" {
				c.Media.Transcription.Model = req.Transcription.Model
			}
		}
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save: "+err.Error())
		return
	}

	writeJSON(w, map[string]any{"status": "saved"})
}

// TestTranscribe tests the transcription setup (placeholder).
func (h *Handler) TestTranscribe(w http.ResponseWriter, r *http.Request) {
	cfg := h.cfg.Get()
	if !cfg.Media.Transcription.Enabled {
		writeError(w, http.StatusBadRequest, "transcription is disabled")
		return
	}
	if cfg.Media.Transcription.APIKey == "" {
		writeError(w, http.StatusBadRequest, "API key not set")
		return
	}

	writeJSON(w, map[string]any{
		"status":  "ok",
		"message": "Transcription config looks valid. Send a voice message and use tg_voice_transcribe to test.",
	})
}

// CacheClear clears the media cache.
func (h *Handler) CacheClear(w http.ResponseWriter, r *http.Request) {
	if err := h.cache.Clear(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to clear cache: "+err.Error())
		return
	}
	writeJSON(w, map[string]any{"status": "cleared"})
}

// CacheStats returns cache statistics.
func (h *Handler) CacheStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.cache.GetStats()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get cache stats: "+err.Error())
		return
	}
	writeJSON(w, stats)
}

// SetupComplete marks the setup as complete.
func (h *Handler) SetupComplete(w http.ResponseWriter, r *http.Request) {
	if err := h.cfg.Update(func(c *config.Config) {
		c.SetupDone = true
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save: "+err.Error())
		return
	}
	writeJSON(w, map[string]any{"status": "setup_complete"})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
