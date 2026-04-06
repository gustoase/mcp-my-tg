package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

func MessagesRead(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		chatID, ok := getInt64(args, "chat_id")
		if !ok {
			return errResult("chat_id is required"), nil
		}

		if err := deps.Guard.CheckChatAccess(chatID); err != nil {
			return errResult(err.Error()), nil
		}

		messages, err := deps.Client.GetMessages(ctx, tgclient.GetMessagesRequest{
			ChatID:   chatID,
			Limit:    getInt(args, "limit", 50),
			OffsetID: getInt(args, "offset_id", 0),
		})
		if err != nil {
			return errResult("Failed to read messages: " + err.Error()), nil
		}

		// Auto-transcribe voice messages if enabled.
		cfg := deps.Config.Get()
		if cfg.Media.AutoTranscribeVoice && cfg.Media.Transcription.Enabled {
			for i, msg := range messages {
				if msg.Media != nil && (msg.Media.Type == "voice" || msg.Media.Type == "audio") {
					cacheKey := fmt.Sprintf("%d_%d", chatID, msg.ID)
					result, err := deps.Downloader.Download(ctx, chatID, msg.ID, false)
					if err == nil {
						tr, err := deps.Transcriber.Transcribe(ctx, result.FilePath, cacheKey, "")
						if err == nil {
							messages[i].Text = fmt.Sprintf("[Voice transcription]: %s", tr.Text)
						}
					}
				}
			}
		}

		return jsonResult(messages), nil
	}
}

func MessagesSearch(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		query := getString(args, "query")
		if query == "" {
			return errResult("query is required"), nil
		}

		req := tgclient.SearchMessagesRequest{
			Query:     query,
			Limit:     getInt(args, "limit", 50),
			MediaType: getString(args, "media_type"),
		}

		if chatID, ok := getInt64(args, "chat_id"); ok {
			if err := deps.Guard.CheckChatAccess(chatID); err != nil {
				return errResult(err.Error()), nil
			}
			req.ChatID = &chatID
		}

		messages, err := deps.Client.SearchMessages(ctx, req)
		if err != nil {
			return errResult("Search failed: " + err.Error()), nil
		}

		return jsonResult(messages), nil
	}
}

func MessageSend(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		if err := deps.Guard.CheckWriteAccess(); err != nil {
			return errResult(err.Error()), nil
		}

		chatID, ok := getInt64(args, "chat_id")
		if !ok {
			return errResult("chat_id is required"), nil
		}

		if err := deps.Guard.CheckChatAccess(chatID); err != nil {
			return errResult(err.Error()), nil
		}

		text := getString(args, "text")
		if text == "" {
			return errResult("text is required"), nil
		}

		var replyToID *int
		if rid, ok := getInt64(args, "reply_to_id"); ok {
			v := int(rid)
			replyToID = &v
		}

		if err := deps.Client.SendMessage(ctx, chatID, text, replyToID); err != nil {
			return errResult("Failed to send: " + err.Error()), nil
		}

		return jsonResult(map[string]any{
			"status":  "sent",
			"chat_id": chatID,
			"text":    text,
		}), nil
	}
}
