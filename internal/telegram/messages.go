package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
)

// MediaInfo describes media attached to a message.
type MediaInfo struct {
	Type      string `json:"type"` // photo, voice, video_note, document, video, audio, sticker
	FileID    string `json:"file_id,omitempty"`
	FileName  string `json:"file_name,omitempty"`
	FileSize  int64  `json:"file_size,omitempty"`
	MimeType  string `json:"mime_type,omitempty"`
	Duration  int    `json:"duration,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
}

// Message represents a Telegram message.
type Message struct {
	ID         int        `json:"id"`
	SenderName string     `json:"sender_name"`
	SenderID   int64      `json:"sender_id"`
	Text       string     `json:"text"`
	Date       int        `json:"date"`
	ReplyToID  int        `json:"reply_to_id,omitempty"`
	Media      *MediaInfo `json:"media,omitempty"`
}

// GetMessagesRequest specifies parameters for reading messages.
type GetMessagesRequest struct {
	ChatID   int64
	Limit    int
	OffsetID int
	MinDate  int
	MaxDate  int
}

// GetMessages reads messages from a chat.
func (c *Client) GetMessages(ctx context.Context, req GetMessagesRequest) ([]Message, error) {
	api := c.API()

	if req.Limit <= 0 {
		req.Limit = 50
	}

	peer, err := c.ResolvePeer(ctx, req.ChatID)
	if err != nil {
		return nil, err
	}

	history, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
		Peer:     peer,
		Limit:    req.Limit,
		OffsetID: req.OffsetID,
	})
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	// Cache peers and build user index for sender names.
	users := make(map[int64]string)
	switch h := history.(type) {
	case *tg.MessagesMessages:
		c.peers.StoreFromEntities(h.Users, h.Chats)
		indexUserNames(h.Users, users)
		return convertMessages(h.Messages, users), nil
	case *tg.MessagesMessagesSlice:
		c.peers.StoreFromEntities(h.Users, h.Chats)
		indexUserNames(h.Users, users)
		return convertMessages(h.Messages, users), nil
	case *tg.MessagesChannelMessages:
		c.peers.StoreFromEntities(h.Users, h.Chats)
		indexUserNames(h.Users, users)
		return convertMessages(h.Messages, users), nil
	}

	return nil, nil
}

// SearchMessagesRequest specifies parameters for message search.
type SearchMessagesRequest struct {
	Query     string
	ChatID    *int64
	Limit     int
	MinDate   int
	MaxDate   int
	MediaType string // photo, voice, document, video, audio, or empty for all
}

// SearchMessages searches for messages.
func (c *Client) SearchMessages(ctx context.Context, req SearchMessagesRequest) ([]Message, error) {
	api := c.API()

	if req.Limit <= 0 {
		req.Limit = 50
	}

	var peer tg.InputPeerClass
	if req.ChatID != nil {
		var err error
		peer, err = c.ResolvePeer(ctx, *req.ChatID)
		if err != nil {
			return nil, err
		}
	} else {
		peer = &tg.InputPeerEmpty{}
	}

	filter := resolveMediaFilter(req.MediaType)

	result, err := api.MessagesSearch(ctx, &tg.MessagesSearchRequest{
		Peer:    peer,
		Q:       req.Query,
		Filter:  filter,
		Limit:   req.Limit,
		MinDate: req.MinDate,
		MaxDate: req.MaxDate,
	})
	if err != nil {
		return nil, fmt.Errorf("search messages: %w", err)
	}

	users := make(map[int64]string)
	switch r := result.(type) {
	case *tg.MessagesMessages:
		c.peers.StoreFromEntities(r.Users, r.Chats)
		indexUserNames(r.Users, users)
		return convertMessages(r.Messages, users), nil
	case *tg.MessagesMessagesSlice:
		c.peers.StoreFromEntities(r.Users, r.Chats)
		indexUserNames(r.Users, users)
		return convertMessages(r.Messages, users), nil
	case *tg.MessagesChannelMessages:
		c.peers.StoreFromEntities(r.Users, r.Chats)
		indexUserNames(r.Users, users)
		return convertMessages(r.Messages, users), nil
	}

	return nil, nil
}

// SendMessage sends a text message to a chat.
func (c *Client) SendMessage(ctx context.Context, chatID int64, text string, replyToID *int) error {
	api := c.API()

	peer, err := c.ResolvePeer(ctx, chatID)
	if err != nil {
		return err
	}

	req := &tg.MessagesSendMessageRequest{
		Peer:    peer,
		Message: text,
	}

	if replyToID != nil {
		req.ReplyTo = &tg.InputReplyToMessage{
			ReplyToMsgID: *replyToID,
		}
	}

	_, err = api.MessagesSendMessage(ctx, req)
	if err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}

// ResolvePeer resolves a chat ID to an InputPeer.
// It checks the local cache first (populated from dialog/message responses),
// then falls back to API calls if the peer is not cached.
func (c *Client) ResolvePeer(ctx context.Context, chatID int64) (tg.InputPeerClass, error) {
	// Check cache first — this has full access hashes from dialog fetches.
	if peer, ok := c.peers.Load(chatID); ok {
		return peer, nil
	}

	// Not cached — try to fetch dialogs to populate the cache, then retry.
	if _, err := c.GetChats(ctx, nil, 100, ""); err == nil {
		if peer, ok := c.peers.Load(chatID); ok {
			return peer, nil
		}
	}

	// Last resort: assume basic group chat (no access hash needed).
	return &tg.InputPeerChat{ChatID: chatID}, nil
}

func indexUserNames(userList []tg.UserClass, users map[int64]string) {
	for _, u := range userList {
		if user, ok := u.(*tg.User); ok {
			users[user.ID] = formatUserName(user)
		}
	}
}

func convertMessages(msgs []tg.MessageClass, users map[int64]string) []Message {
	result := make([]Message, 0, len(msgs))

	for _, m := range msgs {
		msg, ok := m.(*tg.Message)
		if !ok {
			continue
		}

		converted := Message{
			ID:   msg.ID,
			Text: msg.Message,
			Date: msg.Date,
		}

		// Sender info.
		if fromID := msg.FromID; fromID != nil {
			switch p := fromID.(type) {
			case *tg.PeerUser:
				converted.SenderID = p.UserID
				converted.SenderName = users[p.UserID]
			}
		}

		// Reply info.
		if replyTo := msg.ReplyTo; replyTo != nil {
			if reply, ok := replyTo.(*tg.MessageReplyHeader); ok {
				converted.ReplyToID = reply.ReplyToMsgID
			}
		}

		// Media info.
		if media := msg.Media; media != nil {
			converted.Media = extractMediaInfo(media)
		}

		result = append(result, converted)
	}

	return result
}

func extractMediaInfo(media tg.MessageMediaClass) *MediaInfo {
	switch m := media.(type) {
	case *tg.MessageMediaPhoto:
		info := &MediaInfo{Type: "photo"}
		if photo, ok := m.Photo.(*tg.Photo); ok {
			for _, size := range photo.Sizes {
				if s, ok := size.(*tg.PhotoSize); ok {
					info.Width = s.W
					info.Height = s.H
				}
			}
		}
		return info

	case *tg.MessageMediaDocument:
		doc, ok := m.Document.(*tg.Document)
		if !ok {
			return nil
		}

		info := &MediaInfo{
			Type:     "document",
			FileSize: doc.Size,
			MimeType: doc.MimeType,
		}

		for _, attr := range doc.Attributes {
			switch a := attr.(type) {
			case *tg.DocumentAttributeFilename:
				info.FileName = a.FileName
			case *tg.DocumentAttributeAudio:
				if a.Voice {
					info.Type = "voice"
				} else {
					info.Type = "audio"
				}
				info.Duration = int(a.Duration)
			case *tg.DocumentAttributeVideo:
				if a.RoundMessage {
					info.Type = "video_note"
				} else {
					info.Type = "video"
				}
				info.Duration = int(a.Duration)
				info.Width = a.W
				info.Height = a.H
			case *tg.DocumentAttributeSticker:
				info.Type = "sticker"
			}
		}

		return info

	default:
		return nil
	}
}

func resolveMediaFilter(mediaType string) tg.MessagesFilterClass {
	switch mediaType {
	case "photo":
		return &tg.InputMessagesFilterPhotos{}
	case "video":
		return &tg.InputMessagesFilterVideo{}
	case "document":
		return &tg.InputMessagesFilterDocument{}
	case "voice", "audio":
		return &tg.InputMessagesFilterVoice{}
	default:
		return &tg.InputMessagesFilterEmpty{}
	}
}
