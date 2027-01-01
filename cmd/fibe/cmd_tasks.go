package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func tasksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "tasks",
		Aliases: []string{"task"},
		Short:   "Manage Tasks (one-shot job workloads)",
		Long: `Manage Fibe Tasks: one-shot job workloads that run to completion (Enterprise).

Unlike Playgrounds (long-running environments), Tasks are created from job-mode
Specs. They start, run their watched services, capture results, and complete.

LIFECYCLE:
  - pending:       Queued for deployment
  - in_progress:   Building and running
  - running:       Containers active, waiting for watched services
  - completed:     Watched services finished (check RESULT for success or failure)
  - error:         One or more services or deployment steps failed

SUBCOMMANDS:
  list                List all Tasks
  get <id-or-name>    Show Task details
  trigger             Run a new Task from a job-mode Spec
  rerun <id-or-name>  Re-run a completed or failed Task
  status <id-or-name> Check Task status and result
  logs <id-or-name>   Get or stream service logs
  delete <id-or-name> Delete a Task`,
	}

	cmd.AddCommand(
		trListCmd(),
		trGetCmd(),
		trTriggerCmd(),
		trRerunCmd(),
		trStatusCmd(),
		trLogsCmd(),
		trDeleteCmd(),
	)
	return cmd
}

func trListCmd() *cobra.Command {
	var query, status, resultStatus, name, sort, createdAfter, createdBefore string
	var spec string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all Tasks",
		Long: `List all Tasks (job-mode runs) accessible to the authenticated account.

FILTERS:
  -q, --query           Search across name (substring match)
  --status              Filter by exact status: pending, in_progress, running, completed, error
  --result-status       Filter job result: succeeded, failed, unknown
  --name                Filter by name (substring match)
  --spec                Filter by Spec ID or name

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601)
  --created-before      Show items created on or before this date (ISO 8601)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at, name, status
                        Direction: asc, desc

RESULT COLUMN:
  ✓   All watched services exited successfully
  ✗   One or more services failed
  ?   Completed, but result details are not available in this response
  ⏳  Still running or pending

OUTPUT:
  Columns: ID, NAME, STATUS, RESULT, SPEC, CREATED
  Use --output json for full details.

EXAMPLES:
  fibe tasks list
  fibe tasks list -q "ci-run"
  fibe tasks list --status completed --sort created_at_desc
  fibe tasks list --created-after 2026-01-01 -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.PlaygroundListParams{}
			if query != "" {
				params.Q = query
			}
			if status != "" {
				params.Status = status
			}
			if resultStatus != "" {
				params.ResultStatus = resultStatus
			}
			if name != "" {
				params.Name = name
			}
			if spec != "" {
				params.SpecIdentifier = spec
			}
			if createdAfter != "" {
				params.CreatedAfter = createdAfter
			}
			if createdBefore != "" {
				params.CreatedBefore = createdBefore
			}
			if sort != "" {
				params.Sort = sort
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			tasks, err := c.Tasks.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(tasks)
				return nil
			}
			headers := []string{"ID", "NAME", "STATUS", "RESULT", "SPEC", "CREATED"}
			rows := make([][]string, len(tasks.Data))
			for i, tr := range tasks.Data {
				rows[i] = []string{
					fmtInt64(tr.ID), tr.Name, tr.Status,
					taskResult(tr), fmtStr(tr.SpecName),
					fmtTimeVal(tr.CreatedAt),
				}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across name")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (pending, in_progress, running, completed, error)")
	cmd.Flags().StringVar(&resultStatus, "result-status", "", "Filter by job result status (succeeded, failed, unknown)")
	cmd.Flags().StringVar(&name, "name", "", "Filter by name (substring)")
	cmd.Flags().StringVar(&spec, "spec", "", "Filter by Spec ID or name")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc)")
	return cmd
}

func trGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id-or-name>",
		Short: "Show detailed Task information",
		Long: `Get detailed information about a specific Task.

Table output prints summary fields, status, result, and errors. Use --output json
or yaml for full details including service info and per-service job results.

EXAMPLES:
  fibe tasks get 42
  fibe tasks get 42 --output json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			tr, err := c.Tasks.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(tr)
				return nil
			}
			fmt.Printf("ID:        %d\n", tr.ID)
			fmt.Printf("Name:      %s\n", tr.Name)
			fmt.Printf("Status:    %s\n", tr.Status)
			fmt.Printf("Result:    %s\n", taskResult(*tr))
			fmt.Printf("Spec:  %s\n", fmtStr(tr.SpecName))
			fmt.Printf("Created:   %s\n", fmtTimeVal(tr.CreatedAt))
			if tr.ErrorMessage != nil {
				fmt.Printf("Error:     %s\n", *tr.ErrorMessage)
			}
			if tr.JobResult != nil && tr.JobResult.Success != nil {
				fmt.Printf("Success:   %s\n", fmtBool(*tr.JobResult.Success))
			}
			return nil
		},
	}
}

func trTriggerCmd() *cobra.Command {
	var spec string
	var host string
	var name string
	var envOverridesJSON string
	var onlyServices []string
	var exceptServices, revisions []string

	cmd := &cobra.Command{
		Use:   "trigger",
		Short: "Run a new Task from a job-mode Spec",
		Long: `Trigger a new Task run from a job-mode Spec.

A Task name is auto-generated as "{spec-name}-{random}" unless you provide one
explicitly with --name.

REQUIRED FLAGS:
  --spec             ID or name of the job-mode Spec

OPTIONAL FLAGS:
  --host             Target Host ID or name
  --name             Custom Task name (auto-generated if omitted)
  --env-overrides    JSON object of per-run environment overrides
  --only-service     Run only these service names (repeatable or comma-separated)
  --except-service   Exclude these service names (repeatable or comma-separated)

EXAMPLES:
  fibe tasks trigger --spec nightly-build
  fibe tasks trigger --spec nightly-build --host my-host
  fibe tasks trigger --spec nightly-build --name "my-ci-run"
  fibe tasks trigger --spec nightly-build --only-service tests --env-overrides '{"GITHUB_PAT":"..."}'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.TaskTriggerParams{
				SpecIdentifier: spec,
			}
			for _, revision := range revisions {
				id, sha, ok := strings.Cut(revision, "=")
				number, err := strconv.ParseInt(id, 10, 64)
				_, invalid := hex.DecodeString(sha)
				if !ok || err != nil || number <= 0 || strconv.FormatInt(number, 10) != id || len(sha) != 40 || invalid != nil {
					return fmt.Errorf("--revision requires REPOSITORY_ID=FULL_COMMIT_SHA")
				}
				if params.Revisions == nil {
					params.Revisions = make(map[string]string)
				}
				if _, exists := params.Revisions[id]; exists {
					return fmt.Errorf("duplicate revision for Repository %s", id)
				}
				params.Revisions[id] = strings.ToLower(sha)
			}
			if cmd.Flags().Changed("host") {
				params.HostIdentifier = host
			}
			if cmd.Flags().Changed("name") {
				params.Name = name
			}
			if cmd.Flags().Changed("env-overrides") {
				parsed, err := parseStringMapJSONFlag(envOverridesJSON, "env-overrides")
				if err != nil {
					return err
				}
				params.EnvOverrides = parsed
			}
			if len(onlyServices) > 0 {
				params.OnlyServices = onlyServices
			}
			if len(exceptServices) > 0 {
				params.ExceptServices = exceptServices
			}

			if params.SpecID == 0 && params.SpecIdentifier == "" {
				return fmt.Errorf("required field 'spec' not set")
			}

			tr, err := c.Tasks.Trigger(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(tr)
				return nil
			}
			fmt.Printf("Triggered task %d (%s): status: %s\n", tr.ID, tr.Name, tr.Status)
			return nil
		},
	}

	cmd.Flags().StringVar(&spec, "spec", "", "Job-mode Spec ID or name (required)")
	cmd.Flags().StringVar(&host, "host", "", "Target Host ID or name (optional)")
	cmd.Flags().StringVar(&name, "name", "", "Custom Task name (auto-generated if omitted)")
	cmd.Flags().StringVar(&envOverridesJSON, "env-overrides", "", "JSON object of per-run environment overrides")
	cmd.Flags().StringSliceVar(&onlyServices, "only-service", nil, "Run only this service name (repeatable or comma-separated)")
	cmd.Flags().StringArrayVar(&revisions, "revision", nil, "Pin a Repository for this run (REPOSITORY_ID=FULL_COMMIT_SHA, repeatable)")
	cmd.Flags().StringSliceVar(&exceptServices, "except-service", nil, "Exclude this service name (repeatable or comma-separated)")
	return cmd
}

func trRerunCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rerun <id-or-name>",
		Short: "Re-run a completed or failed Task",
		Long: `Create a new Task run by copying the Spec and Host settings from an existing Task.

The new Task gets an auto-generated name unless overridden via --from-file (-f)
(supports JSON/YAML body with name and env_pack_attachments).

EXAMPLES:
  fibe tasks rerun 42
  fibe tasks rerun 42 --from-file rerun.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			p := &fibe.PlaygroundRerunParams{}
			if err := applyFromFile(p); err != nil {
				return err
			}
			tr, err := c.Tasks.RerunWithParamsByIdentifier(ctx(), args[0], p)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(tr)
				return nil
			}
			fmt.Printf("Re-triggered task %d (%s) from source %s: status: %s\n", tr.ID, tr.Name, args[0], tr.Status)
			return nil
		},
	}
}

func trStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status <id-or-name>",
		Short: "Check Task status and job result",
		Long: `Get the current status of a Task.

Table output prints lifecycle status and overall result outcome. Use --output json
or yaml for the full payload including per-service outcomes when completed.

EXAMPLES:
  fibe tasks status 42
  fibe tasks status 42 -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			status, err := c.Tasks.StatusByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(status)
				return nil
			}
			fmt.Printf("Task %d: %s\n", status.ID, status.Status)
			if outcome := fibe.TaskStatusOutcome(status); outcome != fibe.TaskResultRunning {
				fmt.Printf("Result:  %s\n", taskOutcomeLabel(outcome))
			}
			return nil
		},
	}
}

func trLogsCmd() *cobra.Command {
	var service string
	var tail int
	var all bool
	var follow bool
	var maxLines int
	var duration time.Duration

	cmd := &cobra.Command{
		Use:   "logs <id-or-name>",
		Short: "Get logs from a Task",
		Long: `Retrieve or stream logs from a Task.

For completed Tasks, logs are served from cache. For running Tasks, logs are
fetched live from containers. All services are returned by default; use
--service to focus on one service.
Snapshot Task logs return all cached job logs by default; use --tail to limit
the number of lines.

OPTIONAL FLAGS:
  --service     Optional service name to filter logs
  --tail        Number of lines to return (0 returns all cached job logs)
  --all         Return all cached job logs (snapshot mode only)
  --follow      Stream logs continuously
  --max-lines   Follow mode: stop after N log lines (0 = unbounded)
  --duration    Follow mode: stop after this duration, e.g. 10m (0 = until cancelled)

EXAMPLES:
  fibe tasks logs 42
  fibe tasks logs 42 --service app --tail 200
  fibe tasks logs 42 --service results --all
  fibe tasks logs 42 --follow
  fibe tasks logs 42 --service app --follow --duration 10m`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && cmd.Flags().Changed("tail") && tail > 0 {
				return fmt.Errorf("--all and --tail are mutually exclusive")
			}
			if all && follow {
				return fmt.Errorf("--all is only supported for snapshot logs; omit --follow")
			}
			if all {
				tail = 0
			}
			if follow {
				return runLogMonitor(cmd, "task", args[0], service, tail, maxLines, duration)
			}
			progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
			progress.Start("fetching logs for task " + args[0] + "...")
			defer progress.Stop()
			c := newClient(fibe.WithProgress(progress.Progress("fetching logs for task " + args[0])))
			t := &tail
			logs, err := c.Tasks.LogsByIdentifier(ctx(), args[0], service, t)
			progress.Stop()
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(logs)
				return nil
			}
			printPlaygroundLogs(logs, false)
			return nil
		},
	}

	cmd.Flags().StringVar(&service, "service", "", "Optional service name")
	cmd.Flags().IntVar(&tail, "tail", 0, "Number of log lines (0 returns all cached job logs)")
	cmd.Flags().BoolVar(&all, "all", false, "Return all cached job logs")
	cmd.Flags().BoolVar(&follow, "follow", false, "Stream logs continuously")
	cmd.Flags().IntVar(&maxLines, "max-lines", 0, "Follow mode: stop after N log lines (0 = unbounded)")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Follow mode: stop after this duration, e.g. 10m (0 = until cancelled)")
	return cmd
}

func trDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id-or-name>",
		Short: "Delete a Task",
		Long: `Delete a Task and tear down its services.

EXAMPLES:
  fibe tasks delete 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if err := c.Tasks.DeleteByIdentifier(ctx(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Task %s deletion initiated\n", args[0])
			return nil
		},
	}
}

// taskResult returns a human-readable result indicator for a task.
func taskResult(pg fibe.Playground) string {
	switch fibe.TaskOutcome(pg) {
	case fibe.TaskResultSucceeded:
		return "✓"
	case fibe.TaskResultFailed:
		return "✗"
	case fibe.TaskResultUnknown:
		return "?"
	default:
		return "⏳"
	}
}

func taskOutcomeLabel(outcome string) string {
	switch outcome {
	case fibe.TaskResultSucceeded:
		return "✓ success"
	case fibe.TaskResultFailed:
		return "✗ failed"
	case fibe.TaskResultUnknown:
		return "? unknown"
	default:
		return "⏳ running"
	}
}

func parseStringMapJSONFlag(raw, flagName string) (map[string]string, error) {
	var out map[string]string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("--%s must be a JSON object with string values: %w", flagName, err)
	}
	return out, nil
}
