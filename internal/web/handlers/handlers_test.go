package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
	"github.com/a-drozdov/mcp-my-tg/internal/media"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	tmpDir := t.TempDir()

	cfg := config.NewManagerForTesting(tmpDir)

	client := tgclient.NewClient(cfg)
	authService := tgclient.NewAuthService(cfg)
	cache := media.NewCache(cfg)

	return New(cfg, client, authService, cache)
}

func TestStatusEndpoint(t *testing.T) {
	h := newTestHandler(t)

	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()
	h.Status(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["connected"] != false {
		t.Error("expected connected=false")
	}
	if resp["mode"] != "readonly" {
		t.Errorf("expected mode=readonly, got %v", resp["mode"])
	}
}

func TestAuthCredentials(t *testing.T) {
	h := newTestHandler(t)

	body := `{"api_id": 12345, "api_hash": "abc123"}`
	req := httptest.NewRequest("POST", "/api/auth/credentials", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.AuthCredentials(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAuthCredentials_ValidationError(t *testing.T) {
	h := newTestHandler(t)

	body := `{"api_id": 0, "api_hash": ""}`
	req := httptest.NewRequest("POST", "/api/auth/credentials", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.AuthCredentials(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestConfigGet(t *testing.T) {
	h := newTestHandler(t)

	req := httptest.NewRequest("GET", "/api/config", nil)
	w := httptest.NewRecorder()
	h.ConfigGet(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["setup_done"] != false {
		t.Error("expected setup_done=false")
	}
}

func TestConfigUpdate(t *testing.T) {
	h := newTestHandler(t)

	body := `{"mode": "readwrite", "folders": ["Work"]}`
	req := httptest.NewRequest("PUT", "/api/config", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ConfigUpdate(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestConfigMediaGet(t *testing.T) {
	h := newTestHandler(t)

	req := httptest.NewRequest("GET", "/api/config/media", nil)
	w := httptest.NewRecorder()
	h.ConfigMediaGet(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)

	tr := resp["transcription"].(map[string]any)
	if tr["enabled"] != false {
		t.Error("expected transcription disabled by default")
	}
}

func TestConfigMediaUpdate(t *testing.T) {
	h := newTestHandler(t)

	body := `{"auto_transcribe_voice": true, "transcription": {"enabled": true, "base_url": "https://test.com/v1", "model": "whisper-1"}}`
	req := httptest.NewRequest("PUT", "/api/config/media", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ConfigMediaUpdate(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSetupComplete(t *testing.T) {
	h := newTestHandler(t)

	req := httptest.NewRequest("POST", "/api/setup/complete", nil)
	w := httptest.NewRecorder()
	h.SetupComplete(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCacheStats(t *testing.T) {
	h := newTestHandler(t)

	req := httptest.NewRequest("GET", "/api/media/cache/stats", nil)
	w := httptest.NewRecorder()
	h.CacheStats(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
