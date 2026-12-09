package mcpserver

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/resourceschema"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerMutterActionTools() {
	mutterCreateSchema, _, _, _ := resourceschema.SchemaFor("mutter", "create")
	mutterCreateInputSchema := cloneSchemaAndRemoveAgentID(mutterCreateSchema)

	s.addTool(&toolImpl{
		name: "fibe_mutter", routes: "MutterService.CreateItemByAgentIdentifier",
		description: "[MODE:SIDEEFFECTS] Create one short mutter for the current Agent (requires FIBE_AGENT_ID): a visible internal note for proof, problem, or blocker updates.",
		tier:        tierBase,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			agentIDStr := os.Getenv("FIBE_AGENT_ID")
			agentID, err := strconv.ParseInt(agentIDStr, 10, 64)
			if err != nil || agentID <= 0 {
				return nil, fmt.Errorf("FIBE_AGENT_ID environment variable is missing or invalid")
			}

			// Inject ambient agent identifier into payload before schema validation.
			if args == nil {
				args = make(map[string]any)
			}
			args["agent_id_or_name"] = agentIDStr

			if _, _, err := resourceschema.ValidatePayload("mutter", "create", args); err != nil {
				return nil, err
			}
			backendArgs := resourceMutationBackendPayload("mutter", "create", args)
			var p fibe.MutterItemParams
			if err := bindIdentifierArgs(backendArgs, &p, "playground_id"); err != nil {
				return nil, err
			}
			return c.Mutters.CreateItemByAgentIdentifier(ctx, agentIDStr, &p)
		},
	}, mcp.NewTool("fibe_mutter",
		mcp.WithDescription(`Create one short mutter for the current Agent (requires FIBE_AGENT_ID in the environment).

Use this as the dedicated Agent progress channel. Keep body text concise. Use type=proof for verified progress, type=problem for unexpected issues, and type=blocker when work cannot continue without user input.`),
		withRawInputSchema(mutterCreateInputSchema),
	))

	s.addTool(&toolImpl{
		name: "fibe_mutters_get", routes: "GET:/api/agents/{agent}/mutter",
		description: "[MODE:OVERSEER] Retrieve an Agent's mutter stream by id_or_name, with optional Playground, query, status, and severity filters.",
		tier:        tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			agentIdentifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			var p fibe.MutterListParams
			if err := bindArgs(args, &p); err != nil {
				return nil, err
			}
			if playgroundIdentifier, ok := argIdentifier(args, "playground_id_or_name", ""); ok {
				p.PlaygroundID = playgroundIdentifier
			}
			return c.Mutters.GetByAgentIdentifier(ctx, agentIdentifier, &p)
		},
	}, mcp.NewTool("fibe_mutters_get",
		mcp.WithDescription(`Retrieve an Agent's mutter stream by id_or_name.

Pass id_or_name for the Agent whose mutters you want to inspect. Optional filters narrow the stream: playground_id_or_name, query, status, severity, page, and per_page. This is a transcript-style read, not a get-by-mutter-ID call.`),
		withRawInputSchema(mutterGetInputSchema()),
	))
}

func mutterGetInputSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"id_or_name"},
		"properties": map[string]any{
			"id_or_name": map[string]any{
				"oneOf": []any{
					map[string]any{"type": "integer", "minimum": 1},
					map[string]any{"type": "string", "minLength": 1},
				},
				"description": "Agent ID or name whose mutter stream should be retrieved.",
			},
			"playground_id_or_name": map[string]any{
				"oneOf": []any{
					map[string]any{"type": "integer", "minimum": 1},
					map[string]any{"type": "string", "minLength": 1},
				},
				"description": "Optional Playground ID or slug-safe name used to filter the mutter stream.",
			},
			"query": map[string]any{
				"type":        "string",
				"description": "Optional substring search across mutter values.",
			},
			"status": map[string]any{
				"type":        "string",
				"description": "Optional status filter.",
			},
			"severity": map[string]any{
				"type":        "string",
				"description": "Optional severity filter.",
			},
			"page": map[string]any{
				"type":        "integer",
				"description": "Page number for paginated mutter results.",
				"minimum":     1,
			},
			"per_page": map[string]any{
				"type":        "integer",
				"description": "Number of mutter results per page.",
				"minimum":     1,
			},
		},
	}
}

func cloneSchemaAndRemoveAgentID(schema any) map[string]any {
	m, ok := schema.(map[string]any)
	if !ok {
		return map[string]any{}
	}

	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}

	if repositories, ok := out["properties"].(map[string]any); ok {
		newRepositories := make(map[string]any, len(repositories))
		for k, v := range repositories {
			if k != "agent_id" && k != "agent_id_or_name" {
				newRepositories[k] = v
			}
		}
		out["properties"] = newRepositories
	}

	if reqs, ok := out["required"].([]string); ok {
		newReqs := make([]string, 0, len(reqs))
		for _, r := range reqs {
			if r != "agent_id" && r != "agent_id_or_name" {
				newReqs = append(newReqs, r)
			}
		}
		out["required"] = newReqs
	}

	return out
}
