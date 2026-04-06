package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func ConfigGet(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return jsonResult(deps.Config.SafeConfig()), nil
	}
}

func UnreadSummary(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		chats, err := deps.Client.GetChats(ctx, nil, 100, "")
		if err != nil {
			return errResult("Failed to get chats: " + err.Error()), nil
		}

		type unreadChat struct {
			ID                int64  `json:"id"`
			Title             string `json:"title"`
			UnreadCount       int    `json:"unread_count"`
			LastMessagePreview string `json:"last_message_preview,omitempty"`
		}

		var unread []unreadChat
		for _, chat := range chats {
			if chat.UnreadCount > 0 {
				unread = append(unread, unreadChat{
					ID:                chat.ID,
					Title:             chat.Title,
					UnreadCount:       chat.UnreadCount,
					LastMessagePreview: chat.LastMessagePreview,
				})
			}
		}

		return jsonResult(map[string]any{
			"total_unread_chats": len(unread),
			"chats":             unread,
		}), nil
	}
}
