package tools

import (
	"github.com/a-drozdov/mcp-my-tg/internal/access"
	"github.com/a-drozdov/mcp-my-tg/internal/config"
	"github.com/a-drozdov/mcp-my-tg/internal/media"
	tgclient "github.com/a-drozdov/mcp-my-tg/internal/telegram"
)

// Deps holds shared dependencies for all MCP tools.
type Deps struct {
	Config      *config.Manager
	Client      *tgclient.Client
	Guard       *access.Guard
	Downloader  *media.Downloader
	Transcriber *media.Transcriber
}
