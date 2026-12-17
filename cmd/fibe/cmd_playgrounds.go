package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func playgroundsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "playgrounds",
		Aliases: []string{"pg"},
		Short:   "Manage Playgrounds (running environments)",
		Long: `Manage Fibe Playgrounds: live instances deployed from your Specs.

A Playground is a running environment created from a Spec on a Host.
Playgrounds can be started, stopped, restarted, rolled out, and monitored.
Maintenance mode is a routing overlay: a Playground keeps its lifecycle status
while exposed service URLs serve a static HTTP 503 maintenance page.

LIFECYCLE STATES:
  - pending:       Queued for deployment
  - in_progress:   Building or starting services (inspect with 'fibe pg logs')
  - running:       Running and active
  - error:         Failed (check error_message, 'fibe pg debug', and logs)
  - has_changes:   Spec or source changed since last deploy (apply with 'fibe pg rollout')
  - completed:     Job run finished
  - stopping:      Stop requested and waiting for containers to stop
  - stopped:       Containers stopped; can be started again
  - destroying:    Delete requested and cleanup is in progress

TROUBLESHOOTING:
  - Stuck in pending: Verify the target Host is active and reachable over SSH.
  - has_changes: Run 'fibe pg rollout <id-or-name>' to rebuild with the latest config.

SUBCOMMANDS:
  list                              List all Playgrounds
  get <id-or-name>                  Show Playground details
  create                            Create a new Playground
  update <id-or-name>               Update Playground settings
  delete <id-or-name>               Delete a Playground
  rollout <id-or-name>              Recreate with latest Spec configuration
  rerun <id-or-name>                Create a new Playground from an existing one
  switch-template <id-or-name>      Switch Playground to another template version
  hard-restart <id-or-name>         Hard restart all services
  stop <id-or-name>                 Stop Playground containers
  start <id-or-name>                Start a stopped Playground
  maintenance enable <id-or-name>   Enable maintenance routing
  maintenance disable <id-or-name>  Disable maintenance routing
  extend <id-or-name>               Extend expiration time
  status <id-or-name>               Check Playground status
  compose <id-or-name>              Get Docker Compose configuration
  logs <id-or-name>                 Get or stream service logs
  env <id-or-name>                  Get environment metadata
  debug <id-or-name>                Get debug diagnostics`,
	}

	cmd.AddCommand(
		pgListCmd(),
		pgGetCmd(),
		pgCreateCmd(),
		pgUpdateCmd(),
		pgDeleteCmd(),
		pgRolloutCmd(),
		pgRerunCmd(),
		pgSwitchTemplateCmd(),
		pgHardRestartCmd(),
		pgStopCmd(),
		pgCancelCmd(),
		pgStartCmd(),
		pgMaintenanceCmd(),
		pgExtendCmd(),
		pgStatusCmd(),
		pgComposeCmd(),
		pgLogsCmd(),
		pgEnvCmd(),
		pgDebugCmd(),
	)
	return cmd
}

func pgListCmd() *cobra.Command {
	var query, status, name, sort, createdAfter, createdBefore string
	var spec, host string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all Playgrounds (excludes Tasks)",
		Long: `List all Playgrounds accessible to the authenticated account.
Tasks (job-mode workloads) are excluded; use 'fibe tasks list' instead.

FILTERS:
  -q, --query           Search across name (substring match)
  --status              Filter by exact status: pending, in_progress, running, error, has_changes, completed, stopping, stopped, destroying
  --name                Filter by name (substring match)
  --spec                Filter by Spec ID or name
  --host                Filter by Host ID or name

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601, e.g. 2026-01-15)
  --created-before      Show items created on or before this date (ISO 8601, e.g. 2026-06-30)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at, name, status
                        Direction: asc, desc
                        Default: created_at_desc
                        Example: --sort name_asc

OUTPUT:
  Columns: ID, NAME, STATUS, MAINT, SPEC, EXPIRES
  Use --output json for full details.

EXAMPLES:
  fibe playgrounds list
  fibe pg list -q "my-app"
  fibe pg list --status running --sort name_asc
  fibe pg list --created-after 2026-01-01 --created-before 2026-06-01
  fibe pg list -q myapp --status running -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			f := false
			params := &fibe.PlaygroundListParams{JobMode: &f}
			if query != "" {
				params.Q = query
			}
			if status != "" {
				params.Status = status
			}
			if name != "" {
				params.Name = name
			}
			if spec != "" {
				params.SpecIdentifier = spec
			}
			if host != "" {
				params.HostIdentifier = host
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
			pgs, err := c.Playgrounds.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pgs)
				return nil
			}
			headers := []string{"ID", "NAME", "STATUS", "MAINT", "SPEC", "SCHEDULE"}
			rows := make([][]string, len(pgs.Data))
			for i, pg := range pgs.Data {
				deadline := fmtTime(pg.ExpiresAt)
				if pg.StopsAt != nil {
					deadline = "Stops " + fmtTime(pg.StopsAt)
				} else if pg.ExpiresAt != nil {
					deadline = "Expires " + deadline
				}
				rows[i] = []string{
					fmtInt64(pg.ID), pg.Name, pg.Status, fmtMaintenance(pg.MaintenanceEnabled),
					fmtStr(pg.SpecName), deadline,
				}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across name")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status")
	cmd.Flags().StringVar(&name, "name", "", "Filter by name (substring)")
	cmd.Flags().StringVar(&spec, "spec", "", "Filter by Spec ID or name")
	cmd.Flags().StringVar(&host, "host", "", "Filter by Host ID or name")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc, name_asc)")
	return cmd
}

func pgGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id-or-name>",
		Short: "Show detailed Playground information",
		Long: `Get detailed information about a specific Playground.

Includes compose project, service URLs, service status, sources, build status,
error messages, and job results.
The default table output hides the internal HTTP basic-auth password.
Use structured output with --only internal_password when you intentionally need it.

EXAMPLES:
  fibe playgrounds get 42
  fibe playgrounds get my-playground
  fibe pg get 42 --output json --only service_urls
  fibe pg get 42 --output json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			pg, err := c.Playgrounds.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			printPlaygroundDetails(pg)
			return nil
		},
	}
}

func printPlaygroundDetails(pg *fibe.Playground) {
	fmt.Printf("ID:              %d\n", pg.ID)
	fmt.Printf("Name:            %s\n", pg.Name)
	fmt.Printf("Status:          %s\n", pg.Status)
	fmt.Printf("Maintenance:     %s\n", fmtMaintenance(pg.MaintenanceEnabled))
	fmt.Printf("Job mode:        %s\n", fmtBool(pg.JobMode))
	fmt.Printf("Spec:        %s (%s)\n", fmtStr(pg.SpecName), fmtInt64Ptr(pg.SpecID))
	fmt.Printf("Host:         %s (%s)\n", fmtStr(pg.HostName), fmtInt64Ptr(pg.HostID))
	fmt.Printf("Compose project: %s\n", fmtStr(pg.ComposeProject))
	if pg.PersistentVolumePrefix != nil {
		fmt.Printf("Volume prefix:   %s\n", *pg.PersistentVolumePrefix)
	}
	if pg.RootDomain != nil {
		fmt.Printf("Root domain:     %s\n", *pg.RootDomain)
	}
	if pg.RoutingScheme != nil {
		fmt.Printf("Routing scheme:  %s\n", *pg.RoutingScheme)
	}
	if pg.StopsAt != nil {
		fmt.Printf("Stops once:      %s\n", fmtTime(pg.StopsAt))
	} else {
		fmt.Printf("Expires:         %s\n", fmtTime(pg.ExpiresAt))
	}
	fmt.Printf("Created:         %s\n", fmtTimeVal(pg.CreatedAt))
	if pg.LastAppliedAt != nil {
		fmt.Printf("Last applied:    %s\n", fmtTime(pg.LastAppliedAt))
	}
	if pg.NeedsRecreation != nil {
		fmt.Printf("Needs recreation: %s\n", fmtBoolPtr(pg.NeedsRecreation))
	}
	if reason := strings.TrimSpace(strings.Join(pg.StateReasons, "; ")); reason != "" {
		fmt.Printf("Reason:          %s\n", reason)
	} else if pg.StateReason != nil && strings.TrimSpace(*pg.StateReason) != "" {
		fmt.Printf("Reason:          %s\n", *pg.StateReason)
	}
	if pg.ErrorMessage != nil {
		fmt.Printf("Error:           %s\n", *pg.ErrorMessage)
	}

	printPlaygroundServiceURLs(pg.ServiceURLs)
	printPlaygroundServices(pg.Services)
	printPlaygroundSources(pg.ServiceSources)
	printPlaygroundBuildStatuses(pg.BuildStatuses)
	printPlaygroundJobResult(pg.JobResult)
	printPlaygroundTeardown(pg.Teardown)
}

func printPlaygroundServiceURLs(urls []fibe.PlaygroundServiceURL) {
	if len(urls) == 0 {
		return
	}

	fmt.Println()
	fmt.Println("Service URLs:")
	rows := make([][]string, len(urls))
	authRequired := false
	for i, url := range urls {
		if url.AuthRequired {
			authRequired = true
		}
		rows[i] = []string{
			valueOrDash(url.Name),
			valueOrDash(url.Type),
			playgroundURLAccess(url),
			playgroundURLStatus(url),
			valueOrDash(url.URL),
		}
	}
	outputTable([]string{"SERVICE", "TYPE", "ACCESS", "STATUS", "URL"}, rows)
	if authRequired {
		fmt.Println()
		fmt.Println("HTTP basic auth: username playground; password hidden. Use -o json --only internal_password when you intentionally need it.")
	}
}

func printPlaygroundServices(services []fibe.PlaygroundServiceInfo) {
	if len(services) == 0 {
		return
	}

	fmt.Println()
	fmt.Println("Services:")
	rows := make([][]string, len(services))
	for i, service := range services {
		rows[i] = []string{
			valueOrDash(service.Name),
			valueOrDash(service.Status),
			valueOrDash(service.Health),
			fmtBool(service.Running),
			fmtIntPtr(service.ExitCode),
			valueOrDash(service.Image),
		}
	}
	outputTable([]string{"SERVICE", "STATUS", "HEALTH", "RUNNING", "EXIT", "IMAGE"}, rows)
}

func printPlaygroundSources(sources []map[string]any) {
	if len(sources) == 0 {
		return
	}

	fmt.Println()
	fmt.Println("Sources:")
	rows := make([][]string, len(sources))
	for i, source := range sources {
		rows[i] = []string{
			mapValueString(source, "service"),
			mapValueString(source, "repository_name"),
			mapValueString(source, "branch"),
			mapValueString(source, "repository_url"),
		}
	}
	outputTable([]string{"SERVICE", "REPOSITORY", "BRANCH", "REPOSITORY"}, rows)
}

func printPlaygroundBuildStatuses(statuses []fibe.PlaygroundBuildStatus) {
	if len(statuses) == 0 {
		return
	}

	fmt.Println()
	fmt.Println("Builds:")
	rows := make([][]string, len(statuses))
	for i, status := range statuses {
		rows[i] = []string{
			valueOrDash(status.ServiceName),
			valueOrDash(status.Branch),
			fmtBuildSnapshot(status.Active),
			fmtBuildSnapshot(status.Running),
			fmtBuildSnapshot(status.Latest),
		}
	}
	outputTable([]string{"SERVICE", "BRANCH", "ACTIVE", "RUNNING", "LATEST"}, rows)
}

func printPlaygroundJobResult(result *fibe.JobResult) {
	if result == nil {
		return
	}

	fmt.Println()
	fmt.Printf("Job result: %s\n", jobResultLabel(result.Success))
	if result.Summary != nil {
		summary := result.Summary
		fmt.Printf("Job summary: %d watched, %d succeeded, %d failed\n", summary.WatchedTotal, len(summary.Succeeded), len(summary.Failed))
	}
}

func printPlaygroundTeardown(teardown map[string]any) {
	if len(teardown) == 0 {
		return
	}

	fmt.Println()
	fmt.Printf("Teardown: %s\n", truncateString(compactJSON(teardown), 240))
}

func playgroundURLAccess(url fibe.PlaygroundServiceURL) string {
	if url.AuthRequired {
		if url.Visibility != "" {
			return url.Visibility + " auth"
		}
		return "auth"
	}
	return valueOrDefault(url.Visibility, "public")
}

func playgroundURLStatus(url fibe.PlaygroundServiceURL) string {
	parts := []string{}
	if url.Status != "" {
		parts = append(parts, url.Status)
	}
	if url.Health != "" {
		parts = append(parts, "health="+url.Health)
	}
	if url.Running != nil {
		if *url.Running {
			parts = append(parts, "running")
		} else {
			parts = append(parts, "not-running")
		}
	}
	if url.ExitCode != nil {
		parts = append(parts, fmt.Sprintf("exit=%d", *url.ExitCode))
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, "/")
}

func fmtIntPtr(value *int) string {
	if value == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *value)
}

func fmtBuildSnapshot(build *fibe.PlaygroundBuildRecordSnapshot) string {
	if build == nil {
		return "-"
	}
	sha := displayBuildSHA(build)
	if sha == "" {
		return build.Status
	}
	return build.Status + "@" + sha
}

func jobResultLabel(success *bool) string {
	if success == nil {
		return "unknown"
	}
	if *success {
		return "succeeded"
	}
	return "failed"
}

func mapValueString(values map[string]any, key string) string {
	if values == nil {
		return "-"
	}
	return valueOrDash(fmt.Sprint(values[key]))
}

func valueOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func valueOrDash(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "<nil>" {
		return "-"
	}
	return value
}

func stopDeadlineFlag(cmd *cobra.Command) {
	cmd.Flags().String("stops-at", "", "Stop once at an RFC 3339 timestamp and keep data volumes for Start (Playgrounds only)")
}

func readStopDeadline(cmd *cobra.Command, target **time.Time) error {
	if !cmd.Flags().Changed("stops-at") {
		return nil
	}
	value, err := cmd.Flags().GetString("stops-at")
	if err != nil {
		return err
	}
	at, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("--stops-at requires an RFC 3339 timestamp with a time zone")
	}
	*target = &at
	return nil
}

func pgCreateCmd() *cobra.Command {
	var name string
	var spec string
	var host string
	var serviceFlags []string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Deploy a Spec as a running Playground",
		Long: `Deploy an existing Spec onto a Host as a running Playground.

For a one-shot deployment directly from raw Docker Compose YAML, a template, or
a GitHub repository (without pre-creating a Spec), use 'fibe launch' instead.

SUBDOMAINS:
  - Exposed services receive a unique subdomain under the Host's root domain.
  - Subdomains must be unique on the Host; Fibe rejects conflicting subdomains.
  - To set an explicit subdomain instead of an auto-generated one, pass
    --service <service>.subdomain=<name> or set services.<name>.subdomain in --from-file.

REQUIRED FLAGS:
  --name   Playground name
  --spec   ID or name of the Spec to deploy

OPTIONAL FLAGS:
  --host   Target Host ID or name (inferred from FIBE_HOST_ID or the sole launchable Host when omitted)

SERVICE OVERRIDES:
  --service SERVICE.FIELD=VALUE may be repeated and merges into the services map.
  Supported fields: subdomain, exposure_port, exposure_visibility, path_rule,
  start_command, image, dockerfile_path, env_file_path, healthcheck_path,
  env_vars.KEY, git_config.branch_name, git_config.base_branch_name,
  git_config.create_branch.

EXAMPLES:
  fibe playgrounds create --name my-app --spec starter --host my-host
  fibe pg create --name staging --spec starter --stops-at 2027-01-15T18:00:00Z
  fibe pg create --name demo --spec starter --host my-host --service web.subdomain=demo
  echo '{"name": "test", "spec_id": 5, "host_id": 2}' | fibe pg create -f -
  fibe pg create -f payload.json` + generateSchemaDoc(&fibe.PlaygroundCreateParams{}),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.PlaygroundCreateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}

			if err := readStopDeadline(cmd, &params.StopsAt); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = name
			}
			if cmd.Flags().Changed("spec") {
				params.SpecIdentifier = spec
			}
			if cmd.Flags().Changed("host") {
				params.HostIdentifier = host
			}
			if len(serviceFlags) > 0 {
				if err := applyPlaygroundServiceOverrides(params, serviceFlags); err != nil {
					return err
				}
			}

			if params.Name == "" {
				return fmt.Errorf("required field 'name' not set")
			}
			if params.SpecID == 0 && params.SpecIdentifier == "" {
				return fmt.Errorf("required field 'spec' not set")
			}
			if params.HostID == nil && params.HostIdentifier == "" {
				inferred, err := resolveLaunchHostIdentifier(c, "")
				if err != nil {
					return err
				}
				params.HostIdentifier = inferred
			}
			if len(params.Services) > 0 {
				specIdentifier := params.SpecIdentifier
				if specIdentifier == "" && params.SpecID > 0 {
					specIdentifier = strconv.FormatInt(params.SpecID, 10)
				}
				ps, err := c.Specs.GetByIdentifier(ctx(), specIdentifier)
				if err != nil {
					return err
				}
				if err := validateServiceOverrideNames(specServiceNames(ps), params.Services); err != nil {
					return err
				}
			}

			pg, err := c.Playgrounds.Create(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			fmt.Printf("Created playground %d (%s): status: %s\n", pg.ID, pg.Name, pg.Status)
			return nil
		},
	}

	stopDeadlineFlag(cmd)
	cmd.Flags().StringVar(&name, "name", "", "Playground name (required)")
	cmd.Flags().StringVar(&spec, "spec", "", "Spec ID or name (required)")
	cmd.Flags().StringVar(&host, "host", "", "Host ID or name (optional when FIBE_HOST_ID is set or exactly one launchable Host exists)")
	cmd.Flags().StringArrayVar(&serviceFlags, "service", nil, "Set service override as SERVICE.FIELD=VALUE (repeatable)")
	return cmd
}

func pgUpdateCmd() *cobra.Command {
	var name string
	var spec, host string

	cmd := &cobra.Command{
		Use:   "update <id-or-name>",
		Short: "Update Playground settings",
		Long: `Update an existing Playground's configuration.

OPTIONAL FLAGS:
  --name   New Playground name
  --spec   Switch to a different Spec by ID or name
  --host   Move to a different Host by ID or name

For complex updates (services, build_overrides_yaml), use --from-file:
  fibe playgrounds update 42 -f update.json

EXAMPLES:
  fibe playgrounds update 42 --name new-name
  fibe pg update 42 --stops-at 2027-01-15T18:00:00Z
  fibe pg update 42 --host 7
  fibe pg update 42 --spec 12 --host 7` + generateSchemaDoc(&fibe.PlaygroundUpdateParams{}),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.PlaygroundUpdateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if err := readStopDeadline(cmd, &params.StopsAt); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("spec") {
				params.SpecIdentifier = spec
			}
			if cmd.Flags().Changed("host") {
				params.HostIdentifier = host
			}
			pg, err := c.Playgrounds.UpdateByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			fmt.Printf("Updated playground %d (%s)\n", pg.ID, pg.Name)
			return nil
		},
	}

	stopDeadlineFlag(cmd)
	cmd.Flags().StringVar(&name, "name", "", "New Playground name")
	cmd.Flags().StringVar(&spec, "spec", "", "Switch to a different Spec by ID or name")
	cmd.Flags().StringVar(&host, "host", "", "Move to a different Host by ID or name")
	return cmd
}

func pgDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id-or-name>",
		Short: "Delete a Playground",
		Long: `Delete a Playground and tear down all its services.

This operation runs asynchronously: the Playground is marked for deletion and
its containers are stopped and removed.

WARNING: This action is irreversible. All data in non-persistent volumes will be lost.

EXAMPLES:
  fibe playgrounds delete 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if err := c.Playgrounds.DeleteByIdentifier(ctx(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Playground %s deletion initiated\n", args[0])
			return nil
		},
	}
}

func pgRolloutCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "rollout <id-or-name>",
		Short: "Recreate Playground with latest configuration",
		Long: `Trigger a rollout to recreate the Playground with the latest Spec configuration.

Tears down existing containers and rebuilds them from current settings.
Use this after updating the Spec or source commits.

EXAMPLES:
  fibe playgrounds rollout 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := &fibe.PlaygroundActionParams{ActionType: fibe.PlaygroundActionRollout}
			if cmd.Flags().Changed("force") {
				params.Force = &force
			}
			pg, err := runPlaygroundActionWithProgress(cmd, args[0], "rolling out playground "+args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			fmt.Printf("Rollout initiated for playground %d: status: %s\n", pg.ID, pg.Status)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Bypass server state guards when permitted")
	return cmd
}

func pgRerunCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "rerun <id-or-name>",
		Short: "Create a new Playground from an existing one",
		Long: `Create a new Playground from an existing source Playground. The new
Playground copies the source's Spec, Host, and service settings, and gets a
generated name unless --name is given. The source is left unchanged.

ENV pack attachments (Enterprise) follow the source Playground's attachments
unless overridden with --from-file (JSON or YAML):
  env_pack_attachments omitted or null  keep the source's ordered attachments
  env_pack_attachments: []              attach no ENV packs to the new Playground
  env_pack_attachments: [...]           attach exactly these ENV packs, in order

Attachments are applied on this explicit operation only; changing a pack or
list later does not affect an already-created Playground until you rerun,
roll out, or apply it again.

Use 'fibe tasks rerun' for job-mode Tasks.

OPTIONAL FLAGS:
  --name        Name for the new Playground
  --from-file   JSON/YAML body: {"name": "...", "env_pack_attachments": [...]}

EXAMPLES:
  fibe playgrounds rerun 42
  fibe pg rerun my-app --name my-app-copy
  fibe pg rerun 42 --from-file attachments.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			p := &fibe.PlaygroundRerunParams{}
			if err := applyFromFile(p); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				p.Name = &name
			}
			source, err := c.Playgrounds.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return fmt.Errorf("fibe: fetch source playground for rerun: %w", err)
			}
			pg, err := c.Playgrounds.Rerun(ctx(), source.ID, p)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			fmt.Printf("Re-ran playground %d (%s) from source %s: status: %s\n", pg.ID, pg.Name, args[0], pg.Status)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Name for the new Playground (auto-generated if omitted)")
	return cmd
}

func pgHardRestartCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "hard-restart <id-or-name>",
		Short: "Hard restart all Playground services",
		Long: `Perform a hard restart of all services in the Playground.

Unlike rollout, this does not rebuild containers: it stops and restarts them.
Use this when services are unresponsive but the configuration has not changed.

EXAMPLES:
  fibe playgrounds hard-restart 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := &fibe.PlaygroundActionParams{ActionType: fibe.PlaygroundActionHardRestart}
			if cmd.Flags().Changed("force") {
				params.Force = &force
			}
			pg, err := runPlaygroundActionWithProgress(cmd, args[0], "hard restarting playground "+args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			fmt.Printf("Hard restart initiated for playground %d: status: %s\n", pg.ID, pg.Status)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Bypass server state guards when permitted")
	return cmd
}

func pgCancelCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "cancel <id-or-name> <operation-id>",
		Short: "Cancel a deployment using the operation ID from pg status",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := newClient().Playgrounds.CancelDeployment(ctx(), args[0], args[1])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
			} else {
				fmt.Printf("Deployment %s %s\n", result.OperationID, result.State)
			}
			return nil
		},
	}
}

func pgStopCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "stop <id-or-name>",
		Short: "Stop Playground containers",
		Long: `Stop a running Playground while preserving its record and persistent volumes.

Queues the standard Playground stop path and transitions through stopping to
stopped once container teardown completes.

EXAMPLES:
  fibe playgrounds stop 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := &fibe.PlaygroundActionParams{ActionType: fibe.PlaygroundActionStop}
			if cmd.Flags().Changed("force") {
				params.Force = &force
			}
			pg, err := runPlaygroundActionWithProgress(cmd, args[0], "stopping playground "+args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			fmt.Printf("Stop initiated for playground %d: status: %s\n", pg.ID, pg.Status)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Bypass server state guards when permitted")
	return cmd
}

func pgStartCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "start <id-or-name>",
		Short: "Start a stopped Playground",
		Long: `Start a stopped Playground using its current Spec and service settings.

Queues the standard deployment path and preserves persistent volumes unless the
Spec is configured otherwise.

EXAMPLES:
  fibe playgrounds start 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := &fibe.PlaygroundActionParams{ActionType: fibe.PlaygroundActionStart}
			if cmd.Flags().Changed("force") {
				params.Force = &force
			}
			pg, err := runPlaygroundActionWithProgress(cmd, args[0], "starting playground "+args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(pg)
				return nil
			}
			fmt.Printf("Start initiated for playground %d: status: %s\n", pg.ID, pg.Status)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Bypass server state guards when permitted")
	return cmd
}

func pgMaintenanceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "maintenance",
		Short: "Manage Playground maintenance routing",
		Long: `Manage Playground maintenance routing.

Maintenance mode does not start, stop, retry, or redeploy the Playground.
It keeps the Playground status unchanged while exposed service URLs route to
a static HTTP 503 maintenance page ("This playground is not ready yet.").

EXAMPLES:
  fibe playgrounds maintenance enable 42
  fibe playgrounds maintenance disable 42`,
	}
	cmd.AddCommand(pgMaintenanceEnableCmd(), pgMaintenanceDisableCmd())
	return cmd
}

func pgMaintenanceEnableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "enable <id-or-name>",
		Short: "Enable Playground maintenance routing",
		Long: `Route exposed service URLs for a Playground to a static HTTP 503 maintenance page.

EXAMPLES:
  fibe playgrounds maintenance enable 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pg, err := runPlaygroundActionWithProgress(cmd, args[0], "enabling maintenance for playground "+args[0], &fibe.PlaygroundActionParams{ActionType: fibe.PlaygroundActionEnableMaintenance})
			if err != nil {
				return err
			}
			fmt.Printf("Maintenance enabled for playground %d: status: %s\n", pg.ID, pg.Status)
			return nil
		},
	}
}

func pgMaintenanceDisableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "disable <id-or-name>",
		Short: "Disable Playground maintenance routing",
		Long: `Restore normal traffic routing for a Playground's exposed service URLs.

EXAMPLES:
  fibe playgrounds maintenance disable 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pg, err := runPlaygroundActionWithProgress(cmd, args[0], "disabling maintenance for playground "+args[0], &fibe.PlaygroundActionParams{ActionType: fibe.PlaygroundActionDisableMaintenance})
			if err != nil {
				return err
			}
			fmt.Printf("Maintenance disabled for playground %d: status: %s\n", pg.ID, pg.Status)
			return nil
		},
	}
}

func runPlaygroundActionWithProgress(cmd *cobra.Command, identifier string, action string, params *fibe.PlaygroundActionParams) (*fibe.PlaygroundStatus, error) {
	progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
	progress.Start(action + "...")
	defer progress.Stop()
	c := newClient(fibe.WithProgress(progress.Progress(action)))
	return c.Playgrounds.ActionByIdentifier(ctx(), identifier, params)
}

func pgExtendCmd() *cobra.Command {
	var hours int

	cmd := &cobra.Command{
		Use:   "extend <id-or-name>",
		Short: "Extend Playground expiration time",
		Long: `Extend the expiration time of a Playground.

Playgrounds expire after a configured duration unless extended or set to never expire.

OPTIONAL FLAGS:
  --hours   Number of hours to extend (defaults to the installation setting)

EXAMPLES:
  fibe playgrounds extend 42
  fibe pg extend 42 --hours 24`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			var h *int
			if hours > 0 {
				h = &hours
			}
			result, err := c.Playgrounds.ExtendExpirationByIdentifier(ctx(), args[0], h)
			if err != nil {
				return err
			}
			if result.StopsAt != nil {
				fmt.Printf("Playground %d stops at %s\n", result.ID, fmtTime(result.StopsAt))
				return nil
			}
			fmt.Printf("Playground %d extended: expires: %s\n", result.ID, fmtTimeVal(result.ExpiresAt))
			return nil
		},
	}

	cmd.Flags().IntVar(&hours, "hours", 0, "Hours to extend")
	return cmd
}

func pgStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status <id-or-name>",
		Short: "Check Playground status",
		Long: `Get the current runtime status of a Playground.

Table output prints lifecycle status, maintenance state, state reasons, and
service build status. Use --output json or yaml for the full payload, including
service details and job results when available.

EXAMPLES:
  fibe playgrounds status 42
  fibe pg status 42 -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			status, err := c.Playgrounds.RuntimeStatusByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(status)
				return nil
			}
			fmt.Printf("Playground %d: %s (maintenance: %s)\n", status.ID, status.Status, fmtMaintenance(status.MaintenanceEnabled))
			if reason := strings.TrimSpace(statusReasonText(&status.PlaygroundStatus)); reason != "" {
				fmt.Printf("Reason: %s\n", reason)
			}
			printDeploymentProgress(status.RuntimeOperation)
			for _, build := range status.BuildStatuses {
				fmt.Printf("Commit %s: %s\n", build.ServiceName, fmtPlaygroundBuildStatus(build))
			}
			return nil
		},
	}
}

func statusReasonText(status *fibe.PlaygroundStatus) string {
	if status == nil {
		return ""
	}
	if len(status.StateReasons) > 0 {
		return strings.Join(status.StateReasons, "; ")
	}
	if status.StateReason != nil {
		return *status.StateReason
	}
	return ""
}

func fmtPlaygroundBuildStatus(build fibe.PlaygroundBuildStatus) string {
	parts := []string{}
	if build.Branch != "" {
		parts = append(parts, build.Branch)
	}
	if build.Active != nil {
		parts = append(parts, fmt.Sprintf("active %s@%s", build.Active.Status, displayBuildSHA(build.Active)))
	}
	if build.Running != nil {
		parts = append(parts, fmt.Sprintf("running %s@%s", build.Running.Status, displayBuildSHA(build.Running)))
	}
	if build.Latest != nil && !sameBuildSnapshot(build.Latest, build.Active) && !sameBuildSnapshot(build.Latest, build.Running) {
		parts = append(parts, fmt.Sprintf("latest %s@%s", build.Latest.Status, displayBuildSHA(build.Latest)))
	}
	if len(parts) == 0 {
		return "no build record"
	}
	return strings.Join(parts, " | ")
}

func sameBuildSnapshot(a, b *fibe.PlaygroundBuildRecordSnapshot) bool {
	return a != nil && b != nil && a.ID == b.ID
}

func displayBuildSHA(build *fibe.PlaygroundBuildRecordSnapshot) string {
	if build == nil {
		return ""
	}
	if build.ShortCommitSHA != "" {
		return build.ShortCommitSHA
	}
	if len(build.CommitSHA) > 7 {
		return build.CommitSHA[:7]
	}
	return build.CommitSHA
}

func pgComposeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "compose <id-or-name>",
		Short: "Get Playground Docker Compose configuration",
		Long: `Retrieve the generated Docker Compose YAML for a Playground.

Returns the Compose YAML and Compose project name.

EXAMPLES:
  fibe playgrounds compose 42
  fibe pg compose 42 --output json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			compose, err := c.Playgrounds.ComposeByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(compose)
				return nil
			}
			fmt.Printf("Project: %s\n\n%s", compose.ComposeProject, compose.ComposeYAML)
			return nil
		},
	}
}

func pgLogsCmd() *cobra.Command {
	var service string
	var tail int
	var all, timestamps bool
	var follow bool
	var maxLines int
	var duration time.Duration

	cmd := &cobra.Command{
		Use:   "logs <id-or-name>",
		Short: "Get logs from a Playground",
		Long: `Retrieve or stream logs from a Playground.

Returns recent log lines across all services by default; pass --service to focus
on one container. Omitting --tail uses the server snapshot default; pass --all
or --tail 0 to return all cached job logs when available.

OPTIONAL FLAGS:
  --service     Optional service name to filter logs
  --tail        Number of lines to return (0 returns all cached job logs)
  --all         Return all cached job logs when available (snapshot mode only)
  --follow      Stream logs continuously
  --max-lines   Follow mode: stop after N log lines (0 = unbounded)
  --duration    Follow mode: stop after this duration, e.g. 10m (0 = until cancelled)

EXAMPLES:
  fibe playgrounds logs 42
  fibe pg logs 42 --service web --tail 100
  fibe pg logs 42 --service results --all
  fibe pg logs 42 --follow
  fibe pg logs 42 --service web --follow --duration 10m`,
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
				return runLogMonitor(cmd, "playground", args[0], service, tail, maxLines, duration)
			}
			progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
			progress.Start("fetching logs for playground " + args[0] + "...")
			defer progress.Stop()
			c := newClient(fibe.WithProgress(progress.Progress("fetching logs for playground " + args[0])))
			var t *int
			if all || cmd.Flags().Changed("tail") {
				t = &tail
			}
			logs, err := c.Playgrounds.LogsByIdentifier(ctx(), args[0], service, t)
			progress.Stop()
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(logs)
				return nil
			}
			printPlaygroundLogs(logs, timestamps)
			return nil
		},
	}

	cmd.Flags().StringVar(&service, "service", "", "Optional service name")
	cmd.Flags().IntVar(&tail, "tail", 0, "Number of log lines (0 returns all cached job logs; omitted uses server default)")
	cmd.Flags().BoolVar(&timestamps, "timestamps", false, "Show container timestamps with log lines")
	cmd.Flags().BoolVar(&all, "all", false, "Return all cached job logs when available")
	cmd.Flags().BoolVar(&follow, "follow", false, "Stream logs continuously")
	cmd.Flags().IntVar(&maxLines, "max-lines", 0, "Follow mode: stop after N log lines (0 = unbounded)")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Follow mode: stop after this duration, e.g. 10m (0 = until cancelled)")
	return cmd
}

func pgEnvCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "env <id-or-name>",
		Short: "Get Playground environment metadata",
		Long: `Get the merged environment variables and metadata for a Playground.

Returns the final merged environment, per-source metadata showing where
each variable comes from, and system-reserved keys.

EXAMPLES:
  fibe playgrounds env 42`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			env, err := c.Playgrounds.EnvMetadataByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			outputJSON(env)
			return nil
		},
	}
}

func pgDebugCmd() *cobra.Command {
	var includeBuildLogs, refresh bool
	cmd := &cobra.Command{
		Use:   "debug <id-or-name>",
		Short: "Get Playground debug diagnostics",
		Long: `Get read-only debug diagnostics for a Playground.

Default table output prints a human-readable summary (Playground status,
startup state, missing artifacts, and Compose-up log tail when present, falling
back to JSON otherwise). Use --output json or yaml for the full diagnostic
payload.

OPTIONAL FLAGS:
  --refresh      Inspect current containers and recent health probes on the Host
  --build-logs   Include retained build logs in debug output

EXAMPLES:
  fibe playgrounds debug 42
  fibe pg debug 42 --build-logs -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
			progress.Start("loading debug info for playground " + args[0] + "...")
			defer progress.Stop()
			c := newClient(fibe.WithProgress(progress.Progress("loading debug info for playground " + args[0])))
			params := &fibe.PlaygroundBuildLogDebugParams{IncludeBuildLogs: &includeBuildLogs}
			if refresh {
				params.Refresh = &refresh
			}
			debug, err := c.Playgrounds.DebugWithBuildLogsByIdentifier(ctx(), args[0], params)
			progress.Stop()
			if err != nil {
				return err
			}
			if effectiveOutput() == "table" {
				printPlaygroundDebugSummary(debug)
				return nil
			}
			outputJSON(debug)
			return nil
		},
	}
	cmd.Flags().BoolVar(&refresh, "refresh", false, "Request a fresh observation from the Host")
	cmd.Flags().BoolVar(&includeBuildLogs, "build-logs", false, "Include retained build logs in debug output")
	return cmd
}

func printPlaygroundLogs(logs *fibe.PlaygroundLogs, timestamps bool) {
	if logs.Source == "compose_up" || logs.Source == "none" {
		fmt.Printf("Source: %s\n", logs.Source)
		if logs.Source == "none" {
			switch logs.EmptyReason {
			case "container_absent":
				fmt.Println("No matching container was present at inspection.")
			case "no_output_in_range":
				fmt.Println("The container had no output in the requested range.")
			default:
				fmt.Println("No log entries matched. Check pg debug --refresh for container state.")
			}
		}
		if logs.Startup != nil {
			fmt.Printf("Startup: %s", logs.Startup.State)
			if logs.Startup.ExitCode != nil {
				fmt.Printf(" exit=%d", *logs.Startup.ExitCode)
			}
			if !logs.Startup.Available {
				fmt.Print(" unavailable")
			}
			fmt.Println()
			if len(logs.Startup.MissingArtifacts) > 0 {
				fmt.Printf("Missing artifacts: %s\n", strings.Join(logs.Startup.MissingArtifacts, ", "))
			}
			if logs.Startup.Error != "" {
				fmt.Printf("Error: %s\n", logs.Startup.Error)
			}
		}
		if len(logs.Lines) > 0 {
			fmt.Println()
		}
	}
	if (timestamps || logs.Service == "") && len(logs.Entries) > 0 {
		for _, entry := range logs.Entries {
			if timestamps && entry.Timestamp != "" {
				fmt.Printf("%s ", entry.Timestamp)
			}
			if logs.Service != "" || entry.Service == "" {
				fmt.Println(entry.Line)
				continue
			}
			fmt.Printf("[%s] %s\n", entry.Service, entry.Line)
		}
		return
	}
	for _, line := range logs.Lines {
		fmt.Println(line)
	}
}

func printDeploymentProgress(op map[string]any) {
	if op != nil {
		for _, key := range []string{"id", "state", "phase", "phase_started_at", "observation_missing", "generation", "elapsed_seconds", "deadline", "inspected_at", "blocked_by", "observed_generation", "observed_at", "observation_age_seconds", "last_confirmed_step", "last_confirmed_at", "last_error", "next_action", "cancellation"} {
			if v := op[key]; v != nil {
				fmt.Printf("%s: %v\n", strings.ReplaceAll(key, "_", " "), v)
			}
		}
	}
}

func printPlaygroundDebugSummary(debug map[string]any) {
	if op, ok := debug["runtime_operation"].(map[string]any); ok {
		printDeploymentProgress(op)
	}
	if evidence, ok := debug["failure_evidence"].(map[string]any); ok {
		fmt.Printf("Latest failed deployment %v, generation %v\n", evidence["operation_id"], evidence["generation"])
		outputJSON(evidence["services"])
	}
	if playground, ok := debug["playground"].(map[string]any); ok {
		fmt.Printf("Playground: %v", playground["id"])
		if name, ok := playground["name"].(string); ok && name != "" {
			fmt.Printf(" %s", name)
		}
		if status, ok := playground["status"].(string); ok && status != "" {
			fmt.Printf(" status=%s", status)
		}
		fmt.Println()
	}
	if startup, ok := debug["startup"].(map[string]any); ok {
		if cached, ok := debug["cached"].(bool); ok && cached {
			fmt.Println("Cached observation. Use --refresh for current Host diagnostics.")
		}
		if records, ok := debug["build_records"].([]any); ok {
			for _, raw := range records {
				record, _ := raw.(map[string]any)
				if log := record["build_log"]; log != nil {
					fmt.Printf("Build log for %v\n", record["service_name"])
					outputJSON(log)
				}
			}
		}
		objects, _ := debug["objects"].([]any)
		for _, raw := range objects {
			object, _ := raw.(map[string]any)
			probes, _ := object["probes"].([]any)
			if len(probes) > 0 {
				fmt.Printf("Health probes for %v (%v)\n", object["service"], object["health"])
				outputJSON(probes)
			}
		}
		fmt.Printf("Startup: %v", startup["state"])
		if exitCode, ok := startup["exit_code"]; ok && exitCode != nil {
			fmt.Printf(" exit=%v", exitCode)
		}
		if available, ok := startup["available"].(bool); ok && !available {
			fmt.Print(" unavailable")
		}
		fmt.Println()
		if missing, ok := stringSliceFromAny(startup["missing_artifacts"]); ok && len(missing) > 0 {
			fmt.Printf("Missing artifacts: %s\n", strings.Join(missing, ", "))
		}
		if logTail, ok := stringSliceFromAny(startup["log_tail"]); ok && len(logTail) > 0 {
			fmt.Println("Compose-up log tail:")
			for _, line := range logTail {
				fmt.Println(line)
			}
		}
		return
	}
	outputJSON(debug)
}

func stringSliceFromAny(value any) ([]string, bool) {
	items, ok := value.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			out = append(out, text)
		}
	}
	return out, true
}

func fmtMaintenance(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}
