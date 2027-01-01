package mcpserver

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/localplaygrounds"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerGreenfieldTools() {
	s.addTool(&toolImpl{
		name: "fibe_greenfield_create", routes: "GreenfieldService.Create", description: "Create one or more Git repositories and Fibe Repositories, an app-owned template version, and a deployed Playground, wait until it is running, and link it locally.", tier: tierGreenfield,
		annotations: toolAnnotations{Idempotent: false},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			params, waitTimeout, err := greenfieldArgsWithClient(ctx, c, args)
			if err != nil {
				return nil, err
			}

			result, err := c.Greenfield.Create(ctx, params)
			if err != nil {
				return nil, err
			}
			if result.Playground == nil || result.Playground.ID == 0 {
				return nil, fmt.Errorf("greenfield create did not return a playground id")
			}

			if waitTimeout > 0 {
				waitArgs := map[string]any{
					"id_or_name": result.Playground.ID,
					"status":     "running",
					"timeout":    waitTimeout.String(),
					"interval":   "3s",
				}
				if _, err := s.runWait(ctx, c, waitArgs); err != nil {
					return nil, err
				}
			}
			pg, err := c.Playgrounds.Get(ctx, result.Playground.ID)
			if err != nil {
				return nil, err
			}
			result.Playground = pg

			link, err := localplaygrounds.Link(greenfieldTarget(result), "", c.BaseURL())
			if err != nil {
				result.Link = nil
			} else {
				result.Link = link
			}

			return result, nil
		},
	}, mcp.NewTool("fibe_greenfield_create",
		mcp.WithDescription("Create a greenfield app in one call: Git repositories and Fibe Repositories, an app-owned template version, a deployed Playground, wait until running, and link it locally in PLAYGROUNDS_DIR (fallback: /app/playground)."),
		mcp.WithString("name", mcp.Description("Repository/app name; must be unique. Optional when repository_url is provided (inferred from the repository name).")),
		mcp.WithString("template_id_or_name", mcp.Description("Template ID or name to use. Optional; defaults to the base template.")),
		mcp.WithNumber("template_version_id", mcp.Description("Exact template version ID to use. Optional; cannot be combined with template_id_or_name or version.")),
		mcp.WithString("version", mcp.Description("Template version tag or number for template_id_or_name, for example v1. Optional; defaults to the latest available version.")),
		mcp.WithString("template_body", mcp.Description("Template YAML body to use directly. Optional; cannot be combined with template_id_or_name, template_version_id, or version.")),
		mcp.WithString("template_body_path", mcp.Description("Absolute local path to a template YAML file (local MCP only). Optional; cannot be combined with template_body, template_id_or_name, template_version_id, or version.")),
		mcp.WithString("repository_url", mcp.Description("GitHub repository as owner/repo, owner/repo@ref, or https://github.com/owner/repo. Optional alternative to template inputs.")),
		mcp.WithString("config_path", mcp.Description("Config file path inside the GitHub repository. Optional; defaults to fibe.yml, fibe.yaml, docker-compose.yml, or docker-compose.yaml.")),
		mcp.WithString("github_ref", mcp.Description("Git branch, tag, or commit for the config file. Optional.")),
		mcp.WithString("github_account", mcp.Description("GitHub App installation account owner to use when multiple installations are connected.")),
		mcp.WithNumber("github_installation_id", mcp.Description("GitHub App installation ID to use when multiple installations are connected.")),
		mcp.WithString("git_provider", mcp.Description("Destination Git provider: gitea or github. Optional; the installation chooses a provider when omitted.")),
		mcp.WithBoolean("private", mcp.Description("Create the destination repository as private. Optional; Fibe defaults Gitea greenfield repositories to private.")),
		mcp.WithString("host_id_or_name", mcp.Description("Target Host ID or name. Optional; defaults to FIBE_HOST_ID or the sole launchable Host.")),
		mcp.WithObject("variables", mcp.Description("Template variables map, for example {\"app_name\":\"Tower\"}. Optional.")),
		mcp.WithObject("service_subdomains", mcp.Description("Exposed service subdomain overrides, for example {\"app\":\"my-app\",\"admin\":\"my-app-admin\"}. Optional.")),
		mcp.WithString("wait_timeout", mcp.Description("Maximum wait duration such as 10m (default: 10m). Optional.")),
	))
}

func greenfieldArgs(args map[string]any) (*fibe.GreenfieldCreateParams, time.Duration, error) {
	return greenfieldArgsWithClient(context.Background(), nil, args)
}

func greenfieldArgsWithClient(ctx context.Context, c *fibe.Client, args map[string]any) (*fibe.GreenfieldCreateParams, time.Duration, error) {
	name := argString(args, "name")
	if argString(args, "template_body") != "" && argString(args, "template_body_path") != "" {
		return nil, 0, fmt.Errorf("pass only one of template_body or template_body_path")
	}

	var private *bool
	if _, ok := args["private"]; ok {
		value := argBool(args, "private")
		private = &value
	}

	var templateID *int64
	templateIdentifier := argString(args, "template_id_or_name")
	if id, ok := argInt64(args, "template_id_or_name"); ok && id > 0 {
		templateID = &id
		if templateIdentifier == "" {
			templateIdentifier = strconv.FormatInt(id, 10)
		}
	}
	var templateVersionID *int64
	if id, ok := argInt64(args, "template_version_id"); ok && id > 0 {
		templateVersionID = &id
	}
	version := argString(args, "version")
	if version != "" && templateID == nil && templateIdentifier == "" {
		return nil, 0, fmt.Errorf("version requires template_id_or_name")
	}
	if templateVersionID != nil && (templateID != nil || templateIdentifier != "" || version != "") {
		return nil, 0, fmt.Errorf("template_version_id cannot be combined with template_id_or_name or version")
	}
	templateBody, err := readInlineOrPathTextArgOptional(args, "template_body", "template_body_path")
	if err != nil {
		return nil, 0, err
	}
	if templateBody != "" && (templateID != nil || templateIdentifier != "" || templateVersionID != nil || version != "") {
		return nil, 0, fmt.Errorf("template_body cannot be combined with template_id_or_name, template_version_id, or version")
	}
	var installation *int64
	repoArgs := args
	if firstStringArg(args, "repository_url", "repository", "repo") == "" {
		if _, present := args["github_installation_id"]; present {
			id, ok := argInt64(args, "github_installation_id")
			if !ok || id <= 0 {
				return nil, 0, fmt.Errorf("github_installation_id must be a positive integer")
			}
			installation = &id
			repoArgs = maps.Clone(args)
			delete(repoArgs, "github_installation_id")
		}
	}
	repoRequest, err := resolveMCPGitHubRepoRequest(ctx, c, repoArgs, name)
	if err != nil {
		return nil, 0, err
	}
	if repoRequest != nil {
		if templateBody != "" || templateID != nil || templateIdentifier != "" || templateVersionID != nil || version != "" {
			return nil, 0, fmt.Errorf("repository_url cannot be combined with template_body, template_id_or_name, template_version_id, or version")
		}
		name = repoRequest.Name
	}
	if name == "" {
		return nil, 0, fmt.Errorf("required field 'name' not set")
	}

	hostID, hostIdentifier, err := resolveMCPHost(ctx, c, args)
	if err != nil {
		return nil, 0, err
	}

	timeout := parseDuration(argString(args, "wait_timeout"), 10*time.Minute)

	params := &fibe.GreenfieldCreateParams{
		Name:                 name,
		GitHubInstallationID: installation,
		TemplateID:           templateID,
		TemplateIdentifier:   templateIdentifier,
		TemplateVersionID:    templateVersionID,
		Version:              version,
		TemplateBody:         templateBody,
		GitProvider:          argString(args, "git_provider"),
		Private:              private,
		HostID:               hostID,
		HostIdentifier:       hostIdentifier,
		Variables:            greenfieldVariables(args["variables"]),
		ServiceSubdomains:    greenfieldStringMap(args["service_subdomains"]),
	}
	if repoRequest != nil {
		params.RepositoryURL = repoRequest.URL
		params.ConfigPath = repoRequest.ConfigPath
		params.GitHubRef = repoRequest.Ref
		params.GitHubAccount = repoRequest.Account
		params.GitHubInstallationID = repoRequest.GitHubInstallationID
	}
	return params, timeout, nil
}

func parseHostIDEnv() (int64, error) {
	raw := strings.TrimSpace(os.Getenv("FIBE_HOST_ID"))
	if raw == "" {
		return 0, fmt.Errorf("host_id is required when the current Host is not available (FIBE_HOST_ID is not set)")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("FIBE_HOST_ID must be a positive integer")
	}
	return id, nil
}

func greenfieldVariables(raw any) map[string]any {
	out := map[string]any{}
	values, ok := raw.(map[string]any)
	if !ok {
		return out
	}
	for key, value := range values {
		normalized := normalizeVariableKey(key)
		if normalized != "" {
			out[normalized] = value
		}
	}
	return out
}

func greenfieldStringMap(raw any) map[string]string {
	out := map[string]string{}
	values, ok := raw.(map[string]any)
	if !ok {
		return out
	}
	for key, value := range values {
		normalized := normalizeVariableKey(key)
		item := strings.TrimSpace(fmt.Sprint(value))
		if normalized != "" && item != "" && item != "<nil>" {
			out[normalized] = item
		}
	}
	return out
}

func normalizeVariableKey(key string) string {
	return strings.TrimLeft(strings.TrimSpace(key), "-")
}

func readInlineOrPathTextArgOptional(args map[string]any, inlineKey, pathKey string) (string, error) {
	if argString(args, inlineKey) == "" && argString(args, pathKey) == "" {
		return "", nil
	}
	return readInlineOrPathTextArg(args, inlineKey, pathKey)
}

func greenfieldTarget(result *fibe.GreenfieldResult) string {
	if result.Playground != nil && result.Playground.SpecName != nil && *result.Playground.SpecName != "" {
		return *result.Playground.SpecName
	}
	if result.Spec != nil && result.Spec.Name != "" {
		return result.Spec.Name
	}
	if result.Playground != nil && result.Playground.Name != "" {
		return result.Playground.Name
	}
	return result.Name
}
