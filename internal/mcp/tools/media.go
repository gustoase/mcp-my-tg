package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func MediaGet(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		chatID, ok := getInt64(args, "chat_id")
		if !ok {
			return errResult("chat_id is required"), nil
		}

		if err := deps.Guard.CheckChatAccess(chatID); err != nil {
			return errResult(err.Error()), nil
		}

		messageID := getInt(args, "message_id", 0)
		if messageID == 0 {
			return errResult("message_id is required"), nil
		}

		asBase64 := getBool(args, "as_base64")

		result, err := deps.Downloader.Download(ctx, chatID, messageID, asBase64)
		if err != nil {
			return errResult("Download failed: " + err.Error()), nil
		}

		return jsonResult(result), nil
	}
}

func VoiceTranscribe(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		chatID, ok := getInt64(args, "chat_id")
		if !ok {
			return errResult("chat_id is required"), nil
		}

		if err := deps.Guard.CheckChatAccess(chatID); err != nil {
			return errResult(err.Error()), nil
		}

		messageID := getInt(args, "message_id", 0)
		if messageID == 0 {
			return errResult("message_id is required"), nil
		}

		language := getString(args, "language")

		// Download the voice message first.
		downloaded, err := deps.Downloader.Download(ctx, chatID, messageID, false)
		if err != nil {
			return errResult("Download failed: " + err.Error()), nil
		}

		cacheKey := fmt.Sprintf("%d_%d", chatID, messageID)
		result, err := deps.Transcriber.Transcribe(ctx, downloaded.FilePath, cacheKey, language)
		if err != nil {
			return errResult("Transcription failed: " + err.Error()), nil
		}

		response := map[string]any{
			"text":      result.Text,
			"language":  result.Language,
			"duration":  downloaded.Duration,
			"file_name": downloaded.FileName,
		}

		return jsonResult(response), nil
	}
}

func FileDownload(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.Params.Arguments

		chatID, ok := getInt64(args, "chat_id")
		if !ok {
			return errResult("chat_id is required"), nil
		}

		if err := deps.Guard.CheckChatAccess(chatID); err != nil {
			return errResult(err.Error()), nil
		}

		messageID := getInt(args, "message_id", 0)
		if messageID == 0 {
			return errResult("message_id is required"), nil
		}

		result, err := deps.Downloader.Download(ctx, chatID, messageID, false)
		if err != nil {
			return errResult("Download failed: " + err.Error()), nil
		}

		return jsonResult(result), nil
	}
}
