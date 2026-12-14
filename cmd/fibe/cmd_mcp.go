package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/fibegg/sdk/internal/mcpserver"
	"github.com/spf13/cobra"
)

func mcpCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Run Fibe as a local Model Context Protocol server",
		Long: `Run the Fibe CLI as a local MCP server so MCP clients can drive Fibe
without spawning a new CLI process per operation.

TRANSPORTS:
  stdio            (default): one client per spawned process; single-tenant
  sse              --http <addr>: multiple clients over SSE (non-loopback requires --require-auth)
  streamable-http  --http <addr> --streamable: multiple clients over streamable HTTP

SUBCOMMANDS:
  serve      Run the MCP server (default: stdio)
  install    Register the server in a client's MCP config
             (claude-code | claude-desktop | cursor | vscode | antigravity | codex)
  uninstall  Remove the server from a client's MCP config
  config     Print the client-specific config snippet for manual registration
  docs       Print metadata for every registered MCP tool as JSON

ENV VARS:
  FIBE_API_KEY                       Fallback API key when no local profile is configured
  FIBE_DOMAIN                        Fallback API domain when the selected profile lacks a domain
  FIBE_MCP_YOLO=1                    Skip confirm:true gate on destructive tools
  FIBE_MCP_TOOLS                     Tool surface: full, core, or comma tiers (e.g. other,meta)
  FIBE_MCP_EDITION                   Edition filtering: auto (default) or full
  FIBE_MCP_REQUIRE_AUTH=1            Refuse calls with no resolved API key (required for non-loopback HTTP)
  FIBE_MCP_ALLOWED_DOMAINS           Comma-separated exact origins allowed for X-Fibe-Domain
  FIBE_MCP_ALLOW_LOCAL_ACCESS=1      Allow local tools on loopback HTTP only
  FIBE_MCP_AUDIT_LOG                 Write JSON-line tool-call audit log to path (or 'stderr')
  FIBE_MCP_PIPELINE_CACHE_SIZE       Max cached pipeline results (default 256)
  FIBE_MCP_PIPELINE_CACHE_ENTRY_MAX  Max bytes per cached pipeline result (default 1048576)
  FIBE_MCP_PIPELINE_MAX_STEPS        Max steps per pipeline (default 25)
  FIBE_MCP_PIPELINE_MAX_ITERATIONS   Max total for_each iterations per pipeline (default 50)

EXAMPLES:
  fibe mcp serve                                                # stdio, full toolset
  fibe mcp serve --tools core                                   # meta+base+greenfield+brownfield
  fibe mcp serve --tools other,meta                             # selected named tiers
  fibe mcp serve --yolo                                         # skip destructive confirm gate
  FIBE_MCP_TOOLS=full fibe mcp serve --http :8080 --require-auth  # multi-tenant SSE

  fibe mcp install --client claude-code                         # wire into project .mcp.json
  fibe mcp install --client claude-code --user                  # wire into ~/.claude.json
  fibe mcp install --client codex                               # wire into ~/.codex/config.toml
  fibe mcp config --client claude-desktop                       # print config snippet`,
	}
	cmd.AddCommand(
		mcpServeCmd(),
		mcpInstallCmd(),
		mcpUninstallCmd(),
		mcpConfigCmd(),
		mcpDocsCmd(),
	)
	return cmd
}

func mcpServeCmd() *cobra.Command {
	var (
		httpAddr       string
		streamableHTTP bool
		toolSet        string
		edition        string
		yolo           bool
		requireAuth    bool
		allowedDomains []string
		allowLocal     bool
		cacheSize      int
		cacheEntryMax  int
		maxSteps       int
		maxIterations  int
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the Fibe MCP server",
		Long: `Run the Fibe MCP server. Default transport is stdio (single-tenant,
spawned by MCP clients such as Claude Code). Pass --http to serve over SSE,
or combine --http with --streamable for streamable HTTP.

TOOL SURFACE:
  --tools full             Complete registered tool surface
  --tools core             meta+base+greenfield+brownfield
  --tools other,meta       Comma-separated named tiers
  --edition auto           Follow the server route manifest (default, env: FIBE_MCP_EDITION)
  --edition full           Offer all tools in the selected tiers

SAFETY:
  --yolo                   Skip the confirm:true gate on destructive tools
                           (equivalent to FIBE_MCP_YOLO=1)

MULTI-TENANT (HTTP only):
  --require-auth           Reject requests with no resolved API key; required for
                           non-loopback --http listeners (env: FIBE_MCP_REQUIRE_AUTH)

  Per-request auth:        Authorization: Bearer <fibe-api-key> (or X-Fibe-API-Key)
  Per-session auth:        Call the fibe_auth_set tool once per session

PIPELINE:
  --pipeline-cache-size N       Max cached pipeline results (default 256)
  --pipeline-cache-entry-max N  Max bytes per cached entry (default 1048576)
  --pipeline-max-steps N        Hard cap on steps per pipeline (default 25)
  --pipeline-max-iterations N   Max total for_each iterations (default 50)

EXAMPLES:
  fibe mcp serve
  fibe mcp serve --tools full --yolo
  fibe mcp serve --http 127.0.0.1:8080 --streamable
  fibe mcp serve --http :8080 --require-auth`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if streamableHTTP && httpAddr == "" {
				return fmt.Errorf("--streamable requires --http")
			}
			mode, err := resolveMCPEdition(cmd, edition)
			if err != nil {
				return err
			}
			cfg := mcpserver.DefaultConfig()
			if mode != "" {
				cfg.Edition = mode
			}
			auth := resolveCLIAuth()
			cfg.APIKey = auth.APIKey
			cfg.Domain = auth.Domain
			cfg.Profile = auth.Profile
			cfg.AuthSource = auth.AuthSource
			cfg.DomainSource = auth.DomainSource
			cfg.Debug = flagDebug

			cfg.ToolSet = resolveEnv("FIBE_MCP_TOOLS", toolSet, cfg.ToolSet)
			cfg.Yolo = yolo || envBool("FIBE_MCP_YOLO")
			cfg.RequireAuth = requireAuth || envBool("FIBE_MCP_REQUIRE_AUTH")
			cfg.AllowLocalAccess = allowLocal || envBool("FIBE_MCP_ALLOW_LOCAL_ACCESS")
			cfg.AllowedDomains = append(cfg.AllowedDomains, allowedDomains...)
			if raw := os.Getenv("FIBE_MCP_ALLOWED_DOMAINS"); raw != "" {
				for _, domain := range strings.Split(raw, ",") {
					if domain = strings.TrimSpace(domain); domain != "" {
						cfg.AllowedDomains = append(cfg.AllowedDomains, domain)
					}
				}
			}
			if cacheSize > 0 {
				cfg.PipelineCacheSize = cacheSize
			} else if v := envInt("FIBE_MCP_PIPELINE_CACHE_SIZE"); v > 0 {
				cfg.PipelineCacheSize = v
			}
			if cacheEntryMax > 0 {
				cfg.PipelineCacheEntryMax = cacheEntryMax
			} else if v := envInt("FIBE_MCP_PIPELINE_CACHE_ENTRY_MAX"); v > 0 {
				cfg.PipelineCacheEntryMax = v
			}
			if maxSteps > 0 {
				cfg.PipelineMaxSteps = maxSteps
			} else if v := envInt("FIBE_MCP_PIPELINE_MAX_STEPS"); v > 0 {
				cfg.PipelineMaxSteps = v
			}
			if maxIterations > 0 {
				cfg.PipelineMaxIterations = maxIterations
			} else if v := envInt("FIBE_MCP_PIPELINE_MAX_ITERATIONS"); v > 0 {
				cfg.PipelineMaxIterations = v
			}

			if cfg.Yolo {
				fmt.Fprintln(os.Stderr, "WARN: --yolo enabled; destructive tools do not require confirm:true")
			}

			cfg.CobraRoot = cmd.Root()
			if exe, err := os.Executable(); err == nil {
				cfg.CobraExecutable = exe
			}

			srv := mcpserver.New(cfg)
			if err := srv.RegisterAll(); err != nil {
				return fmt.Errorf("register: %w", err)
			}

			ctx := cmd.Context()
			if httpAddr != "" {
				return srv.ServeHTTP(ctx, httpAddr, streamableHTTP)
			}
			return srv.ServeStdio(ctx)
		},
	}
	cmd.Flags().StringVar(&httpAddr, "http", "", "Listen on host:port for SSE transport (default: stdio)")
	cmd.Flags().BoolVar(&streamableHTTP, "streamable", false, "Use streamable-HTTP transport instead of SSE (requires --http)")
	cmd.Flags().StringVar(&edition, "edition", "auto", "Edition filtering: auto or full (env: FIBE_MCP_EDITION)")
	cmd.Flags().StringVar(&toolSet, "tools", "", "Tool surface: full, core, or comma tiers such as other,meta (env: FIBE_MCP_TOOLS, default: full)")
	cmd.Flags().BoolVar(&yolo, "yolo", false, "Skip confirm:true gate on destructive tools (env: FIBE_MCP_YOLO)")
	cmd.Flags().BoolVar(&requireAuth, "require-auth", false, "Reject requests with no resolved API key; required for non-loopback --http (env: FIBE_MCP_REQUIRE_AUTH)")
	cmd.Flags().StringSliceVar(&allowedDomains, "allowed-domain", nil, "Additional exact API origin allowed for X-Fibe-Domain (repeatable; env: FIBE_MCP_ALLOWED_DOMAINS)")
	cmd.Flags().BoolVar(&allowLocal, "allow-local-access", false, "Allow local filesystem/profile/process tools on loopback HTTP only (env: FIBE_MCP_ALLOW_LOCAL_ACCESS)")
	cmd.Flags().IntVar(&cacheSize, "pipeline-cache-size", 0, "Max cached pipeline results (env: FIBE_MCP_PIPELINE_CACHE_SIZE)")
	cmd.Flags().IntVar(&cacheEntryMax, "pipeline-cache-entry-max", 0, "Max bytes per cached entry (env: FIBE_MCP_PIPELINE_CACHE_ENTRY_MAX)")
	cmd.Flags().IntVar(&maxSteps, "pipeline-max-steps", 0, "Max steps per pipeline (env: FIBE_MCP_PIPELINE_MAX_STEPS)")
	cmd.Flags().IntVar(&maxIterations, "pipeline-max-iterations", 0, "Max total for_each iterations (env: FIBE_MCP_PIPELINE_MAX_ITERATIONS)")
	return cmd
}

func mcpInstallCmd() *cobra.Command {
	var client, project string
	var dryRun, userScope bool
	var opts installOptions
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Register the Fibe MCP server in a client's config",
		Long: `Write the Fibe MCP server into an MCP client's configuration file.

SUPPORTED CLIENTS:
  claude-code      project .mcp.json by default (use --user for ~/.claude.json)
  claude-desktop   ~/Library/Application Support/Claude/claude_desktop_config.json
  cursor           ~/.cursor/mcp.json (or project .cursor/mcp.json with --project .)
  vscode           ~/.vscode/mcp.json (or workspace .vscode/mcp.json with --project .)
  antigravity      ~/.gemini/antigravity/mcp_config.json
  codex            ~/.codex/config.toml (or project .codex/config.toml with --project .)

The installer detects the absolute path of the current fibe executable and
emits an entry that launches "fibe mcp serve" on stdio by default.

For Antigravity, Cursor, VS Code, and Codex you can also emit a URL-backed
config entry that points at a separately managed streamable-HTTP server:

  fibe mcp install --client antigravity --transport streamable-http \
    --url https://fibe.example.com/mcp

  fibe mcp install --client codex --transport streamable-http \
    --url http://127.0.0.1:7797/mcp

Cursor and VS Code support the same transport:

  fibe mcp install --client cursor --transport streamable-http \
    --url https://fibe.example.com/mcp
  fibe mcp install --client vscode --transport streamable-http \
    --url https://fibe.example.com/mcp

URL-backed mode is useful when you already operate a managed remote MCP
endpoint. Stdio remains the default because the CLI does not supervise a
long-lived local HTTP daemon.

AUTH AND ENV VARS:
  Stdio installs pin a local auth profile by passing --profile to
  "fibe mcp serve". API keys are not written into client config by default.
  Use --api-key/--domain only when you intentionally want explicit serve
  overrides in the spawned MCP process. URL-backed installs configure bearer
  authentication (Authorization headers for Antigravity, Cursor, and VS Code;
  bearer_token_env_var = "FIBE_API_KEY" for Codex).

TOOL TIERS:
  --tools full             Expose the complete registered tool surface up front (default)
  --tools core             Expose meta+base+greenfield+brownfield
  --tools other,meta       Expose only the selected named tiers
  --edition auto           Follow the server route manifest (default, env: FIBE_MCP_EDITION)
  --edition full           Offer all tools in the selected tiers

EXAMPLES:
  fibe mcp install --client claude-code
  fibe mcp install --client claude-code --user
  fibe mcp install --client antigravity --api-key fibe_live_... --domain https://fibe.example.com
  fibe mcp install --client claude-desktop --tools full --yolo
  fibe mcp install --client codex --profile staging
  fibe mcp install --client cursor --env FOO=bar --env BAZ=qux
  fibe mcp install --client codex --project .
  fibe mcp install --client cursor --transport streamable-http --url https://fibe.example.com/mcp
  fibe mcp install --client vscode --transport streamable-http --url https://fibe.example.com/mcp
  fibe mcp install --client codex --transport streamable-http --url http://127.0.0.1:7797/mcp
  fibe mcp install --client antigravity --dry-run`,
		RunE: func(cmd *cobra.Command, args []string) error {
			edition, err := resolveMCPEdition(cmd, opts.Edition)
			if err != nil {
				return err
			}
			opts.Edition = edition
			resolvedProject, err := resolveMCPProjectScope(client, project, userScope)
			if err != nil {
				return err
			}
			return runMCPInstall(client, resolvedProject, dryRun, opts)
		},
	}
	cmd.Flags().StringVar(&client, "client", "claude-code", "Target client: "+mcpClientFlagHelp)
	cmd.Flags().StringVar(&project, "project", "", "Install into a project-scoped config (pass the project directory). Default for claude-code: current directory.")
	cmd.Flags().BoolVar(&userScope, "user", false, "Install into the user-scoped config when the client supports both user and project configs")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print the resolved target path and proposed config without writing")
	cmd.Flags().StringVar(&opts.APIKey, "api-key", "", "Pass a literal API key to mcp serve as an explicit override")
	cmd.Flags().StringVar(&opts.Domain, "domain", "", "Pass a literal domain to mcp serve as an explicit override")
	cmd.Flags().StringVar(&opts.Profile, "profile", "", "Profile to pin in stdio MCP config (default: active profile)")
	cmd.Flags().StringArrayVar(&opts.Env, "env", nil, "Additional env var (KEY=VALUE). Repeatable.")
	cmd.Flags().StringVar(&opts.Edition, "edition", "auto", "Edition filtering for stdio: auto or full (env: FIBE_MCP_EDITION)")
	cmd.Flags().StringVar(&opts.ToolSet, "tools", "", "Tool surface: full, core, or comma tiers such as other,meta")
	cmd.Flags().BoolVar(&opts.Yolo, "yolo", false, "Pass FIBE_MCP_YOLO=1 so destructive tools skip the confirm:true gate")
	cmd.Flags().StringVar(&opts.AuditLog, "audit-log", "", "Write MCP tool-call audit log to this path (or 'stderr')")
	cmd.Flags().StringVar(&opts.Transport, "transport", "", "Install transport override. Supported: stdio (default) or streamable-http with --url (antigravity, cursor, vscode, codex)")
	cmd.Flags().StringVar(&opts.URL, "url", "", "URL for URL-backed MCP clients, e.g. http://127.0.0.1:7797/mcp or https://fibe.example.com/mcp")
	return cmd
}

func mcpUninstallCmd() *cobra.Command {
	var client, project string
	var dryRun, userScope bool
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the Fibe MCP server from a client's config",
		Long: `Remove the "fibe" entry from an MCP client's configuration file without
touching other registered servers.

EXAMPLES:
  fibe mcp uninstall --client claude-code
  fibe mcp uninstall --client claude-code --user
  fibe mcp uninstall --client claude-desktop --dry-run
  fibe mcp uninstall --client codex --project .`,
		RunE: func(cmd *cobra.Command, args []string) error {
			resolvedProject, err := resolveMCPProjectScope(client, project, userScope)
			if err != nil {
				return err
			}
			return runMCPUninstall(client, resolvedProject, dryRun)
		},
	}
	cmd.Flags().StringVar(&client, "client", "claude-code", "Target client: "+mcpClientFlagHelp)
	cmd.Flags().StringVar(&project, "project", "", "Operate on a project-scoped config (pass the project directory). Default for claude-code: current directory.")
	cmd.Flags().BoolVar(&userScope, "user", false, "Operate on the user-scoped config when the client supports both user and project configs")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print the resolved target path and proposed content without writing")
	return cmd
}

func mcpConfigCmd() *cobra.Command {
	var client string
	var opts installOptions
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Print the MCP config snippet for a client",
		Long: `Print the client-specific config snippet needed to register the Fibe
MCP server manually in an MCP client's configuration.

EXAMPLES:
  fibe mcp config --client claude-code
  fibe mcp config --client claude-desktop
  fibe mcp config --client antigravity --transport streamable-http --url https://fibe.example.com/mcp
  fibe mcp config --client cursor --transport streamable-http --url https://fibe.example.com/mcp
  fibe mcp config --client vscode --transport streamable-http --url https://fibe.example.com/mcp
  fibe mcp config --client codex
  fibe mcp config --client codex --transport streamable-http --url http://127.0.0.1:7797/mcp`,
		RunE: func(cmd *cobra.Command, args []string) error {
			bin, err := os.Executable()
			if err != nil {
				bin = "fibe"
			}
			entry, _, err := buildMCPInstallEntry(client, bin, opts)
			if err != nil {
				return err
			}
			switch client {
			case "claude-code":
				fmt.Println(`// Add under "mcpServers" in ~/.claude.json or project-root .mcp.json:`)
				snippet := map[string]any{mcpServerName: entry}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(snippet)
			case "claude-desktop":
				fmt.Println(`// Add under "mcpServers" in ~/Library/Application Support/Claude/claude_desktop_config.json:`)
				snippet := map[string]any{mcpServerName: entry}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(snippet)
			case "cursor":
				fmt.Println(`// Add under "mcpServers" in ~/.cursor/mcp.json:`)
				snippet := map[string]any{mcpServerName: entry}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(snippet)
			case "vscode":
				fmt.Println(`// Add under "servers" in .vscode/mcp.json (schema differs slightly: see VS Code docs):`)
				snippet := map[string]any{mcpServerName: entry}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(snippet)
			case "antigravity":
				fmt.Println(`// Add under "mcpServers" in ~/.gemini/antigravity/mcp_config.json:`)
				snippet := map[string]any{mcpServerName: entry}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(snippet)
			case "codex":
				fmt.Println(`# Add to ~/.codex/config.toml or .codex/config.toml:`)
				snippet := map[string]any{
					"mcp_servers": map[string]any{
						mcpServerName: entry,
					},
				}
				out, err := marshalMCPConfig(snippet, mcpConfigTOML)
				if err != nil {
					return err
				}
				_, err = os.Stdout.Write(out)
				return err
			default:
				return fmt.Errorf("unknown client %q: valid: %s", client, mcpValidClientList)
			}
		},
	}
	cmd.Flags().StringVar(&client, "client", "claude-code", "Target client: "+mcpClientFlagHelp)
	cmd.Flags().StringVar(&opts.APIKey, "api-key", "", "Pass a literal API key to mcp serve as an explicit override")
	cmd.Flags().StringVar(&opts.Domain, "domain", "", "Pass a literal domain to mcp serve as an explicit override")
	cmd.Flags().StringVar(&opts.Profile, "profile", "", "Profile to pin in stdio MCP config (default: active profile)")
	cmd.Flags().StringArrayVar(&opts.Env, "env", nil, "Additional env var (KEY=VALUE). Repeatable.")
	cmd.Flags().StringVar(&opts.ToolSet, "tools", "", "Tool surface: full, core, or comma tiers such as other,meta")
	cmd.Flags().BoolVar(&opts.Yolo, "yolo", false, "Pass FIBE_MCP_YOLO=1 so destructive tools skip the confirm:true gate")
	cmd.Flags().StringVar(&opts.AuditLog, "audit-log", "", "Write MCP tool-call audit log to this path (or 'stderr')")
	cmd.Flags().StringVar(&opts.Transport, "transport", "", "Snippet transport override. Supported: stdio (default) or streamable-http with --url (antigravity, cursor, vscode, codex)")
	cmd.Flags().StringVar(&opts.URL, "url", "", "URL for URL-backed MCP clients, e.g. http://127.0.0.1:7797/mcp or https://fibe.example.com/mcp")
	return cmd
}

func resolveMCPEdition(cmd *cobra.Command, value string) (string, error) {
	if !cmd.Flags().Changed("edition") {
		value = os.Getenv("FIBE_MCP_EDITION")
		if value == "" {
			return "", nil
		}
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "auto", "full":
		return strings.ToLower(strings.TrimSpace(value)), nil
	case "enterprise":
		return "full", nil
	default:
		return "", fmt.Errorf("invalid MCP edition mode; use auto or full for --edition or FIBE_MCP_EDITION")
	}
}

func resolveEnv(envKey, flagVal, def string) string {
	if flagVal != "" {
		return flagVal
	}
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	return def
}

func envBool(key string) bool {
	v := os.Getenv(key)
	if v == "" {
		return false
	}
	switch v {
	case "1", "true", "TRUE", "yes", "on":
		return true
	}
	return false
}

func envInt(key string) int {
	v := os.Getenv(key)
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

func mcpDocsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "docs",
		Short: "Print full MCP tool catalog as JSON",
		Long: `Print metadata for every registered MCP tool as a single JSON document.

Useful for generating documentation, feeding into search indexes, or
inspecting the full tool surface without starting an MCP server.

The output includes all tools regardless of tier (meta, base, greenfield,
brownfield, overseer, local, other).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := mcpserver.DefaultConfig()
			cfg.CobraRoot = cmd.Root()
			if exe, err := os.Executable(); err == nil {
				cfg.CobraExecutable = exe
			}
			srv := mcpserver.New(cfg)
			if err := srv.RegisterAll(); err != nil {
				return fmt.Errorf("register: %w", err)
			}

			tools := srv.AllTools()
			sort.Slice(tools, func(i, j int) bool {
				return tools[i].Name < tools[j].Name
			})

			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(map[string]any{
				"count": len(tools),
				"tools": tools,
			})
		},
	}
}
