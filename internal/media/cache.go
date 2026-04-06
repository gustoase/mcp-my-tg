package media

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
)

// Cache manages the LRU media file cache.
type Cache struct {
	cfg config.Provider
}

func NewCache(cfg config.Provider) *Cache {
	return &Cache{cfg: cfg}
}

// Stats returns cache usage info.
type CacheStats struct {
	Dir        string `json:"dir"`
	FileCount  int    `json:"file_count"`
	TotalSize  int64  `json:"total_size"`
	MaxSize    int64  `json:"max_size"`
	UsageRatio float64 `json:"usage_ratio"`
}

// GetStats returns current cache statistics.
func (c *Cache) GetStats() (*CacheStats, error) {
	cfg := c.cfg.Get()
	dir := cfg.Media.CacheDir
	maxSize := parseSize(cfg.Media.CacheMaxSize)

	var totalSize int64
	var fileCount int

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return &CacheStats{Dir: dir, MaxSize: maxSize}, nil
		}
		return nil, fmt.Errorf("read cache dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		totalSize += info.Size()
		fileCount++
	}

	ratio := float64(0)
	if maxSize > 0 {
		ratio = float64(totalSize) / float64(maxSize)
	}

	return &CacheStats{
		Dir:        dir,
		FileCount:  fileCount,
		TotalSize:  totalSize,
		MaxSize:    maxSize,
		UsageRatio: ratio,
	}, nil
}

// Cleanup removes oldest files until cache is under max size.
func (c *Cache) Cleanup() error {
	cfg := c.cfg.Get()
	dir := cfg.Media.CacheDir
	maxSize := parseSize(cfg.Media.CacheMaxSize)

	if maxSize <= 0 {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read cache dir: %w", err)
	}

	type fileInfo struct {
		path    string
		size    int64
		modTime int64
	}

	var files []fileInfo
	var totalSize int64

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, fileInfo{
			path:    filepath.Join(dir, entry.Name()),
			size:    info.Size(),
			modTime: info.ModTime().UnixNano(),
		})
		totalSize += info.Size()
	}

	if totalSize <= maxSize {
		return nil
	}

	// Sort by modification time (oldest first).
	sort.Slice(files, func(i, j int) bool {
		return files[i].modTime < files[j].modTime
	})

	for _, f := range files {
		if totalSize <= maxSize {
			break
		}
		if err := os.Remove(f.path); err != nil {
			log.Warn().Err(err).Str("path", f.path).Msg("failed to remove cached file")
			continue
		}
		totalSize -= f.size
		log.Debug().Str("path", f.path).Msg("removed cached file (LRU cleanup)")
	}

	return nil
}

// Clear removes all cached files.
func (c *Cache) Clear() error {
	dir := c.cfg.Get().Media.CacheDir
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read cache dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		os.Remove(filepath.Join(dir, entry.Name()))
	}

	return nil
}

// parseSize parses human-readable size like "1GB", "500MB".
func parseSize(s string) int64 {
	s = strings.TrimSpace(strings.ToUpper(s))

	// Check longest suffixes first to avoid "B" matching before "GB".
	suffixes := []struct {
		suffix string
		mult   int64
	}{
		{"TB", 1024 * 1024 * 1024 * 1024},
		{"GB", 1024 * 1024 * 1024},
		{"MB", 1024 * 1024},
		{"KB", 1024},
		{"B", 1},
	}

	for _, entry := range suffixes {
		if strings.HasSuffix(s, entry.suffix) {
			numStr := strings.TrimSuffix(s, entry.suffix)
			num, err := strconv.ParseFloat(strings.TrimSpace(numStr), 64)
			if err != nil {
				return 0
			}
			return int64(num * float64(entry.mult))
		}
	}

	// Try plain number (bytes).
	num, _ := strconv.ParseInt(s, 10, 64)
	return num
}
