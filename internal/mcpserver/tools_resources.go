package mcpserver

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/resourceschema"
	"github.com/mark3labs/mcp-go/mcp"
)

type flatResourceTool struct {
	list           func(context.Context, *fibe.Client, map[string]any) (any, error)
	get            func(context.Context, *fibe.Client, string) (any, error)
	getWithArgs    func(context.Context, *fibe.Client, map[string]any) (any, error)
	delete         func(context.Context, *fibe.Client, string) error
	deleteWithArgs func(context.Context, *fibe.Client, map[string]any) error
}

func (s *Server) registerResourceTools() {
	resources := flatResourceTools()
	listResourceSelectors := resourceschema.CanonicalResourcesForOperation("list")
	getResourceSelectors := resourceschema.CanonicalResourcesForOperation("get")
	deleteResourceSelectors := resourceschema.CanonicalResourcesForOperation("delete")

	s.addTool(&toolImpl{
		name: "fibe_resource_list", routes: "-",
		description: "List a supported Fibe resource. Use fibe_schema with resource=list to discover resource names, aliases, and list parameters.",
		tier:        tierBase,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			name, rt, err := resolveFlatResource(resources, args, "list")
			if err != nil {
				return nil, err
			}
			if _, _, err := resourceschema.ValidatePayload(name, "list", canonicalResourceArgs(args, name)); err != nil {
				return nil, err
			}
			params, err := resourceParams(args)
			if err != nil {
				return nil, err
			}
			return rt.list(ctx, c, params)
		},
	}, mcp.NewTool("fibe_resource_list",
		mcp.WithDescription("List a supported Fibe resource. Use fibe_schema with resource=list to discover resource names, aliases, and list parameters."),
		mcp.WithString("resource", mcp.Required(), mcp.Enum(listResourceSelectors...), mcp.Description("Canonical resource name or explicit alias, for example playground, spec, repository, or api_key.")),
		mcp.WithObject("params", mcp.Description("Resource-specific list filters. Inspect with fibe_schema using the target resource and operation \"list\".")),
	))

	s.addTool(&toolImpl{
		name: "fibe_resource_watch", routes: "-",
		description: "Watch supported Fibe resource events (currently supports agent resources).",
		tier:        tierBase,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			resource := argString(args, "resource")
			canonical, ok := resourceschema.CanonicalResource(resource)
			if !ok {
				return nil, fmt.Errorf("unknown resource %q", resource)
			}
			if _, _, _, ok := resourceschema.SchemaFor(canonical, "watch"); !ok {
				return nil, fmt.Errorf("resource %q does not support watch", canonical)
			}
			if _, _, err := resourceschema.ValidatePayload(canonical, "watch", canonicalResourceArgs(args, canonical)); err != nil {
				return nil, err
			}
			return s.runResourceWatch(ctx, c, canonical, args)
		},
	}, mcp.NewTool("fibe_resource_watch",
		mcp.WithDescription("Watch supported Fibe resource events (currently supports agent resources)."),
		mcp.WithString("resource", mcp.Required(), mcp.Enum(resourceschema.CanonicalResourcesForOperation("watch")...), mcp.Description("Canonical resource name (aliases also accepted at runtime).")),
		mcp.WithNumber("max_events", mcp.Description("Stop after this many events (default: 25).")),
		mcp.WithString("duration", mcp.Description("Maximum watch duration such as 30s or 5m (default: 30s, max: 30m).")),
	))

	s.addTool(&toolImpl{
		name: "fibe_resource_get", routes: "-",
		description: "Get a supported Fibe resource by ID, by name for named resources, or by key for secrets. Playground reads include service_urls and service runtime status. Secret and job_env reads do not reveal plaintext values; artefact_attachment and agent_attachment return base64-encoded file content.",
		tier:        tierBase,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			name, rt, err := resolveFlatResource(resources, args, "get")
			if err != nil {
				return nil, err
			}
			if _, ok := args["reveal"]; ok {
				return nil, fmt.Errorf("field 'reveal' is not supported by fibe_resource_get")
			}
			if _, _, err := resourceschema.ValidatePayload(name, "get", canonicalResourceArgs(args, name)); err != nil {
				return nil, err
			}
			if rt.getWithArgs != nil {
				return rt.getWithArgs(ctx, c, args)
			}
			identifier, err := resourceIdentifierArg(name, args)
			if err != nil {
				return nil, err
			}
			return rt.get(ctx, c, identifier)
		},
	}, mcp.NewTool("fibe_resource_get",
		mcp.WithDescription("Get a supported Fibe resource by ID, by name for named resources, or by key for secrets. Playground reads include service_urls and service runtime status. Secret and job_env reads do not reveal plaintext values; artefact_attachment and agent_attachment return base64-encoded file content."),
		mcp.WithString("resource", mcp.Required(), mcp.Enum(getResourceSelectors...), mcp.Description("Canonical resource name or explicit alias, for example playground, artefact, artefact_attachment, spec, repository, or webhook.")),
		mcp.WithNumber("id", mcp.Description("Numeric ID of the selected resource.")),
		mcp.WithString("id_or_name", mcp.Description("Numeric ID or name for named resources.")),
		mcp.WithString("id_or_key", mcp.Description("Numeric ID or key for secrets.")),
		mcp.WithString("agent_id_or_name", mcp.Description("Agent ID or name for Agent-scoped reads such as agent_attachment and agent_poke.")),
		mcp.WithString("filename", mcp.Description("Runtime filename for Agent-scoped reads such as agent_attachment.")),
		mcp.WithString("conversation_id", mcp.Description("Runtime conversation or thread ID for Agent-scoped reads such as agent_attachment.")),
		mcp.WithString("save_to_path", mcp.Description("Optional absolute local file path to save artefact_attachment or agent_attachment bytes instead of returning content_base64 (local MCP only).")),
	))

	s.addTool(&toolImpl{
		name: "fibe_resource_delete", routes: "-",
		description: "Delete a supported Fibe resource by ID, by name for named resources, or by key for secrets.",
		tier:        tierBase,
		annotations: toolAnnotations{Destructive: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			name, rt, err := resolveFlatResource(resources, args, "delete")
			if err != nil {
				return nil, err
			}
			validationArgs := canonicalResourceArgs(args, name)
			delete(validationArgs, "confirm")
			if _, _, err := resourceschema.ValidatePayload(name, "delete", validationArgs); err != nil {
				return nil, err
			}
			if rt.deleteWithArgs != nil {
				if err := rt.deleteWithArgs(ctx, c, args); err != nil {
					return nil, err
				}
				return deletedResourceResultFromArgs(name, args), nil
			}
			identifier, err := resourceIdentifierArg(name, args)
			if err != nil {
				return nil, err
			}
			if err := rt.delete(ctx, c, identifier); err != nil {
				return nil, err
			}
			return deletedResourceResult(name, identifier), nil
		},
	}, mcp.NewTool("fibe_resource_delete",
		mcp.WithDescription("Delete a supported Fibe resource by ID, by name for named resources, or by key for secrets."),
		mcp.WithString("resource", mcp.Required(), mcp.Enum(deleteResourceSelectors...), mcp.Description("Canonical resource name or explicit alias, for example playground, spec, repository, or api_key.")),
		mcp.WithNumber("id", mcp.Description("Numeric ID of the selected resource.")),
		mcp.WithString("id_or_name", mcp.Description("Numeric ID or name for named resources.")),
		mcp.WithString("id_or_key", mcp.Description("Numeric ID or key for secrets.")),
		mcp.WithString("agent_id_or_name", mcp.Description("Agent ID or name for Agent-scoped deletes such as agent_poke.")),
		mcp.WithString("template_id_or_name", mcp.Description("Template ID or name for template-scoped deletes such as template_version.")),
		mcp.WithBoolean("confirm", mcp.Description("Must be true unless the MCP server runs with --yolo.")),
	))
}

// flatResourceRoutes maps the selectors in flatResourceTools to their SDK operations.
var flatResourceRoutes = map[string]operationRoutes{
	"agent.delete":            "AgentService.DeleteByIdentifier",
	"agent.get":               "AgentService.GetByIdentifier",
	"agent.list":              "AgentService.List",
	"agent.watch":             "GET:/cable",
	"agent_attachment.get":    "AgentService.DownloadAttachmentByIdentifier",
	"agent_poke.delete":       "AgentService.DeletePokeByIdentifier",
	"agent_poke.get":          "AgentService.GetPokeByIdentifier",
	"agent_poke.list":         "AgentService.ListPokesByIdentifier",
	"api_key.delete":          "APIKeyService.Delete",
	"api_key.list":            "APIKeyService.List",
	"artefact.get":            "ArtefactService.GetByIdentifier",
	"artefact.list":           "ArtefactService.ListAll",
	"artefact_attachment.get": "ArtefactService.DownloadByIdentifier",
	"audit_log.list":          "AuditLogService.List",
	"category.list":           "TemplateCategoryService.List",
	"env_pack.delete":         "EnvPackService.Delete",
	"env_pack.get":            "EnvPackService.Get",
	"env_pack.list":           "EnvPackService.List",
	"host.delete":             "HostService.DeleteByIdentifier",
	"host.get":                "HostService.GetByIdentifier",
	"host.list":               "HostService.List",
	"job_env.delete":          "JobEnvService.Delete",
	"job_env.get":             "JobEnvService.Get",
	"job_env.list":            "JobEnvService.List",
	"memory.delete":           "MemoryService.Delete",
	"memory.get":              "MemoryService.Get",
	"memory.list":             "MemoryService.List",
	"playground.delete":       "PlaygroundService.DeleteByIdentifier",
	"playground.get":          "PlaygroundService.GetByIdentifier",
	"playground.list":         "PlaygroundService.List",
	"repository.delete":       "RepositoryService.DeleteByIdentifier",
	"repository.get":          "RepositoryService.GetByIdentifier",
	"repository.list":         "RepositoryService.List",
	"secret.delete":           "SecretService.DeleteByIdentifier",
	"secret.get":              "SecretService.GetByIdentifier",
	"secret.list":             "SecretService.List",
	"spec.delete":             "SpecService.DeleteByIdentifier",
	"spec.get":                "SpecService.GetByIdentifier",
	"spec.list":               "SpecService.List",
	"task.delete":             "TaskService.DeleteByIdentifier",
	"task.get":                "TaskService.GetByIdentifier",
	"task.list":               "TaskService.List",
	"template.delete":         "ImportTemplateService.DeleteByIdentifier",
	"template.get":            "ImportTemplateService.GetByIdentifier",
	"template.list":           "ImportTemplateService.List",
	"template_source.delete":  "ImportTemplateService.ClearSourceByIdentifier",
	"template_version.delete": "ImportTemplateVersionService.DeleteByTemplateIdentifier",
	"template_version.list":   "ImportTemplateService.ListVersionsByIdentifier",
	"webhook.delete":          "WebhookEndpointService.Delete",
	"webhook.get":             "WebhookEndpointService.Get",
	"webhook.list":            "WebhookEndpointService.List",
	"webhook_delivery.list":   "WebhookEndpointService.ListDeliveries",
}

func flatResourceTools() map[string]flatResourceTool {
	return map[string]flatResourceTool{
		"env_pack": {
			list: listResource[fibe.EnvPackListParams](func(ctx context.Context, c *fibe.Client, p *fibe.EnvPackListParams) (any, error) {
				return c.EnvPacks.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return nil, err
				}
				return c.EnvPacks.Get(ctx, id)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return err
				}
				return c.EnvPacks.Delete(ctx, id)
			},
		},
		"playground": {
			list: listResource[fibe.PlaygroundListParams](func(ctx context.Context, c *fibe.Client, p *fibe.PlaygroundListParams) (any, error) {
				f := false
				if p.JobMode == nil {
					p.JobMode = &f
				}
				return c.Playgrounds.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Playgrounds.GetByIdentifier(ctx, identifier)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.Playgrounds.DeleteByIdentifier(ctx, identifier)
			},
		},
		"task": {
			list: listResource[fibe.PlaygroundListParams](func(ctx context.Context, c *fibe.Client, p *fibe.PlaygroundListParams) (any, error) {
				return c.Tasks.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Tasks.GetByIdentifier(ctx, identifier)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.Tasks.DeleteByIdentifier(ctx, identifier)
			},
		},
		"agent": {
			list: listResource[fibe.AgentListParams](func(ctx context.Context, c *fibe.Client, p *fibe.AgentListParams) (any, error) {
				return c.Agents.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Agents.GetByIdentifier(ctx, identifier)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.Agents.DeleteByIdentifier(ctx, identifier)
			},
		},
		"agent_attachment": {
			getWithArgs: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				agentID, err := requiredIdentifier(args, "agent_id_or_name", "")
				if err != nil {
					return nil, err
				}
				filename := argString(args, "filename")
				body, returnedFilename, contentType, err := c.Agents.DownloadAttachmentByIdentifier(ctx, agentID, filename, &fibe.AgentDataParams{ConversationID: argString(args, "conversation_id")})
				if err != nil {
					return nil, err
				}
				defer body.Close()
				data, err := io.ReadAll(body)
				if err != nil {
					return nil, err
				}
				if returnedFilename == "" {
					returnedFilename = filename
				}
				if savePath := argString(args, "save_to_path"); savePath != "" {
					savedPath, err := writeLocalFile(savePath, data)
					if err != nil {
						return nil, err
					}
					return map[string]any{
						"resource":         "agent_attachment",
						"agent_id_or_name": agentID,
						"filename":         returnedFilename,
						"content_type":     contentType,
						"saved_path":       savedPath,
						"size":             len(data),
						"conversation_id":  argString(args, "conversation_id"),
					}, nil
				}
				return map[string]any{
					"resource":         "agent_attachment",
					"agent_id_or_name": agentID,
					"filename":         returnedFilename,
					"content_type":     contentType,
					"content_base64":   base64.StdEncoding.EncodeToString(data),
					"size":             len(data),
					"conversation_id":  argString(args, "conversation_id"),
				}, nil
			},
		},
		"agent_poke": {
			list: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				agentID, err := requiredIdentifier(args, "agent_id_or_name", "")
				if err != nil {
					return nil, err
				}
				var p fibe.AgentPokeListParams
				if err := bindArgs(args, &p); err != nil {
					return nil, err
				}
				return c.Agents.ListPokesByIdentifier(ctx, agentID, &p)
			},
			getWithArgs: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				agentID, err := requiredIdentifier(args, "agent_id_or_name", "")
				if err != nil {
					return nil, err
				}
				pokeID, err := requiredPositiveID(args, "id")
				if err != nil {
					return nil, err
				}
				return c.Agents.GetPokeByIdentifier(ctx, agentID, pokeID)
			},
			deleteWithArgs: func(ctx context.Context, c *fibe.Client, args map[string]any) error {
				agentID, err := requiredIdentifier(args, "agent_id_or_name", "")
				if err != nil {
					return err
				}
				pokeID, err := requiredPositiveID(args, "id")
				if err != nil {
					return err
				}
				return c.Agents.DeletePokeByIdentifier(ctx, agentID, pokeID)
			},
		},
		"artefact": {
			list: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				backendArgs := resourceMutationBackendPayload("artefact", "list", args)
				var p fibe.ArtefactListParams
				if err := bindArgs(backendArgs, &p); err != nil {
					return nil, err
				}
				return c.Artefacts.ListAll(ctx, &p)
			},
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Artefacts.GetByIdentifier(ctx, identifier)
			},
		},
		"artefact_attachment": {
			getWithArgs: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				identifier, err := resourceIdentifierArg("artefact_attachment", args)
				if err != nil {
					return nil, err
				}
				body, filename, contentType, err := c.Artefacts.DownloadByIdentifier(ctx, identifier)
				if err != nil {
					return nil, err
				}
				defer body.Close()
				data, err := io.ReadAll(body)
				if err != nil {
					return nil, err
				}
				if savePath := argString(args, "save_to_path"); savePath != "" {
					savedPath, err := writeLocalFile(savePath, data)
					if err != nil {
						return nil, err
					}
					return map[string]any{
						"resource":     "artefact_attachment",
						"id_or_name":   identifier,
						"filename":     filename,
						"content_type": contentType,
						"saved_path":   savedPath,
						"size":         len(data),
					}, nil
				}
				return map[string]any{
					"resource":       "artefact_attachment",
					"id_or_name":     identifier,
					"filename":       filename,
					"content_type":   contentType,
					"content_base64": base64.StdEncoding.EncodeToString(data),
					"size":           len(data),
				}, nil
			},
		},
		"spec": {
			list: listResource[fibe.SpecListParams](func(ctx context.Context, c *fibe.Client, p *fibe.SpecListParams) (any, error) {
				return c.Specs.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Specs.GetByIdentifier(ctx, identifier)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.Specs.DeleteByIdentifier(ctx, identifier)
			},
		},
		"repository": {
			list: listResource[fibe.RepositoryListParams](func(ctx context.Context, c *fibe.Client, p *fibe.RepositoryListParams) (any, error) {
				return c.Repositories.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Repositories.GetByIdentifier(ctx, identifier)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.Repositories.DeleteByIdentifier(ctx, identifier)
			},
		},
		"host": {
			list: listResource[fibe.HostListParams](func(ctx context.Context, c *fibe.Client, p *fibe.HostListParams) (any, error) {
				return c.Hosts.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Hosts.GetByIdentifier(ctx, identifier)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.Hosts.DeleteByIdentifier(ctx, identifier)
			},
		},
		"secret": {
			list: listResource[fibe.SecretListParams](func(ctx context.Context, c *fibe.Client, p *fibe.SecretListParams) (any, error) {
				return c.Secrets.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.Secrets.GetByIdentifier(ctx, identifier, false)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.Secrets.DeleteByIdentifier(ctx, identifier)
			},
		},
		"api_key": {
			list: listResource[fibe.APIKeyListParams](func(ctx context.Context, c *fibe.Client, p *fibe.APIKeyListParams) (any, error) {
				return c.APIKeys.List(ctx, p)
			}),
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return err
				}
				return c.APIKeys.Delete(ctx, id)
			},
		},
		"webhook": {
			list: listResource[fibe.WebhookEndpointListParams](func(ctx context.Context, c *fibe.Client, p *fibe.WebhookEndpointListParams) (any, error) {
				return c.WebhookEndpoints.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return nil, err
				}
				return c.WebhookEndpoints.Get(ctx, id)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return err
				}
				return c.WebhookEndpoints.Delete(ctx, id)
			},
		},
		"webhook_delivery": {
			list: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				id, ok := argInt64(args, "webhook_id")
				if !ok {
					return nil, fmt.Errorf("required field 'params.webhook_id' not set")
				}
				if id <= 0 {
					return nil, fmt.Errorf("field 'params.webhook_id' must be greater than zero")
				}
				var p fibe.ListParams
				if err := bindArgs(args, &p); err != nil {
					return nil, err
				}
				return c.WebhookEndpoints.ListDeliveries(ctx, id, &p)
			},
		},
		"template": {
			list: listResource[fibe.ImportTemplateListParams](func(ctx context.Context, c *fibe.Client, p *fibe.ImportTemplateListParams) (any, error) {
				return c.ImportTemplates.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				return c.ImportTemplates.GetByIdentifier(ctx, identifier)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				return c.ImportTemplates.DeleteByIdentifier(ctx, identifier)
			},
		},
		"template_version": {
			list: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
				identifier, err := requiredIdentifier(args, "template_id_or_name", "")
				if err != nil {
					return nil, err
				}
				var p fibe.ListParams
				if err := bindArgs(args, &p); err != nil {
					return nil, err
				}
				return c.ImportTemplates.ListVersionsByIdentifier(ctx, identifier, &p)
			},
			deleteWithArgs: func(ctx context.Context, c *fibe.Client, args map[string]any) error {
				templateIdentifier, err := requiredIdentifier(args, "template_id_or_name", "")
				if err != nil {
					return err
				}
				identifier, err := resourceIdentifierArg("template_version", args)
				if err != nil {
					return err
				}
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return err
				}
				return c.ImportTemplateVersions.DeleteByTemplateIdentifier(ctx, templateIdentifier, id)
			},
		},
		"template_source": {
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				_, err := c.ImportTemplates.ClearSourceByIdentifier(ctx, identifier)
				return err
			},
		},
		"job_env": {
			list: listResource[fibe.JobEnvListParams](func(ctx context.Context, c *fibe.Client, p *fibe.JobEnvListParams) (any, error) {
				return c.JobEnv.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return nil, err
				}
				return c.JobEnv.Get(ctx, id, false)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return err
				}
				return c.JobEnv.Delete(ctx, id)
			},
		},
		"audit_log": {
			list: listResource[fibe.AuditLogListParams](func(ctx context.Context, c *fibe.Client, p *fibe.AuditLogListParams) (any, error) {
				return c.AuditLogs.List(ctx, p)
			}),
		},
		"memory": {
			list: listResource[fibe.MemoryListParams](func(ctx context.Context, c *fibe.Client, p *fibe.MemoryListParams) (any, error) {
				return c.Memories.List(ctx, p)
			}),
			get: func(ctx context.Context, c *fibe.Client, identifier string) (any, error) {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return nil, err
				}
				return c.Memories.Get(ctx, id)
			},
			delete: func(ctx context.Context, c *fibe.Client, identifier string) error {
				id, err := parsePositiveIdentifierID(identifier, "id")
				if err != nil {
					return err
				}
				return c.Memories.Delete(ctx, id)
			},
		},
		"category": {
			list: listResource[fibe.ListParams](func(ctx context.Context, c *fibe.Client, p *fibe.ListParams) (any, error) {
				return c.TemplateCategories.List(ctx, p)
			}),
		},
	}
}

func listResource[P any](fn func(context.Context, *fibe.Client, *P) (any, error)) func(context.Context, *fibe.Client, map[string]any) (any, error) {
	return func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
		var p P
		if err := bindArgs(args, &p); err != nil {
			return nil, err
		}
		return fn(ctx, c, &p)
	}
}

func (s *Server) runResourceWatch(ctx context.Context, c *fibe.Client, resource string, args map[string]any) (any, error) {
	maxEvents := 25
	if n, ok := argInt64(args, "max_events"); ok && n > 0 {
		maxEvents = int(n)
	}
	duration := parseDuration(argString(args, "duration"), 30*time.Second)
	if duration > 30*time.Minute {
		duration = 30 * time.Minute
	}

	streamCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	events, errs := c.Cable.SubscribeResource(streamCtx, cableResourceName(resource))
	progressToken := progressTokenFromCtx(ctx)
	collected := make([]fibe.CableEvent, 0, maxEvents)

	for events != nil || errs != nil {
		select {
		case ev, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			collected = append(collected, ev)
			if progressToken != nil {
				s.sendProgress(streamCtx, progressToken, float64(len(collected)), resource+" resource event")
			}
			if maxEvents > 0 && len(collected) >= maxEvents {
				cancel()
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil && streamCtx.Err() == nil {
				return nil, err
			}
		case <-streamCtx.Done():
			return map[string]any{"resource": resource, "events": collected, "count": len(collected)}, nil
		}
	}

	return map[string]any{"resource": resource, "events": collected, "count": len(collected)}, nil
}

func cableResourceName(resource string) string {
	switch resource {
	case "agent":
		return "Agent"
	default:
		return resource
	}
}

func resolveFlatResource(resources map[string]flatResourceTool, args map[string]any, operation string) (string, flatResourceTool, error) {
	raw := argString(args, "resource")
	if raw == "" {
		return "", flatResourceTool{}, fmt.Errorf("required field 'resource' not set")
	}
	name, ok := resourceschema.CanonicalResource(raw)
	if !ok {
		return "", flatResourceTool{}, fmt.Errorf("unknown resource %q; supported flat resources: %s", raw, resourceschema.FlatResourceNamesString())
	}
	rt, ok := resources[name]
	if !ok {
		return "", flatResourceTool{}, fmt.Errorf("resource %q is not supported by generic resource tools", name)
	}
	switch operation {
	case "list":
		if rt.list == nil {
			return "", flatResourceTool{}, fmt.Errorf("resource %q does not support list", name)
		}
	case "get":
		if rt.get == nil && rt.getWithArgs == nil {
			return "", flatResourceTool{}, fmt.Errorf("resource %q does not support get", name)
		}
	case "delete":
		if rt.delete == nil && rt.deleteWithArgs == nil {
			return "", flatResourceTool{}, fmt.Errorf("resource %q does not support delete", name)
		}
	default:
		return "", flatResourceTool{}, fmt.Errorf("unsupported resource operation %q", operation)
	}
	return name, rt, nil
}

func resourceParams(args map[string]any) (map[string]any, error) {
	raw, ok := args["params"]
	if !ok || raw == nil {
		return map[string]any{}, nil
	}
	params, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("field 'params' must be an object")
	}
	return params, nil
}

func canonicalResourceArgs(args map[string]any, canonical string) map[string]any {
	out := make(map[string]any, len(args))
	for key, value := range args {
		out[key] = value
	}
	out["resource"] = canonical
	return out
}

func resourceIdentifierArg(resource string, args map[string]any) (string, error) {
	if namedResource(resource) {
		if identifier, ok := argIdentifier(args, "id_or_name", ""); ok {
			return identifier, nil
		}
		if identifier, ok := argIdentifier(args, "id", ""); ok {
			return identifier, nil
		}
		return "", fmt.Errorf("required field %q or %q not set", "id", "id_or_name")
	}
	if keyedResource(resource) {
		if identifier, ok := argIdentifier(args, "id_or_key", ""); ok {
			return identifier, nil
		}
		if identifier, ok := argIdentifier(args, "id", ""); ok {
			return identifier, nil
		}
		return "", fmt.Errorf("required field %q or %q not set", "id", "id_or_key")
	}
	id, err := requiredPositiveID(args, "id")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", id), nil
}

func deletedResourceResult(resource, identifier string) map[string]any {
	out := map[string]any{"resource": resource, "identifier": identifier, "deleted": true}
	if id, err := parsePositiveIdentifierID(identifier, "id"); err == nil {
		out["id"] = id
	}
	return out
}

func deletedResourceResultFromArgs(resource string, args map[string]any) map[string]any {
	out := map[string]any{"resource": resource, "deleted": true}
	if id, ok := argInt64(args, "id"); ok {
		out["id"] = id
	}
	if agentID := argString(args, "agent_id_or_name"); agentID != "" {
		out["agent_id_or_name"] = agentID
	} else if agentID, ok := argInt64(args, "agent_id_or_name"); ok {
		out["agent_id_or_name"] = fmt.Sprintf("%d", agentID)
	}
	return out
}
