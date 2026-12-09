package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

var (
	// Injected at build time via ldflags:
	//   -ldflags "-X main.version=v1.0.0 -X main.commit=abc123 -X main.date=2024-01-01"
	version = "devel"
	commit  = "none"
	date    = "unknown"

	flagAPIKey        string
	flagDomain        string
	flagProfile       string
	flagDebug         bool
	flagOutput        string
	flagOnly          []string
	flagPage          int
	flagPerPage       int
	flagFromFile      string
	flagExplainErrors bool
	commandCtxMu      sync.RWMutex
	commandCtx        context.Context
)

func RootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fibe",
		Short: "Fibe CLI: manage Playgrounds, Agents, and Hosts",
		Long: `Fibe CLI is the official command-line interface for the Fibe API.

It provides complete access to all Fibe resources: playgrounds, tasks, agents,
specs, repositories, hosts (servers), secrets, templates,
webhooks, and more.

CORE CONCEPTS:
  - Specs combine Docker Compose services with Repositories.
  - Hosts are SSH-connected Docker servers that run your environments.
  - Playgrounds are long-running environments deployed from a Spec on a Host.
  - Tasks are one-shot job workloads (job-mode Specs) that run to completion.

AUTHENTICATION:
  Run 'fibe login --domain <host> --api-key <key>' or 'fibe auth login --domain <host>'
  to save a named profile (default profile name: default). Use --profile to target
  a different saved profile. Pass --domain or set FIBE_DOMAIN when the profile
  lacks a domain. FIBE_API_KEY is a fallback when no profile is configured.

EXAMPLES:
  fibe playgrounds list                          List all Playgrounds
  fibe tasks list                                List all Tasks
  fibe tasks trigger --spec 12                   Run a Task from a job-mode Spec
  fibe agents list                               List all Agents
  fibe playgrounds logs 42 --service web         Fetch recent logs for a service (add --follow to stream)
  fibe doctor                                    Check auth and show account info

OUTPUT:
  Default is a human-readable table. Set FIBE_OUTPUT to change globally.
  --output table   Human-readable table (default)
  --output json    Machine-readable JSON
  --output yaml    YAML output
  --only id,name   Filter output to specific fields (structured output, plus select table views)

STRUCTURED OUTPUT EXAMPLES:
  export FIBE_OUTPUT=yaml
  fibe pg list --only id,name,status --page 1 --per-page 50
  fibe agents get 5 --only id,name,authenticated

INPUT FILES (JSON/YAML):
  Complex create and update commands accept payloads with --from-file (-f).
  From a file:      fibe pg create -f payload.json
  File redirection: fibe pg create < payload.json
  Explicit stdin:   cat payload.yml | fibe pg create -f -
  Flag overrides:   fibe pg create -f payload.json --name "override-name"

PAGINATION:
  Most list commands return 25 items per page by default (some endpoints, such as
  installation repository listings, default to 30).
  Use --page and --per-page to navigate results.
  Example: fibe playgrounds list --page 2 --per-page 10

DOCUMENTATION:
  Run any command with --help for detailed usage information.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			setCommandContext(cmd.Context())
			return nil
		},
		PersistentPostRun: func(cmd *cobra.Command, args []string) {
			setCommandContext(context.Background())
		},
		Version: version,
	}

	cmd.PersistentFlags().StringVar(&flagAPIKey, "api-key", "", "API key override")
	cmd.PersistentFlags().StringVar(&flagDomain, "domain", "", "API domain (defaults to the selected profile domain or FIBE_DOMAIN)")
	cmd.PersistentFlags().StringVar(&flagProfile, "profile", "", "Auth profile to use (defaults to active profile or default)")
	cmd.PersistentFlags().BoolVar(&flagDebug, "debug", false, "Enable HTTP debug logging")
	cmd.PersistentFlags().StringVarP(&flagOutput, "output", "o", "", "Output format: table, json, yaml (defaults to $FIBE_OUTPUT or table)")
	cmd.PersistentFlags().StringSliceVar(&flagOnly, "only", nil, "Filter response to specific fields (e.g. --only id,name,status)")
	cmd.PersistentFlags().IntVar(&flagPage, "page", 0, "Page number for list endpoints (default: 1)")
	cmd.PersistentFlags().IntVar(&flagPerPage, "per-page", 0, "Items per page for list endpoints (server default: 25, or 30 for installation repositories)")
	cmd.PersistentFlags().StringVarP(&flagFromFile, "from-file", "f", "", "Load request payload from a JSON or YAML file, or - for stdin")
	cmd.PersistentFlags().BoolVar(&flagExplainErrors, "explain-errors", false, "Output errors as structured JSON (stderr) or YAML (stdout) instead of plain text")

	cmd.AddCommand(
		teamCmd(),
		playgroundsCmd(),
		tasksCmd(),
		agentsCmd(),
		specsCmd(),
		repositoriesCmd(),
		hostsCmd(),
		secretsCmd(),
		jobEnvCmd(),
		envPacksCmd(),
		apiKeysCmd(),
		templatesCmd(),
		webhooksCmd(),
		feedbacksCmd(),
		auditLogsCmd(),
		monitorCmd(),
		greenfieldCmd(),
		launchCmd(),
		categoriesCmd(),
		artefactsCmd(),
		muttersCmd(),
		giteaReposCmd(),
		githubCmd(),
		githubReposCmd(),
		installationsCmd(),
		repoStatusCmd(),
		statusCmd(),
		serverInfoCmd(),
		schemaCmd(),
		waitCmd(),
		doctorCmd(),
		configCmd(),
		authCmd(),
		authLoginCmd(),
		localCmd(),
		mcpCmd(),
		versionCmd(),
		completionCmd(),
		docsCmd(),
	)

	cobra.AddTemplateFunc("nameWithAlias", func(cmd *cobra.Command) string {
		if len(cmd.Aliases) == 0 {
			return cmd.Name()
		}
		shortest := cmd.Aliases[0]
		for _, a := range cmd.Aliases[1:] {
			if len(a) < len(shortest) {
				shortest = a
			}
		}
		return fmt.Sprintf("%s (%s)", cmd.Name(), shortest)
	})

	cobra.AddTemplateFunc("aliasPadding", func(parent *cobra.Command) int {
		maxLen := 0
		for _, c := range parent.Commands() {
			if !c.IsAvailableCommand() && c.Name() != "help" {
				continue
			}
			n := len(c.Name())
			if len(c.Aliases) > 0 {
				shortest := c.Aliases[0]
				for _, a := range c.Aliases[1:] {
					if len(a) < len(shortest) {
						shortest = a
					}
				}
				n += len(shortest) + 3 // " (" + alias + ")"
			}
			if n > maxLen {
				maxLen = n
			}
		}
		return maxLen
	})

	cobra.AddTemplateFunc("rpadAlias", func(s string, padding int) string {
		if len(s) >= padding {
			return s
		}
		return s + strings.Repeat(" ", padding-len(s))
	})

	cmd.SetUsageTemplate(usageTemplateWithAliases)
	annotateCommandSafety(cmd)

	return cmd
}

// usageTemplateWithAliases is the default Cobra usage template modified to show
// the shortest alias in parentheses after each command name.
const usageTemplateWithAliases = `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$padding := aliasPadding .}}

Available Commands:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpadAlias (nameWithAlias .) $padding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`

func newClient(extra ...fibe.Option) *fibe.Client {
	resolved := resolveCLIAuth()
	if resolved.WithheldKey != "" {
		fmt.Fprintln(os.Stderr, withheldKeyHint(resolved))
	}
	opts := []fibe.Option{
		fibe.WithDisableAutoConfig(),
		fibe.WithDomain(resolved.Domain),
	}

	if resolved.APIKey != "" {
		opts = append(opts, fibe.WithAPIKey(resolved.APIKey))
	}
	if flagDebug {
		opts = append(opts, fibe.WithDebug())
	}

	opts = append(opts, fibe.WithCircuitBreaker(fibe.DefaultBreakerConfig))
	opts = append(opts, fibe.WithRateLimitAutoWait())
	opts = append(opts, extra...)
	if resolved.CredentialContext.OwnerType != "" {
		opts = append(opts, fibe.WithOwnerContext(resolved.CredentialContext.OwnerContext))
	}

	return fibe.NewClient(opts...)
}

func effectiveOutput() string {
	if flagOutput != "" {
		return flagOutput
	}
	if v := os.Getenv("FIBE_OUTPUT"); v != "" {
		return v
	}
	return "table"
}

func projectForOutput(v any, fields []string) any {
	if len(fields) == 0 {
		return v
	}

	set := make(map[string]bool)
	for _, f := range fields {
		for _, part := range strings.Split(f, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				set[trimmed] = true
			}
		}
	}
	if len(set) == 0 {
		return v
	}

	data, err := json.Marshal(v)
	if err != nil {
		return v
	}

	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return v
	}

	return projectRawForOutput(raw, set)
}

func projectRawForOutput(raw any, set map[string]bool) any {
	switch value := raw.(type) {
	case []any:
		for i, item := range value {
			if m, ok := item.(map[string]any); ok {
				value[i] = projectMapForOutput(m, set)
			}
		}
		return value
	case map[string]any:
		return projectMapEnvelopeForOutput(value, set)
	default:
		return raw
	}
}

func projectMapEnvelopeForOutput(raw map[string]any, set map[string]bool) map[string]any {
	var dataKey string
	if _, ok := raw["data"]; ok {
		dataKey = "data"
	} else if _, ok := raw["Data"]; ok {
		dataKey = "Data"
	}

	if dataKey != "" {
		if dataSlice, ok := raw[dataKey].([]any); ok {
			for i, item := range dataSlice {
				if m, ok := item.(map[string]any); ok {
					dataSlice[i] = projectMapForOutput(m, set)
				}
			}
			raw[dataKey] = dataSlice
			return raw
		}
		if dataMap, ok := raw[dataKey].(map[string]any); ok {
			raw[dataKey] = projectMapForOutput(dataMap, set)
			return raw
		}
	}
	return projectMapForOutput(raw, set)
}

func projectMapForOutput(raw map[string]any, set map[string]bool) map[string]any {
	for key := range raw {
		if !set[key] {
			delete(raw, key)
		}
	}
	return raw
}

func output(v any) {
	if len(flagOnly) > 0 {
		v = projectForOutput(v, flagOnly)
	}
	switch effectiveOutput() {
	case "yaml":
		fmt.Print(fibe.ToYAML(v))
	default:
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(v); err != nil {
			fmt.Fprintf(os.Stderr, "Error: encode output: %v\n", err)
		}
	}
}

func outputJSON(v any) {
	output(v)
}

func outputError(err error) {
	format := effectiveOutput()

	if format == "json" || format == "yaml" || flagExplainErrors {
		code, statusCode, details, reqId := structuredErrorFields(err)

		errMap := map[string]any{
			"error": map[string]any{
				"message": err.Error(),
				"code":    code,
				"status":  statusCode,
			},
		}

		if details != nil {
			errMap["error"].(map[string]any)["details"] = details
		}
		if reqId != "" {
			errMap["error"].(map[string]any)["request_id"] = reqId
		}

		switch format {
		case "yaml":
			fmt.Print(fibe.ToYAML(errMap))
		default:
			enc := json.NewEncoder(os.Stderr)
			enc.SetIndent("", "  ")
			if encodeErr := enc.Encode(errMap); encodeErr != nil {
				fmt.Fprintf(os.Stderr, "Error: encode structured error: %v\n", encodeErr)
			}
		}
		return
	}

	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}

type structuredCLIError interface {
	error
	ErrorCode() string
	ErrorStatus() int
	ErrorDetails() map[string]any
}

func structuredErrorFields(err error) (string, int, map[string]any, string) {
	var apiErr *fibe.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code, apiErr.StatusCode, apiErr.Details, apiErr.RequestID
	}

	var terminalErr *fibe.PlaygroundTerminalError
	if errors.As(err, &terminalErr) {
		return fibe.ErrCodePlaygroundTerminalState, 422, terminalErr.Details(), ""
	}

	var structured structuredCLIError
	if errors.As(err, &structured) {
		status := structured.ErrorStatus()
		if status == 0 {
			status = 500
		}
		code := structured.ErrorCode()
		if code == "" {
			code = "UNKNOWN_ERROR"
		}
		return code, status, structured.ErrorDetails(), ""
	}

	return "UNKNOWN_ERROR", 500, nil, ""
}

func outputTable(headers []string, rows [][]string) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for i, h := range headers {
		if i > 0 {
			fmt.Fprint(w, "\t")
		}
		fmt.Fprint(w, h)
	}
	fmt.Fprintln(w)
	for _, row := range rows {
		for i, cell := range row {
			if i > 0 {
				fmt.Fprint(w, "\t")
			}
			fmt.Fprint(w, cell)
		}
		fmt.Fprintln(w)
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: flush table output: %v\n", err)
	}
}

func fmtTime(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Format("2006-01-02 15:04")
}

func fmtTimeVal(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02 15:04")
}

func fmtBool(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func fmtBoolPtr(b *bool) string {
	if b == nil {
		return "-"
	}
	return fmtBool(*b)
}

func fmtInt64(n int64) string {
	return fmt.Sprintf("%d", n)
}

func fmtInt64Ptr(n *int64) string {
	if n == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *n)
}

func fmtStr(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}

func ctx() context.Context {
	// --only projects the final CLI output. Internal SDK lookups still need
	// identity, authorization and readiness fields to complete an operation.
	return currentCommandContext()
}

func setCommandContext(ctx context.Context) {
	commandCtxMu.Lock()
	commandCtx = ctx
	commandCtxMu.Unlock()
}

func currentCommandContext() context.Context {
	commandCtxMu.RLock()
	ctx := commandCtx
	commandCtxMu.RUnlock()
	if ctx != nil {
		return ctx
	}
	return context.Background()
}

func mustMarkFlagRequired(cmd *cobra.Command, name string) {
	if err := cmd.MarkFlagRequired(name); err != nil {
		panic(fmt.Sprintf("mark required flag %q: %v", name, err))
	}
}

func writeDownload(body io.Reader, destination string) (int64, error) {
	if destination == "-" {
		return io.Copy(os.Stdout, body)
	}
	dir := filepath.Dir(destination)
	if info, err := os.Lstat(destination); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return 0, fmt.Errorf("destination must be a regular non-symlink file: %s", destination)
		}
	} else if !os.IsNotExist(err) {
		return 0, err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(destination)+"-*")
	if err != nil {
		return 0, err
	}
	tmpName := tmp.Name()
	keep := false
	defer func() {
		_ = tmp.Close()
		if !keep {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o644); err != nil {
		return 0, err
	}
	n, err := io.Copy(tmp, body)
	if err != nil {
		return n, err
	}
	if err := tmp.Sync(); err != nil {
		return n, err
	}
	if err := tmp.Close(); err != nil {
		return n, err
	}
	if err := os.Rename(tmpName, destination); err != nil {
		return n, err
	}
	keep = true
	// #nosec G304 -- dir is the validated parent of the explicit download destination.
	dirFile, err := os.Open(dir)
	if err != nil {
		return n, err
	}
	defer dirFile.Close()
	if err := dirFile.Sync(); err != nil {
		return n, err
	}
	return n, nil
}

func listParams() *fibe.ListParams {
	if flagPage == 0 && flagPerPage == 0 {
		return nil
	}
	return &fibe.ListParams{Page: flagPage, PerPage: flagPerPage}
}
