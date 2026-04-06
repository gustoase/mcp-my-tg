package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
)

// Folder represents a Telegram folder (dialog filter).
type Folder struct {
	ID        int      `json:"id"`
	Title     string   `json:"title"`
	Emoji     string   `json:"emoji,omitempty"`
	ChatCount int      `json:"chat_count"`
}

// GetFolders returns all Telegram folders (dialog filters).
func (c *Client) GetFolders(ctx context.Context) ([]Folder, error) {
	api := c.API()

	filters, err := api.MessagesGetDialogFilters(ctx)
	if err != nil {
		return nil, fmt.Errorf("get dialog filters: %w", err)
	}

	var folders []Folder
	for _, f := range filters.GetFilters() {
		switch v := f.(type) {
		case *tg.DialogFilter:
			chatCount := len(v.GetIncludePeers())
			emoji, _ := v.GetEmoticon()
			folders = append(folders, Folder{
				ID:        v.GetID(),
				Title:     v.GetTitle().Text,
				Emoji:     emoji,
				ChatCount: chatCount,
			})
		case *tg.DialogFilterChatlist:
			chatCount := len(v.GetIncludePeers())
			emoji, _ := v.GetEmoticon()
			folders = append(folders, Folder{
				ID:        v.GetID(),
				Title:     v.GetTitle().Text,
				Emoji:     emoji,
				ChatCount: chatCount,
			})
		}
	}

	return folders, nil
}

// GetFolderChatIDs returns peer IDs included in a specific folder.
func (c *Client) GetFolderChatIDs(ctx context.Context, folderID int) ([]int64, error) {
	api := c.API()

	filters, err := api.MessagesGetDialogFilters(ctx)
	if err != nil {
		return nil, fmt.Errorf("get dialog filters: %w", err)
	}

	for _, f := range filters.GetFilters() {
		switch v := f.(type) {
		case *tg.DialogFilter:
			if v.GetID() == folderID {
				peers := v.GetIncludePeers()
				c.cacheFolderPeers(peers)
				return extractPeerIDs(peers), nil
			}
		case *tg.DialogFilterChatlist:
			if v.GetID() == folderID {
				peers := v.GetIncludePeers()
				c.cacheFolderPeers(peers)
				return extractPeerIDs(peers), nil
			}
		}
	}

	return nil, fmt.Errorf("folder %d not found", folderID)
}

func (c *Client) cacheFolderPeers(peers []tg.InputPeerClass) {
	for _, p := range peers {
		switch v := p.(type) {
		case *tg.InputPeerUser:
			c.peers.Store(v.UserID, v)
		case *tg.InputPeerChat:
			c.peers.Store(v.ChatID, v)
		case *tg.InputPeerChannel:
			c.peers.Store(v.ChannelID, v)
		}
	}
}

func extractPeerIDs(peers []tg.InputPeerClass) []int64 {
	ids := make([]int64, 0, len(peers))
	for _, p := range peers {
		switch v := p.(type) {
		case *tg.InputPeerUser:
			ids = append(ids, v.UserID)
		case *tg.InputPeerChat:
			ids = append(ids, v.ChatID)
		case *tg.InputPeerChannel:
			ids = append(ids, v.ChannelID)
		}
	}
	return ids
}
