package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerLogsFollowTool() {
	s.addTool(&toolImpl{
		name: "fibe_logs_follow", routes: followLogsRoutes, description: "Stream live Playground or Task logs as progress notifications. Omitting service streams all services.", tier: tierBrownfield,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			return s.runLogsFollow(ctx, c, args)
		},
	}, mcp.NewTool("fibe_logs_follow",
		mcp.WithDescription(`Stream live Playground or Task logs as MCP progress notifications (target=task is Enterprise-only). Omitting service streams all services. Returns when duration elapses or max_lines is reached.

Prefer fibe_playgrounds_logs for a one-shot snapshot. Use follow mode when you need to wait for a specific log pattern to appear.`),
		mcp.WithString("id_or_name", mcp.Required(), mcp.Description("Playground or Task numeric ID or slug-safe name.")),
		mcp.WithString("target", mcp.Enum("playground", "task"), mcp.Description("Target type: playground (default) or task (Enterprise-only).")),
		mcp.WithString("service", mcp.Description("Optional Compose service name, for example web or worker. Omit to stream all services.")),
		mcp.WithNumber("tail", mcp.Description("Initial lines from history (default: 50).")),
		mcp.WithString("duration", mcp.Description("Maximum follow duration such as 30s or 5m (default: 30s).")),
		mcp.WithNumber("max_lines", mcp.Description("Stop after this many new lines (default: 500).")),
		mcp.WithString("format", mcp.Enum("both", "lines", "events"), mcp.Description("Output fields to include: both (default), lines (compact log lines only), or events (raw stream events only).")),
	))
}

func (s *Server) runLogsFollow(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
	identifier, err := requiredIdentifier(args, "id_or_name", "")
	if err != nil {
		return nil, err
	}
	format := strings.ToLower(strings.TrimSpace(argString(args, "format")))
	switch format {
	case "", "both":
		format = "both"
	case "lines", "events":
	default:
		return nil, fmt.Errorf("format must be both, lines, or events")
	}
	service := argString(args, "service")
	tail := 50
	if t, ok := argInt64(args, "tail"); ok && t > 0 {
		tail = int(t)
	}
	maxLines := 500
	if n, ok := argInt64(args, "max_lines"); ok && n > 0 {
		maxLines = int(n)
	}
	duration := parseDuration(argString(args, "duration"), 30*time.Second)

	streamCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	opts := &fibe.LogsStreamOptions{
		Tail:     tail,
		MaxLines: maxLines,
	}

	target := strings.ToLower(strings.TrimSpace(argString(args, "target")))
	var ch <-chan fibe.LogStreamEvent
	var errs <-chan error
	switch target {
	case "", "playground", "playgrounds":
		target = "playground"
		ch, errs = c.Playgrounds.LogStreamByIdentifier(streamCtx, identifier, service, opts)
	case "task", "tasks":
		target = "task"
		ch, errs = c.Tasks.LogStreamByIdentifier(streamCtx, identifier, service, opts)
	default:
		return nil, fmt.Errorf("target must be playground or task")
	}

	progressToken := progressTokenFromCtx(ctx)
	var collected []fibe.LogStreamEvent
	var lines []map[string]string
	tick := 0
	for ch != nil || errs != nil {
		select {
		case ev, ok := <-ch:
			if !ok {
				ch = nil
				continue
			}
			collected = append(collected, ev)
			if ev.Type == "log" {
				tick++
				lines = append(lines, map[string]string{"text": ev.Line, "source": ev.Stream, "service": ev.Service})
				if progressToken != nil {
					s.sendProgress(streamCtx, progressToken, float64(tick), ev.Line)
				}
			} else if ev.Type == "status" && progressToken != nil {
				tick++
				s.sendProgress(streamCtx, progressToken, float64(tick), ev.Status)
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				return nil, err
			}
		case <-streamCtx.Done():
			ch = nil
			errs = nil
		}
	}

	out := map[string]any{
		"id_or_name": identifier,
		"target":     target,
		"service":    service,
	}
	if format == "both" || format == "events" {
		out["events"] = collected
		out["count"] = len(collected)
	}
	if format == "both" || format == "lines" {
		out["lines"] = lines
		out["line_count"] = len(lines)
	}
	return out, nil
}
