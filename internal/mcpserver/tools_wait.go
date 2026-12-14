package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// registerWaitTool wires fibe_playgrounds_wait. It polls until the playground
// reaches a target status, emitting progress notifications on each tick so
// hosts can display live updates.
func (s *Server) registerWaitTool() {
	s.addTool(&toolImpl{
		name: "fibe_playgrounds_wait", routes: "PlaygroundService.RuntimeStatusByIdentifier", description: "Block and poll until a Playground reaches a target status and, for running Playgrounds by default, reported services are ready.", tier: tierBrownfield,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			return s.runWait(ctx, c, args)
		},
	}, mcp.NewTool("fibe_playgrounds_wait",
		mcp.WithDescription("Block and poll until a Playground reaches a target status and, for running Playgrounds by default, reported services are ready."),
		mcp.WithString("id_or_name", mcp.Required(), mcp.Description("Playground numeric ID or slug-safe name.")),
		mcp.WithString("status", mcp.Required(), mcp.Description("Target Playground status, for example running, stopped, or has_changes.")),
		mcp.WithString("readiness", mcp.Description("Readiness mode: services waits for reported service readiness when status is running; lifecycle waits only for the top-level status. Defaults to services for status=running and lifecycle otherwise.")),
		mcp.WithString("timeout", mcp.Description("Maximum wait duration such as 5m or 10m (default: 10m).")),
		mcp.WithString("interval", mcp.Description("Polling interval such as 3s or 5s (default: 3s).")),
	))

}

// runWait implements the polling loop for playground_wait. It emits
// notifications/progress on every tick so hosts see status transitions
// without the agent having to loop.
func (s *Server) runWait(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
	identifier, err := requiredIdentifier(args, "id_or_name", "")
	if err != nil {
		return nil, err
	}
	target := argString(args, "status")
	if target == "" {
		return nil, fmt.Errorf("required field 'status' not set")
	}
	readiness, err := fibe.NormalizePlaygroundWaitReadiness(argString(args, "readiness"), target)
	if err != nil {
		return nil, err
	}
	timeout := parseDuration(argString(args, "timeout"), 10*time.Minute)
	interval := parseDuration(argString(args, "interval"), 3*time.Second)

	// Extract progress token from the MCP request meta (if any). The mcp-go
	// server exposes notification helpers; we use SendNotificationToClient
	// with a progress token so hosts that track it can correlate updates.
	progressToken := progressTokenFromCtx(ctx)

	waitCtx, cancelWait := context.WithTimeout(ctx, timeout)
	defer cancelWait()

	var (
		cableEvents <-chan fibe.CableEvent
		cableErrs   <-chan error
		cableSub    bool
	)

	tick := 0
	for {
		tick++
		var (
			status    string
			payload   any
			fetchErr  error
			pending   string
			terminal  bool
			terminalE string
		)
		pg, err := c.Playgrounds.RuntimeStatusByIdentifier(waitCtx, identifier)
		fetchErr = err
		if err == nil {
			payload = pg
			status = pg.Status
			if status == "error" || status == "failed" || status == "destroyed" {
				if status != target {
					terminal = true
					terminalE = fibe.PlaygroundTerminalStateError(&pg.PlaygroundStatus)
				}
			}
		}

		if fetchErr != nil {
			if ctx.Err() == nil && waitCtx.Err() != nil {
				return nil, fmt.Errorf("timeout after %s", timeout)
			}
			return nil, fetchErr
		}

		if progressToken != nil {
			s.sendProgress(ctx, progressToken, float64(tick), playgroundWaitProgressMessage(&pg.PlaygroundStatus))
		}

		ready, pending := fibe.PlaygroundRuntimeStatusMatchesWaitTarget(pg, target, readiness)
		if ready {
			return payload, nil
		}
		if terminal {
			return nil, fmt.Errorf("%s", terminalE)
		}

		// Subscribe to ActionCable ResourceChannel for instant status transition
		// wakeups on the first wait iteration; falls back silently to polling if
		// the server rejects or closes /cable.
		if !cableSub && pg.ID > 0 {
			cableSub = true
			cableEvents, cableErrs = c.Cable.SubscribePlayground(waitCtx, pg.ID)
		}

		// When ActionCable push is active and interval is the default (>= 1s),
		// use a safety poll interval of max(interval, 15s) to cut HTTP load
		// while still reacting instantly to push events. Preserve short test
		// intervals (< 1s) unchanged.
		sleep := interval
		if cableEvents != nil && interval >= time.Second && sleep < 15*time.Second {
			sleep = 15 * time.Second
		}
		timer := time.NewTimer(sleep)
	waitLoop:
		for {
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-waitCtx.Done():
				timer.Stop()
				if pending == "" {
					pending = fmt.Sprintf("last status: %s", status)
				}
				if len(pg.Services) > 0 {
					pending = fmt.Sprintf("%s; services: %s", pending, fibe.PlaygroundServiceReadinessSummary(pg.Services))
				}
				return nil, fmt.Errorf("timeout after %s: %s", timeout, pending)
			case _, ok := <-cableEvents:
				timer.Stop()
				if !ok {
					cableEvents = nil
				}
				break waitLoop
			case _, ok := <-cableErrs:
				if !ok {
					cableErrs = nil
				}
				cableEvents = nil
				if sleep > interval {
					if !timer.Stop() {
						select {
						case <-timer.C:
						default:
						}
					}
					sleep = interval
					timer.Reset(sleep)
				}
			case <-timer.C:
				break waitLoop
			}
		}
	}
}

func playgroundWaitProgressMessage(pg *fibe.PlaygroundStatus) string {
	if pg == nil {
		return "status: unknown"
	}
	parts := []string{fmt.Sprintf("status: %s", pg.Status)}
	if len(pg.StateReasons) > 0 {
		parts = append(parts, "reason: "+strings.Join(pg.StateReasons, "; "))
	} else if pg.StateReason != nil && strings.TrimSpace(*pg.StateReason) != "" {
		parts = append(parts, "reason: "+strings.TrimSpace(*pg.StateReason))
	}
	builds := activeBuildProgressParts(pg.BuildStatuses)
	if len(builds) > 0 {
		parts = append(parts, "commits: "+strings.Join(builds, ", "))
	}
	if len(pg.Services) > 0 {
		parts = append(parts, "services: "+fibe.PlaygroundServiceReadinessSummary(pg.Services))
	}
	return strings.Join(parts, " | ")
}

func activeBuildProgressParts(statuses []fibe.PlaygroundBuildStatus) []string {
	parts := make([]string, 0, len(statuses))
	for _, status := range statuses {
		build := status.Active
		if build == nil {
			build = status.Running
		}
		if build == nil {
			build = status.Latest
		}
		if build == nil {
			continue
		}
		sha := build.ShortCommitSHA
		if sha == "" {
			sha = build.CommitSHA
			if len(sha) > 7 {
				sha = sha[:7]
			}
		}
		parts = append(parts, fmt.Sprintf("%s %s@%s", status.ServiceName, build.Status, sha))
	}
	return parts
}

// sendProgress emits a notifications/progress message tagged with the
// provided progressToken. Errors are swallowed: missing progress
// notifications should never abort the underlying operation.
func (s *Server) sendProgress(ctx context.Context, token any, progress float64, message string) {
	params := map[string]any{
		"progressToken": token,
		"progress":      progress,
		"message":       message,
	}
	_ = s.mcp.SendNotificationToClient(ctx, "notifications/progress", params)
}

type ctxKeyProgressToken struct{}

func withProgressToken(ctx context.Context, token any) context.Context {
	if token == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKeyProgressToken{}, token)
}

// progressTokenFromCtx retrieves the progress token the client passed in the
// _meta field of the original CallToolRequest.
func progressTokenFromCtx(ctx context.Context) any {
	if token := ctx.Value(ctxKeyProgressToken{}); token != nil {
		return token
	}
	sess := mcpserver.ClientSessionFromContext(ctx)
	if sess == nil {
		return nil
	}
	type metaHolder interface {
		RequestMeta() map[string]any
	}
	if h, ok := sess.(metaHolder); ok {
		if meta := h.RequestMeta(); meta != nil {
			return meta["progressToken"]
		}
	}
	return nil
}

// parseDuration accepts Go duration strings; falls back to def on empty/invalid.
func parseDuration(raw string, def time.Duration) time.Duration {
	if raw == "" {
		return def
	}
	if !strings.ContainsAny(raw, "mhs") {
		raw = raw + "s"
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return def
	}
	return d
}
