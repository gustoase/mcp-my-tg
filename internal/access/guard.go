package access

import (
	"fmt"
	"strings"

	"github.com/a-drozdov/mcp-my-tg/internal/config"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

// Guard enforces folder/chat access control based on config.
type Guard struct {
	cfg config.Provider
}

func NewGuard(cfg config.Provider) *Guard {
	return &Guard{cfg: cfg}
}

// CheckChatAccess returns an error if the chat is not in the allow-list.
// If access is not explicitly configured, all chats are allowed.
func (g *Guard) CheckChatAccess(chatID int64) error {
	cfg := g.cfg.Get()

	// If never explicitly configured via UI, allow all.
	if !cfg.Access.Configured && len(cfg.Access.Chats) == 0 && len(cfg.Access.Folders) == 0 {
		return nil
	}

	// Check explicit chat allow-list.
	for _, c := range cfg.Access.Chats {
		if matchesChatID(c, chatID) {
			return nil
		}
	}

	// If only folders are configured (no explicit chats), we can't check here
	// because folder membership requires API calls. Allow and let folder filter handle it.
	if len(cfg.Access.Chats) == 0 && len(cfg.Access.Folders) > 0 {
		return nil
	}

	return fmt.Errorf("chat %d is not in the allowed list", chatID)
}

// CheckWriteAccess returns an error if mode is not "readwrite".
func (g *Guard) CheckWriteAccess() error {
	cfg := g.cfg.Get()
	if cfg.Access.Mode != "readwrite" {
		return fmt.Errorf("write access denied: mode is %q, set to \"readwrite\" in settings", cfg.Access.Mode)
	}
	return nil
}

// FilterFolders filters folders based on the allow-list.
func (g *Guard) FilterFolders(folders []tgclient.Folder) []tgclient.Folder {
	cfg := g.cfg.Get()

	if !cfg.Access.Configured && len(cfg.Access.Folders) == 0 {
		return folders
	}

	allowed := make(map[string]bool, len(cfg.Access.Folders))
	for _, f := range cfg.Access.Folders {
		allowed[strings.ToLower(f)] = true
	}

	var filtered []tgclient.Folder
	for _, f := range folders {
		if allowed[strings.ToLower(f.Title)] {
			filtered = append(filtered, f)
		}
	}
	return filtered
}

// IsReadOnly returns true if mode is readonly.
func (g *Guard) IsReadOnly() bool {
	return g.cfg.Get().Access.Mode != "readwrite"
}

func matchesChatID(configured string, chatID int64) bool {
	// Try numeric match.
	if fmt.Sprintf("%d", chatID) == configured {
		return true
	}
	// Username-based matching not possible without API call, skip.
	return false
}
