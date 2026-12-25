package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func agentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "agents",
		Aliases: []string{"ag", "agent"},
		Short:   "Manage AI Agents",
		Long: `Manage Fibe Agents: AI-powered assistants that run on your Hosts and work with your Playgrounds.

Agents authenticate with their AI provider, support mounted files, scheduled
pokes, conversations, messages, activity logs, chat attachments, and (on
Enterprise) Library Artefacts and personal defaults.

PROVIDERS:
  gemini, antigravity, claude-code, openai-codex, opencode
  (cursor is temporarily disabled for creating new Agents; existing Cursor Agents remain accessible)

SUBCOMMANDS:
  list                                        List all Agents
  get <id-or-name>                            Show Agent details
  create                                      Create a new Agent
  update <id-or-name>                         Update Agent settings
  delete <id-or-name>                         Delete an Agent
  duplicate <id-or-name>                      Clone an Agent
  start-chat <id-or-name>                     Start an interactive chat session on a Host
  restart-chat <id-or-name>                   Restart the current chat container
  runtime-status <id-or-name>                 Show Agent chat live status
  watch                                       Watch Agent resource events
  live-state <id-or-name>                     Show Agent conversation live state
  create-conversation <id-or-name>            Create or upsert an Agent conversation
  delete-conversation <id-or-name>            Delete an Agent conversation
  interrupt <id-or-name>                      Interrupt a running Agent turn
  purge-chat <id-or-name>                     Tear down Agent chat container and volumes
  chat <id-or-name> [message]                 Queue a chat message for an Agent
  upload-attachment <id-or-name>              Upload a chat attachment
  download-attachment <id-or-name> <filename> Download a chat attachment
  authenticate <id-or-name>                   Authenticate Agent with its AI provider
  add-mounted-file <id-or-name>               Attach a mounted file or Artefact snapshot
  update-mounted-file <id-or-name>            Update mounted file metadata
  remove-mounted-file <id-or-name>            Remove a mounted file
  pokes                                       Manage scheduled Agent pokes
  messages <id-or-name>                       Get Agent messages
  set-messages <id-or-name>                   Replace Agent messages content
  activity <id-or-name>                       Get Agent activity log
  set-activity <id-or-name>                   Replace Agent activity content
  gitea-token <id-or-name>                    Get Agent's Gitea access token
  defaults                                    Manage personal Agent defaults (Enterprise)`,
	}

	cmd.AddCommand(
		agListCmd(),
		agGetCmd(),
		agCreateCmd(),
		agUpdateCmd(),
		agDeleteCmd(),
		agDuplicateCmd(),
		agStartChatCmd(),
		agRestartChatCmd(),
		agRuntimeStatusCmd(),
		agWatchCmd(),
		agLiveStateCmd(),
		agCreateConversationCmd(),
		agDeleteConversationCmd(),
		agInterruptCmd(),
		agPurgeChatCmd(),
		agSendMessageCmd(),
		agUploadAttachmentCmd(),
		agDownloadAttachmentCmd(),
		agAuthCmd(),
		agAddMountedFileCmd(),
		agUpdateMountedFileCmd(),
		agRemoveMountedFileCmd(),
		agPokesCmd(),
		agMessagesCmd(),
		agSetMessagesCmd(),
		agActivityCmd(),
		agSetActivityCmd(),
		agGiteaTokenCmd(),
		agentDefaultsCmd(),
	)
	return cmd
}

func agListCmd() *cobra.Command {
	var query, provider, status, name, sort, createdAfter, createdBefore string
	var includeRuntimeStatus bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all Agents",
		Long: `List all Agents accessible to the authenticated account.

FILTERS:
  -q, --query           Search across name and description (substring match)
  --provider            Filter by provider: gemini, antigravity, claude-code, openai-codex, opencode, cursor
  --status              Filter by exact status: pending, authenticated, error
  --name                Filter by name (substring match)

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601)
  --created-before      Show items created on or before this date (ISO 8601)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at, name
                        Direction: asc, desc
                        Default: created_at_desc

OUTPUT:
  Columns: ID, NAME, PROVIDER, STATUS, AUTH
  Add --include-runtime-status to include runtime reachability and queue columns.
  Use --output json for full details.

EXAMPLES:
  fibe agents list
  fibe ag list -q "my-agent" --status authenticated
  fibe ag list --provider gemini --sort name_asc
  fibe ag list --created-after 2026-01-01 -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.AgentListParams{}
			if query != "" {
				params.Q = query
			}
			if provider != "" {
				params.Provider = provider
			}
			if status != "" {
				params.Status = status
			}
			if name != "" {
				params.Name = name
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
			if includeRuntimeStatus {
				params.IncludeRuntimeStatus = &includeRuntimeStatus
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			agents, err := c.Agents.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(agents)
				return nil
			}
			headers := []string{"ID", "NAME", "PROVIDER", "STATUS", "AUTH"}
			if includeRuntimeStatus {
				headers = append(headers, "RUNTIME", "REACHABLE", "BUSY", "QUEUE")
			}
			rows := make([][]string, len(agents.Data))
			for i, a := range agents.Data {
				row := []string{
					fmtInt64(a.ID), a.Name, a.Provider, a.Status, fmtBool(a.Authenticated),
				}
				if includeRuntimeStatus {
					row = append(row, agentRuntimeStatusColumns(a.RuntimeStatus)...)
				}
				rows[i] = row
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across name and description")
	cmd.Flags().StringVar(&provider, "provider", "", "Filter by provider (gemini, antigravity, claude-code, openai-codex, opencode, cursor)")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (pending, authenticated, error)")
	cmd.Flags().StringVar(&name, "name", "", "Filter by name (substring)")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc, name_asc)")
	cmd.Flags().BoolVar(&includeRuntimeStatus, "include-runtime-status", false, "Include runtime status for listed Agents (opt-in; may probe running runtimes)")
	return cmd
}

func agGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id-or-name>",
		Short: "Show Agent details",
		Long: `Get detailed information about a specific Agent.

EXAMPLES:
  fibe agents get builder
  fibe ag get my-agent --output json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			agent, err := c.Agents.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(agent)
				return nil
			}
			fmt.Printf("ID:            %d\n", agent.ID)
			fmt.Printf("Name:          %s\n", agent.Name)
			fmt.Printf("Provider:      %s (%s)\n", agent.Provider, agent.ProviderLabel)
			fmt.Printf("Status:        %s\n", agent.Status)
			fmt.Printf("Authenticated: %s\n", fmtBool(agent.Authenticated))
			if agent.VPN != nil {
				fmt.Printf("Private network: %s\n", agent.VPN.Provider)
			}
			fmt.Printf("Sync:          %s\n", fmtBool(agent.SyncEnabled))
			fmt.Printf("Syscheck:      %s\n", fmtBool(agent.SyscheckEnabled))
			fmt.Printf("Created:       %s\n", fmtTime(agent.CreatedAt))
			return nil
		},
	}
}
func agentRuntimeStatusColumns(status *fibe.AgentRuntimeStatus) []string {
	if status == nil {
		return []string{"", "", "", ""}
	}
	return []string{
		status.Status,
		fmtBool(status.RuntimeReachable),
		fmtBool(status.IsProcessing),
		strconv.Itoa(status.QueueCount),
	}
}

func agCreateCmd() *cobra.Command {
	var vpn vpnFlags
	var name, provider, modelOptions, memoryLimit, cpuLimit string
	var prompt, systemPromptMode, mainMD, mainMDMode, mcpJSON, postInitScript, customEnv, cliVersion, providerArgs string
	var skillToggleFlags []string
	var mountFiles, mountArtefacts []string
	var playgroundAuditLogsID string
	var syncEnabled, syscheckEnabled, providerAPIKeyMode, buildInPublic bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new Agent",
		Long: `Create a new AI Agent.

REQUIRED FLAGS:
  --name                      Agent name

OPTIONAL FLAGS:
  --provider                  Provider type (defaults to gemini)
  --sync                      Enable sync
  --syscheck                  Enable system checks
  --provider-api-key-mode     Use provider API key authentication instead of subscription/OAuth mode
  --model-options             Pin provider model option for this Agent
  --memory-limit              Memory limit, for example 4G
  --cpu-limit                 CPU limit, for example 1.5
  --prompt                    Agent-specific system prompt override
  --system-prompt-mode        System prompt mode: default, append, or override
  --main-md                   Agent-specific main.md override
  --main-md-mode              main.md mode: default, append, or override
  --mcp-json                  MCP configuration JSON for the runtime
  --post-init-script          Shell script run after Agent initialization
  --custom-env                KEY=VALUE lines injected into the Agent runtime
  --cli-version               Fibe CLI version pin for this Agent
  --provider-args             Provider CLI flags, for example "--bare --max-tokens 4096"
  --skill-toggle              Skill toggle as filename=true|false (repeatable)
  --build-in-public           Show the Agent on the public profile when enabled (Enterprise)
  --playground-audit-logs-id  Playground ID or name for public timeline Audit Logs (Enterprise)
  --mount-file                Local file mount as ./path:%{agent_data}/target.ext (repeatable)
  --mount-artefact            Library Artefact snapshot mount as id-or-name:%{workspace}/docs/file.md (Enterprise; repeatable)

EXAMPLES:
  fibe agents create --name my-agent --provider claude-code
  fibe ag create --name builder --provider opencode --provider-api-key-mode --model-options openai/gpt-4.1` + generateSchemaDoc(&fibe.AgentCreateParams{}),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.AgentCreateParams{Provider: provider}
			if err := vpn.readAgentInput(params); err != nil {
				return err
			}

			if cmd.Flags().Changed("name") {
				params.Name = name
			}
			if cmd.Flags().Changed("provider") {
				params.Provider = provider
			}
			if cmd.Flags().Changed("sync") {
				params.SyncEnabled = &syncEnabled
			}
			if cmd.Flags().Changed("syscheck") {
				params.SyscheckEnabled = &syscheckEnabled
			}
			if cmd.Flags().Changed("build-in-public") {
				params.BuildInPublic = &buildInPublic
			}
			if cmd.Flags().Changed("playground-audit-logs-id") {
				params.BuildInPublicPlaygroundIdentifier = playgroundAuditLogsID
			}
			if cmd.Flags().Changed("provider-api-key-mode") {
				params.ProviderAPIKeyMode = &providerAPIKeyMode
			}
			if cmd.Flags().Changed("model-options") {
				params.ModelOptions = &modelOptions
			}
			if cmd.Flags().Changed("memory-limit") {
				params.MemoryLimit = &memoryLimit
			}
			if cmd.Flags().Changed("cpu-limit") {
				params.CpuLimit = &cpuLimit
			}
			if cmd.Flags().Changed("prompt") {
				params.Prompt = &prompt
			}
			if cmd.Flags().Changed("system-prompt-mode") {
				params.SystemPromptMode = &systemPromptMode
			}
			if cmd.Flags().Changed("main-md") {
				params.MainMD = &mainMD
			}
			if cmd.Flags().Changed("main-md-mode") {
				params.MainMDMode = &mainMDMode
			}
			if cmd.Flags().Changed("mcp-json") {
				params.MCPJSON = &mcpJSON
			}
			if cmd.Flags().Changed("post-init-script") {
				params.PostInitScript = &postInitScript
			}
			if cmd.Flags().Changed("custom-env") {
				params.CustomEnv = &customEnv
			}
			if cmd.Flags().Changed("cli-version") {
				params.CLIVersion = &cliVersion
			}
			if cmd.Flags().Changed("provider-args") {
				params.ProviderArgsCLI = &providerArgs
			}
			toggles, err := parseSkillToggleFlags(skillToggleFlags)
			if err != nil {
				return err
			}
			if len(toggles) > 0 {
				params.SkillToggles = toggles
			}
			mounts, err := parseAgentCreateMountFlags(mountFiles, mountArtefacts)
			if err != nil {
				return err
			}
			if len(mounts) > 0 {
				params.Mounts = mounts
			}

			if params.Name == "" {
				return fmt.Errorf("required field 'name' not set")
			}

			if err := vpn.apply(cmd, &params.VPN); err != nil {
				return err
			}
			agent, err := c.Agents.Create(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(agent)
				return nil
			}
			fmt.Printf("Created agent %d (%s)\n", agent.ID, agent.Name)
			return nil
		},
	}

	vpn.bind(cmd, false)
	cmd.Flags().StringVar(&name, "name", "", "Agent name (required)")
	cmd.Flags().StringVar(&provider, "provider", "gemini", "Provider: gemini, antigravity, claude-code, openai-codex, opencode (cursor disabled for creation)")
	cmd.Flags().BoolVar(&syncEnabled, "sync", false, "Enable sync")
	cmd.Flags().BoolVar(&syscheckEnabled, "syscheck", false, "Enable system checks")
	cmd.Flags().BoolVar(&buildInPublic, "build-in-public", false, "Show this Agent on the public profile (Enterprise)")
	cmd.Flags().StringVar(&playgroundAuditLogsID, "playground-audit-logs-id", "", "Playground ID or name for public timeline Audit Logs (Enterprise)")
	cmd.Flags().BoolVar(&providerAPIKeyMode, "provider-api-key-mode", false, "Use provider API key authentication mode")
	cmd.Flags().StringVar(&modelOptions, "model-options", "", "Provider model option")
	cmd.Flags().StringVar(&memoryLimit, "memory-limit", "", "Memory limit, for example 4G")
	cmd.Flags().StringVar(&cpuLimit, "cpu-limit", "", "CPU limit, for example 1.5")
	cmd.Flags().StringVar(&prompt, "prompt", "", "Agent-specific system prompt override")
	cmd.Flags().StringVar(&systemPromptMode, "system-prompt-mode", "", "System prompt mode: default, append, override")
	cmd.Flags().StringVar(&mainMD, "main-md", "", "Agent-specific main.md override")
	cmd.Flags().StringVar(&mainMDMode, "main-md-mode", "", "main.md mode: default, append, override")
	cmd.Flags().StringVar(&mcpJSON, "mcp-json", "", "MCP configuration JSON")
	cmd.Flags().StringVar(&postInitScript, "post-init-script", "", "Shell script run after Agent initialization")
	cmd.Flags().StringVar(&customEnv, "custom-env", "", "KEY=VALUE lines injected into the Agent runtime")
	cmd.Flags().StringVar(&cliVersion, "cli-version", "", "Fibe CLI version pin")
	cmd.Flags().StringVar(&providerArgs, "provider-args", "", "Provider CLI flags, for example \"--bare --max-tokens 4096\"")
	cmd.Flags().StringArrayVar(&skillToggleFlags, "skill-toggle", nil, "Skill toggle as filename=true|false (repeatable)")
	cmd.Flags().StringArrayVar(&mountFiles, "mount-file", nil, "Local file mount as ./path:%{agent_data}/target.ext (repeatable)")
	cmd.Flags().StringArrayVar(&mountArtefacts, "mount-artefact", nil, "Library Artefact snapshot mount as id-or-name:%{workspace}/docs/file.md (Enterprise; repeatable)")
	return cmd
}

func agUpdateCmd() *cobra.Command {
	var vpn vpnFlags
	var name, modelOptions, memoryLimit, cpuLimit string
	var prompt, systemPromptMode, mainMD, mainMDMode, mcpJSON, postInitScript, customEnv, cliVersion, providerArgs string
	var skillToggleFlags []string
	var syncEnabled, syscheckEnabled bool
	var buildInPublicPlaygroundID string

	cmd := &cobra.Command{
		Use:   "update <id-or-name>",
		Short: "Update Agent settings",
		Long: `Update an existing Agent's configuration.

OPTIONAL FLAGS:
  --name                       New Agent name
  --sync                       Enable or disable sync
  --syscheck                   Enable or disable system checks
  --model-options              Provider model option
  --memory-limit               Memory limit with unit, for example 4G
  --cpu-limit                  CPU limit, for example 1.5
  --prompt                     Agent-specific system prompt override
  --system-prompt-mode         System prompt mode: default, append, or override
  --main-md                    Agent-specific main.md override
  --main-md-mode               main.md mode: default, append, or override
  --mcp-json                   MCP configuration JSON for the runtime
  --post-init-script           Shell script run after Agent initialization
  --custom-env                 KEY=VALUE lines injected into the Agent runtime
  --cli-version                Fibe CLI version pin for this Agent
  --provider-args              Provider CLI flags, for example "--bare --max-tokens 4096"
  --skill-toggle               Skill toggle as filename=true|false (repeatable)
  --build-in-public-playground Playground ID or name for public builds (Enterprise)

EXAMPLES:
  fibe agents update builder --name new-name
  fibe ag update my-agent --sync=false --memory-limit 4G` + generateSchemaDoc(&fibe.AgentUpdateParams{}),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.AgentUpdateParams{}
			if err := vpn.readAgentInput(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("sync") {
				params.SyncEnabled = &syncEnabled
			}
			if cmd.Flags().Changed("syscheck") {
				params.SyscheckEnabled = &syscheckEnabled
			}
			if cmd.Flags().Changed("model-options") {
				params.ModelOptions = &modelOptions
			}
			if cmd.Flags().Changed("memory-limit") {
				params.MemoryLimit = &memoryLimit
			}
			if cmd.Flags().Changed("cpu-limit") {
				params.CpuLimit = &cpuLimit
			}
			if cmd.Flags().Changed("build-in-public-playground") {
				params.BuildInPublicPlaygroundIdentifier = buildInPublicPlaygroundID
			}
			if cmd.Flags().Changed("prompt") {
				params.Prompt = &prompt
			}
			if cmd.Flags().Changed("system-prompt-mode") {
				params.SystemPromptMode = &systemPromptMode
			}
			if cmd.Flags().Changed("main-md") {
				params.MainMD = &mainMD
			}
			if cmd.Flags().Changed("main-md-mode") {
				params.MainMDMode = &mainMDMode
			}
			if cmd.Flags().Changed("mcp-json") {
				params.MCPJSON = &mcpJSON
			}
			if cmd.Flags().Changed("post-init-script") {
				params.PostInitScript = &postInitScript
			}
			if cmd.Flags().Changed("custom-env") {
				params.CustomEnv = &customEnv
			}
			if cmd.Flags().Changed("cli-version") {
				params.CLIVersion = &cliVersion
			}
			if cmd.Flags().Changed("provider-args") {
				params.ProviderArgsCLI = &providerArgs
			}
			toggles, err := parseSkillToggleFlags(skillToggleFlags)
			if err != nil {
				return err
			}
			if len(toggles) > 0 {
				params.SkillToggles = toggles
			}
			if err := vpn.apply(cmd, &params.VPN); err != nil {
				return err
			}
			params.ClearVPN = params.ClearVPN || vpn.clear
			agent, err := c.Agents.UpdateByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(agent)
				return nil
			}
			fmt.Printf("Updated agent %d (%s)\n", agent.ID, agent.Name)
			return nil
		},
	}

	vpn.bind(cmd, true)
	cmd.Flags().StringVar(&name, "name", "", "New Agent name")
	cmd.Flags().BoolVar(&syncEnabled, "sync", false, "Enable or disable sync")
	cmd.Flags().BoolVar(&syscheckEnabled, "syscheck", false, "Enable or disable system checks")
	cmd.Flags().StringVar(&modelOptions, "model-options", "", "Provider model option")
	cmd.Flags().StringVar(&memoryLimit, "memory-limit", "", "Memory limit with unit, for example 4G")
	cmd.Flags().StringVar(&cpuLimit, "cpu-limit", "", "CPU limit, for example 1.5")
	cmd.Flags().StringVar(&prompt, "prompt", "", "Agent-specific system prompt override")
	cmd.Flags().StringVar(&systemPromptMode, "system-prompt-mode", "", "System prompt mode: default, append, override")
	cmd.Flags().StringVar(&mainMD, "main-md", "", "Agent-specific main.md override")
	cmd.Flags().StringVar(&mainMDMode, "main-md-mode", "", "main.md mode: default, append, override")
	cmd.Flags().StringVar(&mcpJSON, "mcp-json", "", "MCP configuration JSON")
	cmd.Flags().StringVar(&postInitScript, "post-init-script", "", "Shell script run after Agent initialization")
	cmd.Flags().StringVar(&customEnv, "custom-env", "", "KEY=VALUE lines injected into the Agent runtime")
	cmd.Flags().StringVar(&cliVersion, "cli-version", "", "Fibe CLI version pin")
	cmd.Flags().StringVar(&providerArgs, "provider-args", "", "Provider CLI flags, for example \"--bare --max-tokens 4096\"")
	cmd.Flags().StringArrayVar(&skillToggleFlags, "skill-toggle", nil, "Skill toggle as filename=true|false (repeatable)")
	cmd.Flags().StringVar(&buildInPublicPlaygroundID, "build-in-public-playground", "", "Playground ID or name for public builds (Enterprise)")
	return cmd
}

func parseSkillToggleFlags(flags []string) (map[string]bool, error) {
	toggles := map[string]bool{}
	for _, raw := range flags {
		name, value, ok := strings.Cut(raw, "=")
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		if !ok || name == "" || value == "" {
			return nil, fmt.Errorf("--skill-toggle must be filename=true|false")
		}
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return nil, fmt.Errorf("--skill-toggle %q has invalid boolean value: %w", raw, err)
		}
		toggles[name] = enabled
	}
	return toggles, nil
}

func parseAgentCreateMountFlags(fileSpecs, artefactSpecs []string) ([]fibe.AgentMountSpec, error) {
	mounts := make([]fibe.AgentMountSpec, 0, len(fileSpecs)+len(artefactSpecs))
	for _, spec := range fileSpecs {
		source, target, err := splitMountSpec(spec, "--mount-file")
		if err != nil {
			return nil, err
		}
		mounts = append(mounts, fibe.AgentMountSpec{
			SourceType:  "upload",
			Filename:    filepath.Base(source),
			ContentPath: source,
			MountPath:   target,
		})
	}
	for _, spec := range artefactSpecs {
		source, target, err := splitMountSpec(spec, "--mount-artefact")
		if err != nil {
			return nil, err
		}
		identifier := strings.TrimSpace(source)
		if identifier == "" {
			return nil, fmt.Errorf("--mount-artefact source must be an artefact ID or name")
		}
		mounts = append(mounts, fibe.AgentMountSpec{
			SourceType:         "artefact",
			ArtefactIdentifier: identifier,
			MountPath:          target,
		})
	}
	return mounts, nil
}

func splitMountSpec(spec, flag string) (string, string, error) {
	parts := strings.SplitN(spec, ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", "", fmt.Errorf("%s must be SOURCE:TARGET_PATH", flag)
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}

func agDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id-or-name>",
		Short: "Delete an Agent",
		Long: `Delete an Agent and its associated data (messages, conversations, and mounts).

WARNING: This action is irreversible.

EXAMPLES:
  fibe agents delete my-agent`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if err := c.Agents.DeleteByIdentifier(ctx(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Agent %s deleted\n", args[0])
			return nil
		},
	}
}

func agDuplicateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "duplicate <id-or-name>",
		Short: "Clone an existing Agent",
		Long: `Create a copy of an existing Agent with its configuration.

The new Agent gets a new ID with matching settings.

EXAMPLES:
  fibe agents duplicate my-agent`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			agent, err := c.Agents.DuplicateByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(agent)
				return nil
			}
			fmt.Printf("Duplicated agent %s -> new agent %d (%s)\n", args[0], agent.ID, agent.Name)
			return nil
		},
	}
}

func agStartChatCmd() *cobra.Command {
	var host string
	cmd := &cobra.Command{
		Use:   "start-chat <id-or-name>",
		Short: "Start an interactive chat session for an Agent",
		Long: `Start the Agent chat runtime on a target Host.

REQUIRED FLAGS:
  --host   Target Host ID or name

EXAMPLES:
  fibe agents start-chat builder --host my-host
  fibe ag start-chat my-agent --host prod-host`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if host == "" {
				return fmt.Errorf("required field 'host' not set")
			}
			session, err := newClient().Agents.StartChatByAgentIdentifier(ctx(), args[0], host)
			if err != nil {
				return err
			}
			outputJSON(session)
			return nil
		},
	}
	cmd.Flags().StringVar(&host, "host", "", "Target Host ID or name (required)")
	return cmd
}

func agRuntimeStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "runtime-status <id-or-name>",
		Short: "Show Agent chat live status",
		Long: `Show the latest chat status for an Agent and its authentication, processing, and queue state.

EXAMPLES:
  fibe agents runtime-status builder
  fibe ag runtime-status my-agent -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			status, err := newClient().Agents.RuntimeStatusByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(status)
				return nil
			}
			fmt.Printf("ID:                %d\n", status.ID)
			fmt.Printf("Status:            %s\n", status.Status)
			fmt.Printf("Chat URL:          %s\n", fmtStr(status.ChatURL))
			fmt.Printf("Runtime reachable: %s\n", fmtBool(status.RuntimeReachable))
			fmt.Printf("Authenticated:     %s\n", fmtBool(status.Authenticated))
			fmt.Printf("Processing:        %s\n", fmtBool(status.IsProcessing))
			fmt.Printf("Queue count:       %d\n", status.QueueCount)
			if v := status.VPN; v != nil {
				fmt.Printf("VPN:               %s %s %s %s\n", v.Provider, v.State, v.Address, v.DeviceID)
			}
			return nil
		},
	}
}

func agWatchCmd() *cobra.Command {
	var maxEvents int
	var duration time.Duration
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Watch Agent resource events",
		Long: `Watch Agent resource events through Fibe's live event stream.

Events are emitted as NDJSON and include the raw resource event payload.

OPTIONAL FLAGS:
  --max-events   Stop after this many events (0 = unbounded)
  --duration     Stop after this duration, e.g. 1m or 30s (0 = until cancelled)

EXAMPLES:
  fibe agents watch
  fibe ag watch --max-events 5 --duration 1m`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			watchCtx := ctx()
			cancel := func() {}
			if duration > 0 {
				watchCtx, cancel = context.WithTimeout(watchCtx, duration)
			}
			defer cancel()

			events, errs := newClient().Cable.SubscribeResource(watchCtx, "Agent")
			enc := json.NewEncoder(cmd.OutOrStdout())
			count := 0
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
					count++
					if maxEvents > 0 && count >= maxEvents {
						cancel()
					}
				case err, ok := <-errs:
					if !ok {
						errs = nil
						continue
					}
					if err != nil && watchCtx.Err() == nil {
						return err
					}
				case <-watchCtx.Done():
					return nil
				}
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&maxEvents, "max-events", 0, "Stop after this many events (0 = unbounded)")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Stop after this duration, e.g. 1m or 30s (0 = until cancelled)")
	return cmd
}

func agLiveStateCmd() *cobra.Command {
	var conversationID string
	cmd := &cobra.Command{
		Use:   "live-state <id-or-name>",
		Short: "Show Agent live state",
		Long: `Show the current live state for an Agent conversation.

Includes transient processing state and streamed text when available.

OPTIONAL FLAGS:
  --conversation-id   Specific conversation/thread ID

EXAMPLES:
  fibe agents live-state builder --conversation-id conv-123
  fibe ag live-state my-agent -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			state, err := newClient().Agents.LiveStateByIdentifier(ctx(), args[0], &fibe.AgentDataParams{ConversationID: conversationID})
			if err != nil {
				return err
			}
			outputJSON(state)
			return nil
		},
	}
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Specific conversation/thread ID")
	return cmd
}

func agCreateConversationCmd() *cobra.Command {
	var conversationID, title string
	cmd := &cobra.Command{
		Use:   "create-conversation <id-or-name>",
		Short: "Create or upsert an Agent conversation",
		Long: `Create or upsert a named conversation thread for an Agent.

REQUIRED FLAGS:
  --conversation-id   Conversation/thread ID

OPTIONAL FLAGS:
  --title             Human-readable title

EXAMPLES:
  fibe agents create-conversation builder --conversation-id conv-123 --title "Landing page"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(conversationID) == "" {
				return fmt.Errorf("required field 'conversation-id' not set")
			}
			result, err := newClient().Agents.CreateConversationByIdentifier(ctx(), args[0], &fibe.AgentConversationParams{
				ConversationID: conversationID,
				Title:          title,
			})
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Conversation/thread ID (required)")
	cmd.Flags().StringVar(&title, "title", "", "Human-readable title")
	return cmd
}

func agDeleteConversationCmd() *cobra.Command {
	var conversationID string
	cmd := &cobra.Command{
		Use:   "delete-conversation <id-or-name>",
		Short: "Delete an Agent conversation",
		Long: `Delete a conversation for an Agent.

REQUIRED FLAGS:
  --conversation-id   Conversation/thread ID

EXAMPLES:
  fibe agents delete-conversation builder --conversation-id conv-123`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(conversationID) == "" {
				return fmt.Errorf("required field 'conversation-id' not set")
			}
			if err := newClient().Agents.DeleteConversationByIdentifier(ctx(), args[0], conversationID); err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(map[string]any{"deleted": true, "conversation_id": conversationID})
				return nil
			}
			fmt.Printf("Conversation %s deleted for agent %s\n", conversationID, args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Conversation/thread ID (required)")
	return cmd
}

func agInterruptCmd() *cobra.Command {
	var conversationID string
	cmd := &cobra.Command{
		Use:   "interrupt <id-or-name>",
		Short: "Interrupt a running Agent turn",
		Long: `Interrupt the current running turn for an Agent.

OPTIONAL FLAGS:
  --conversation-id   Specific conversation/thread ID

EXAMPLES:
  fibe agents interrupt builder --conversation-id conv-123
  fibe ag interrupt my-agent`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := newClient().Agents.InterruptByIdentifier(ctx(), args[0], &fibe.AgentConversationParams{ConversationID: conversationID})
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Specific conversation/thread ID")
	return cmd
}

func agRestartChatCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restart-chat <id-or-name>",
		Short: "Restart an Agent chat",
		Long: `Restart the current Agent chat container in place.

Preserves chat volumes and queues the standard start/deploy path so the chat
uses the currently configured image when it comes back up.

EXAMPLES:
  fibe agents restart-chat builder
  fibe ag restart-chat my-agent -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			session, err := newClient().Agents.RestartChatByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(session)
				return nil
			}
			fmt.Printf("Restart queued for chat %d for agent %s (status: %s)\n", session.ID, args[0], session.Status)
			return nil
		},
	}
}

func agPurgeChatCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "purge-chat <id-or-name>",
		Short: "Queue teardown of an Agent chat container and volumes",
		Long: `Queue teardown of the latest Agent chat environment and its persistent volumes.

WARNING: This removes persistent volumes for the Agent chat.

EXAMPLES:
  fibe agents purge-chat builder
  fibe ag purge-chat my-agent -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			session, err := newClient().Agents.PurgeChatByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(session)
				return nil
			}
			status := session.RequestStatus
			if status == "" {
				status = session.Status
			}
			fmt.Printf("Purge queued for chat %d for agent %s (status: %s)\n", session.ID, args[0], status)
			return nil
		},
	}
}

func agSendMessageCmd() *cobra.Command {
	var text string
	var conversationID string
	var busyPolicy string
	var attachmentPaths []string
	var attachmentFilenames []string

	cmd := &cobra.Command{
		Use:     "chat <id-or-name> [message]",
		Aliases: []string{"send-message"},
		Short:   "Queue a chat message for an Agent",
		Long: `Send a text message to an Agent.

The Agent processes the message asynchronously and the API returns an HTTP 202
Accepted acknowledgement rather than waiting for the Agent's reply.

MESSAGE:
  Pass text as a positional argument, with --text, via --from-file (-f), or pass
  "-" to read from stdin.

OPTIONAL FLAGS:
  --text                  Message text to send
  --conversation-id       Specific conversation/thread ID
  --busy-policy           Behavior when the Agent is busy: reject, queue, or steer
  --attach                Local file path to upload before sending (repeatable)
  --attachment-filename   Already-uploaded filename to include (repeatable)

EXAMPLES:
  fibe agents chat builder "Fix the failing tests"
  fibe agents chat builder - < prompt.md
  fibe agents send-message builder --text "Run the integration tests"
  fibe ag chat my-agent --conversation-id conv-123 "Use this log" --attach ./log.txt
  echo '{"text": "Debug the build output"}' | fibe agents send-message my-agent -f -
  fibe agents chat my-agent -f instructions.json` + generateSchemaDoc(&fibe.AgentChatParams{}),
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.AgentChatParams{}
			positionalText := ""
			if len(args) > 1 {
				positionalText = strings.Join(args[1:], " ")
			}
			if positionalText != "" && cmd.Flags().Changed("text") {
				return fmt.Errorf("pass message either as positional text or --text, not both")
			}
			if positionalText == "-" && flagFromFile == "-" {
				return fmt.Errorf("cannot read both message text and --from-file from stdin")
			}
			if flagFromFile != "" || positionalText == "" {
				if err := applyFromFile(params); err != nil {
					return err
				}
			}
			if positionalText == "-" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("read message from stdin: %w", err)
				}
				params.Text = string(data)
			} else if positionalText != "" {
				params.Text = positionalText
			}
			if cmd.Flags().Changed("text") {
				params.Text = text
			}
			if cmd.Flags().Changed("conversation-id") {
				params.ConversationID = conversationID
			}
			if cmd.Flags().Changed("busy-policy") {
				params.BusyPolicy = busyPolicy
			}
			if len(attachmentFilenames) > 0 {
				params.AttachmentFilenames = append(params.AttachmentFilenames, attachmentFilenames...)
			}
			if params.Text == "" {
				return fmt.Errorf("required field 'text' not set")
			}
			for _, path := range attachmentPaths {
				upload, err := c.Agents.UploadByIdentifier(ctx(), args[0], &fibe.AgentUploadParams{
					FilePath:       path,
					ConversationID: params.ConversationID,
				})
				if err != nil {
					return err
				}
				if upload.Filename != "" {
					params.AttachmentFilenames = append(params.AttachmentFilenames, upload.Filename)
				}
			}
			result, err := c.Agents.ChatByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}

	cmd.Flags().StringVar(&text, "text", "", "Chat message text")
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Specific conversation/thread ID")
	cmd.Flags().StringVar(&busyPolicy, "busy-policy", "", "Behavior when the Agent is busy: reject, queue, or steer")
	cmd.Flags().StringArrayVar(&attachmentPaths, "attach", nil, "Local file path to upload before sending (repeatable)")
	cmd.Flags().StringArrayVar(&attachmentFilenames, "attachment-filename", nil, "Already-uploaded filename to include (repeatable)")
	return cmd
}

func agUploadAttachmentCmd() *cobra.Command {
	var filePath, filename, conversationID string
	cmd := &cobra.Command{
		Use:     "upload-attachment <id-or-name>",
		Aliases: []string{"upload"},
		Short:   "Upload a chat attachment",
		Long: `Upload a file for an Agent chat.

The returned filename can be passed to chat/send-message with --attachment-filename
or downloaded later with download-attachment.

REQUIRED FLAGS:
  --file              Local file path to upload

OPTIONAL FLAGS:
  --filename          Override uploaded filename
  --conversation-id   Specific conversation/thread ID

EXAMPLES:
  fibe agents upload-attachment my-agent --file ./context.zip
  fibe ag upload my-agent --conversation-id conv-123 --file ./screenshot.png -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(filePath) == "" {
				return fmt.Errorf("required field 'file' not set")
			}
			result, err := newClient().Agents.UploadByIdentifier(ctx(), args[0], &fibe.AgentUploadParams{
				FilePath:       filePath,
				FileName:       filename,
				ConversationID: conversationID,
			})
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
				return nil
			}
			fmt.Printf("Uploaded: %s\n", result.Filename)
			return nil
		},
	}
	cmd.Flags().StringVar(&filePath, "file", "", "Local file path to upload (required)")
	cmd.Flags().StringVar(&filename, "filename", "", "Override uploaded filename")
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Specific conversation/thread ID")
	return cmd
}

func agDownloadAttachmentCmd() *cobra.Command {
	var to, conversationID string
	cmd := &cobra.Command{
		Use:     "download-attachment <id-or-name> <filename>",
		Aliases: []string{"download-upload"},
		Short:   "Download a chat attachment",
		Long: `Download an Agent chat attachment.

REQUIRED FLAGS:
  --to                Output file path (use - for stdout)

OPTIONAL FLAGS:
  --conversation-id   Specific conversation/thread ID

EXAMPLES:
  fibe agents download-attachment my-agent runtime-file.zip --to ./runtime-file.zip
  fibe ag download-upload my-agent screenshot.png --conversation-id conv-123 --to - > screenshot.png`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(to) == "" {
				return fmt.Errorf("required field 'to' not set")
			}
			body, filename, contentType, err := newClient().Agents.DownloadAttachmentByIdentifier(ctx(), args[0], args[1], &fibe.AgentDataParams{ConversationID: conversationID})
			if err != nil {
				return err
			}
			defer body.Close()

			n, err := writeDownload(body, to)
			if err != nil {
				return fmt.Errorf("write content: %w", err)
			}
			if to != "-" {
				if filename == "" {
					filename = args[1]
				}
				fmt.Fprintf(os.Stderr, "Wrote %d bytes (filename: %s, content-type: %s) to %s\n", n, filename, contentType, to)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "Output file path (required, use - for stdout)")
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Specific conversation/thread ID")
	return cmd
}

func agAuthCmd() *cobra.Command {
	var token, opencodeProvider, baseURL string

	cmd := &cobra.Command{
		Use:   "authenticate <id-or-name>",
		Short: "Authenticate an Agent with its AI provider",
		Long: `Authenticate an Agent with its configured AI provider.

Provide the provider API key or credential token via --token. For OpenCode
Agents, optionally select the upstream backend with --opencode-provider and
override the endpoint with --base-url.

FLAGS:
  --token               AI provider API key or credential token
  --opencode-provider   OpenCode provider for token auth (openrouter, anthropic, gemini, openai,
                        deepseek, custom-openai-compatible, custom-anthropic, custom-gemini;
                        default: openrouter)
  --base-url            Optional custom AI provider API base URL

EXAMPLES:
  fibe agents authenticate builder --token sk-ant-xxxx
  fibe agents authenticate opencode-agent --token sk-ant-xxxx --opencode-provider anthropic
  fibe ag authenticate custom-agent --token sk-xxxx --opencode-provider custom-openai-compatible --base-url https://api.example.com/v1`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.AgentAuthenticateParams{}
			if token != "" {
				params.Token = &token
			}
			if opencodeProvider != "" {
				params.OpenCodeProvider = &opencodeProvider
			}
			if baseURL != "" {
				params.BaseURL = &baseURL
			}
			agent, err := c.Agents.AuthenticateByIdentifierWithParams(ctx(), args[0], params)
			if err != nil {
				return err
			}
			fmt.Printf("Agent %d authenticated: %s\n", agent.ID, fmtBool(agent.Authenticated))
			return nil
		},
	}

	cmd.Flags().StringVar(&token, "token", "", "AI provider API key or credential token")
	cmd.Flags().StringVar(&opencodeProvider, "opencode-provider", "", "OpenCode provider for token auth (openrouter, anthropic, gemini, openai, deepseek, custom-openai-compatible, custom-anthropic, custom-gemini; default: openrouter)")
	cmd.Flags().StringVar(&baseURL, "base-url", "", "Custom AI provider API base URL")
	return cmd
}

func agMessagesCmd() *cobra.Command {
	var conversationID string
	cmd := &cobra.Command{
		Use:   "messages <id-or-name>",
		Short: "Get Agent messages",
		Long: `Retrieve stored conversation messages for an Agent.

Messages are returned as JSON.

OPTIONAL FLAGS:
  --conversation-id   Specific conversation/thread ID

EXAMPLES:
  fibe agents messages my-agent
  fibe agents messages my-agent --conversation-id conv-123`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			data, err := c.Agents.GetMessagesByIdentifierWithParams(ctx(), args[0], &fibe.AgentDataParams{ConversationID: conversationID})
			if err != nil {
				return err
			}
			outputJSON(data)
			return nil
		},
	}
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Specific conversation/thread ID")
	return cmd
}

func agActivityCmd() *cobra.Command {
	var conversationID string
	cmd := &cobra.Command{
		Use:   "activity <id-or-name>",
		Short: "Get Agent activity log",
		Long: `Retrieve the activity log for an Agent.

Activity logs record actions taken by the Agent and their outcomes.

OPTIONAL FLAGS:
  --conversation-id   Specific conversation/thread ID

EXAMPLES:
  fibe agents activity my-agent
  fibe agents activity my-agent --conversation-id conv-123`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			data, err := c.Agents.GetActivityByIdentifierWithParams(ctx(), args[0], &fibe.AgentDataParams{ConversationID: conversationID})
			if err != nil {
				return err
			}
			outputJSON(data)
			return nil
		},
	}
	cmd.Flags().StringVar(&conversationID, "conversation-id", "", "Specific conversation/thread ID")
	return cmd
}

func agGiteaTokenCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "gitea-token <id-or-name>",
		Short: "Get Agent's Gitea access token",
		Long: `Get a Gitea access token for an Agent (Enterprise).

Returns the token, Gitea host, and username.

EXAMPLES:
  fibe agents gitea-token my-agent`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			token, err := c.Agents.GetGiteaTokenByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(token)
				return nil
			}
			fmt.Printf("Token:     %s\n", token.Token)
			fmt.Printf("Host:      %s\n", token.GiteaHost)
			fmt.Printf("Username:  %s\n", token.Username)
			return nil
		},
	}
}

func agSetMessagesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set-messages <id-or-name>",
		Short: "Replace Agent messages content",
		Long: `Replace the stored messages content for an Agent.

Reads a JSON array from stdin or --from-file (-f). Each record needs a string id.

EXAMPLES:
  echo '[{"id":"message-1","role":"user","body":"hi"}]' | fibe agents set-messages my-agent -f -
  fibe agents set-messages my-agent -f messages.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var payload any
			if err := applyFromFile(&payload); err != nil {
				return err
			}
			c := newClient()
			if len(rawPayload) == 0 {
				return fmt.Errorf("provide content via --from-file or STDIN")
			}
			err := c.Agents.UpdateMessagesByIdentifier(ctx(), args[0], string(rawPayload))
			if err != nil {
				return err
			}
			fmt.Println("Messages updated")
			return nil
		},
	}
}

func agSetActivityCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set-activity <id-or-name>",
		Short: "Replace Agent activity content",
		Long: `Replace the stored activity log content for an Agent.

Reads a JSON array from stdin or --from-file (-f). Each record needs a string id.

EXAMPLES:
  cat activity.json | fibe agents set-activity my-agent -f -
  fibe agents set-activity my-agent -f activity.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var payload any
			if err := applyFromFile(&payload); err != nil {
				return err
			}
			c := newClient()
			if len(rawPayload) == 0 {
				return fmt.Errorf("provide content via --from-file or STDIN")
			}
			err := c.Agents.UpdateActivityByIdentifier(ctx(), args[0], string(rawPayload))
			if err != nil {
				return err
			}
			fmt.Println("Activity updated")
			return nil
		},
	}
}
