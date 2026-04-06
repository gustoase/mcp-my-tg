package telegram

import (
	"context"
	"fmt"
	"io"

	"github.com/gotd/td/tg"
)

// DownloadableMedia contains info needed to download media from a message.
type DownloadableMedia struct {
	InputLocation tg.InputFileLocationClass
	FileSize      int64
	FileName      string
	MimeType      string
	MediaType     string // photo, voice, video, document, etc.
	Duration      int
}

// GetDownloadableMedia extracts download info from a message.
func (c *Client) GetDownloadableMedia(ctx context.Context, chatID int64, messageID int) (*DownloadableMedia, error) {
	api := c.API()

	peer, err := c.ResolvePeer(ctx, chatID)
	if err != nil {
		return nil, err
	}

	msgs, err := api.MessagesGetMessages(ctx, []tg.InputMessageClass{
		&tg.InputMessageID{ID: messageID},
	})
	if err != nil {
		// If direct fetch fails, try channel messages.
		if ch, ok := peer.(*tg.InputPeerChannel); ok {
			channelMsgs, chErr := api.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
				Channel: &tg.InputChannel{ChannelID: ch.ChannelID, AccessHash: ch.AccessHash},
				ID:      []tg.InputMessageClass{&tg.InputMessageID{ID: messageID}},
			})
			if chErr != nil {
				return nil, fmt.Errorf("get message: %w", chErr)
			}
			msgs = channelMsgs
		} else {
			return nil, fmt.Errorf("get message: %w", err)
		}
	}

	var msgList []tg.MessageClass
	switch m := msgs.(type) {
	case *tg.MessagesMessages:
		msgList = m.Messages
	case *tg.MessagesMessagesSlice:
		msgList = m.Messages
	case *tg.MessagesChannelMessages:
		msgList = m.Messages
	}

	for _, raw := range msgList {
		msg, ok := raw.(*tg.Message)
		if !ok || msg.ID != messageID {
			continue
		}

		if msg.Media == nil {
			return nil, fmt.Errorf("message %d has no media", messageID)
		}

		return extractDownloadable(msg.Media)
	}

	return nil, fmt.Errorf("message %d not found", messageID)
}

// DownloadMedia downloads media to a writer. Returns bytes written.
func (c *Client) DownloadMedia(ctx context.Context, loc tg.InputFileLocationClass, w io.Writer) (int64, error) {
	api := c.API()

	var (
		offset int64
		total  int64
		limit  = 1024 * 1024 // 1MB chunks
	)

	for {
		result, err := api.UploadGetFile(ctx, &tg.UploadGetFileRequest{
			Location: loc,
			Offset:   offset,
			Limit:    limit,
		})
		if err != nil {
			return total, fmt.Errorf("download chunk at offset %d: %w", offset, err)
		}

		file, ok := result.(*tg.UploadFile)
		if !ok {
			return total, fmt.Errorf("unexpected upload file type: %T", result)
		}

		if len(file.Bytes) == 0 {
			break
		}

		n, err := w.Write(file.Bytes)
		if err != nil {
			return total, fmt.Errorf("write chunk: %w", err)
		}

		total += int64(n)
		offset += int64(len(file.Bytes))

		if len(file.Bytes) < limit {
			break
		}
	}

	return total, nil
}

func extractDownloadable(media tg.MessageMediaClass) (*DownloadableMedia, error) {
	switch m := media.(type) {
	case *tg.MessageMediaPhoto:
		photo, ok := m.Photo.(*tg.Photo)
		if !ok {
			return nil, fmt.Errorf("no photo data")
		}

		// Get the largest photo size.
		var bestSize *tg.PhotoSize
		for _, size := range photo.Sizes {
			if ps, ok := size.(*tg.PhotoSize); ok {
				if bestSize == nil || ps.W*ps.H > bestSize.W*bestSize.H {
					bestSize = ps
				}
			}
		}

		sizeType := ""
		if bestSize != nil {
			sizeType = bestSize.Type
		}

		var fileSize int64
		if bestSize != nil {
			fileSize = int64(bestSize.Size)
		}

		return &DownloadableMedia{
			InputLocation: &tg.InputPhotoFileLocation{
				ID:            photo.ID,
				AccessHash:    photo.AccessHash,
				FileReference: photo.FileReference,
				ThumbSize:     sizeType,
			},
			FileSize:  fileSize,
			FileName:  fmt.Sprintf("photo_%d.jpg", photo.ID),
			MimeType:  "image/jpeg",
			MediaType: "photo",
		}, nil

	case *tg.MessageMediaDocument:
		doc, ok := m.Document.(*tg.Document)
		if !ok {
			return nil, fmt.Errorf("no document data")
		}

		dm := &DownloadableMedia{
			InputLocation: &tg.InputDocumentFileLocation{
				ID:            doc.ID,
				AccessHash:    doc.AccessHash,
				FileReference: doc.FileReference,
			},
			FileSize:  doc.Size,
			MimeType:  doc.MimeType,
			MediaType: "document",
		}

		for _, attr := range doc.Attributes {
			switch a := attr.(type) {
			case *tg.DocumentAttributeFilename:
				dm.FileName = a.FileName
			case *tg.DocumentAttributeAudio:
				dm.Duration = int(a.Duration)
				if a.Voice {
					dm.MediaType = "voice"
				} else {
					dm.MediaType = "audio"
				}
			case *tg.DocumentAttributeVideo:
				dm.Duration = int(a.Duration)
				if a.RoundMessage {
					dm.MediaType = "video_note"
				} else {
					dm.MediaType = "video"
				}
			}
		}

		if dm.FileName == "" {
			dm.FileName = fmt.Sprintf("file_%d", doc.ID)
		}

		return dm, nil

	default:
		return nil, fmt.Errorf("unsupported media type: %T", media)
	}
}
