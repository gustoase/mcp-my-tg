package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
)

const (
	DefaultConfigDir  = ".mcp-tg"
	DefaultConfigFile = "config.yaml"
	DefaultWebPort    = 9876
	DefaultMediaDir   = "media"
)

type Config struct {
	Telegram    TelegramConfig    `yaml:"telegram"`
	Access      AccessConfig      `yaml:"access"`
	Media       MediaConfig       `yaml:"media"`
	Web         WebConfig         `yaml:"web"`
	SetupDone   bool              `yaml:"setup_done"`
}

type TelegramConfig struct {
	APIID   int    `yaml:"api_id"`
	APIHash string `yaml:"api_hash"`
}

type AccessConfig struct {
	Folders    []string `yaml:"folders" json:"folders"`
	Chats      []string `yaml:"chats" json:"chats"`
	Mode       string   `yaml:"mode" json:"mode"`             // "readonly" | "readwrite"
	Configured bool     `yaml:"configured" json:"configured"` // true once user explicitly set folders/chats via UI
}

type MediaConfig struct {
	CacheDir            string              `yaml:"cache_dir"`
	CacheMaxSize        string              `yaml:"cache_max_size"`
	AutoTranscribeVoice bool                `yaml:"auto_transcribe_voice"`
	MaxFileDownloadSize string              `yaml:"max_file_download_size"`
	Transcription       TranscriptionConfig `yaml:"transcription"`
}

type TranscriptionConfig struct {
	Enabled bool   `yaml:"enabled"`
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
}

type WebConfig struct {
	Port int `yaml:"port"`
}

func DefaultConfig() Config {
	homeDir, _ := os.UserHomeDir()
	return Config{
		Access: AccessConfig{
			Mode: "readonly",
		},
		Media: MediaConfig{
			CacheDir:            filepath.Join(homeDir, DefaultConfigDir, DefaultMediaDir),
			CacheMaxSize:        "1GB",
			AutoTranscribeVoice: false,
			MaxFileDownloadSize: "50MB",
			Transcription: TranscriptionConfig{
				Enabled: false,
				BaseURL: "https://api.openai.com/v1",
				Model:   "whisper-1",
			},
		},
		Web: WebConfig{
			Port: DefaultWebPort,
		},
	}
}

// Provider is the read-only interface for accessing config.
// Allows mocking in tests.
type Provider interface {
	Get() Config
}

// Manager handles config loading, saving, and hot-reload.
// Implements Provider.
type Manager struct {
	mu       sync.RWMutex
	cfg      Config
	path     string
	watchers []func(Config)
}

// NewManagerForTesting creates a Manager with a custom config dir. For tests only.
func NewManagerForTesting(dir string) *Manager {
	configPath := filepath.Join(dir, DefaultConfigFile)
	m := &Manager{
		cfg:  DefaultConfig(),
		path: configPath,
	}
	m.load() // ignore error if file doesn't exist
	return m
}

func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home dir: %w", err)
	}

	configDir := filepath.Join(homeDir, DefaultConfigDir)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}

	configPath := filepath.Join(configDir, DefaultConfigFile)

	m := &Manager{
		cfg:  DefaultConfig(),
		path: configPath,
	}

	if err := m.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load config: %w", err)
	}

	return m, nil
}

func (m *Manager) Get() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}

func (m *Manager) Update(fn func(*Config)) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	updated := m.cfg
	fn(&updated)
	m.cfg = updated

	if err := m.save(); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	for _, w := range m.watchers {
		w(updated)
	}

	return nil
}

func (m *Manager) OnChange(fn func(Config)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.watchers = append(m.watchers, fn)
}

func (m *Manager) Path() string {
	return m.path
}

func (m *Manager) ConfigDir() string {
	return filepath.Dir(m.path)
}

func (m *Manager) SessionPath() string {
	return filepath.Join(m.ConfigDir(), "session.json")
}

func (m *Manager) load() error {
	data, err := os.ReadFile(m.path)
	if err != nil {
		return err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	defaults := DefaultConfig()
	if cfg.Access.Mode == "" {
		cfg.Access.Mode = defaults.Access.Mode
	}
	if cfg.Media.CacheDir == "" {
		cfg.Media.CacheDir = defaults.Media.CacheDir
	}
	if cfg.Media.CacheMaxSize == "" {
		cfg.Media.CacheMaxSize = defaults.Media.CacheMaxSize
	}
	if cfg.Media.MaxFileDownloadSize == "" {
		cfg.Media.MaxFileDownloadSize = defaults.Media.MaxFileDownloadSize
	}
	if cfg.Web.Port == 0 {
		cfg.Web.Port = defaults.Web.Port
	}

	m.cfg = cfg
	return nil
}

func (m *Manager) save() error {
	data, err := yaml.Marshal(m.cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	return os.WriteFile(m.path, data, 0600)
}

// WatchFile starts watching the config file for external changes.
// It reloads config and notifies watchers when the file is modified.
func (m *Manager) WatchFile() error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create file watcher: %w", err)
	}

	go func() {
		defer watcher.Close()
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
					m.mu.Lock()
					if err := m.load(); err != nil {
						log.Error().Err(err).Msg("failed to reload config")
					} else {
						cfg := m.cfg
						for _, w := range m.watchers {
							w(cfg)
						}
						log.Info().Msg("config reloaded from file")
					}
					m.mu.Unlock()
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Error().Err(err).Msg("config file watcher error")
			}
		}
	}()

	return watcher.Add(m.ConfigDir())
}

// SafeConfig returns config without sensitive fields (for API responses).
func (m *Manager) SafeConfig() map[string]any {
	cfg := m.Get()
	return map[string]any{
		"telegram": map[string]any{
			"api_id":   cfg.Telegram.APIID,
			"has_hash": cfg.Telegram.APIHash != "",
		},
		"access": cfg.Access,
		"media": map[string]any{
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
		},
		"web": cfg.Web,
		"setup_done": cfg.SetupDone,
	}
}
