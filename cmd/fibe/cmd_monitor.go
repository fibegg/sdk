package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func monitorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "monitor",
		Aliases: []string{"mon"},
		Short:   "List or follow Agent events and stream Playground or Task logs",
		Long: `Monitor Agent activity and stream live Playground or Task logs.

Modes:
  list    One-shot paginated query for Agent events
  follow  Poll for newly produced Agent events
  logs    Stream live Playground or Task logs

Monitorable types (see --type):
  message   Chat messages
  activity  Activity entries
  mutter    Agent mutters (Enterprise)
  artefact  Generated Artefacts (Enterprise)

API keys require the "monitor:read" scope (per-Agent restrictions are supported
via granular scopes). Use "fibe monitor list -q ..." to search across Agent
content.`,
	}
	cmd.AddCommand(monitorListCmd(), monitorFollowCmd(), monitorLogsCmd())
	return cmd
}

func monitorListCmd() *cobra.Command {
	var agentIDs, types, since, query string
	var contentLimit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List monitor events (one-shot, paginated)",
		Long: `List monitor events matching the given filters, newest first.

FILTERS:
  --agent           Comma-separated Agent IDs or names (empty = all accessible)
  --type            Comma-separated event types: message, activity,
                    mutter (Enterprise), artefact (Enterprise). Default: all available.
  --since           ISO 8601 lower bound on occurred_at
  -q, --query       Full-text search across content
  --content-limit   Advanced: truncate each payload to N bytes

PAGINATION:
  Use the global --page and --per-page flags (default 1 / 25).

EXAMPLES:
  fibe monitor list --agent 42
  fibe mon list --type message,activity -q error
  fibe mon list --since 2026-04-16T00:00:00Z --page 2 --per-page 50 -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.MonitorListParams{
				AgentIDs:     agentIDs,
				Types:        types,
				Since:        since,
				Q:            query,
				ContentLimit: contentLimit,
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			res, err := c.Monitor.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(res)
				return nil
			}
			headers := []string{"OCCURRED_AT", "AGENT", "TYPE", "ITEM_ID"}
			rows := make([][]string, len(res.Data))
			for i, ev := range res.Data {
				rows[i] = []string{ev.OccurredAt, fmtInt64(ev.AgentID), ev.Type, truncateString(ev.ItemID, 48)}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentIDs, "agent", "", "Comma-separated Agent IDs or names")
	cmd.Flags().StringVar(&types, "type", "", "Comma-separated types (message, activity, mutter, artefact)")
	cmd.Flags().StringVar(&since, "since", "", "Lower bound timestamp (ISO 8601)")
	cmd.Flags().StringVarP(&query, "query", "q", "", "Full-text search across content")
	cmd.Flags().IntVar(&contentLimit, "content-limit", 0, "Advanced: truncate each payload to N bytes")
	return cmd
}

func monitorFollowCmd() *cobra.Command {
	var agentIDs, types, since, query string
	var contentLimit, maxEvents int
	var pollInterval, duration time.Duration
	cmd := &cobra.Command{
		Use:   "follow",
		Short: "Stream monitor events as they happen",
		Long: `Follow monitor events, emitting each one as NDJSON on stdout
in oldest-first order within each poll window.

STREAMING:
  Follows by polling the list endpoint with a rolling since watermark. The stream
  closes when --duration elapses, --max-events is hit, the process receives
  a signal, or an unrecoverable error occurs.

EXAMPLES:
  fibe monitor follow --agent 42
  fibe mon follow --type message,artefact -q error --duration 10m
  fibe mon follow --max-events 50 --poll-interval 5s`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.MonitorListParams{
				AgentIDs:     agentIDs,
				Types:        types,
				Since:        since,
				Q:            query,
				ContentLimit: contentLimit,
			}
			opts := &fibe.MonitorFollowOptions{
				PollInterval: pollInterval,
				Duration:     duration,
				MaxEvents:    maxEvents,
			}
			events, errs := c.Monitor.Follow(ctx(), params, opts)

			enc := json.NewEncoder(cmd.OutOrStdout())
			for events != nil || errs != nil {
				select {
				case ev, ok := <-events:
					if !ok {
						events = nil
						continue
					}
					if err := enc.Encode(ev); err != nil {
						return err
					}
				case err, ok := <-errs:
					if !ok {
						errs = nil
						continue
					}
					if err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&agentIDs, "agent", "", "Comma-separated Agent IDs or names")
	cmd.Flags().StringVar(&types, "type", "", "Comma-separated types (message, activity, mutter, artefact)")
	cmd.Flags().StringVar(&since, "since", "", "Start timestamp in ISO 8601 (default: now)")
	cmd.Flags().StringVarP(&query, "query", "q", "", "Full-text search across content")
	cmd.Flags().IntVar(&contentLimit, "content-limit", 0, "Advanced: truncate each payload to N bytes")
	cmd.Flags().IntVar(&maxEvents, "max-events", 0, "Stop after N events (0 = unbounded)")
	cmd.Flags().DurationVar(&pollInterval, "poll-interval", 2*time.Second, "Polling interval")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Stop after this duration (0 = until cancelled)")
	return cmd
}

func monitorLogsCmd() *cobra.Command {
	var target, service string
	var tail, maxLines int
	var duration time.Duration
	cmd := &cobra.Command{
		Use:   "logs <id-or-name>",
		Short: "Stream Playground or Task logs",
		Long: `Stream live runtime logs for a Playground or Task.

By default this subscribes to all services in a Playground. Pass --service
to stream one Compose service. Use --target task for Enterprise job-mode Tasks.

EXAMPLES:
  fibe monitor logs 42
  fibe mon logs staging --service web
  fibe mon logs ci-run --target task --duration 10m --max-lines 500`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLogMonitor(cmd, target, args[0], service, tail, maxLines, duration)
		},
	}
	cmd.Flags().Bool("timestamps", false, "Show container timestamps with log lines")
	cmd.Flags().StringVar(&target, "target", "playground", "Target type: playground or task (task is Enterprise-only)")
	cmd.Flags().StringVar(&service, "service", "", "Optional Compose service name")
	cmd.Flags().IntVar(&tail, "tail", 0, "Initial lines from history (0 = server default)")
	cmd.Flags().IntVar(&maxLines, "max-lines", 0, "Stop after N log lines (0 = unbounded)")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Stop after this duration (0 = until cancelled)")
	return cmd
}

func runLogMonitor(cmd *cobra.Command, target, identifier, service string, tail int, maxLines int, duration time.Duration) error {
	timestamps, _ := cmd.Flags().GetBool("timestamps")
	monitorCtx := ctx()
	cancel := func() {}
	if duration > 0 {
		monitorCtx, cancel = context.WithTimeout(monitorCtx, duration)
	}
	defer cancel()

	opts := &fibe.LogsStreamOptions{Tail: tail, MaxLines: maxLines}
	var events <-chan fibe.LogStreamEvent
	var errs <-chan error
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "", "playground", "playgrounds":
		events, errs = newClient().Playgrounds.LogStreamByIdentifier(monitorCtx, identifier, service, opts)
	case "task", "tasks":
		events, errs = newClient().Tasks.LogStreamByIdentifier(monitorCtx, identifier, service, opts)
	default:
		return fmt.Errorf("unknown target %q: expected playground or task", target)
	}

	jsonOutput := effectiveOutput() != "table"
	enc := json.NewEncoder(cmd.OutOrStdout())
	for events != nil || errs != nil {
		select {
		case ev, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			if jsonOutput {
				if err := enc.Encode(ev); err != nil {
					return err
				}
				continue
			}
			switch ev.Type {
			case "log":
				if timestamps && ev.Timestamp != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "%s ", ev.Timestamp)
				}
				if service == "" && ev.Service != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "%s | %s\n", ev.Service, ev.Line)
				} else {
					fmt.Fprintln(cmd.OutOrStdout(), ev.Line)
				}
			case "status":
				if ev.Message != "" {
					fmt.Fprintf(cmd.ErrOrStderr(), "[%s] %s\n", ev.Status, ev.Message)
				} else {
					fmt.Fprintf(cmd.ErrOrStderr(), "[%s]\n", ev.Status)
				}
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil && monitorCtx.Err() == nil {
				return err
			}
		case <-monitorCtx.Done():
			return nil
		}
	}
	return nil
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

func monitorTypesDocHint() string {
	return strings.Join(fibe.MonitorValidTypes, ", ")
}

var _ = monitorTypesDocHint
