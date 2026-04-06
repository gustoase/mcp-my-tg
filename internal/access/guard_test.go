package access

import (
	"testing"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

// mockConfig implements config.Provider for testing.
type mockConfig struct {
	cfg config.Config
}

func (m *mockConfig) Get() config.Config { return m.cfg }

func TestCheckChatAccess_NoRestrictions(t *testing.T) {
	guard := NewGuard(&mockConfig{cfg: config.Config{
		Access: config.AccessConfig{Mode: "readonly"},
	}})

	if err := guard.CheckChatAccess(12345); err != nil {
		t.Errorf("expected no error with empty allow-list, got: %v", err)
	}
}

func TestCheckChatAccess_WithAllowList(t *testing.T) {
	guard := NewGuard(&mockConfig{cfg: config.Config{
		Access: config.AccessConfig{
			Chats: []string{"100", "200"},
			Mode:  "readonly",
		},
	}})

	if err := guard.CheckChatAccess(100); err != nil {
		t.Errorf("expected chat 100 to be allowed, got: %v", err)
	}
	if err := guard.CheckChatAccess(999); err == nil {
		t.Error("expected chat 999 to be denied")
	}
}

func TestCheckChatAccess_FoldersOnly(t *testing.T) {
	guard := NewGuard(&mockConfig{cfg: config.Config{
		Access: config.AccessConfig{
			Folders: []string{"Work"},
			Mode:    "readonly",
		},
	}})

	// With only folders configured (no chats), should allow through.
	if err := guard.CheckChatAccess(12345); err != nil {
		t.Errorf("expected access allowed with folders-only config, got: %v", err)
	}
}

func TestCheckWriteAccess(t *testing.T) {
	tests := []struct {
		mode    string
		allowed bool
	}{
		{"readonly", false},
		{"readwrite", true},
	}

	for _, tt := range tests {
		guard := NewGuard(&mockConfig{cfg: config.Config{
			Access: config.AccessConfig{Mode: tt.mode},
		}})

		err := guard.CheckWriteAccess()
		if tt.allowed && err != nil {
			t.Errorf("mode %q: expected write allowed, got error: %v", tt.mode, err)
		}
		if !tt.allowed && err == nil {
			t.Errorf("mode %q: expected write denied", tt.mode)
		}
	}
}

func TestFilterFolders(t *testing.T) {
	guard := NewGuard(&mockConfig{cfg: config.Config{
		Access: config.AccessConfig{Folders: []string{"Work", "Projects"}},
	}})

	folders := []tgclient.Folder{
		{ID: 1, Title: "Work"},
		{ID: 2, Title: "Personal"},
		{ID: 3, Title: "Projects"},
	}

	filtered := guard.FilterFolders(folders)
	if len(filtered) != 2 {
		t.Fatalf("expected 2 filtered folders, got %d", len(filtered))
	}
	if filtered[0].Title != "Work" || filtered[1].Title != "Projects" {
		t.Error("unexpected folder order")
	}
}

func TestFilterFolders_NoRestrictions(t *testing.T) {
	guard := NewGuard(&mockConfig{cfg: config.Config{}})

	folders := []tgclient.Folder{{ID: 1, Title: "A"}, {ID: 2, Title: "B"}}
	filtered := guard.FilterFolders(folders)
	if len(filtered) != 2 {
		t.Errorf("expected all folders when no restrictions, got %d", len(filtered))
	}
}

func TestFilterFolders_CaseInsensitive(t *testing.T) {
	guard := NewGuard(&mockConfig{cfg: config.Config{
		Access: config.AccessConfig{Folders: []string{"work"}},
	}})

	folders := []tgclient.Folder{{ID: 1, Title: "Work"}}
	filtered := guard.FilterFolders(folders)
	if len(filtered) != 1 {
		t.Error("expected case-insensitive folder match")
	}
}

func TestIsReadOnly(t *testing.T) {
	guard := NewGuard(&mockConfig{cfg: config.Config{
		Access: config.AccessConfig{Mode: "readonly"},
	}})
	if !guard.IsReadOnly() {
		t.Error("expected IsReadOnly true")
	}

	guard = NewGuard(&mockConfig{cfg: config.Config{
		Access: config.AccessConfig{Mode: "readwrite"},
	}})
	if guard.IsReadOnly() {
		t.Error("expected IsReadOnly false")
	}
}
