package mcpserver

import (
	"context"
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

// registerCustomTools wires tools that don't fit the uniform CRUD helpers in
// tools_resource_mutations.go: operations with odd signatures, extra required
// string parameters, or compose-YAML payloads.
func (s *Server) registerCustomTools() {
	// Needs: id_or_name (identifier), service (string, optional), tail (int, optional).
	s.addTool(&toolImpl{
		name: "fibe_playgrounds_logs", routes: "PlaygroundService.LogsByIdentifier", description: "[MODE:DIALOG] Retrieve Playground logs. Omitting service returns all services.", tier: tierBrownfield,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			service := argString(args, "service")
			var tail *int
			if t, ok := argInt64(args, "tail"); ok && t > 0 {
				n := int(t)
				tail = &n
			}
			return c.Playgrounds.LogsByIdentifier(ctx, identifier, service, tail)
		},
	}, mcp.NewTool("fibe_playgrounds_logs",
		mcp.WithDescription("[MODE:DIALOG] Retrieve Playground logs. Omitting service returns all services."),
		mcp.WithString("id_or_name", mcp.Required(), mcp.Description("Playground numeric ID or slug-safe name.")),
		mcp.WithString("service", mcp.Description("Optional Compose service name, for example web or worker. Omit to return all services.")),
		mcp.WithNumber("tail", mcp.Description("Number of log lines to return (server defaults to 1000 when omitted; clamped to 1-5000).")),
	))

	s.addTool(&toolImpl{
		name: "fibe_repo_status_check", routes: "RepoStatusService.Check", description: "[MODE:DIALOG] Verify Repository readiness. Results describe repository access and may include runtime writability or fork and mirror guidance.", tier: tierOther,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			type input struct {
				GithubURLs []string `json:"github_urls"`
			}
			var in input
			if err := bindArgs(args, &in); err != nil {
				return nil, err
			}
			if len(in.GithubURLs) == 0 {
				return nil, fmt.Errorf("required field 'github_urls' not set")
			}
			return c.RepoStatus.Check(ctx, in.GithubURLs)
		},
	}, mcp.NewTool("fibe_repo_status_check",
		mcp.WithDescription("[MODE:DIALOG] Verify Repository readiness. Results describe repository access and may include runtime writability or fork and mirror guidance."),
		mcp.WithArray("github_urls", mcp.Required(),
			mcp.Description("GitHub repository URLs to check."),
			mcp.WithStringItems()),
	))

	s.addTool(&toolImpl{
		name: "fibe_get_github_token", routes: "InstallationService.GetGitHubToken", description: "[MODE:SIDEEFFECTS] Request a GitHub credential for the named repository. The server selects the credential.", tier: tierOther,
		annotations: toolAnnotations{Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			repo := argString(args, "repo")
			if repo == "" {
				return nil, fmt.Errorf("required field 'repo' not set")
			}
			return c.Installations.GetGitHubToken(ctx, repo)
		},
	}, mcp.NewTool("fibe_get_github_token",
		mcp.WithDescription("[MODE:SIDEEFFECTS] Request a GitHub credential for the named repository. The server selects the credential."),
		mcp.WithString("repo", mcp.Required(), mcp.Description("Full GitHub repository name, for example owner/repo.")),
	))
}
