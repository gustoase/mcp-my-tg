package media

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

// Downloader handles media download and caching.
type Downloader struct {
	cfg    config.Provider
	client *tgclient.Client
}

func NewDownloader(cfg config.Provider, client *tgclient.Client) *Downloader {
	return &Downloader{cfg: cfg, client: client}
}

// DownloadResult contains the result of a media download.
type DownloadResult struct {
	FilePath  string `json:"file_path"`
	FileName  string `json:"file_name"`
	FileSize  int64  `json:"file_size"`
	MimeType  string `json:"mime_type"`
	MediaType string `json:"media_type"`
	Duration  int    `json:"duration,omitempty"`
	Base64    string `json:"base64,omitempty"`
	Content   string `json:"content,omitempty"` // For text files.
}

// Download downloads media from a message, using cache if available.
func (d *Downloader) Download(ctx context.Context, chatID int64, messageID int, asBase64 bool) (*DownloadResult, error) {
	media, err := d.client.GetDownloadableMedia(ctx, chatID, messageID)
	if err != nil {
		return nil, err
	}

	cacheDir := d.cfg.Get().Media.CacheDir
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}

	// Check cache.
	cachedPath := filepath.Join(cacheDir, fmt.Sprintf("%d_%d_%s", chatID, messageID, media.FileName))
	if info, err := os.Stat(cachedPath); err == nil && info.Size() > 0 {
		log.Debug().Str("path", cachedPath).Msg("media cache hit")
		return d.buildResult(cachedPath, media, asBase64)
	}

	// Download to file.
	f, err := os.Create(cachedPath)
	if err != nil {
		return nil, fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	written, err := d.client.DownloadMedia(ctx, media.InputLocation, f)
	if err != nil {
		os.Remove(cachedPath)
		return nil, fmt.Errorf("download: %w", err)
	}

	log.Info().
		Str("file", media.FileName).
		Int64("size", written).
		Str("type", media.MediaType).
		Msg("media downloaded")

	return d.buildResult(cachedPath, media, asBase64)
}

func (d *Downloader) buildResult(path string, media *tgclient.DownloadableMedia, asBase64 bool) (*DownloadResult, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	result := &DownloadResult{
		FilePath:  path,
		FileName:  media.FileName,
		FileSize:  info.Size(),
		MimeType:  media.MimeType,
		MediaType: media.MediaType,
		Duration:  media.Duration,
	}

	// Return base64 for photos.
	if asBase64 || media.MediaType == "photo" {
		data, err := os.ReadFile(path)
		if err == nil {
			result.Base64 = base64.StdEncoding.EncodeToString(data)
		}
	}

	// Extract text content for text files.
	if isTextFile(media.MimeType, media.FileName) {
		data, err := os.ReadFile(path)
		if err == nil && len(data) <= 100*1024 { // 100KB limit
			result.Content = string(data)
		}
	}

	return result, nil
}

func isTextFile(mimeType, fileName string) bool {
	textMimes := []string{
		"text/", "application/json", "application/xml",
		"application/javascript", "application/typescript",
		"application/x-yaml", "application/toml",
	}
	for _, tm := range textMimes {
		if strings.HasPrefix(mimeType, tm) {
			return true
		}
	}

	textExts := []string{
		".txt", ".md", ".json", ".yaml", ".yml", ".toml",
		".csv", ".xml", ".html", ".css", ".js", ".ts",
		".py", ".go", ".rs", ".java", ".kt", ".swift",
		".sh", ".bash", ".zsh", ".fish", ".env", ".gitignore",
		".sql", ".graphql", ".proto", ".dockerfile",
	}
	ext := strings.ToLower(filepath.Ext(fileName))
	for _, te := range textExts {
		if ext == te {
			return true
		}
	}

	return false
}
