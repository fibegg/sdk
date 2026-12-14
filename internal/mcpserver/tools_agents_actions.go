package mcpserver

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerAgentActionTools() {
	s.addTool(&toolImpl{
		name: "fibe_agents_send_message", routes: "AgentService.ChatByIdentifier", description: "Send one text message to an Agent chat, optionally uploading local attachments first.", tier: tierOverseer,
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
			chatRes, err := c.Agents.ChatByIdentifier(ctx, identifier, &p)
			if err != nil {
				return nil, err
			}
			if !argBool(args, "wait") {
				return chatRes, nil
			}
			timeout := parseDuration(argString(args, "timeout"), 5*time.Minute)
			interval := parseDuration(argString(args, "interval"), 2*time.Second)
			liveState, waitErr := s.waitForAgentTurn(ctx, c, identifier, p.ConversationID, timeout, interval)
			if waitErr != nil {
				return nil, waitErr
			}
			out := map[string]any{
				"accepted":   chatRes,
				"live_state": liveState,
			}
			if msgs, msgErr := c.Agents.GetMessagesByIdentifierWithParams(ctx, identifier, &fibe.AgentDataParams{
				ConversationID: p.ConversationID,
				Tail:           1,
			}); msgErr == nil && msgs != nil {
				if sliced := sliceAgentData(msgs, 1, 0); sliced != nil {
					if items, ok := sliced.Content.([]any); ok && len(items) > 0 {
						out["last_message"] = items[0]
					}
				}
			}
			return out, nil
		},
	}, mcp.NewTool("fibe_agents_send_message",
		mcp.WithDescription("Send one text message to an Agent chat, optionally uploading local attachments first and optionally waiting for the turn to settle."),
		withRawInputSchema(agentSendMessageInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_start_chat", routes: "AgentService.StartChatByAgentIdentifier", description: "Start or reconnect an Agent chat on host_id_or_name, or on the Host from FIBE_HOST_ID when omitted.", tier: tierOverseer,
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
			started, err := c.Agents.StartChatByAgentIdentifier(ctx, identifier, hostIdentifier)
			if err != nil {
				return nil, err
			}
			if !argBool(args, "wait") {
				return started, nil
			}
			timeout := parseDuration(argString(args, "timeout"), 3*time.Minute)
			interval := parseDuration(argString(args, "interval"), 3*time.Second)
			status, waitErr := s.waitForAgentReachable(ctx, c, identifier, timeout, interval)
			if waitErr != nil {
				return nil, waitErr
			}
			return map[string]any{
				"started":        started,
				"runtime_status": status,
			}, nil
		},
	}, mcp.NewTool("fibe_agents_start_chat",
		mcp.WithDescription("Start or reconnect an Agent chat on host_id_or_name, or on the Host from FIBE_HOST_ID when omitted. Pass wait=true to wait until the runtime is reachable."),
		withRawInputSchema(agentStartChatInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_runtime_status", routes: "AgentService.RuntimeStatusByIdentifier", description: "Check Agent reachability, authentication, queue, and processing state.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.RuntimeStatusByIdentifier(ctx, identifier)
		},
	}, mcp.NewTool("fibe_agents_runtime_status",
		mcp.WithDescription("Check Agent reachability, authentication, queue, and processing state."),
		withRawInputSchema(agentIdentifierOnlyInputSchema("Agent ID or name.")),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_live_state", routes: "AgentService.LiveStateByIdentifier", description: "Check conversation-scoped Agent live stream state.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.LiveStateByIdentifier(ctx, identifier, &fibe.AgentDataParams{ConversationID: argString(args, "conversation_id")})
		},
	}, mcp.NewTool("fibe_agents_live_state",
		mcp.WithDescription("Check conversation-scoped Agent live stream state."),
		withRawInputSchema(agentConversationInputSchema("Agent ID or name.", false)),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_messages", routes: "AgentService.GetMessagesByIdentifierWithParams", description: "Read Agent messages, optionally scoped to a conversation.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			tail, limit := agentDataSliceArgs(args)
			since := argString(args, "since")
			data, err := c.Agents.GetMessagesByIdentifierWithParams(ctx, identifier, &fibe.AgentDataParams{
				ConversationID: argString(args, "conversation_id"),
				Tail:           tail,
				Limit:          limit,
				Since:          since,
			})
			if err != nil {
				return nil, err
			}
			return sliceAgentDataNewestFirst(data, tail, limit), nil
		},
	}, mcp.NewTool("fibe_agents_messages",
		mcp.WithDescription("Read Agent messages, optionally scoped to a conversation. Pass tail, limit, or since to bound response size."),
		withRawInputSchema(agentDataInputSchema("Agent ID or name.")),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_activity", routes: "AgentService.GetActivityByIdentifierWithParams", description: "Read Agent activity, optionally scoped to a conversation.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			tail, limit := agentDataSliceArgs(args)
			since := argString(args, "since")
			data, err := c.Agents.GetActivityByIdentifierWithParams(ctx, identifier, &fibe.AgentDataParams{
				ConversationID: argString(args, "conversation_id"),
				Tail:           tail,
				Limit:          limit,
				Since:          since,
			})
			if err != nil {
				return nil, err
			}
			return sliceAgentData(data, tail, limit), nil
		},
	}, mcp.NewTool("fibe_agents_activity",
		mcp.WithDescription("Read Agent activity, optionally scoped to a conversation. Pass tail, limit, or since to bound response size."),
		withRawInputSchema(agentDataInputSchema("Agent ID or name.")),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_wait", routes: "AgentService.LiveStateByIdentifier AgentService.RuntimeStatusByIdentifier", description: "Wait until an Agent turn settles (idle) or its chat runtime becomes reachable, emitting MCP progress notifications.", tier: tierOverseer,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			target := strings.ToLower(strings.TrimSpace(argString(args, "target")))
			if target == "" {
				target = "idle"
			}
			switch target {
			case "reachable":
				timeout := parseDuration(argString(args, "timeout"), 3*time.Minute)
				interval := parseDuration(argString(args, "interval"), 3*time.Second)
				return s.waitForAgentReachable(ctx, c, identifier, timeout, interval)
			case "idle":
				conversationID := argString(args, "conversation_id")
				timeout := parseDuration(argString(args, "timeout"), 5*time.Minute)
				interval := parseDuration(argString(args, "interval"), 2*time.Second)
				liveState, err := s.waitForAgentTurn(ctx, c, identifier, conversationID, timeout, interval)
				if err != nil {
					return nil, err
				}
				out := map[string]any{
					"live_state": liveState,
				}
				if msgs, msgErr := c.Agents.GetMessagesByIdentifierWithParams(ctx, identifier, &fibe.AgentDataParams{
					ConversationID: conversationID,
					Tail:           1,
				}); msgErr == nil && msgs != nil {
					if sliced := sliceAgentDataNewestFirst(msgs, 1, 0); sliced != nil {
						if items, ok := sliced.Content.([]any); ok && len(items) > 0 {
							out["last_message"] = items[0]
						}
					}
				}
				return out, nil
			default:
				return nil, fmt.Errorf("target must be idle or reachable")
			}
		},
	}, mcp.NewTool("fibe_agents_wait",
		mcp.WithDescription("Wait until an Agent turn settles (target=idle, default) or its chat runtime becomes reachable (target=reachable), emitting MCP progress notifications."),
		withRawInputSchema(agentWaitInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_create_conversation", routes: "AgentService.CreateConversationByIdentifier", description: "Create or update an Agent conversation.", tier: tierOverseer,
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
		mcp.WithDescription("Create or update an Agent conversation."),
		withRawInputSchema(agentCreateConversationInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_delete_conversation", routes: "AgentService.DeleteConversationByIdentifier", description: "Delete an Agent conversation.", tier: tierOverseer,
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
		mcp.WithDescription("Delete an Agent conversation."),
		withRawInputSchema(agentDeleteConversationInputSchema()),
	))

	s.addTool(&toolImpl{
		name: "fibe_agents_interrupt", routes: "AgentService.InterruptByIdentifier", description: "Interrupt a running Agent turn.", tier: tierOverseer,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			return c.Agents.InterruptByIdentifier(ctx, identifier, &fibe.AgentConversationParams{ConversationID: argString(args, "conversation_id")})
		},
	}, mcp.NewTool("fibe_agents_interrupt",
		mcp.WithDescription("Interrupt a running Agent turn."),
		withRawInputSchema(agentConversationInputSchema("Agent ID or name.", false)),
	))

	s.addTool(&toolImpl{
		name: "fibe_update_name", routes: "AgentService.Update", description: "Rename the current Agent (identified by FIBE_AGENT_ID), for example when the conversation topic changes.", tier: tierBase,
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
		mcp.WithDescription("Rename the current Agent (identified by FIBE_AGENT_ID), for example when the conversation topic changes."),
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
	props := schema["properties"].(map[string]any)
	props["host_id_or_name"] = identifierInputProperty("Optional target Host ID or name. Defaults to the Host from FIBE_HOST_ID.")
	props["wait"] = map[string]any{
		"type":        "boolean",
		"description": "Wait until the Agent runtime reports reachable (default: false).",
	}
	props["timeout"] = map[string]any{
		"type":        "string",
		"description": "Maximum wait duration when wait=true (default: 3m).",
	}
	props["interval"] = map[string]any{
		"type":        "string",
		"description": "Polling interval when wait=true (default: 3s).",
	}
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

func agentDataInputSchema(description string) map[string]any {
	schema := agentConversationInputSchema(description, false)
	props := schema["properties"].(map[string]any)
	props["tail"] = map[string]any{
		"type":        "integer",
		"minimum":     1,
		"description": "Return only the last N items.",
	}
	props["limit"] = map[string]any{
		"type":        "integer",
		"minimum":     1,
		"description": "Maximum number of items to return.",
	}
	props["since"] = map[string]any{
		"type":        "string",
		"description": "Only return items at or after this RFC3339 or Unix timestamp.",
	}
	return schema
}

func agentWaitInputSchema() map[string]any {
	schema := agentConversationInputSchema("Agent ID or name.", false)
	props := schema["properties"].(map[string]any)
	props["target"] = map[string]any{
		"type":        "string",
		"enum":        []string{"idle", "reachable"},
		"description": "Wait target: idle (default, wait until current turn and queue finish) or reachable (wait until chat runtime is reachable).",
	}
	props["timeout"] = map[string]any{
		"type":        "string",
		"description": "Maximum wait duration (default: 5m for idle, 3m for reachable).",
	}
	props["interval"] = map[string]any{
		"type":        "string",
		"description": "Polling interval (default: 2s for idle, 3s for reachable).",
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
	repositories["wait"] = map[string]any{
		"type":        "boolean",
		"description": "Wait until the Agent finishes processing this turn and return the live state and last message (default: false).",
	}
	repositories["timeout"] = map[string]any{
		"type":        "string",
		"description": "Maximum wait duration when wait=true (default: 5m).",
	}
	repositories["interval"] = map[string]any{
		"type":        "string",
		"description": "Polling interval when wait=true (default: 2s).",
	}
	schema["required"] = []string{"id_or_name", "text"}
	return schema
}

func agentDataSliceArgs(args map[string]any) (tail, limit int) {
	if v, ok := argInt64(args, "tail"); ok && v > 0 {
		tail = int(v)
	}
	if v, ok := argInt64(args, "limit"); ok && v > 0 {
		limit = int(v)
	}
	return tail, limit
}

func sliceAgentDataNewestFirst(data *fibe.AgentData, tail, limit int) *fibe.AgentData {
	if data == nil || (tail <= 0 && limit <= 0) {
		return data
	}
	items, ok := data.Content.([]any)
	if !ok {
		return data
	}
	n := tail
	if n <= 0 || (limit > 0 && limit < n) {
		n = limit
	}
	if n > 0 && len(items) > n {
		cp := *data
		cp.Content = items[:n]
		return &cp
	}
	return data
}

func sliceAgentData(data *fibe.AgentData, tail, limit int) *fibe.AgentData {
	if data == nil || (tail <= 0 && limit <= 0) {
		return data
	}
	items, ok := data.Content.([]any)
	if !ok {
		return data
	}
	n := tail
	if n <= 0 || (limit > 0 && limit < n) {
		n = limit
	}
	if n > 0 && len(items) > n {
		cp := *data
		cp.Content = items[len(items)-n:]
		return &cp
	}
	return data
}

func (s *Server) waitForAgentReachable(ctx context.Context, c *fibe.Client, identifier string, timeout, interval time.Duration) (*fibe.AgentRuntimeStatus, error) {
	progressToken := progressTokenFromCtx(ctx)
	deadline := time.After(timeout)
	tick := 0
	for {
		tick++
		status, err := c.Agents.RuntimeStatusByIdentifier(ctx, identifier)
		if err != nil {
			return nil, err
		}
		if progressToken != nil {
			s.sendProgress(ctx, progressToken, float64(tick), fmt.Sprintf("agent %s status=%s reachable=%v auth=%v", identifier, status.Status, status.RuntimeReachable, status.Authenticated))
		}
		if status.RuntimeReachable {
			return status, nil
		}
		if status.Status == "error" || status.Status == "failed" || status.Status == "destroyed" {
			return nil, fmt.Errorf("agent %s reached terminal status %s", identifier, status.Status)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline:
			return nil, fmt.Errorf("timeout after %s waiting for agent %s to become reachable (last status: %s)", timeout, identifier, status.Status)
		case <-time.After(interval):
		}
	}
}

func (s *Server) waitForAgentTurn(ctx context.Context, c *fibe.Client, identifier, conversationID string, timeout, interval time.Duration) (*fibe.AgentConversationLiveState, error) {
	progressToken := progressTokenFromCtx(ctx)
	deadline := time.After(timeout)
	tick := 0
	for {
		tick++
		state, err := c.Agents.LiveStateByIdentifier(ctx, identifier, &fibe.AgentDataParams{ConversationID: conversationID})
		if err != nil {
			return nil, err
		}
		if progressToken != nil {
			s.sendProgress(ctx, progressToken, float64(tick), fmt.Sprintf("agent %s processing=%v queued=%d", identifier, state.IsProcessing, state.QueuedTurns))
		}
		if !state.IsProcessing && state.QueuedTurns == 0 {
			return state, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline:
			return nil, fmt.Errorf("timeout after %s waiting for agent %s turn to settle (processing=%v, queued=%d)", timeout, identifier, state.IsProcessing, state.QueuedTurns)
		case <-time.After(interval):
		}
	}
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
