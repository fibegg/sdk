package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerPlaygroundMutationTools() {
	s.addTool(&toolImpl{
		name: "fibe_playgrounds_action", routes: "PlaygroundService.ActionByIdentifier", description: "Run one Playground lifecycle action: cancel, rollout, hard_restart, stop, start, retry_compose, enable_maintenance, or disable_maintenance.", tier: tierBrownfield,
		annotations: toolAnnotations{Destructive: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			identifier, err := requiredIdentifier(args, "id_or_name", "")
			if err != nil {
				return nil, err
			}
			actionType := argString(args, "action_type")
			if actionType == "" {
				return nil, fmt.Errorf("required field 'action_type' not set")
			}
			if actionType == "cancel" {
				return c.Playgrounds.CancelDeployment(ctx, identifier, argString(args, "operation_id"))
			}
			p := &fibe.PlaygroundActionParams{ActionType: actionType}
			if _, ok := args["force"]; ok {
				force := argBool(args, "force")
				p.Force = &force
			}
			actionResult, err := c.Playgrounds.ActionByIdentifier(ctx, identifier, p)
			if err != nil {
				return nil, err
			}
			if !argBool(args, "wait") {
				return actionResult, nil
			}
			targetStatus := inferredActionTargetStatus(actionType)
			if targetStatus == "" {
				return actionResult, nil
			}
			waitArgs := map[string]any{
				"id_or_name": identifier,
				"status":     targetStatus,
			}
			if timeout := argString(args, "wait_timeout"); timeout != "" {
				waitArgs["timeout"] = timeout
			}
			if interval := argString(args, "wait_interval"); interval != "" {
				waitArgs["interval"] = interval
			}
			if readiness := argString(args, "readiness"); readiness != "" {
				waitArgs["readiness"] = readiness
			}
			waitResult, waitErr := s.runWait(ctx, c, waitArgs)
			if waitErr != nil {
				diagnose := true
				if _, ok := args["diagnose_on_failure"]; ok {
					diagnose = argBool(args, "diagnose_on_failure")
				}
				if diagnose {
					refresh := true
					diag, diagErr := c.Playgrounds.DebugWithParamsByIdentifier(ctx, identifier, &fibe.PlaygroundDebugParams{
						Mode:     "summary",
						Refresh:  &refresh,
						LogsTail: 50,
					})
					if diagErr == nil && diag != nil {
						return map[string]any{
							"action":      actionResult,
							"wait_target": targetStatus,
							"wait_error":  waitErr.Error(),
							"diagnostics": diag,
						}, nil
					}
				}
				return nil, waitErr
			}
			return map[string]any{
				"action":         actionResult,
				"wait_target":    targetStatus,
				"runtime_status": waitResult,
			}, nil
		},
	}, mcp.NewTool("fibe_playgrounds_action",
		mcp.WithDescription("Run one Playground lifecycle action: cancel, rollout, hard_restart, stop, start, retry_compose, enable_maintenance, or disable_maintenance. Pass wait=true to wait for the target status (and attach diagnostics on failure)."),
		mcp.WithString("id_or_name", mcp.Required(), mcp.Description("Playground numeric ID or slug-safe name.")),
		mcp.WithString("action_type", mcp.Required(), mcp.Description("Lifecycle action to perform: cancel, rollout, hard_restart, stop, start, retry_compose, enable_maintenance, or disable_maintenance.")),
		mcp.WithString("operation_id", mcp.Description("Required for cancel. Use runtime_operation.id from Playground status.")),
		mcp.WithBoolean("force", mcp.Description("Bypass normal state guards when the server permits forced execution.")),
		mcp.WithBoolean("wait", mcp.Description("Wait until the Playground reaches the action's target status (running for rollout/start/hard_restart/retry_compose, stopped for stop). Default: false.")),
		mcp.WithString("wait_timeout", mcp.Description("Maximum wait duration when wait=true, such as 5m or 10m (default: 10m).")),
		mcp.WithString("wait_interval", mcp.Description("Polling interval when wait=true, such as 3s or 5s (default: 3s).")),
		mcp.WithString("readiness", mcp.Description("Readiness mode when wait=true: services or lifecycle.")),
		mcp.WithBoolean("diagnose_on_failure", mcp.Description("When wait=true and waiting fails, fetch summary Playground diagnostics instead of failing blind (default: true).")),
		mcp.WithBoolean("confirm", mcp.Description("Must be true unless the MCP server runs with --yolo.")),
	))
	registerPlaygroundDebugTool := func(name, desc string) {
		s.addTool(&toolImpl{
			name: name, routes: "PlaygroundService.DebugWithParamsByIdentifier", description: desc, tier: tierBrownfield,
			annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
			handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				identifier, err := requiredIdentifier(args, "id_or_name", "")
				if err != nil {
					return nil, err
				}
				refresh := true
				if _, ok := args["refresh"]; ok {
					refresh = argBool(args, "refresh")
				}
				mode := argString(args, "mode")
				if mode == "" {
					mode = "summary"
				}
				logsTail := 0
				if raw, ok := argInt64(args, "logs_tail"); ok {
					logsTail = int(raw)
				}
				return c.Playgrounds.DebugWithParamsByIdentifier(ctx, identifier, &fibe.PlaygroundDebugParams{
					Mode:     mode,
					Refresh:  &refresh,
					Service:  argString(args, "service"),
					LogsTail: logsTail,
				})
			},
		}, mcp.NewTool(name,
			mcp.WithDescription(desc),
			mcp.WithString("id_or_name", mcp.Required(), mcp.Description("Playground numeric ID or slug-safe name.")),
			mcp.WithString("mode", mcp.Description("Output detail mode: summary (default) or full.")),
			mcp.WithBoolean("refresh", mcp.Description("Refresh Docker state before reading diagnostics (default: true).")),
			mcp.WithString("service", mcp.Description("Optional Compose service name to focus diagnostics on.")),
			mcp.WithNumber("logs_tail", mcp.Description("Optional number of recent service log lines to include.")),
		))
	}
	registerPlaygroundDebugTool("fibe_playgrounds_debug", "Retrieve Playground service, container, port, path, label, status, URL, and recent-log diagnostics. Defaults to mode=summary and refresh=true.")
}

func inferredActionTargetStatus(actionType string) string {
	switch strings.ToLower(strings.TrimSpace(actionType)) {
	case "rollout", "start", "hard_restart", "retry_compose":
		return "running"
	case "stop":
		return "stopped"
	default:
		return ""
	}
}
