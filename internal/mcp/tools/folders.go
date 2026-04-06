package tools

import (
	"context"
	"encoding/json"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func FoldersList(deps *Deps) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		folders, err := deps.Client.GetFolders(ctx)
		if err != nil {
			return errResult("Failed to get folders: " + err.Error()), nil
		}

		filtered := deps.Guard.FilterFolders(folders)

		data, _ := json.Marshal(filtered)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.TextContent{
					Type: "text",
					Text: string(data),
				},
			},
		}, nil
	}
}
