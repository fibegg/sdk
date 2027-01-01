package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func launchCmd() *cobra.Command {
	var (
		name                 string
		envPackSelection     string
		template             string
		templateVersion      string
		spec                 string
		compose              string
		repo                 string
		repoFile             string
		repoRef              string
		githubAccount        string
		githubInstallationID int64
		host                 string
		version              int64
		jobMode              bool
		createPlayground     bool
		noCreatePlayground   bool
		persistVolumes       bool
		wait                 bool
		waitTimeout          time.Duration
		launchVars           []string
		launchRepositories   []string
		envFlags             []string
		subdomainFlags       []string
		serviceFlags         []string
	)

	cmd := &cobra.Command{
		Use:   "launch [source]",
		Short: "Launch a Spec, template, Compose file, or GitHub Repository",
		Long: `Launch a Fibe Playground or Spec from one explicit source.

SOURCE SELECTION:
  [source]                         Positional source: GitHub repo (owner/repo[@ref] or URL)
                                   or unambiguous template or Spec name (numeric IDs require a flag)
  --template <id-or-name>          Launch latest or selected version of a template (Enterprise)
  --template-version <id>          Launch an exact template version ID (Enterprise)
  --spec <id-or-name>              Create a Playground from an existing Spec
  --compose <yaml-or-@file>        Create a Spec and Playground from Compose YAML
  --repo <owner/repo[@ref]|url>    Create a Spec and Playground from a GitHub Repository
  -f, --from-file <path-or-->      Read Compose YAML from a file or stdin when no other source is set

If a template is selected and neither --version nor --template-version is set,
the latest template version is used. If --host is omitted, the CLI uses
FIBE_HOST_ID or infers the sole launchable Host.

SERVICE OVERRIDES & FLAGS:
  --service SERVICE.FIELD=VALUE applies runtime Playground overrides only; it
  does not modify the Compose file, template version, or Spec.
  Existing Spec launches use --service; --var, --env, --subdomain, and
  --persist-volumes are rejected for that source. --version requires --template.
  --repository, --job-mode, and Playground creation toggles require Compose or
  Repository sources. --file, --ref and --github-account require Repository sources.
  --github-installation-id also works with Team templates. --wait-timeout requires --wait.
  Text supplied as @path must be readable; a failed read is never sent literally.

EXAMPLES:
  fibe launch --template starter-app --name app-staging --host my-host --persist-volumes --subdomain web=app-staging --service web.exposure_port=3000 --service web.exposure_visibility=external
  fibe launch --template-version 912 --name branch-a --host my-host --subdomain web=branch-a --wait
  fibe launch --spec starter --name demo --host my-host --service worker.env_vars.QUEUE=critical
  fibe launch --compose @docker-compose.yml --name demo --host my-host --persist-volumes
  fibe launch --repo owner/repo@main --name demo --host my-host
  fibe launch owner/repo@main --name demo --host my-host`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			refs, err := parseLaunchEnvPacks(envPackSelection, cmd.Flags().Changed("env-pack-attachments"))
			if err != nil {
				return err
			}
			var filePayload map[string]any
			if err := applyFromFile(&filePayload); err != nil {
				return err
			}
			if compose == "" && len(rawPayload) > 0 && len(args) == 0 {
				compose = string(rawPayload)
			}
			source, err := detectLaunchSource(cmd, c, args, launchSourceFlagValues{
				Template:        template,
				TemplateVersion: templateVersion,
				Spec:            spec,
				Compose:         compose,
				Repo:            repo,
			})
			if err != nil {
				return err
			}
			if err := validateLaunchSourceFlags(cmd, source.Kind); err != nil {
				return err
			}
			if cmd.Flags().Changed("version") && version <= 0 {
				return fmt.Errorf("--version must be a positive integer")
			}
			if source.Kind == launchSourceTemplateVersion {
				if _, err := positiveInputID(source.Value, "--template-version"); err != nil {
					return err
				}
			}
			if cmd.Flags().Changed("github-installation-id") && githubInstallationID <= 0 {
				return fmt.Errorf("--github-installation-id must be a positive integer ID")
			}
			if cmd.Flags().Changed("create-playground") && cmd.Flags().Changed("no-create-playground") {
				return fmt.Errorf("use only one of --create-playground and --no-create-playground")
			}
			if cmd.Flags().Changed("wait-timeout") && waitTimeout <= 0 {
				return fmt.Errorf("--wait-timeout must be positive")
			}
			if cmd.Flags().Changed("wait-timeout") && !wait {
				return fmt.Errorf("--wait-timeout requires --wait")
			}
			if wait && (noCreatePlayground || (cmd.Flags().Changed("create-playground") && !createPlayground)) {
				return fmt.Errorf("--wait requires playground creation")
			}
			if err := applyLaunchRepositories(&fibe.LaunchParams{}, launchRepositories); err != nil {
				return err
			}
			if source.Kind == launchSourceCompose {
				value, err := readTextValue(source.Value)
				if err != nil {
					return err
				}
				source.Value = value
			}

			serviceOverrides, err := parsePlaygroundServiceOverrides(serviceFlags)
			if err != nil {
				return err
			}
			subdomains, err := parseSubdomainFlags(subdomainFlags)
			if err != nil {
				return err
			}
			envOverrides, err := parseEnvFlags(envFlags)
			if err != nil {
				return err
			}
			variables, err := parseKeyValueFlags(launchVars)
			if err != nil {
				return err
			}
			hostIdentifier, err := resolveLaunchHostIdentifier(c, host)
			if err != nil {
				return err
			}

			var result any
			var playgroundID int64
			switch source.Kind {
			case launchSourceTemplate:
				if templateVersion != "" {
					return fmt.Errorf("--template cannot be combined with --template-version; use one source selector")
				}
				result, playgroundID, err = runTemplateLaunch(c, githubInstallationID, source.Value, name, hostIdentifier, version, persistVolumes, cmd.Flags().Changed("persist-volumes"), variables, envOverrides, subdomains, serviceOverrides, refs)
			case launchSourceTemplateVersion:
				result, playgroundID, err = runTemplateVersionLaunch(c, githubInstallationID, source.Value, name, hostIdentifier, persistVolumes, cmd.Flags().Changed("persist-volumes"), variables, envOverrides, subdomains, serviceOverrides, refs)
			case launchSourceSpec:
				result, playgroundID, err = runSpecLaunch(cmd, c, source.Value, name, hostIdentifier, serviceOverrides, refs)
			case launchSourceCompose, launchSourceRepo:
				result, playgroundID, err = runComposeOrRepoLaunch(cmd, c, source, args, name, repoFile, repoRef, githubAccount, githubInstallationID, hostIdentifier, jobMode, createPlayground, noCreatePlayground, persistVolumes, cmd.Flags().Changed("persist-volumes"), launchRepositories, variables, envOverrides, subdomains, serviceOverrides, refs)
			default:
				err = fmt.Errorf("unsupported launch source %q", source.Kind)
			}
			if err != nil {
				return err
			}
			if wait {
				waitProgress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
				if playgroundID > 0 {
					waitProgress.Start(fmt.Sprintf("waiting for playground %d to reach running...", playgroundID))
				}
				pg, err := waitForCreatedPlayground(c, playgroundID, waitTimeout, func(status string) {
					waitProgress.Update(fmt.Sprintf("status: %s", status))
				})
				waitProgress.Stop()
				if err != nil {
					return err
				}
				if pg != nil && effectiveOutput() == "table" {
					printPlaygroundDetails(pg)
					return nil
				}
				result = mergeWaitedPlaygroundResult(result, pg)
			}
			outputJSON(result)
			return nil
		},
	}

	cmd.Flags().StringVar(&envPackSelection, "env-pack-attachments", "", "Ordered ENV pack attachments as a JSON array or @file (Enterprise; [] attaches none, omitted/null inherits)")
	cmd.Flags().StringVar(&template, "template", "", "Template ID or name")
	cmd.Flags().StringVar(&templateVersion, "template-version", "", "Exact template version ID")
	stopDeadlineFlag(cmd)
	cmd.Flags().StringVar(&spec, "spec", "", "Spec ID or name")
	cmd.Flags().StringVar(&compose, "compose", "", "Docker Compose or Fibe YAML content, or @path")
	cmd.Flags().StringVar(&repo, "repo", "", "GitHub repository as owner/repo, owner/repo@ref, or URL")
	cmd.Flags().StringVar(&name, "name", "", "Playground or Spec name")
	cmd.Flags().StringVar(&host, "host", "", "Target Host ID or name (inferred from FIBE_HOST_ID or sole launchable Host when omitted)")
	cmd.Flags().Int64Var(&version, "version", 0, "Template version number when --template is used (omitted uses latest)")
	cmd.Flags().StringVar(&repoFile, "file", "", "Config file path inside the GitHub repository")
	cmd.Flags().StringVar(&repoRef, "ref", "", "Git branch, tag, or commit for Repository config")
	cmd.Flags().StringVar(&githubAccount, "github-account", "", "GitHub App installation account owner")
	cmd.Flags().Int64Var(&githubInstallationID, "github-installation-id", 0, "GitHub App installation ID")
	cmd.Flags().BoolVar(&jobMode, "job-mode", false, "Create as a job-mode Task for Compose or Repository sources (Enterprise)")
	cmd.Flags().BoolVar(&createPlayground, "create-playground", false, "Force Playground creation for Compose or Repository sources")
	cmd.Flags().BoolVar(&noCreatePlayground, "no-create-playground", false, "Create only the Spec for Compose or Repository sources")
	cmd.Flags().BoolVar(&persistVolumes, "persist-volumes", false, "Persist Docker volumes across Playground recreations")
	cmd.Flags().BoolVar(&wait, "wait", false, "Wait for created Playground to reach running")
	cmd.Flags().DurationVar(&waitTimeout, "wait-timeout", 10*time.Minute, "Maximum wait duration (requires --wait)")
	cmd.Flags().StringArrayVar(&launchVars, "var", nil, "Template variable override as key=value (repeatable)")
	cmd.Flags().StringArrayVar(&launchRepositories, "repository", nil, "Map private Git repository to Repository ID or name for Compose or Repository sources")
	cmd.Flags().StringArrayVar(&envFlags, "env", nil, "Runtime environment override as KEY=VALUE (repeatable)")
	cmd.Flags().StringArrayVar(&subdomainFlags, "subdomain", nil, "Service subdomain override as SERVICE=SUBDOMAIN (repeatable)")
	cmd.Flags().StringArrayVar(&serviceFlags, "service", nil, "Runtime service override as SERVICE.FIELD=VALUE (repeatable)")
	return cmd
}

func mergeWaitedPlaygroundResult(result any, pg *fibe.Playground) any {
	if pg == nil {
		return result
	}
	switch typed := result.(type) {
	case *fibe.Playground:
		return pg
	case *fibe.GreenfieldResult:
		typed.Playground = pg
		return typed
	default:
		return result
	}
}

func runTemplateLaunch(c *fibe.Client, installation int64, template, name, host string, version int64, persistVolumes bool, persistChanged bool, variables map[string]any, env map[string]string, subdomains map[string]string, services map[string]*fibe.ServiceConfig, envPacks ...*[]fibe.EnvPackAttachmentInput) (*fibe.LaunchResult, int64, error) {
	params := &fibe.ImportTemplateLaunchParams{
		EnvPackAttachments: firstLaunchEnvPacks(envPacks),
		HostIdentifier:     host,
		Name:               name,
		Variables:          variables,
		EnvOverrides:       env,
		ServiceSubdomains:  subdomains,
		Services:           serviceConfigMapAny(services),
	}
	if version > 0 {
		params.Version = &version
	}
	if persistChanged {
		params.PersistVolumes = &persistVolumes
	}
	if installation > 0 {
		params.GitHubInstallationID = &installation
	}
	result, err := c.ImportTemplates.LaunchWithParamsByIdentifier(ctx(), template, params)
	if err != nil {
		return nil, 0, err
	}
	if result.ID <= 0 {
		return nil, 0, fmt.Errorf("template launch response is missing its Playground admission ID")
	}
	return result, result.ID, nil
}

func runTemplateVersionLaunch(c *fibe.Client, installation int64, templateVersion, name, host string, persistVolumes bool, persistChanged bool, variables map[string]any, env map[string]string, subdomains map[string]string, services map[string]*fibe.ServiceConfig, envPacks ...*[]fibe.EnvPackAttachmentInput) (*fibe.GreenfieldResult, int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(templateVersion), 10, 64)
	if err != nil || id <= 0 {
		return nil, 0, fmt.Errorf("--template-version must be a positive integer ID")
	}
	params := &fibe.GreenfieldCreateParams{
		EnvPackAttachments: firstLaunchEnvPacks(envPacks),
		Name:               name,
		TemplateVersionID:  &id,
		HostIdentifier:     host,
		Variables:          variables,
		EnvOverrides:       env,
		ServiceSubdomains:  subdomains,
		Services:           serviceConfigMapAny(services),
	}
	if persistChanged {
		params.PersistVolumes = &persistVolumes
	}
	if installation > 0 {
		params.GitHubInstallationID = &installation
	}
	result, err := c.Greenfield.Create(ctx(), params)
	if err != nil {
		return nil, 0, err
	}
	var playgroundID int64
	if result.Playground != nil {
		playgroundID = result.Playground.ID
	}
	return result, playgroundID, nil
}

func runSpecLaunch(cmd *cobra.Command, c *fibe.Client, spec, name, host string, services map[string]*fibe.ServiceConfig, envPacks ...*[]fibe.EnvPackAttachmentInput) (*fibe.Playground, int64, error) {
	if name == "" {
		return nil, 0, fmt.Errorf("required field 'name' not set")
	}
	var stop *time.Time
	if err := readStopDeadline(cmd, &stop); err != nil {
		return nil, 0, err
	}
	ps, err := c.Specs.GetByIdentifier(ctx(), spec)
	if err != nil {
		return nil, 0, err
	}
	if err := validateServiceOverrideNames(specServiceNames(ps), services); err != nil {
		return nil, 0, err
	}
	params := &fibe.PlaygroundCreateParams{
		StopsAt:            stop,
		EnvPackAttachments: firstLaunchEnvPacks(envPacks),
		Name:               name,
		SpecIdentifier:     spec,
		HostIdentifier:     host,
		Services:           services,
	}
	result, err := c.Playgrounds.Create(ctx(), params)
	if err != nil {
		return nil, 0, err
	}
	return result, result.ID, nil
}

func runComposeOrRepoLaunch(cmd *cobra.Command, c *fibe.Client, source launchSource, args []string, name, repoFile, repoRef, githubAccount string, githubInstallationID int64, host string, jobMode, createPlayground, noCreatePlayground, persistVolumes, persistChanged bool, launchRepositories []string, variables map[string]any, env map[string]string, subdomains map[string]string, services map[string]*fibe.ServiceConfig, envPacks ...*[]fibe.EnvPackAttachmentInput) (*fibe.LaunchResult, int64, error) {
	params := &fibe.LaunchParams{
		EnvPackAttachments: firstLaunchEnvPacks(envPacks), Name: name, HostIdentifier: host}
	if source.Kind == launchSourceCompose {
		params.ComposeYAML = source.Value // Explicit @file input was resolved before Host lookup.
		if params.ComposeYAML == "" && len(rawPayload) > 0 {
			params.ComposeYAML = string(rawPayload)
		}
	}
	if source.Kind == launchSourceRepo {
		params.RepositoryURL = source.Value
	}
	if cmd.Flags().Changed("file") {
		params.ConfigPath = repoFile
	}
	if cmd.Flags().Changed("ref") {
		params.GitHubRef = repoRef
	}
	if cmd.Flags().Changed("github-account") {
		params.GitHubAccount = githubAccount
	}
	if cmd.Flags().Changed("github-installation-id") && githubInstallationID > 0 {
		id := githubInstallationID
		params.GitHubInstallationID = &id
	}
	if cmd.Flags().Changed("job-mode") {
		params.JobMode = &jobMode
	}
	if cmd.Flags().Changed("create-playground") {
		v := createPlayground
		params.CreatePlayground = &v
	}
	if cmd.Flags().Changed("no-create-playground") {
		v := !noCreatePlayground
		params.CreatePlayground = &v
	}
	if persistChanged {
		v := persistVolumes
		params.PersistVolumes = &v
	}
	params.EnvOverrides = env
	params.ServiceSubdomains = subdomains
	params.Services = serviceConfigMapAny(services)
	params.Variables = mapStringAnyToString(variables)
	if err := applyLaunchRepositories(params, launchRepositories); err != nil {
		return nil, 0, err
	}
	if source.Kind == launchSourceRepo {
		repoRequest, err := resolveGitHubRepoRequest(cmd, c, nil, githubRepoRequestOptions{
			ExistingURL:            params.RepositoryURL,
			ExistingName:           params.Name,
			ExistingRef:            params.GitHubRef,
			ExistingConfigPath:     params.ConfigPath,
			ExistingAccount:        params.GitHubAccount,
			ExistingInstallationID: params.GitHubInstallationID,
			FlagRef:                repoRef,
			FlagFile:               repoFile,
			FlagAccount:            githubAccount,
			FlagInstallationID:     githubInstallationID,
		})
		if err != nil {
			return nil, 0, err
		}
		if repoRequest != nil {
			params.RepositoryURL = repoRequest.URL
			params.Name = repoRequest.Name
			params.GitHubRef = repoRequest.Ref
			params.ConfigPath = repoRequest.ConfigPath
			params.GitHubAccount = repoRequest.Account
			params.GitHubInstallationID = repoRequest.GitHubInstallationID
		}
	}
	if params.Name == "" {
		return nil, 0, fmt.Errorf("required field 'name' not set")
	}
	if params.ComposeYAML != "" {
		if err := validateServiceOverrideNames(composeServiceNames(params.ComposeYAML), services); err != nil {
			return nil, 0, err
		}
	}
	result, err := c.Launch.Create(ctx(), params)
	if err != nil {
		return nil, 0, err
	}
	return result, result.PlaygroundID, nil
}

func applyLaunchRepositories(params *fibe.LaunchParams, values []string) error {
	if len(values) == 0 {
		return nil
	}
	params.RepositoryMappings = make(map[string]int64)
	params.RepositoryMappingIdentifiers = make(map[string]string)
	for _, value := range values {
		key, target, ok := strings.Cut(value, "=")
		key, target = strings.TrimSpace(key), strings.TrimSpace(target)
		if !ok || key == "" || target == "" || strings.Contains(target, "=") {
			return fmt.Errorf("--repository expects REPOSITORY=ID_OR_NAME with nonempty values")
		}
		if _, exists := params.RepositoryMappings[key]; exists {
			return fmt.Errorf("--repository repeats mapping for %q", key)
		}
		if _, exists := params.RepositoryMappingIdentifiers[key]; exists {
			return fmt.Errorf("--repository repeats mapping for %q", key)
		}
		if id, err := strconv.ParseInt(target, 10, 64); err == nil {
			if id <= 0 {
				return fmt.Errorf("--repository numeric target must be a positive ID")
			}
			params.RepositoryMappings[key] = id
		} else {
			if strings.Trim(target, "+-0123456789") == "" {
				return fmt.Errorf("--repository numeric target must be a positive ID")
			}
			params.RepositoryMappingIdentifiers[key] = target
		}
	}
	return nil
}

func validateLaunchSourceFlags(cmd *cobra.Command, kind launchSourceKind) error {
	if cmd.Flags().Changed("stops-at") && kind != launchSourceSpec {
		return fmt.Errorf("--stops-at requires --spec")
	}
	for _, name := range []string{"version", "var", "env", "subdomain", "persist-volumes", "repository", "job-mode", "create-playground", "no-create-playground", "file", "ref", "github-account", "github-installation-id"} {
		if !cmd.Flags().Changed(name) {
			continue
		}
		allowed := false
		switch name {
		case "github-installation-id":
			allowed = kind == launchSourceTemplate || kind == launchSourceTemplateVersion || kind == launchSourceRepo
		case "version":
			allowed = kind == launchSourceTemplate
		case "var", "env", "subdomain", "persist-volumes":
			allowed = kind != launchSourceSpec
		case "repository", "job-mode", "create-playground", "no-create-playground":
			allowed = kind == launchSourceCompose || kind == launchSourceRepo
		default:
			allowed = kind == launchSourceRepo
		}
		if !allowed {
			return fmt.Errorf("--%s is not supported for %s launch sources; existing Spec runtime overrides use --service", name, kind)
		}
	}
	return nil
}

func mapStringAnyToString(values map[string]any) map[string]string {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]string, len(values))
	for key, value := range values {
		out[key] = fmt.Sprint(value)
	}
	return out
}

func firstLaunchEnvPacks(refs []*[]fibe.EnvPackAttachmentInput) *[]fibe.EnvPackAttachmentInput {
	if len(refs) == 0 {
		return nil
	}
	return refs[0]
}
func parseLaunchEnvPacks(value string, supplied bool) (*[]fibe.EnvPackAttachmentInput, error) {
	if !supplied {
		return nil, nil
	}
	data := []byte(value)
	if strings.HasPrefix(value, "@") {
		var err error
		data, err = os.ReadFile(strings.TrimPrefix(value, "@"))
		if err != nil {
			return nil, err
		}
	}
	var refs []fibe.EnvPackAttachmentInput
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&refs); err != nil {
		return nil, fmt.Errorf("env-pack-attachments: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return nil, fmt.Errorf("env-pack-attachments must contain one JSON array or null")
	}
	if refs == nil {
		return nil, nil
	}
	if err := (&fibe.EnvPackAttachmentsParams{Attachments: &refs}).Validate(); err != nil {
		return nil, err
	}
	return &refs, nil
}
