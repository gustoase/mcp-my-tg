package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func ChatsList(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		var folderID *int
		if fid, ok := getInt64(args, "folder_id"); ok {
			v := int(fid)
			folderID = &v
		}

		limit := getInt(args, "limit", 50)
		query := getString(args, "query")

		chats, err := deps.Client.GetChats(ctx, folderID, limit, query)
		if err != nil {
			return errResult("Failed to get chats: " + err.Error()), nil
		}

		return jsonResult(chats), nil
	}
}

func ChatInfo(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		chatID, ok := getInt64(args, "chat_id")
		if !ok {
			return errResult("chat_id is required"), nil
		}

		if err := deps.Guard.CheckChatAccess(chatID); err != nil {
			return errResult(err.Error()), nil
		}

		// Get full chat info via Telegram API.
		peer, err := deps.Client.ResolvePeer(ctx, chatID)
		if err != nil {
			return errResult("Failed to resolve chat: " + err.Error()), nil
		}

		info := map[string]any{
			"chat_id": chatID,
			"peer":    fmt.Sprintf("%T", peer),
		}

		return jsonResult(info), nil
	}
}
