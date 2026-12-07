package mcpserver

import (
	"context"
	"fmt"
	"os"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerFeedbackMutationTools() {
	s.addTool(&toolImpl{
		name: "fibe_feedbacks_list", routes: "GET:/api/agents/{agent}/feedbacks",
		description: "[MODE:OVERSEER] List feedback entries for the current Agent (identified by FIBE_AGENT_ID).",
		tier:        tierBrownfield,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			agentIdentifier := os.Getenv("FIBE_AGENT_ID")
			if agentIdentifier == "" {
				return nil, fmt.Errorf("FIBE_AGENT_ID environment variable is missing")
			}
			var p fibe.FeedbackListParams
			backendArgs := map[string]any{}
			for k, v := range args {
				if k != "playground_id_or_name" {
					backendArgs[k] = v
				}
			}
			if playgroundIdentifier := argString(args, "playground_id_or_name"); playgroundIdentifier != "" {
				backendArgs["playground_id"] = playgroundIdentifier
			}
			if err := bindArgs(backendArgs, &p); err != nil {
				return nil, err
			}
			return c.Feedbacks.ListByAgentIdentifier(ctx, agentIdentifier, &p)
		},
	}, mcp.NewTool("fibe_feedbacks_list",
		mcp.WithDescription("[MODE:OVERSEER] List feedback entries for the current Agent (identified by FIBE_AGENT_ID)."),
		withRawInputSchema(feedbackListSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_feedbacks_get", routes: "GET:/api/agents/{agent}/feedbacks/{id}",
		description: "[MODE:OVERSEER] Get one feedback entry for the current Agent (identified by FIBE_AGENT_ID), including user comments on artefacts or mutters.",
		tier:        tierBrownfield,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			agentIdentifier := os.Getenv("FIBE_AGENT_ID")
			if agentIdentifier == "" {
				return nil, fmt.Errorf("FIBE_AGENT_ID environment variable is missing")
			}
			id, ok := argInt64(args, "feedback_id")
			if !ok {
				return nil, fmt.Errorf("required field 'feedback_id' not set")
			}
			return c.Feedbacks.GetByAgentIdentifier(ctx, agentIdentifier, id)
		},
	}, mcp.NewTool("fibe_feedbacks_get",
		mcp.WithDescription("[MODE:OVERSEER] Get one feedback entry for the current Agent (identified by FIBE_AGENT_ID), including user comments on artefacts or mutters."),
		mcp.WithNumber("feedback_id", mcp.Required(), mcp.Description(idDescription("feedback_id"))),
	))
}

func feedbackListSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"query":                 map[string]any{"type": "string", "description": "Search across comment, selected_text, and context."},
			"source_type":           map[string]any{"type": "string", "description": "Filter by feedback source type."},
			"source_id":             map[string]any{"type": "string", "description": "Filter by source identifier."},
			"playground_id_or_name": identifierInputProperty("Optional Playground ID or slug-safe name filter."),
			"created_after":         map[string]any{"type": "string", "description": "Filter to feedback created at or after this ISO 8601 timestamp."},
			"created_before":        map[string]any{"type": "string", "description": "Filter to feedback created at or before this ISO 8601 timestamp."},
			"sort":                  map[string]any{"type": "string", "description": "Sort order, for example created_at_desc."},
			"page":                  map[string]any{"type": "integer", "minimum": 1},
			"per_page":              map[string]any{"type": "integer", "minimum": 1},
		},
	}
}
