package media

import (
	"context"
	"fmt"
	"os"
	"sync"

	openai "github.com/sashabaranov/go-openai"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
)

// TranscriptionResult contains the result of audio transcription.
type TranscriptionResult struct {
	Text     string  `json:"text"`
	Duration int     `json:"duration,omitempty"`
	Language string  `json:"language,omitempty"`
}

// Transcriber handles audio-to-text transcription via OpenAI-compatible API.
type Transcriber struct {
	cfg   config.Provider
	mu    sync.RWMutex
	cache map[string]*TranscriptionResult // key: "chatID_messageID"
}

func NewTranscriber(cfg config.Provider) *Transcriber {
	return &Transcriber{
		cfg:   cfg,
		cache: make(map[string]*TranscriptionResult),
	}
}

// Transcribe transcribes an audio file. Returns cached result if available.
func (t *Transcriber) Transcribe(ctx context.Context, filePath string, cacheKey string, language string) (*TranscriptionResult, error) {
	cfg := t.cfg.Get()

	if !cfg.Media.Transcription.Enabled {
		return nil, fmt.Errorf("transcription is disabled — enable it in settings")
	}

	if cfg.Media.Transcription.APIKey == "" {
		// Try env variable.
		envKey := os.Getenv("TRANSCRIPTION_API_KEY")
		if envKey == "" {
			return nil, fmt.Errorf("transcription API key not configured — set it in settings")
		}
		cfg.Media.Transcription.APIKey = envKey
	}

	// Check cache.
	t.mu.RLock()
	if cached, ok := t.cache[cacheKey]; ok {
		t.mu.RUnlock()
		return cached, nil
	}
	t.mu.RUnlock()

	// Create OpenAI client with custom base URL.
	clientCfg := openai.DefaultConfig(cfg.Media.Transcription.APIKey)
	clientCfg.BaseURL = cfg.Media.Transcription.BaseURL
	client := openai.NewClientWithConfig(clientCfg)

	model := cfg.Media.Transcription.Model
	if model == "" {
		model = "whisper-1"
	}

	req := openai.AudioRequest{
		Model:    model,
		FilePath: filePath,
	}
	if language != "" && language != "auto" {
		req.Language = language
	}

	resp, err := client.CreateTranscription(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("transcription API call failed: %w", err)
	}

	result := &TranscriptionResult{
		Text:     resp.Text,
		Language: resp.Language,
	}

	// Cache result.
	t.mu.Lock()
	t.cache[cacheKey] = result
	t.mu.Unlock()

	return result, nil
}

// ClearCache clears the transcription cache.
func (t *Transcriber) ClearCache() {
	t.mu.Lock()
	t.cache = make(map[string]*TranscriptionResult)
	t.mu.Unlock()
}
