package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
)

// Chat represents a Telegram chat (dialog).
type Chat struct {
	ID                int64  `json:"id"`
	Title             string `json:"title"`
	Type              string `json:"type"` // "private", "group", "supergroup", "channel"
	UnreadCount       int    `json:"unread_count"`
	LastMessagePreview string `json:"last_message_preview,omitempty"`
	LastMessageDate   int64  `json:"last_message_date,omitempty"`
}

// GetChats returns dialogs, optionally filtered by folder.
func (c *Client) GetChats(ctx context.Context, folderID *int, limit int, query string) ([]Chat, error) {
	api := c.API()

	if limit <= 0 {
		limit = 50
	}

	var chats []Chat

	if folderID != nil {
		// Get chats from specific folder.
		chatIDs, err := c.GetFolderChatIDs(ctx, *folderID)
		if err != nil {
			return nil, err
		}
		_ = chatIDs // Used for filtering below.
	}

	// Fetch dialogs.
	dialogs, err := api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		OffsetPeer: &tg.InputPeerEmpty{},
		Limit:      limit,
	})
	if err != nil {
		return nil, fmt.Errorf("get dialogs: %w", err)
	}

	var (
		users    = make(map[int64]*tg.User)
		chatMap  = make(map[int64]*tg.Chat)
		chanMap  = make(map[int64]*tg.Channel)
		msgMap   = make(map[int64]*tg.Message)
	)

	switch d := dialogs.(type) {
	case *tg.MessagesDialogs:
		c.peers.StoreFromEntities(d.Users, d.Chats)
		indexEntities(d.Users, d.Chats, d.Messages, users, chatMap, chanMap, msgMap)
	case *tg.MessagesDialogsSlice:
		c.peers.StoreFromEntities(d.Users, d.Chats)
		indexEntities(d.Users, d.Chats, d.Messages, users, chatMap, chanMap, msgMap)
	}

	switch d := dialogs.(type) {
	case *tg.MessagesDialogs:
		chats = extractChats(d.Dialogs, users, chatMap, chanMap, msgMap, folderID, query)
	case *tg.MessagesDialogsSlice:
		chats = extractChats(d.Dialogs, users, chatMap, chanMap, msgMap, folderID, query)
	}

	return chats, nil
}

func indexEntities(
	userList []tg.UserClass,
	chatList []tg.ChatClass,
	msgList []tg.MessageClass,
	users map[int64]*tg.User,
	chatMap map[int64]*tg.Chat,
	chanMap map[int64]*tg.Channel,
	msgMap map[int64]*tg.Message,
) {
	for _, u := range userList {
		if user, ok := u.(*tg.User); ok {
			users[user.ID] = user
		}
	}
	for _, ch := range chatList {
		switch v := ch.(type) {
		case *tg.Chat:
			chatMap[v.ID] = v
		case *tg.Channel:
			chanMap[v.ID] = v
		}
	}
	for _, m := range msgList {
		if msg, ok := m.(*tg.Message); ok {
			peer := msg.PeerID
			switch p := peer.(type) {
			case *tg.PeerUser:
				msgMap[p.UserID] = msg
			case *tg.PeerChat:
				msgMap[p.ChatID] = msg
			case *tg.PeerChannel:
				msgMap[p.ChannelID] = msg
			}
		}
	}
}

func extractChats(
	dialogs []tg.DialogClass,
	users map[int64]*tg.User,
	chatMap map[int64]*tg.Chat,
	chanMap map[int64]*tg.Channel,
	msgMap map[int64]*tg.Message,
	folderID *int,
	query string,
) []Chat {
	var result []Chat

	for _, d := range dialogs {
		dialog, ok := d.(*tg.Dialog)
		if !ok {
			continue
		}

		// Filter by folder if specified.
		if folderID != nil && dialog.FolderID != *folderID {
			continue
		}

		var (
			id    int64
			title string
			typ   string
		)

		switch p := dialog.Peer.(type) {
		case *tg.PeerUser:
			id = p.UserID
			typ = "private"
			if u, ok := users[p.UserID]; ok {
				title = formatUserName(u)
			}
		case *tg.PeerChat:
			id = p.ChatID
			typ = "group"
			if ch, ok := chatMap[p.ChatID]; ok {
				title = ch.Title
			}
		case *tg.PeerChannel:
			id = p.ChannelID
			if ch, ok := chanMap[p.ChannelID]; ok {
				title = ch.Title
				if ch.Broadcast {
					typ = "channel"
				} else {
					typ = "supergroup"
				}
			}
		}

		// Filter by query if specified.
		if query != "" && !containsCI(title, query) {
			continue
		}

		chat := Chat{
			ID:          id,
			Title:       title,
			Type:        typ,
			UnreadCount: dialog.UnreadCount,
		}

		if msg, ok := msgMap[id]; ok {
			chat.LastMessagePreview = truncate(msg.Message, 100)
			chat.LastMessageDate = int64(msg.Date)
		}

		result = append(result, chat)
	}

	return result
}

func formatUserName(u *tg.User) string {
	if u.FirstName != "" && u.LastName != "" {
		return u.FirstName + " " + u.LastName
	}
	if u.FirstName != "" {
		return u.FirstName
	}
	if u.Username != "" {
		return "@" + u.Username
	}
	return fmt.Sprintf("user_%d", u.ID)
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}

func containsCI(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(substr) == 0 ||
		findCI(s, substr))
}

func findCI(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if equalFoldASCII(s[i:i+len(substr)], substr) {
			return true
		}
	}
	return false
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
