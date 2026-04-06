package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Access.Mode != "readonly" {
		t.Errorf("expected default mode 'readonly', got %q", cfg.Access.Mode)
	}
	if cfg.Media.CacheMaxSize != "1GB" {
		t.Errorf("expected default cache max size '1GB', got %q", cfg.Media.CacheMaxSize)
	}
	if cfg.Media.MaxFileDownloadSize != "50MB" {
		t.Errorf("expected default max file download '50MB', got %q", cfg.Media.MaxFileDownloadSize)
	}
	if cfg.Media.Transcription.Enabled {
		t.Error("expected transcription disabled by default")
	}
	if cfg.Web.Port != DefaultWebPort {
		t.Errorf("expected default web port %d, got %d", DefaultWebPort, cfg.Web.Port)
	}
	if cfg.Media.AutoTranscribeVoice {
		t.Error("expected auto transcribe disabled by default")
	}
}

func TestManagerCreateAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	configDir := filepath.Join(tmpDir, ".mcp-tg")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}

	configPath := filepath.Join(configDir, "config.yaml")

	m := &Manager{
		cfg:  DefaultConfig(),
		path: configPath,
	}

	// Update and save.
	if err := m.Update(func(c *Config) {
		c.Telegram.APIID = 12345
		c.Telegram.APIHash = "testhash"
		c.Access.Mode = "readwrite"
		c.Access.Folders = []string{"Work", "Personal"}
	}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Verify file was created.
	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("Config file not created: %v", err)
	}

	// Reload from file.
	m2 := &Manager{
		cfg:  DefaultConfig(),
		path: configPath,
	}
	if err := m2.load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	cfg := m2.Get()
	if cfg.Telegram.APIID != 12345 {
		t.Errorf("expected api_id 12345, got %d", cfg.Telegram.APIID)
	}
	if cfg.Telegram.APIHash != "testhash" {
		t.Errorf("expected api_hash 'testhash', got %q", cfg.Telegram.APIHash)
	}
	if cfg.Access.Mode != "readwrite" {
		t.Errorf("expected mode 'readwrite', got %q", cfg.Access.Mode)
	}
	if len(cfg.Access.Folders) != 2 {
		t.Errorf("expected 2 folders, got %d", len(cfg.Access.Folders))
	}
}

func TestManagerOnChange(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	m := &Manager{
		cfg:  DefaultConfig(),
		path: configPath,
	}

	called := false
	m.OnChange(func(cfg Config) {
		called = true
		if cfg.Access.Mode != "readwrite" {
			t.Errorf("expected 'readwrite' in callback, got %q", cfg.Access.Mode)
		}
	})

	if err := m.Update(func(c *Config) {
		c.Access.Mode = "readwrite"
	}); err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Error("OnChange callback was not called")
	}
}

func TestManagerSafeConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	m := &Manager{
		cfg:  DefaultConfig(),
		path: configPath,
	}

	m.Update(func(c *Config) {
		c.Telegram.APIID = 999
		c.Telegram.APIHash = "secret_hash"
		c.Media.Transcription.APIKey = "secret_key"
	})

	safe := m.SafeConfig()

	tg := safe["telegram"].(map[string]any)
	if tg["api_id"].(int) != 999 {
		t.Error("expected api_id in safe config")
	}
	if _, ok := tg["api_hash"]; ok {
		t.Error("api_hash should NOT be in safe config")
	}
	if !tg["has_hash"].(bool) {
		t.Error("expected has_hash to be true")
	}

	mediaCfg := safe["media"].(map[string]any)
	tr := mediaCfg["transcription"].(map[string]any)
	if _, ok := tr["api_key"]; ok {
		t.Error("api_key should NOT be in safe config")
	}
	if !tr["has_api_key"].(bool) {
		t.Error("expected has_api_key to be true")
	}
}

func TestManagerDefaults(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write minimal config.
	os.WriteFile(configPath, []byte("telegram:\n  api_id: 1\n"), 0600)

	m := &Manager{
		cfg:  DefaultConfig(),
		path: configPath,
	}

	if err := m.load(); err != nil {
		t.Fatal(err)
	}

	cfg := m.Get()
	if cfg.Access.Mode != "readonly" {
		t.Errorf("expected default mode 'readonly', got %q", cfg.Access.Mode)
	}
	if cfg.Web.Port != DefaultWebPort {
		t.Errorf("expected default port %d, got %d", DefaultWebPort, cfg.Web.Port)
	}
}
