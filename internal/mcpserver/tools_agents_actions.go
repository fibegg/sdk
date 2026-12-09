package mcpserver

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerAgentActionTools() {
	s.addTool(&toolImpl{
		name: "fibe_agents_send_message", routes: "AgentService.ChatByIdentifier", description: "[MODE:OVERSEER] Send one text message to an Agent chat, optionally uploading local attachments first.", tier: tierOverseer,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			var p fibe.AgentChatParams
			if err := bindArgs(args, &p); err != nil {
				return nil, err
			}
			if p.Text == "" {
				return nil, fmt.Errorf("required field 'text' not set")
			}
			for _, path := range argStringList(args, "attachment_paths") {
				upload, err := c.Agents.UploadByIdentifier(ctx, identifier, &fibe.AgentUploadParams{
					FilePath:       path,
					ConversationID: p.ConversationID,
				})
				if err != nil {
					return nil, err
				}
				if upload.Filename != "" {
					p.AttachmentFilenames = append(p.AttachmentFilenames, upload.Filename)
				}
			}
			return c.Agents.ChatByIdentifier(ctx, identifier, &p)
		},
	}, mcp.NewTool("fibe_agents_send_message",
		mcp.WithDescription("[MODE:OVERSEER] Send one text message to an Agent chat, optionally uploading local attachments first."),
		withRawInputSchema(agentSendMessageInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_start_chat", routes: "AgentService.StartChatByAgentIdentifier", description: "[MODE:SIDEEFFECTS] Start or reconnect an Agent chat on host_id_or_name, or on the Host from FIBE_HOST_ID when omitted.", tier: tierOverseer,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			hostIdentifier, err := startChatHostIdentifier(args)
			if err != nil {
				return nil, fmt.Errorf("fibe_agents_start_chat requires host_id_or_name or an implicit Host: %w", err)
			}
			return c.Agents.StartChatByAgentIdentifier(ctx, identifier, hostIdentifier)
		},
	}, mcp.NewTool("fibe_agents_start_chat",
		mcp.WithDescription("[MODE:SIDEEFFECTS] Start or reconnect an Agent chat on host_id_or_name, or on the Host from FIBE_HOST_ID when omitted."),
		withRawInputSchema(agentStartChatInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_runtime_status", routes: "AgentService.RuntimeStatusByIdentifier", description: "[MODE:OVERSEER] Check Agent reachability, authentication, queue, and processing state.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.RuntimeStatusByIdentifier(ctx, identifier)
		},
	}, mcp.NewTool("fibe_agents_runtime_status",
		mcp.WithDescription("[MODE:OVERSEER] Check Agent reachability, authentication, queue, and processing state."),
		withRawInputSchema(agentIdentifierOnlyInputSchema("Agent ID or name.")),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_live_state", routes: "AgentService.LiveStateByIdentifier", description: "[MODE:OVERSEER] Check conversation-scoped Agent live stream state.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.LiveStateByIdentifier(ctx, identifier, &fibe.AgentDataParams{ConversationID: argString(args, "conversation_id")})
		},
	}, mcp.NewTool("fibe_agents_live_state",
		mcp.WithDescription("[MODE:OVERSEER] Check conversation-scoped Agent live stream state."),
		withRawInputSchema(agentConversationInputSchema("Agent ID or name.", false)),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_messages", routes: "AgentService.GetMessagesByIdentifierWithParams", description: "[MODE:OVERSEER] Read Agent messages, optionally scoped to a conversation.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.GetMessagesByIdentifierWithParams(ctx, identifier, &fibe.AgentDataParams{ConversationID: argString(args, "conversation_id")})
		},
	}, mcp.NewTool("fibe_agents_messages",
		mcp.WithDescription("[MODE:OVERSEER] Read Agent messages, optionally scoped to a conversation."),
		withRawInputSchema(agentConversationInputSchema("Agent ID or name.", false)),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_activity", routes: "AgentService.GetActivityByIdentifierWithParams", description: "[MODE:OVERSEER] Read Agent activity, optionally scoped to a conversation.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.GetActivityByIdentifierWithParams(ctx, identifier, &fibe.AgentDataParams{ConversationID: argString(args, "conversation_id")})
		},
	}, mcp.NewTool("fibe_agents_activity",
		mcp.WithDescription("[MODE:OVERSEER] Read Agent activity, optionally scoped to a conversation."),
		withRawInputSchema(agentConversationInputSchema("Agent ID or name.", false)),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_create_conversation", routes: "AgentService.CreateConversationByIdentifier", description: "[MODE:SIDEEFFECTS] Create or update an Agent conversation.", tier: tierOverseer,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.CreateConversationByIdentifier(ctx, identifier, &fibe.AgentConversationParams{
				ConversationID: argString(args, "conversation_id"),
				Title:          argString(args, "title"),
			})
		},
	}, mcp.NewTool("fibe_agents_create_conversation",
		mcp.WithDescription("[MODE:SIDEEFFECTS] Create or update an Agent conversation."),
		withRawInputSchema(agentCreateConversationInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_delete_conversation", routes: "AgentService.DeleteConversationByIdentifier", description: "[MODE:SIDEEFFECTS] Delete an Agent conversation.", tier: tierOverseer,
		annotations: toolAnnotations{Destructive: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			if err := c.Agents.DeleteConversationByIdentifier(ctx, identifier, argString(args, "conversation_id")); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": true, "conversation_id": argString(args, "conversation_id")}, nil
		},
	}, mcp.NewTool("fibe_agents_delete_conversation",
		mcp.WithDescription("[MODE:SIDEEFFECTS] Delete an Agent conversation."),
		withRawInputSchema(agentDeleteConversationInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_interrupt", routes: "AgentService.InterruptByIdentifier", description: "[MODE:SIDEEFFECTS] Interrupt a running Agent turn.", tier: tierOverseer,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.InterruptByIdentifier(ctx, identifier, &fibe.AgentConversationParams{ConversationID: argString(args, "conversation_id")})
		},
	}, mcp.NewTool("fibe_agents_interrupt",
		mcp.WithDescription("[MODE:SIDEEFFECTS] Interrupt a running Agent turn."),
		withRawInputSchema(agentConversationInputSchema("Agent ID or name.", false)),
	))

	s.addTool(&toolImpl{
		name: "fibe_update_name", routes: "AgentService.Update", description: "[MODE:DIALOG] Rename the current Agent (identified by FIBE_AGENT_ID), for example when the conversation topic changes.", tier: tierBase,
		annotations: toolAnnotations{Idempotent: false},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			agentIDStr := os.Getenv("FIBE_AGENT_ID")
			agentID, err := strconv.ParseInt(agentIDStr, 10, 64)
			if err != nil || agentID <= 0 {
				return nil, fmt.Errorf("FIBE_AGENT_ID environment variable is missing or invalid")
			}
			name := argString(args, "name")
			if name == "" {
				return nil, fmt.Errorf("required field 'name' not set or empty")
			}
			params := &fibe.AgentUpdateParams{
				Name: &name,
			}
			if conversationID := strings.TrimSpace(os.Getenv("CONVERSATION_ID")); conversationID != "" {
				params.RenameContext = &fibe.AgentRenameContext{
					ConversationClientID: conversationID,
				}
			}
			return c.Agents.Update(ctx, agentID, params)
		},
	}, mcp.NewTool("fibe_update_name",
		mcp.WithDescription("[MODE:DIALOG] Rename the current Agent (identified by FIBE_AGENT_ID), for example when the conversation topic changes."),
		mcp.WithString("name", mcp.Required(), mcp.Description("New Agent name.")),
	))
}

func agentIdentifierOnlyInputSchema(description string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"id_or_name"},
		"properties": map[string]any{
			"id_or_name": identifierInputProperty(description),
		},
	}
}

func agentStartChatInputSchema() map[string]any {
	schema := agentIdentifierOnlyInputSchema("Agent ID or name.")
	schema["properties"].(map[string]any)["host_id_or_name"] = identifierInputProperty("Optional target Host ID or name. Defaults to the Host from FIBE_HOST_ID.")
	return schema
}

// startChatHostIdentifier prefers an explicit Host, like the CLI's --host,
// and falls back to FIBE_HOST_ID without inferring one from the Host list.
func startChatHostIdentifier(args map[string]any) (string, error) {
	if id, identifier := explicitMCPHost(args); id != nil {
		return strconv.FormatInt(*id, 10), nil
	} else if identifier != "" {
		return identifier, nil
	}
	hostID, err := parseHostIDEnv()
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(hostID, 10), nil
}

func agentConversationInputSchema(description string, requireConversation bool) map[string]any {
	schema := agentIdentifierOnlyInputSchema(description)
	repositories := schema["properties"].(map[string]any)
	repositories["conversation_id"] = map[string]any{
		"type":        "string",
		"description": "Specific conversation or thread ID.",
	}
	if requireConversation {
		schema["required"] = []string{"id_or_name", "conversation_id"}
	}
	return schema
}

func agentDeleteConversationInputSchema() map[string]any {
	schema := agentConversationInputSchema("Agent ID or name.", true)
	schema["properties"].(map[string]any)["confirm"] = map[string]any{
		"type":        "boolean",
		"description": "Set true to confirm deletion unless the MCP server runs with --yolo.",
	}
	return schema
}

func agentCreateConversationInputSchema() map[string]any {
	schema := agentConversationInputSchema("Agent ID or name.", true)
	repositories := schema["properties"].(map[string]any)
	repositories["title"] = map[string]any{
		"type":        "string",
		"description": "Optional human-readable conversation title.",
	}
	return schema
}

func agentSendMessageInputSchema() map[string]any {
	schema := agentIdentifierOnlyInputSchema("Agent ID or name.")
	repositories := schema["properties"].(map[string]any)
	repositories["text"] = map[string]any{
		"type":        "string",
		"minLength":   1,
		"description": "Text message to send to the Agent.",
	}
	repositories["conversation_id"] = map[string]any{
		"type":        "string",
		"description": "Optional conversation or thread ID.",
	}
	repositories["busy_policy"] = map[string]any{
		"type":        "string",
		"description": "Optional runtime busy behavior: queue or reject.",
	}
	repositories["images"] = map[string]any{
		"type":        "array",
		"items":       map[string]any{"type": "string"},
		"description": "Optional image payloads to send to the runtime, such as data URLs.",
	}
	repositories["attachment_paths"] = map[string]any{
		"type":        "array",
		"items":       map[string]any{"type": "string"},
		"description": "Optional local file paths to upload before sending (local MCP only).",
	}
	repositories["attachment_filenames"] = map[string]any{
		"type":        "array",
		"items":       map[string]any{"type": "string"},
		"description": "Optional runtime attachment filenames returned by a previous upload.",
	}
	schema["required"] = []string{"id_or_name", "text"}
	return schema
}

func argStringList(args map[string]any, key string) []string {
	v, ok := args[key]
	if !ok {
		return nil
	}
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if strings.TrimSpace(x) == "" {
			return nil
		}
		return []string{x}
	default:
		return nil
	}
}
