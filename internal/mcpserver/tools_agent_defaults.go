package mcpserver

import (
	"context"
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerAgentDefaultsTools() {
	s.addTool(&toolImpl{
		name: "fibe_agent_defaults_get", routes: "AgentDefaultsService.Get",
		description: "[MODE:DIALOG] Read the authenticated account's Agent default overrides.",
		tier:        tierBase,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			return c.AgentDefaults.Get(ctx)
		},
	}, mcp.NewTool("fibe_agent_defaults_get",
		mcp.WithDescription("[MODE:DIALOG] Read the authenticated account's Agent default overrides."),
	))

	s.addTool(&toolImpl{
		name: "fibe_agent_defaults_update", routes: "AgentDefaultsService.Update",
		description: "[MODE:SIDEEFFECTS] Replace the authenticated account's Agent default overrides using the same agent_defaults JSON shape as the profile UI.",
		tier:        tierBase,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			raw, ok := args["agent_defaults"].(map[string]any)
			if !ok || raw == nil {
				return nil, fmt.Errorf("required field 'agent_defaults' must be an object")
			}
			return c.AgentDefaults.Update(ctx, fibe.AgentDefaults(raw))
		},
	}, mcp.NewTool("fibe_agent_defaults_update",
		mcp.WithDescription("[MODE:SIDEEFFECTS] Replace the authenticated account's Agent default overrides using the same agent_defaults JSON shape as the profile UI."),
		mcp.WithObject("agent_defaults", mcp.Required(), mcp.Description("Account Agent defaults object; use provider_overrides.{provider}.cli_version for per-provider CLI pins and default_mounted_files for runtime files.")),
	))

	s.addTool(&toolImpl{
		name: "fibe_agent_defaults_reset", routes: "AgentDefaultsService.Reset",
		description: "[MODE:SIDEEFFECTS] Clear all account Agent default overrides so installation admin defaults apply.",
		tier:        tierBase,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			return c.AgentDefaults.Reset(ctx)
		},
	}, mcp.NewTool("fibe_agent_defaults_reset",
		mcp.WithDescription("[MODE:SIDEEFFECTS] Clear all account Agent default overrides so installation admin defaults apply."),
	))
}
