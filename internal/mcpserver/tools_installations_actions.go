package mcpserver

import (
	"context"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerInstallationActionTools() {
	s.addTool(&toolImpl{
		name: "fibe_find_github_repos", routes: "GET:/api/github_repositories", description: "[MODE:DIALOG] Search Personal GitHub installations or a selected verified Team installation. Select an installation when the Team has multiple.", tier: tierOther,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			var p fibe.InstallationReposParams
			_ = bindArgs(args, &p)
			return c.Installations.FindGitHubRepos(ctx, &p)
		},
	}, mcp.NewTool("fibe_find_github_repos",
		mcp.WithDescription("[MODE:DIALOG] Search Personal GitHub installations or a selected verified Team installation. Select an installation when the Team has multiple."),
		mcp.WithString("q", mcp.Description("Search query filtering by repository name. Optional; omit to list all accessible repositories.")),
		mcp.WithNumber("github_installation_id", mcp.Description("Verified Team GitHub installation ID; required when multiple installations are connected.")),
		mcp.WithNumber("page", mcp.Description("Page number (default: 1).")),
		mcp.WithNumber("per_page", mcp.Description("Results per page (default: 30, max: 100).")),
	))
}
