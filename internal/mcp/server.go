package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/a-drozdov/mcp-my-tg/internal/access"
	"github.com/a-drozdov/mcp-my-tg/internal/config"
	"github.com/a-drozdov/mcp-my-tg/internal/media"
	"github.com/a-drozdov/mcp-my-tg/internal/mcp/tools"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

// NewServer creates a configured MCP server with all tools registered.
func NewServer(
	cfg *config.Manager,
	client *tgclient.Client,
	guard *access.Guard,
	downloader *media.Downloader,
	transcriber *media.Transcriber,
) *server.MCPServer {
	s := server.NewMCPServer(
		"mcp-my-tg",
		"0.1.0",
		server.WithToolCapabilities(true),
	)

	deps := &tools.Deps{
		Config:      cfg,
		Client:      client,
		Guard:       guard,
		Downloader:  downloader,
		Transcriber: transcriber,
	}

	registerFolderTools(s, deps)
	registerChatTools(s, deps)
	registerMessageTools(s, deps)
	registerMediaTools(s, deps)
	registerConfigTools(s, deps)

	return s
}

func registerFolderTools(s *server.MCPServer, deps *tools.Deps) {
	s.AddTool(
		mcp.NewTool("tg_folders_list",
			mcp.WithDescription("List Telegram folders (dialog filters). Returns id, title, emoji, chat_count for each allowed folder."),
		),
		tools.FoldersList(deps),
	)
}

func registerChatTools(s *server.MCPServer, deps *tools.Deps) {
	s.AddTool(
		mcp.NewTool("tg_chats_list",
			mcp.WithDescription("List Telegram chats/dialogs. Optionally filter by folder_id or search query. Returns id, title, type, unread_count, last_message_preview."),
			mcp.WithNumber("folder_id", mcp.Description("Filter by folder ID")),
			mcp.WithNumber("limit", mcp.Description("Max results (default 50)")),
			mcp.WithString("query", mcp.Description("Search chats by name")),
		),
		tools.ChatsList(deps),
	)

	s.AddTool(
		mcp.NewTool("tg_chat_info",
			mcp.WithDescription("Get detailed info about a specific chat: participants count, description, pinned messages."),
			mcp.WithNumber("chat_id", mcp.Required(), mcp.Description("Chat ID")),
		),
		tools.ChatInfo(deps),
	)
}

func registerMessageTools(s *server.MCPServer, deps *tools.Deps) {
	s.AddTool(
		mcp.NewTool("tg_messages_read",
			mcp.WithDescription("Read messages from a chat. Returns id, sender_name, text, date, media info. Voice messages include transcription if enabled."),
			mcp.WithNumber("chat_id", mcp.Required(), mcp.Description("Chat ID")),
			mcp.WithNumber("limit", mcp.Description("Max messages (default 50)")),
			mcp.WithNumber("offset_id", mcp.Description("Start from this message ID (for pagination)")),
		),
		tools.MessagesRead(deps),
	)

	s.AddTool(
		mcp.NewTool("tg_messages_search",
			mcp.WithDescription("Search messages by text query. Optionally filter by chat, folder, or media type (photo/voice/document/video/audio)."),
			mcp.WithString("query", mcp.Required(), mcp.Description("Search query")),
			mcp.WithNumber("chat_id", mcp.Description("Search in specific chat")),
			mcp.WithNumber("limit", mcp.Description("Max results (default 50)")),
			mcp.WithString("media_type", mcp.Description("Filter: photo, voice, document, video, audio")),
		),
		tools.MessagesSearch(deps),
	)

	s.AddTool(
		mcp.NewTool("tg_message_send",
			mcp.WithDescription("CAUTION: Sends a message from YOUR personal Telegram account. Requires readwrite mode. The recipient will see it as coming from you."),
			mcp.WithNumber("chat_id", mcp.Required(), mcp.Description("Chat ID to send to")),
			mcp.WithString("text", mcp.Required(), mcp.Description("Message text")),
			mcp.WithNumber("reply_to_id", mcp.Description("Reply to message ID")),
		),
		tools.MessageSend(deps),
	)
}

func registerMediaTools(s *server.MCPServer, deps *tools.Deps) {
	s.AddTool(
		mcp.NewTool("tg_media_get",
			mcp.WithDescription("Download media (photo/video/document) from a message. Photos return base64. Documents return file path + text content for text files."),
			mcp.WithNumber("chat_id", mcp.Required(), mcp.Description("Chat ID")),
			mcp.WithNumber("message_id", mcp.Required(), mcp.Description("Message ID")),
			mcp.WithBoolean("as_base64", mcp.Description("Force base64 output (default: auto for photos)")),
		),
		tools.MediaGet(deps),
	)

	s.AddTool(
		mcp.NewTool("tg_voice_transcribe",
			mcp.WithDescription("Transcribe a voice/audio message to text using configured OpenAI-compatible Whisper API."),
			mcp.WithNumber("chat_id", mcp.Required(), mcp.Description("Chat ID")),
			mcp.WithNumber("message_id", mcp.Required(), mcp.Description("Message ID")),
			mcp.WithString("language", mcp.Description("Language hint (e.g. 'ru', 'en'). Default: auto")),
		),
		tools.VoiceTranscribe(deps),
	)

	s.AddTool(
		mcp.NewTool("tg_file_download",
			mcp.WithDescription("Download any attached file from a message. Returns file path, size, mime type. Text files also include content (first 100KB)."),
			mcp.WithNumber("chat_id", mcp.Required(), mcp.Description("Chat ID")),
			mcp.WithNumber("message_id", mcp.Required(), mcp.Description("Message ID")),
		),
		tools.FileDownload(deps),
	)
}

func registerConfigTools(s *server.MCPServer, deps *tools.Deps) {
	s.AddTool(
		mcp.NewTool("tg_config_get",
			mcp.WithDescription("Get current configuration (allowed folders, chats, mode, media settings). Secrets are masked."),
		),
		tools.ConfigGet(deps),
	)

	s.AddTool(
		mcp.NewTool("tg_unread_summary",
			mcp.WithDescription("Get a summary of unread messages across allowed chats. Returns chat name, unread count, and last message preview."),
		),
		tools.UnreadSummary(deps),
	)
}
