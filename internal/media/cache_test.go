package media

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
)

// mockCfg implements config.Provider for testing.
type mockCfg struct {
	cfg config.Config
}

func (m *mockCfg) Get() config.Config { return m.cfg }

func newTestCache(t *testing.T, maxSize string) (*Cache, string) {
	t.Helper()
	tmpDir := t.TempDir()
	return NewCache(&mockCfg{cfg: config.Config{
		Media: config.MediaConfig{
			CacheDir:     tmpDir,
			CacheMaxSize: maxSize,
		},
	}}), tmpDir
}

func TestParseSize(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"1GB", 1024 * 1024 * 1024},
		{"500MB", 500 * 1024 * 1024},
		{"100KB", 100 * 1024},
		{"1024B", 1024},
		{"0", 0},
		{"", 0},
		{"2.5GB", int64(2.5 * 1024 * 1024 * 1024)},
	}

	for _, tt := range tests {
		result := parseSize(tt.input)
		if result != tt.expected {
			t.Errorf("parseSize(%q) = %d, expected %d", tt.input, result, tt.expected)
		}
	}
}

func TestCacheGetStats_EmptyDir(t *testing.T) {
	cache, _ := newTestCache(t, "1GB")

	stats, err := cache.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.FileCount != 0 {
		t.Errorf("expected 0 files, got %d", stats.FileCount)
	}
	if stats.TotalSize != 0 {
		t.Errorf("expected 0 size, got %d", stats.TotalSize)
	}
}

func TestCacheGetStats_WithFiles(t *testing.T) {
	cache, tmpDir := newTestCache(t, "1GB")

	os.WriteFile(filepath.Join(tmpDir, "file1.jpg"), make([]byte, 1000), 0600)
	os.WriteFile(filepath.Join(tmpDir, "file2.ogg"), make([]byte, 2000), 0600)

	stats, err := cache.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.FileCount != 2 {
		t.Errorf("expected 2 files, got %d", stats.FileCount)
	}
	if stats.TotalSize != 3000 {
		t.Errorf("expected 3000 bytes, got %d", stats.TotalSize)
	}
}

func TestCacheClear(t *testing.T) {
	cache, tmpDir := newTestCache(t, "1GB")

	os.WriteFile(filepath.Join(tmpDir, "file1.jpg"), make([]byte, 100), 0600)
	os.WriteFile(filepath.Join(tmpDir, "file2.ogg"), make([]byte, 200), 0600)

	if err := cache.Clear(); err != nil {
		t.Fatal(err)
	}

	entries, _ := os.ReadDir(tmpDir)
	if len(entries) != 0 {
		t.Errorf("expected empty dir after clear, got %d entries", len(entries))
	}
}

func TestCacheCleanup(t *testing.T) {
	cache, tmpDir := newTestCache(t, "2000B")

	os.WriteFile(filepath.Join(tmpDir, "old.jpg"), make([]byte, 1000), 0600)
	os.WriteFile(filepath.Join(tmpDir, "new.jpg"), make([]byte, 2000), 0600)

	if err := cache.Cleanup(); err != nil {
		t.Fatal(err)
	}

	entries, _ := os.ReadDir(tmpDir)
	totalSize := int64(0)
	for _, e := range entries {
		info, _ := e.Info()
		totalSize += info.Size()
	}
	if totalSize > 2000 {
		t.Errorf("expected total under 2000 after cleanup, got %d", totalSize)
	}
}

func TestCacheGetStats_NonexistentDir(t *testing.T) {
	cache := NewCache(&mockCfg{cfg: config.Config{
		Media: config.MediaConfig{CacheDir: "/nonexistent/path", CacheMaxSize: "1GB"},
	}})

	stats, err := cache.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.FileCount != 0 {
		t.Errorf("expected 0 files for nonexistent dir, got %d", stats.FileCount)
	}
}
