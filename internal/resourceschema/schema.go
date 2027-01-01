package resourceschema

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/fibegg/sdk/fibe"
)

type CatalogEntry struct {
	Name       string   `json:"name"`
	Aliases    []string `json:"aliases,omitempty"`
	Operations []string `json:"operations"`
}

type resourceDef struct {
	name       string
	aliases    []string
	operations []string
	listSchema map[string]any
	get        bool
	delete     bool
}

var flatResources = []resourceDef{
	{name: "env_pack", aliases: []string{"env_packs"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.EnvPackListParams](), get: true, delete: true},
	{name: "playground", aliases: []string{"playgrounds"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.PlaygroundListParams](), get: true, delete: true},
	{name: "task", aliases: []string{"tasks"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.PlaygroundListParams](), get: true, delete: true},
	{name: "agent", aliases: []string{"agents"}, operations: []string{"list", "get", "delete", "watch"}, listSchema: listParamsSchema[fibe.AgentListParams](), get: true, delete: true},
	{name: "agent_attachment", aliases: []string{"agent_attachments", "agent_upload", "agent_uploads"}, operations: []string{"get"}, get: true},
	{name: "agent_poke", aliases: []string{"agent_pokes", "pokes"}, operations: []string{"list", "get", "delete"}, listSchema: agentPokeListParamsSchema(), get: true, delete: true},
	{name: "artefact", aliases: []string{"artefacts"}, operations: []string{"list", "get"}, listSchema: artefactListParamsSchema(), get: true},
	{name: "artefact_attachment", aliases: []string{"artefact_attachments"}, operations: []string{"get"}, get: true},
	{name: "spec", aliases: []string{"specs"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.SpecListParams](), get: true, delete: true},
	{name: "repository", aliases: []string{"repositories"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.RepositoryListParams](), get: true, delete: true},
	{name: "host", aliases: []string{"hosts"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.HostListParams](), get: true, delete: true},
	{name: "secret", aliases: []string{"secrets"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.SecretListParams](), get: true, delete: true},
	{name: "api_key", aliases: []string{"api_keys"}, operations: []string{"list", "delete"}, listSchema: listParamsSchema[fibe.APIKeyListParams](), delete: true},
	{name: "webhook", aliases: []string{"webhooks", "webhook_endpoint", "webhook_endpoints"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.WebhookEndpointListParams](), get: true, delete: true},
	{name: "webhook_delivery", aliases: []string{"webhook_deliveries"}, operations: []string{"list"}, listSchema: webhookDeliveryListParamsSchema()},
	{name: "template", aliases: []string{"templates", "import_template", "import_templates"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.ImportTemplateListParams](), get: true, delete: true},
	{name: "template_version", aliases: []string{"template_versions"}, operations: []string{"list", "delete"}, listSchema: templateVersionListParamsSchema(), delete: true},
	{name: "template_source", aliases: []string{"template_sources"}, operations: []string{"delete"}, delete: true},
	{name: "job_env", aliases: []string{"job_envs", "job_environment", "job_environments"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.JobEnvListParams](), get: true, delete: true},
	{name: "audit_log", aliases: []string{"audit_logs"}, operations: []string{"list"}, listSchema: listParamsSchema[fibe.AuditLogListParams]()},
	{name: "memory", aliases: []string{"memories"}, operations: []string{"list", "get", "delete"}, listSchema: listParamsSchema[fibe.MemoryListParams](), get: true, delete: true},
	{name: "category", aliases: []string{"categories", "template_category", "template_categories"}, operations: []string{"list"}, listSchema: listParamsSchema[fibe.ListParams]()},
}

var schemaOnlyResources = []resourceDef{
	{name: "compose", aliases: []string{"composes", "docker_compose"}},
	{name: "mutter", aliases: []string{"mutters"}},
}

var aliasToCanonical = buildAliasMap()

var registry = buildRegistry()

func Catalog() []CatalogEntry {
	resources := schemaResources()
	out := make([]CatalogEntry, 0, len(resources))
	for _, r := range resources {
		aliases := append([]string(nil), r.aliases...)
		operations := SortedOperationNames(r.name)
		out = append(out, CatalogEntry{
			Name:       r.name,
			Aliases:    aliases,
			Operations: operations,
		})
	}
	return out
}

func Registry() map[string]map[string]any {
	return registry
}

func CanonicalResource(raw string) (string, bool) {
	key := NormalizeResource(raw)
	if key == "" {
		return "", false
	}
	name, ok := aliasToCanonical[key]
	return name, ok
}

func NormalizeResource(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	raw = strings.ReplaceAll(raw, "-", "_")
	raw = strings.ReplaceAll(raw, " ", "_")
	for strings.Contains(raw, "__") {
		raw = strings.ReplaceAll(raw, "__", "_")
	}
	return raw
}

func ResourceNames() []string {
	return resourceNames(schemaResources())
}

func FlatResourceNames() []string {
	return resourceNames(flatResources)
}

func ResourceSelectors() []string {
	return resourceSelectorsFor(flatResources, func(resourceDef) bool { return true })
}

func ResourceSelectorsForOperation(operation string) []string {
	op := NormalizeResource(operation)
	return resourceSelectorsFor(flatResources, func(r resourceDef) bool {
		_, ok := registry[r.name][op]
		return ok
	})
}

func CanonicalResourcesForOperation(operation string) []string {
	op := NormalizeResource(operation)
	var names []string
	for _, r := range flatResources {
		if _, ok := registry[r.name][op]; ok {
			names = append(names, r.name)
		}
	}
	sort.Strings(names)
	return names
}

func SchemaResourceSelectors() []string {
	values := append([]string{"list"}, resourceSelectorsFor(schemaResources(), func(resourceDef) bool { return true })...)
	sort.Strings(values)
	return values
}

func CanonicalSchemaResources() []string {
	values := append([]string{"list"}, ResourceNames()...)
	sort.Strings(values)
	return values
}

func OperationNames() []string {
	seen := map[string]bool{}
	for _, ops := range registry {
		for op := range ops {
			seen[op] = true
		}
	}
	values := make([]string, 0, len(seen))
	for op := range seen {
		values = append(values, op)
	}
	sort.Strings(values)
	return values
}

func resourceSelectorsFor(resources []resourceDef, include func(resourceDef) bool) []string {
	seen := map[string]bool{}
	var values []string
	add := func(value string) {
		for _, candidate := range []string{value, strings.ReplaceAll(value, "_", "-")} {
			if candidate != "" && !seen[candidate] {
				values = append(values, candidate)
				seen[candidate] = true
			}
		}
	}
	for _, r := range resources {
		if !include(r) {
			continue
		}
		add(r.name)
		for _, alias := range r.aliases {
			add(NormalizeResource(alias))
		}
	}
	sort.Strings(values)
	return values
}

func ResourceNamesString() string {
	return strings.Join(ResourceNames(), ", ")
}

func FlatResourceNamesString() string {
	return strings.Join(FlatResourceNames(), ", ")
}

func resourceNames(resources []resourceDef) []string {
	names := make([]string, 0, len(resources))
	for _, r := range resources {
		names = append(names, r.name)
	}
	return names
}

func SchemasFor(raw string) (map[string]any, string, bool) {
	name, ok := CanonicalResource(raw)
	if !ok {
		return nil, "", false
	}
	schemas, ok := registry[name]
	return schemas, name, ok
}

func SchemaFor(rawResource, rawOperation string) (any, string, string, bool) {
	schemas, name, ok := SchemasFor(rawResource)
	if !ok {
		return nil, "", "", false
	}
	op := NormalizeResource(rawOperation)
	schema, ok := schemas[op]
	return schema, name, op, ok
}

func CommandSchemaFor(rawResource, rawOperation string) (any, string, string, bool) {
	if schema, name, op, ok := SchemaFor(rawResource, rawOperation); ok {
		return schema, name, op, true
	}
	name, ok := CanonicalResource(rawResource)
	if !ok {
		return nil, "", "", false
	}
	op := NormalizeResource(rawOperation)
	switch name + "." + op {
	case "artefact.create":
		return artefactCreateCommandSchema(), name, op, true
	default:
		return nil, name, op, false
	}
}

func CatalogResponse() map[string]any {
	return map[string]any{
		"resources": Catalog(),
	}
}

func buildAliasMap() map[string]string {
	out := map[string]string{}
	for _, r := range schemaResources() {
		out[r.name] = r.name
		for _, alias := range r.aliases {
			out[NormalizeResource(alias)] = r.name
		}
	}
	return out
}

func schemaResources() []resourceDef {
	out := make([]resourceDef, 0, len(flatResources)+len(schemaOnlyResources))
	out = append(out, flatResources...)
	out = append(out, schemaOnlyResources...)
	return out
}

func buildRegistry() map[string]map[string]any {
	out := map[string]map[string]any{
		"playground": {
			"create": map[string]any{
				"required": []string{"name", "spec_id"},
				"properties": map[string]any{
					"name":     map[string]any{"type": "string", "maxLength": 255, "description": "Playground name."},
					"spec_id":  map[string]any{"type": "integer", "description": "ID of the Spec to use."},
					"host_id":  map[string]any{"type": "integer", "description": "ID of the Host to deploy on."},
					"services": map[string]any{"type": "object", "description": "Per-service configuration overrides."},
				},
			},
			"update": map[string]any{
				"properties": map[string]any{
					"name": map[string]any{"type": "string", "maxLength": 255},
				},
			},
		},
		"agent": {
			"create": map[string]any{
				"required": []string{"name", "provider"},
				"properties": map[string]any{
					"name":        map[string]any{"type": "string", "maxLength": 255, "description": "Agent name."},
					"provider":    map[string]any{"type": "string", "enum": fibe.ValidProviders, "description": "AI provider name."},
					"api_key_id":  map[string]any{"type": "integer", "description": "Agent-accessible Fibe API key ID."},
					"description": map[string]any{"type": "string", "description": "Agent description."},
				},
			},
		},
		"spec": {
			"create": map[string]any{
				"required": []string{"name"},
				"properties": map[string]any{
					"name":               map[string]any{"type": "string", "maxLength": 255},
					"compose_template":   map[string]any{"type": "string", "description": "Docker Compose YAML template"},
					"port_overrides":     map[string]any{"type": "string", "description": "Comma-separated port overrides"},
					"service_subdomains": map[string]any{"type": "object", "description": "Subdomain mapping per service"},
				},
			},
		},
		"repository": {
			"create": map[string]any{
				"required": []string{"repository_url"},
				"properties": map[string]any{
					"name":           map[string]any{"type": "string", "maxLength": 255},
					"repository_url": map[string]any{"type": "string", "format": "uri", "description": "Git repository URL"},
					"default_branch": map[string]any{"type": "string", "description": "Default branch name"},
					"provider":       map[string]any{"type": "string", "enum": []string{"github", "gitea"}, "description": "Git provider"},
				},
			},
		},
		"host": {
			"create": map[string]any{
				"required": []string{"name", "host"},
				"properties": map[string]any{
					"name": map[string]any{"type": "string", "maxLength": 255},
					"host": map[string]any{"type": "string", "description": "SSH hostname or IP"},
					"port": map[string]any{"type": "integer", "default": 22},
					"user": map[string]any{"type": "string", "default": "root"},
				},
			},
		},
		"secret": {
			"create": map[string]any{
				"required": []string{"key", "value"},
				"properties": map[string]any{
					"key":         map[string]any{"type": "string", "maxLength": 255, "pattern": "^[a-zA-Z0-9_-]+$"},
					"value":       map[string]any{"type": "string", "maxLength": 65536},
					"description": map[string]any{"type": "string", "maxLength": 500},
				},
			},
		},
		"webhook": {
			"create": map[string]any{
				"required": []string{"url"},
				"properties": map[string]any{
					"url": map[string]any{"type": "string", "format": "uri", "description": "Endpoint URL to receive events"},
					"events": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Event types to subscribe to. Inspect fibe_schema(resource:webhook, operation:event_types) for the SDK's static enum; unknown values fail with VALIDATION_FAILED.",
						"examples": []string{
							"agent.created", "agent.updated", "agent.destroyed",
							"playground.created", "playground.status.changed", "playground.error",
							"playground.completed", "webhook.test",
						},
					},
					"secret": map[string]any{"type": "string", "description": "Shared secret for HMAC signature verification"},
				},
			},
		},
		"api_key": {
			"create": map[string]any{
				"required": []string{"label"},
				"properties": map[string]any{
					"label":      map[string]any{"type": "string", "maxLength": 255},
					"expires_at": map[string]any{"type": "string", "format": "date-time"},
					"scopes":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Permission scopes"},
				},
			},
		},
	}

	for _, r := range schemaResources() {
		if out[r.name] == nil {
			out[r.name] = map[string]any{}
		}
	}

	out["playground"]["create"] = renameIdentifierFields(paramsSchema[fibe.PlaygroundCreateParams]("name", "spec_id"), map[string]string{"spec_id": "spec_id_or_name", "host_id": "host_id_or_name"})
	out["playground"]["update"] = renameIdentifierFields(renameSchemaField(updateParamsSchemaFor[fibe.PlaygroundUpdateParams]("playground_id"), "playground_id", "id_or_name", "Playground ID or slug-safe name."), map[string]string{"spec_id": "spec_id_or_name", "host_id": "host_id_or_name"})
	out["playground"]["action"] = map[string]any{
		"type":     "object",
		"required": []string{"id_or_name", "action_type"},
		"properties": map[string]any{
			"id_or_name":  namedIdentifierSchema("id_or_name", "Playground ID or slug-safe name."),
			"action_type": map[string]any{"type": "string", "enum": fibe.ValidPlaygroundActions, "description": "Lifecycle action to perform."},
			"force":       map[string]any{"type": "boolean", "description": "Bypass normal state guards when the server permits forced execution."},
		},
	}
	playgroundSwitchTemplate := playgroundSwitchTemplateSchema()
	out["playground"]["switch_template"] = playgroundSwitchTemplate
	agentCreate := withPropertyEnum(renameIdentifierFields(paramsSchema[fibe.AgentCreateParams]("name", "provider"), map[string]string{"build_in_public_playground_id": "build_in_public_playground_id_or_name"}), "provider", fibe.ValidProviders)
	agentCreate = withPropertyEnum(agentCreate, "mode", []string{"oauth", "provider-api-key"})
	withPropertyDescription(agentCreate, "provider", "AI provider for the new Agent.")
	withPropertyDescription(agentCreate, "mode", "Agent provider authentication mode (oauth or provider-api-key). Creating an Agent does not inherit auth from another Agent; use fibe_agents_duplicate when inherited auth is required.")
	withPropertyDescription(agentCreate, "provider_api_key_mode", "Boolean toggle for provider authentication mode: true selects provider-api-key and false selects oauth, overriding mode when set. Use fibe_agents_duplicate to inherit existing auth from another Agent.")
	withPropertyDescription(agentCreate, "api_key_id", "Agent-accessible Fibe API key ID used by the Agent runtime to call the Fibe API (not an LLM provider API key).")
	out["agent"]["create"] = agentCreate
	agentUpdate := renameIdentifierFields(renameSchemaField(updateParamsSchemaFor[fibe.AgentUpdateParams]("agent_id"), "agent_id", "id_or_name", "Agent ID or name."), map[string]string{"build_in_public_playground_id": "build_in_public_playground_id_or_name"})
	withPropertyDescription(agentUpdate, "api_key_id", "Agent-accessible Fibe API key ID used by the Agent runtime to call the Fibe API (not an LLM provider API key).")
	for _, schema := range []map[string]any{agentCreate, agentUpdate} {
		prop := schema["properties"].(map[string]any)["vpn"].(map[string]any)
		prop["description"] = "Opt-in Agent private network. Use provider tailscale (auth_key), netbird (setup_key, optional options.management_url), zerotier (options.network_id), or wireguard (config). Each credentials field takes {secret_id: string} in Enterprise or {value: string}. Prefer Secret references. Set vpn to null on update to disconnect."
		prop["required"] = []string{"provider"}
		nested := prop["properties"].(map[string]any)
		nested["provider"] = map[string]any{"type": "string", "minLength": 1}
		nested["credentials"] = map[string]any{"type": "object", "additionalProperties": structSchema(reflect.TypeOf(fibe.VPNCredential{}))}
		nested["options"] = map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}}
	}
	agentUpdate["properties"].(map[string]any)["vpn"].(map[string]any)["type"] = []string{"object", "null"}
	out["agent"]["update"] = agentUpdate
	out["agent"]["restart_chat"] = resourceActionIDSchema("id_or_name", "Agent ID or name whose active chat runtime should be restarted.")
	out["agent"]["upload_attachment"] = agentUploadAttachmentSchema()
	out["agent"]["watch"] = resourceWatchSchema("agent")
	out["agent_poke"]["create"] = agentPokeCreateSchema()
	out["agent_poke"]["update"] = agentPokeUpdateSchema()
	out["mutter"]["create"] = mutterCreateSchema()
	out["spec"]["create"] = withSpecConfigSchemas(paramsSchema[fibe.SpecCreateParams]("name", "base_compose_yaml"))
	out["spec"]["update"] = withSpecConfigSchemas(renameSchemaField(updateParamsSchemaFor[fibe.SpecUpdateParams]("spec_id"), "spec_id", "id_or_name", "Spec ID or slug-safe name."))
	repoCreate := withPropertyEnum(paramsSchema[fibe.RepositoryCreateParams]("repository_url"), "provider", []string{"github", "gitea"})
	withPropertyDescription(repoCreate, "provider", "Git hosting provider: github or gitea (Community supports github only).")
	out["repository"]["create"] = repoCreate
	repoUpdate := withPropertyEnum(renameSchemaField(updateParamsSchemaFor[fibe.RepositoryUpdateParams]("repository_id"), "repository_id", "id_or_name", "Repository ID or slug-safe name."), "provider", []string{"github", "gitea"})
	withPropertyDescription(repoUpdate, "provider", "Git hosting provider: github or gitea (Community supports github only).")
	out["repository"]["update"] = repoUpdate
	out["host"]["create"] = hostCreateSchema()
	hostUpdate := renameIdentifierFields(renameSchemaField(updateParamsSchemaFor[fibe.HostUpdateParams]("host_id"), "host_id", "id_or_name", "Host ID or slug-safe name."), map[string]string{"repository_id": "repository_id_or_name"})
	withPropertyDescription(hostUpdate, "status", "Host status: active, disabled, or error.")
	withPropertyDescription(hostUpdate, "port", "SSH port.")
	out["host"]["update"] = hostUpdate
	out["host"]["autoconnect_token"] = hostAutoconnectTokenSchema()
	out["host"]["generate_ssh_key"] = resourceActionIDSchema("id_or_name", "Host ID or name used to generate a new SSH keypair.")
	out["host"]["test_connection"] = resourceActionIDSchema("id_or_name", "Host ID or name used to run the connection test.")
	out["repository"]["attach"] = repositoryAttachSchema()
	out["repository"]["mirror"] = repositoryMirrorSchema()
	out["repository"]["sync"] = resourceActionIDSchema("id_or_name", "Repository ID or name to synchronize with its Git remote.")
	out["secret"]["create"] = paramsSchema[fibe.SecretCreateParams]("key", "value")
	out["secret"]["update"] = renameSchemaField(updateParamsSchemaFor[fibe.SecretUpdateParams]("secret_id"), "secret_id", "id_or_key", "Secret ID or key.")
	out["api_key"]["create"] = paramsSchema[fibe.APIKeyCreateParams]("label")
	out["webhook"]["create"] = webhookCreateSchema()
	out["webhook"]["update"] = webhookUpdateSchema()
	out["webhook"]["event_types"] = webhookEventTypesSchema()
	out["webhook"]["test"] = resourceActionIDSchema("webhook_id", "Webhook endpoint ID to receive a simulated test delivery.")
	out["compose"]["validate"] = composeValidateSchema()
	out["template"]["create"] = paramsSchema[fibe.ImportTemplateCreateParams]("name", "category_id", "template_body")
	out["template"]["update"] = templateUpdateSchema()
	templateChange := templateChangeSchema()
	out["template"]["change"] = templateChange
	out["template"]["fork"] = resourceActionIDSchema("id_or_name", "Template ID or name to fork into a new standalone template.")
	out["template"]["source_refresh"] = resourceActionIDSchema("id_or_name", "Template ID or name whose tracked source file should be refreshed.")
	out["template"]["source_set"] = templateSourceSetSchema()
	out["template"]["upgrade_specs"] = templateUpgradeSpecsSchema()
	out["template_version"]["create"] = templateVersionCreateSchema()
	out["template_version"]["toggle_public"] = templateVersionTogglePublicSchema()
	taskTrigger := renameIdentifierFields(paramsSchema[fibe.TaskTriggerParams]("spec_id"), map[string]string{"spec_id": "spec_id_or_name", "host_id": "host_id_or_name"})
	withPropertyDescription(taskTrigger, "env_overrides", "Per-run environment variable overrides for this job-mode Task run.")
	withPropertyDescription(taskTrigger, "only_services", "Limit this job-mode Task run to these Compose service names.")
	withPropertyDescription(taskTrigger, "except_services", "Exclude these Compose service names from this job-mode Task run.")
	withPropertyDescription(taskTrigger, "revisions", "Map Repository IDs to full commit SHAs on the configured branches for this run.")
	out["task"]["trigger"] = taskTrigger
	out["task"]["rerun"] = resourceActionIDSchema("id_or_name", "Source Task ID or name to rerun.")
	out["job_env"]["create"] = jobEnvCreateSchema()
	out["job_env"]["update"] = jobEnvUpdateSchema()
	installEnvPackSchemas(out)
	out["memory"]["memorize"] = MemoryMemorizeSchema()

	for _, r := range flatResources {
		if r.listSchema != nil {
			out[r.name]["list"] = resourceListSchema(r.name, r.listSchema)
		}
		if r.get {
			out[r.name]["get"] = resourceIDSchema(r.name, "fibe_resource_get")
		}
		if r.delete {
			out[r.name]["delete"] = resourceIDSchema(r.name, "fibe_resource_delete")
		}
	}
	overrideResourceIDDescription(out, "artefact_attachment", "get", "Artefact ID whose single file attachment should be downloaded.")
	if schema, ok := out["artefact_attachment"]["get"].(map[string]any); ok {
		if props, ok := schema["properties"].(map[string]any); ok {
			props["save_to_path"] = map[string]any{"type": "string", "description": "Optional absolute local file path to save the attachment to instead of returning base64 (local MCP only)."}
		}
	}
	out["agent_attachment"]["get"] = agentAttachmentGetSchema()
	out["agent_poke"]["get"] = agentPokeIDSchema("fibe_resource_get")
	out["agent_poke"]["delete"] = agentPokeIDSchema("fibe_resource_delete")
	overrideResourceIDDescription(out, "template_source", "delete", "Template ID whose tracked source configuration should be cleared.")
	out["template_version"]["delete"] = templateVersionDeleteSchema()
	return out
}

func paramsSchema[P any](required ...string) map[string]any {
	var p P
	return structSchema(reflect.TypeOf(p), required...)
}

func updateParamsSchemaFor[P any](idField string) map[string]any {
	if idField == "" {
		idField = "id"
	}
	schema := paramsSchema[P]()
	props := schema["properties"].(map[string]any)
	if namedIdentifierField(idField) {
		props[idField] = namedIdentifierSchema(idField, schemaIDDescription(idField)+" or slug-safe name.")
	} else {
		props[idField] = map[string]any{"type": "integer", "description": schemaIDDescription(idField) + ".", "minimum": 1}
	}
	schema["required"] = []string{idField}
	return schema
}

func jobEnvCreateSchema() map[string]any {
	schema := allowEmptyStringProperty(paramsSchema[fibe.JobEnvSetParams]("key", "value"), "value")
	withPropertyDescription(schema, "secret", "Mark this job environment value as secret so reads mask it.")
	withPropertyDescription(schema, "enabled", "Whether this job environment variable is active.")
	return schema
}

func jobEnvUpdateSchema() map[string]any {
	schema := allowEmptyStringProperty(updateParamsSchemaFor[fibe.JobEnvUpdateParams]("job_env_id"), "value")
	withPropertyDescription(schema, "secret", "Mark this job environment value as secret so reads mask it.")
	withPropertyDescription(schema, "enabled", "Whether this job environment variable is active.")
	return schema
}

func allowEmptyStringProperty(schema map[string]any, field string) map[string]any {
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		return schema
	}
	prop, ok := props[field].(map[string]any)
	if !ok {
		return schema
	}
	prop["allowEmptyString"] = true
	return schema
}

func withSpecConfigSchemas(schema map[string]any) map[string]any {
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		return schema
	}
	if services, ok := props["services"].(map[string]any); ok {
		if items, ok := services["items"].(map[string]any); ok {
			if itemProps, ok := items["properties"].(map[string]any); ok {
				if exposure, ok := itemProps["exposure"].(map[string]any); ok {
					withPropertyDescription(exposure, "enabled", "Whether HTTP routing exposure is enabled for this service.")
				}
			}
		}
	}
	props["schedule_config"] = specScheduleConfigSchema()
	props["trigger_config"] = specTriggerConfigSchema()
	return schema
}

func specScheduleConfigSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"description":          "Scheduled job configuration for a job-mode Spec.",
		"properties": map[string]any{
			"enabled": map[string]any{"type": "boolean", "description": "Whether scheduled job runs are enabled."},
			"cron":    map[string]any{"type": "string", "description": "Cron or plain-language schedule expression, for example \"*/5 * * * *\" or \"every 5 minutes\"."},
			"host_id": namedIdentifierSchema("host_id", "Target Host ID or name for scheduled job runs."),
		},
	}
}

func specTriggerConfigSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"description":          "Git event trigger configuration for a job-mode Spec.",
		"properties": map[string]any{
			"enabled":         map[string]any{"type": "boolean", "description": "Whether CI trigger runs are enabled."},
			"event_type":      map[string]any{"type": "string", "enum": []string{"push", "pull_request"}, "description": "Git event type that triggers the Spec."},
			"branch":          map[string]any{"type": "string", "description": "Branch filter for trigger events."},
			"repository_id":   namedIdentifierSchema("repository_id", "Repository ID or name whose Git events trigger the Spec."),
			"host_id":         namedIdentifierSchema("host_id", "Target Host ID or name for CI trigger runs."),
			"agent_id":        namedIdentifierSchema("agent_id", "Agent ID or name to notify when a CI trigger job fails."),
			"max_retries":     map[string]any{"type": "integer", "minimum": 0, "maximum": 10, "description": "Maximum reruns after CI trigger failure."},
			"prompt_template": map[string]any{"type": "string", "description": "Prompt template sent to the selected Agent on CI failure. Supports {{logs}}."},
		},
	}
}

func renameSchemaField(schema map[string]any, oldName, newName, description string) map[string]any {
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		return schema
	}
	if prop, ok := props[oldName].(map[string]any); ok {
		if strings.HasSuffix(newName, "_or_name") || newName == "id_or_name" {
			props[newName] = namedIdentifierSchema(newName, description)
		} else if newName == "id_or_key" {
			props[newName] = map[string]any{"type": "string", "minLength": 1, "description": description}
		} else {
			props[newName] = prop
			if description != "" {
				prop["description"] = description
			}
		}
		delete(props, oldName)
	}
	if required, ok := schema["required"].([]string); ok {
		for i, value := range required {
			if value == oldName {
				required[i] = newName
			}
		}
		schema["required"] = required
	}
	return schema
}

func renameIdentifierFields(schema map[string]any, fields map[string]string) map[string]any {
	for oldName, newName := range fields {
		renameSchemaField(schema, oldName, newName, schemaIDDescription(oldName)+" or name.")
	}
	return schema
}

func artefactListParamsSchema() map[string]any {
	return renameIdentifierFields(
		listParamsSchema[fibe.ArtefactListParams](),
		map[string]string{
			"agent_id":      "agent_id_or_name",
			"playground_id": "playground_id_or_name",
		},
	)
}

func artefactCreateCommandSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"anyOf": []any{
			map[string]any{"required": []string{"body"}},
			map[string]any{"required": []string{"content_path"}},
			map[string]any{"required": []string{"content_base64"}},
		},
		"properties": map[string]any{
			"agent_id_or_name":      namedIdentifierSchema("agent_id_or_name", "Agent ID or name that owns the artefact."),
			"playground_id_or_name": namedIdentifierSchema("playground_id_or_name", "Optional Playground ID or name to associate with the artefact."),
			"name":                  map[string]any{"type": "string", "description": "Artefact name."},
			"description":           map[string]any{"type": "string", "description": "Artefact description."},
			"body":                  map[string]any{"type": "string", "description": "Inline artefact body."},
			"plain_text":            map[string]any{"type": "boolean", "description": "Render body as plain text."},
			"skill":                 map[string]any{"type": "boolean", "description": "Expose the artefact as a skill."},
			"skill_enabled":         map[string]any{"type": "boolean", "description": "Enable the artefact skill by default."},
			"content_path":          map[string]any{"type": "string", "description": "Absolute local file path to upload (local MCP only)."},
			"content_base64":        map[string]any{"type": "string", "description": "Base64-encoded file content."},
			"filename":              map[string]any{"type": "string", "description": "Uploaded filename."},
			"content_type":          map[string]any{"type": "string", "description": "Uploaded MIME content type."},
		},
	}
}

func agentUploadAttachmentSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"id_or_name"},
		"anyOf": []any{
			map[string]any{"required": []string{"content_path"}},
			map[string]any{"required": []string{"content_base64"}},
		},
		"properties": map[string]any{
			"id_or_name":     namedIdentifierSchema("id_or_name", "Agent ID or name that owns the runtime attachment."),
			"content_path":   map[string]any{"type": "string", "description": "Absolute local file path to upload (local MCP only)."},
			"content_base64": map[string]any{"type": "string", "description": "Base64-encoded file content to upload."},
			"filename":       map[string]any{"type": "string", "description": "Runtime filename. Defaults to the basename of content_path, or attachment."},
			"conversation_id": map[string]any{
				"type":        "string",
				"description": "Optional conversation or thread ID.",
			},
		},
	}
}

func agentAttachmentGetSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"resource", "agent_id_or_name", "filename"},
		"properties": map[string]any{
			"resource":         map[string]any{"type": "string", "description": "Use agent_attachment or one of its aliases."},
			"agent_id_or_name": namedIdentifierSchema("agent_id_or_name", "Agent ID or name that owns the runtime attachment."),
			"filename":         map[string]any{"type": "string", "description": "Runtime attachment filename returned by upload or stored in message history."},
			"conversation_id":  map[string]any{"type": "string", "description": "Optional conversation or thread ID."},
			"save_to_path":     map[string]any{"type": "string", "description": "Optional absolute local file path to save the attachment to instead of returning base64 (local MCP only)."},
		},
	}
}

func agentPokeListParamsSchema() map[string]any {
	schema := listParamsSchema[fibe.AgentPokeListParams]()
	props := schema["properties"].(map[string]any)
	props["agent_id_or_name"] = namedIdentifierSchema("agent_id_or_name", "Agent ID or name whose pokes should be listed.")
	schema["required"] = []string{"agent_id_or_name"}
	return schema
}

func agentPokeIDSchema(tool string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"resource", "agent_id_or_name", "id"},
		"properties": map[string]any{
			"resource":         map[string]any{"type": "string", "enum": []string{"agent_poke"}, "description": "Canonical resource name for " + tool + "."},
			"agent_id_or_name": namedIdentifierSchema("agent_id_or_name", "Agent ID or name that owns the poke."),
			"id":               map[string]any{"type": "integer", "description": "Agent poke ID.", "minimum": 1},
		},
	}
}

func agentPokeCreateSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"agent_id_or_name", "schedule", "prompt"},
		"properties": map[string]any{
			"agent_id_or_name": namedIdentifierSchema("agent_id_or_name", "Agent ID or name that owns the poke."),
			"schedule":         map[string]any{"type": "string", "description": "Cron or plain-language schedule expression, for example \"*/5 * * * *\" or \"every 5 minutes\". Minimum interval is 5 minutes."},
			"prompt":           map[string]any{"type": "string", "description": "Prompt to queue for the Agent."},
			"conversation_id":  map[string]any{"type": "string", "description": "Optional target conversation ID. Blank or omitted targets the default conversation."},
			"enabled":          map[string]any{"type": "boolean", "description": "Whether the poke is active. Defaults to true."},
		},
	}
}

func agentPokeUpdateSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"agent_id_or_name", "poke_id"},
		"properties": map[string]any{
			"agent_id_or_name": namedIdentifierSchema("agent_id_or_name", "Agent ID or name that owns the poke."),
			"poke_id":          map[string]any{"type": "integer", "minimum": 1, "description": "Agent poke ID."},
			"schedule":         map[string]any{"type": "string", "description": "Cron or plain-language schedule expression, for example \"*/5 * * * *\" or \"every 5 minutes\". Minimum interval is 5 minutes."},
			"prompt":           map[string]any{"type": "string", "description": "Prompt to queue for the Agent."},
			"conversation_id":  map[string]any{"type": "string", "description": "Optional target conversation ID. Pass an empty string to clear it."},
			"enabled":          map[string]any{"type": "boolean", "description": "Whether the poke is active."},
		},
	}
}

func resourceWatchSchema(resource string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"resource"},
		"properties": map[string]any{
			"resource":   map[string]any{"type": "string", "description": "Resource to watch. Currently supports " + resource + "."},
			"max_events": map[string]any{"type": "integer", "minimum": 1, "description": "Stop after this many events (default: 25)."},
			"duration":   map[string]any{"type": "string", "description": "Maximum watch duration such as 30s or 5m (default: 30s, max: 30m)."},
		},
	}
}

func mutterCreateSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"agent_id_or_name", "type", "body"},
		"properties": map[string]any{
			"agent_id_or_name":      namedIdentifierSchema("agent_id_or_name", "Agent ID or name that owns the mutter."),
			"type":                  map[string]any{"type": "string", "description": "Mutter type label (server accepts arbitrary non-empty strings up to 64 characters). Recommended values for Agent updates are proof, problem, and blocker."},
			"body":                  map[string]any{"type": "string", "description": "Mutter body text."},
			"playground_id_or_name": namedIdentifierSchema("playground_id_or_name", "Optional Playground ID or slug-safe name to associate with the mutter."),
		},
	}
}

func hostCreateSchema() map[string]any {
	schema := paramsSchema[fibe.HostCreateParams]("name", "host", "port", "user", "ssh_private_key")
	props := schema["properties"].(map[string]any)
	if port, ok := props["port"].(map[string]any); ok {
		port["description"] = "SSH port (required; defaults to 22 in the Fibe UI)."
		port["minimum"] = 1
		port["maximum"] = 65535
		port["default"] = 22
	}
	withPropertyDescription(schema, "status", "Host status: active, disabled, or error.")
	return schema
}

func hostAutoconnectTokenSchema() map[string]any {
	schema := paramsSchema[fibe.AutoconnectTokenParams]()
	props := schema["properties"].(map[string]any)
	props["email"].(map[string]any)["description"] = "Email address for TLS certificate registration in the autoconnect script."
	props["domain"].(map[string]any)["description"] = "Base domain name for the Host in the autoconnect script."
	props["ip"].(map[string]any)["description"] = "Public IPv4 address or hostname for SSH access to the Host."
	if sslMode, ok := props["ssl_mode"].(map[string]any); ok {
		sslMode["enum"] = []string{"http", "https"}
		sslMode["description"] = "SSL setup mode for the generated connect script."
	}
	props["dns_provider"].(map[string]any)["description"] = "DNS provider name for wildcard TLS challenges."
	props["dns_credentials"].(map[string]any)["description"] = "DNS provider credential environment variables for TLS challenges."
	return schema
}

func repositoryAttachSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"repo_full_name"},
		"properties": map[string]any{
			"repo_full_name":         map[string]any{"type": "string", "description": "GitHub repository owner/name to attach, for example octocat/Hello-World."},
			"github_installation_id": map[string]any{"type": "integer", "minimum": 1, "description": "Verified Team GitHub installation ID; required when multiple installations are connected."},
		},
	}
}

func repositoryMirrorSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"source_url"},
		"properties": map[string]any{
			"source_url":             map[string]any{"type": "string", "format": "uri", "description": "Source GitHub repository URL to mirror."},
			"github_installation_id": map[string]any{"type": "integer", "minimum": 1, "description": "Verified Team GitHub installation ID; required when multiple installations are connected."},
			"name":                   map[string]any{"type": "string", "description": "Optional name for the mirrored Repository. If omitted, the server infers it from the URL."},
		},
	}
}

func templateSourceSetSchema() map[string]any {
	schema := paramsSchema[fibe.ImportTemplateSourceParams]("source_repository_id", "source_path")
	props := schema["properties"].(map[string]any)
	props["template_id_or_name"] = namedIdentifierSchema("template_id_or_name", "Template ID or name whose tracked source should be configured.")
	props["source_repository_id_or_name"] = namedIdentifierSchema("source_repository_id_or_name", "Source Repository ID or slug-safe name containing the template YAML file.")
	props["source_path"].(map[string]any)["description"] = "Path to the source YAML file inside the Repository."
	props["source_ref"].(map[string]any)["description"] = "Source branch, tag, or Git ref."
	props["source_auto_refresh"].(map[string]any)["description"] = "Refresh the template when matching source changes are detected."
	props["source_auto_upgrade"].(map[string]any)["description"] = "Automatically upgrade linked job Specs after a source refresh creates a new version."
	props["ci_enabled"].(map[string]any)["description"] = "Enable CI workflow sync for this template source."
	props["ci_host_id_or_name"] = namedIdentifierSchema("ci_host_id_or_name", "Host ID or slug-safe name used by CI workflow sync.")
	delete(props, "template_id")
	delete(props, "source_repository_id")
	delete(props, "ci_host_id")
	delete(props, "host_id")
	schema["required"] = []string{"template_id_or_name", "source_repository_id_or_name", "source_path"}
	return schema
}

func templateUpgradeSpecsSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"template_id_or_name", "version_id"},
		"properties": map[string]any{
			"template_id_or_name": namedIdentifierSchema("template_id_or_name", "Template ID or name whose linked job Specs should be upgraded."),
			"version_id":          map[string]any{"type": "integer", "description": "Target template version ID.", "minimum": 1},
		},
	}
}

func templateVersionTogglePublicSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"template_id_or_name", "version_id"},
		"properties": map[string]any{
			"template_id_or_name": namedIdentifierSchema("template_id_or_name", "Template ID or name that owns the version."),
			"version_id":          map[string]any{"type": "integer", "description": "Template version ID whose public visibility should be toggled.", "minimum": 1},
		},
	}
}

func resourceActionIDSchema(idField, description string) map[string]any {
	prop := map[string]any{"type": "integer", "description": description, "minimum": 1}
	if idField == "id_or_name" {
		prop = namedIdentifierSchema(idField, description)
	} else if namedIdentifierField(idField) {
		prop = namedIdentifierSchema(idField, strings.Replace(description, " ID", " ID or slug-safe name", 1))
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{idField},
		"properties": map[string]any{
			idField: prop,
		},
	}
}

func MemoryMemorizeSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"conversation_id", "content"},
		"properties": map[string]any{
			"conversation_id": map[string]any{
				"type":        "string",
				"minLength":   1,
				"description": "Stable local source conversation UUID. This is not a server database ID.",
			},
			"content": map[string]any{
				"type":        "string",
				"minLength":   1,
				"description": "Durable memory text.",
			},
			"agent_id_or_name": map[string]any{
				"oneOf": []any{
					map[string]any{"type": "integer", "minimum": 1},
					map[string]any{"type": "string", "minLength": 1},
				},
				"description": "Optional Fibe Agent ID or name that created the memory. fibe_memorize fills this from FIBE_AGENT_ID when available.",
			},
			"tags": map[string]any{
				"type":        "array",
				"description": "Memory tags. The server normalizes tags to lowercase slug-like strings.",
				"items":       map[string]any{"type": "string"},
			},
			"confidence": map[string]any{
				"type":        "number",
				"minimum":     0,
				"maximum":     1,
				"description": "Confidence from 0 to 1.",
			},
			"memory_key": map[string]any{
				"type":        "string",
				"description": "Optional exact idempotency key. Omit this and the server computes one from content, tags, conversation_id, and groundings.",
			},
			"metadata": map[string]any{
				"type":        "object",
				"description": "Optional memory metadata.",
			},
			"groundings": memoryGroundingsSchema(),
		},
	}
}

func memoryGroundingsSchema() map[string]any {
	return map[string]any{
		"type":        "array",
		"description": "Proof references into normalized messages or raw provider events.",
		"items": map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"message_position": map[string]any{
					"type":        "integer",
					"minimum":     0,
					"description": "Zero-based source message position.",
				},
				"provider_message_uuid": map[string]any{
					"type":        "string",
					"description": "Provider message UUID when available.",
				},
				"raw_event_index": map[string]any{
					"type":        "integer",
					"minimum":     0,
					"description": "Zero-based raw event index when grounding points to raw events.",
				},
				"start_character": map[string]any{
					"type":        "integer",
					"minimum":     0,
					"description": "Start character offset within the normalized message content.",
				},
				"end_character": map[string]any{
					"type":        "integer",
					"minimum":     0,
					"description": "End character offset within the normalized message content.",
				},
				"raw_start_character": map[string]any{
					"type":        "integer",
					"minimum":     0,
					"description": "Start character offset within raw content or raw event text.",
				},
				"raw_end_character": map[string]any{
					"type":        "integer",
					"minimum":     0,
					"description": "End character offset within raw content or raw event text.",
				},
				"quote": map[string]any{
					"type":        "string",
					"description": "Short proof excerpt. Maximum 2000 characters on the server.",
				},
				"metadata": map[string]any{
					"type":        "object",
					"description": "Optional grounding metadata.",
				},
			},
		},
	}
}

func templateUpdateSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"id_or_name"},
		"properties": map[string]any{
			"id_or_name":     namedIdentifierSchema("id_or_name", "Template ID or name."),
			"name":           map[string]any{"type": "string", "description": "New template name."},
			"description":    map[string]any{"type": "string", "description": "New template description."},
			"category_id":    map[string]any{"type": "integer", "description": "New template category ID.", "minimum": 1},
			"filename":       map[string]any{"type": "string", "description": "Image filename when uploading a cover image. Defaults to cover.png."},
			"image_data":     map[string]any{"type": "string", "description": "Base64-encoded cover image data."},
			"content_base64": map[string]any{"type": "string", "description": "Alias for image_data."},
			"content_path":   map[string]any{"type": "string", "description": "Absolute local path to a cover image file (local MCP only)."},
			"content_type":   map[string]any{"type": "string", "enum": []string{"image/jpeg", "image/png", "image/svg+xml", "image/webp"}, "description": "Cover image MIME type. If omitted, the server infers it from filename."},
		},
	}
}

func templateVersionCreateSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"template_id_or_name"},
		"anyOf": []any{
			map[string]any{"required": []string{"template_body"}},
			map[string]any{"required": []string{"template_body_path"}},
		},
		"properties": map[string]any{
			"template_id_or_name": namedIdentifierSchema("template_id_or_name", "Template ID or name."),
			"template_body":       map[string]any{"type": "string", "description": "Template YAML body."},
			"template_body_path":  map[string]any{"type": "string", "description": "Absolute local path to a template YAML file (local MCP only). Use either template_body or template_body_path."},
			"public":              map[string]any{"type": "boolean", "description": "Make this version public."},
			"changelog":           map[string]any{"type": "string", "description": "Human-readable changelog for the created template version."},
			"response_mode":       map[string]any{"type": "string", "enum": []string{"summary", "full"}, "description": "Response detail mode: summary (default) or full."},
		},
	}
}

func webhookEventTypesSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"event_type": map[string]any{
				"type":        "string",
				"enum":        append([]string(nil), fibe.WebhookKnownEvents...),
				"description": "One webhook event type accepted by webhook create/update events.",
			},
			"event_types": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string", "enum": append([]string(nil), fibe.WebhookKnownEvents...)},
				"description": "All webhook event types currently known by this SDK build.",
			},
		},
		"event_types": append([]string(nil), fibe.WebhookKnownEvents...),
	}
}

func composeValidateSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"anyOf": []any{
			map[string]any{"required": []string{"compose_yaml"}},
			map[string]any{"required": []string{"compose_path"}},
		},
		"properties": map[string]any{
			"compose_yaml": map[string]any{"type": "string", "description": "Docker Compose YAML content to validate."},
			"compose_path": map[string]any{"type": "string", "description": "Absolute local path to a Docker Compose YAML file (local MCP only)."},
			"target_type":  map[string]any{"type": "string", "enum": []string{"spec", "template", "task"}, "description": "Validation target (Enterprise only). Use task for job-mode Spec or template constraints."},
			"job_mode":     map[string]any{"type": "boolean", "description": "Apply job-mode validation rules (Enterprise only): at least one watched service and no exposed services."},
		},
	}
}

func playgroundSwitchTemplateSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"id_or_name"},
		"anyOf": []any{
			map[string]any{"required": []string{"template_body"}},
			map[string]any{"required": []string{"template_body_path"}},
			map[string]any{"required": []string{"template_id_or_name"}},
			map[string]any{"required": []string{"template_version_id"}},
		},
		"properties": map[string]any{
			"id_or_name":                     namedIdentifierSchema("id_or_name", "ID or slug-safe name of the deployed Playground whose template will be switched."),
			"mode":                           map[string]any{"type": "string", "enum": []string{"preview", "apply"}, "description": "preview validates and reports diffs, warnings, and required variables without writes; apply commits the change. Defaults to apply."},
			"template_body":                  map[string]any{"type": "string", "description": "Inline template YAML. Creates a new template version, then switches the Playground to it. Mutually exclusive with template_version_id."},
			"template_body_path":             map[string]any{"type": "string", "description": "Absolute local path to a template YAML file (local MCP only)."},
			"template_id_or_name":            namedIdentifierSchema("template_id_or_name", "Existing template ID or name to use. Without template_body, selects the latest version; with template_body, publishes a new version under this template."),
			"template_version_id":            map[string]any{"type": "integer", "description": "Exact existing template version ID to switch to. Mutually exclusive with template_body.", "minimum": 1},
			"template_name":                  map[string]any{"type": "string", "description": "Optional name for the newly created template when template_body is provided without template_id_or_name. Auto-generated otherwise."},
			"variables":                      map[string]any{"type": "object", "description": "Template variable values for the new template version."},
			"regenerate_variables":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Variable names to regenerate from defaults instead of carrying over."},
			"confirm_warnings":               map[string]any{"type": "boolean", "description": "Allow apply to proceed when preview reports switch warnings (for example, dropped services)."},
			"confirm":                        map[string]any{"type": "boolean", "description": "Required true for mode=apply unless the MCP server runs with --yolo."},
			"reuse_existing_repositories":    map[string]any{"type": "boolean", "description": "Reuse the Playground's existing dynamic service Repositories for the target template before creating new ones. Matching keeps same-name services first, then current service order; unused Repositories are retired after the switch."},
			"provision_missing_repositories": map[string]any{"type": "string", "enum": []string{"off", "gitea", "github"}, "description": "When the target template references Git repositories without an existing Fibe Repository, automatically provision a new Git repository (in the connected Gitea or GitHub account) and create a matching Repository. Defaults to \"gitea\" on this tool; set \"off\" to require existing Repositories."},
			"provision_private":              map[string]any{"type": "boolean", "description": "Whether newly provisioned Git repositories should be private. Defaults to true."},
			"provision_inputs": map[string]any{
				"type":        "array",
				"description": "Per-URL overrides for repository provisioning. Each item accepts source_repo_url and optional name_override, default_branch, description, and auto_init.",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"source_repo_url"},
					"properties": map[string]any{
						"source_repo_url": map[string]any{"type": "string", "description": "Source repository URL declared by the target template."},
						"name_override":   map[string]any{"type": "string", "description": "Optional custom name for the provisioned Git repository."},
						"default_branch":  map[string]any{"type": "string", "description": "Optional default branch name for the provisioned Git repository."},
						"description":     map[string]any{"type": "string", "description": "Optional description for the provisioned Git repository."},
						"auto_init":       map[string]any{"type": "boolean", "description": "Initialize the provisioned Git repository with default files."},
					},
				},
			},
			"wait":                 map[string]any{"type": "boolean", "description": "Wait for the Playground to reach a running state after rollout. Defaults to true."},
			"wait_timeout_seconds": map[string]any{"type": "integer", "description": "Maximum seconds to wait. Defaults to 180.", "minimum": 1},
			"diagnose_on_failure":  map[string]any{"type": "boolean", "description": "When wait fails, attach a Playground debug summary. Defaults to true."},
			"response_mode":        map[string]any{"type": "string", "enum": []string{"summary", "full"}, "description": "Response detail mode for the underlying switch result: summary (default) or full."},
			"changelog":            map[string]any{"type": "string", "description": "Optional changelog recorded on the newly created template version when template_body is provided."},
		},
	}
}

func templateChangeSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"target_type", "target_id_or_name", "mode", "change_type"},
		"properties": map[string]any{
			"target_type":                 map[string]any{"type": "string", "enum": []string{"template", "spec", "playground", "task"}, "description": "Resource to start from. With target_type=playground and change_type=switch_existing, switches a deployed Playground to an existing template version."},
			"target_id_or_name":           namedIdentifierSchema("target_id_or_name", "ID or name of the target resource."),
			"mode":                        map[string]any{"type": "string", "enum": []string{"preview", "apply"}, "description": "preview validates and diffs without writes; apply creates or switches resources."},
			"change_type":                 map[string]any{"type": "string", "enum": []string{"patch", "overwrite", "switch_existing"}, "description": "Template change workflow: patch creates a new template version by applying patches to a base version; overwrite creates a new template version from a full replacement template body; switch_existing repoints the Spec, Playground, or Task at an existing template version."},
			"base_version_id":             map[string]any{"type": "integer", "description": "Base template version ID for patch or overwrite. Inferred from the target when possible.", "minimum": 1},
			"target_template_version_id":  map[string]any{"type": "integer", "description": "Existing template version ID to switch the target Spec to. Required for change_type=switch_existing. May belong to another template; the server reconciles Repositories and regenerates services.", "minimum": 1},
			"patches":                     map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "Patch entries: YAML path set/remove or exact search/replace."},
			"edits":                       map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "Alias for patches."},
			"template_body":               map[string]any{"type": "string", "description": "Full replacement template YAML body for change_type=overwrite."},
			"template_body_path":          map[string]any{"type": "string", "description": "Absolute local path to a full replacement template YAML file (local MCP only)."},
			"changelog":                   map[string]any{"type": "string", "description": "Human-readable changelog for a created template version."},
			"public":                      map[string]any{"type": "boolean", "description": "Make the created template version public."},
			"switch_variables":            map[string]any{"type": "object", "description": "Template variables to use when switching a Spec."},
			"regenerate_variables":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Variable names to regenerate while switching."},
			"confirm_warnings":            map[string]any{"type": "boolean", "description": "Allow apply when preview reports switch warnings."},
			"confirm":                     map[string]any{"type": "boolean", "description": "Required true for mode=apply unless the MCP server runs with --yolo. Not required for previews."},
			"reuse_existing_repositories": map[string]any{"type": "boolean", "description": "Reuse the target Spec or Playground's existing dynamic service Repositories before provisioning new ones. Same-name services keep their Repository first; remaining services reuse existing Repositories in current service order; unused Repositories are retired after apply."},
			"post_apply":                  map[string]any{"type": "string", "enum": []string{"none", "rollout_target", "rollout_all", "trigger_task"}, "description": "Optional action after apply (default: none). Tasks can use trigger_task; normal Playgrounds can use rollout_target or rollout_all."},
			"wait":                        map[string]any{"type": "boolean", "description": "Wait for rollout targets or triggered Task completion (default: false)."},
			"wait_timeout_seconds":        map[string]any{"type": "integer", "description": "Maximum seconds to wait (default: 180).", "minimum": 1},
			"diagnose_on_failure":         map[string]any{"type": "boolean", "description": "Attach Playground diagnostics when a wait fails (default: true)."},
			"response_mode":               map[string]any{"type": "string", "enum": []string{"summary", "full"}, "description": "Response detail mode: summary (default) or full."},
			"provision_missing_repositories": map[string]any{
				"type":        "string",
				"enum":        []string{"off", "gitea", "github"},
				"description": "When the target template references Git repositories without an existing Fibe Repository, automatically provision a new Git repository (in the connected Gitea or GitHub account) and create a matching Repository. \"gitea\" provisions private Gitea repositories seeded from the template's source URLs. \"off\" (default) keeps the default behavior: public repositories auto-create Repositories, while private or missing repositories fail with a manual-creation hint.",
			},
			"provision_private": map[string]any{
				"type":        "boolean",
				"description": "Whether newly provisioned Git repositories should be private. Defaults to true.",
			},
			"provision_inputs": map[string]any{
				"type":        "array",
				"description": "Per-URL overrides for repository provisioning. Each source_repo_url must match a URL declared by the target template's services.",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"source_repo_url"},
					"properties": map[string]any{
						"source_repo_url": map[string]any{"type": "string", "description": "Source repository URL declared by the target template."},
						"name_override":   map[string]any{"type": "string", "description": "Optional custom name for the provisioned Git repository."},
						"default_branch":  map[string]any{"type": "string", "description": "Optional default branch name for the provisioned Git repository."},
						"description":     map[string]any{"type": "string", "description": "Optional description for the provisioned Git repository."},
						"auto_init":       map[string]any{"type": "boolean", "description": "Initialize the provisioned Git repository with default files."},
					},
				},
			},
		},
	}
}

func overrideResourceIDDescription(registry map[string]map[string]any, resource, operation, description string) {
	schema, ok := registry[resource][operation].(map[string]any)
	if !ok {
		return
	}
	props, _ := schema["properties"].(map[string]any)
	id, _ := props["id"].(map[string]any)
	if id != nil {
		id["description"] = description
	}
}

func schemaMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = cloneValue(v)
	}
	return out
}

func cloneValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		return cloneMap(x)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = cloneValue(item)
		}
		return out
	case []string:
		return append([]string(nil), x...)
	case []int:
		return append([]int(nil), x...)
	default:
		return x
	}
}

func stringSliceToAny(values []string) []any {
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = value
	}
	return out
}

func webhookCreateSchema() map[string]any {
	schema := paramsSchema[fibe.WebhookEndpointCreateParams]("url", "events")
	return withWebhookEventDescription(schema)
}

func webhookUpdateSchema() map[string]any {
	schema := updateParamsSchemaFor[fibe.WebhookEndpointUpdateParams]("webhook_id")
	return withWebhookEventDescription(schema)
}

func withWebhookEventDescription(schema map[string]any) map[string]any {
	props, _ := schema["properties"].(map[string]any)
	withPropertyDescription(schema, "secret", "Shared secret used to sign webhook deliveries with HMAC.")
	withPropertyDescription(schema, "enabled", "Whether this webhook endpoint receives deliveries.")
	events, _ := props["events"].(map[string]any)
	if events == nil {
		return schema
	}
	events["description"] = "Event types to subscribe to. Inspect fibe_schema(resource:webhook, operation:event_types) for the SDK's static enum; unknown values fail with VALIDATION_FAILED."
	events["items"] = map[string]any{"type": "string", "enum": append([]string(nil), fibe.WebhookKnownEvents...)}
	events["examples"] = []string{
		"agent.created", "agent.updated", "agent.destroyed",
		"playground.created", "playground.status.changed", "playground.error",
		"playground.completed", "webhook.test",
	}
	return schema
}

func withPropertyEnum(schema map[string]any, property string, values []string) map[string]any {
	props, _ := schema["properties"].(map[string]any)
	prop, _ := props[property].(map[string]any)
	if prop == nil {
		return schema
	}
	prop["enum"] = append([]string(nil), values...)
	prop["type"] = "string"
	return schema
}

func resourceListSchema(resource string, params map[string]any) map[string]any {
	required := []string{"resource"}
	if len(requiredFields(params)) > 0 {
		required = append(required, "params")
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             required,
		"properties": map[string]any{
			"resource": map[string]any{
				"type":        "string",
				"enum":        []string{resource},
				"description": "Canonical resource name for fibe_resource_list.",
			},
			"params": withDescription(params, "Resource-specific list filters."),
		},
	}
}

func withDescription(schema map[string]any, description string) map[string]any {
	if schema["description"] == nil {
		schema["description"] = description
	}
	return schema
}

func withPropertyDescription(schema map[string]any, property string, description string) map[string]any {
	props, _ := schema["properties"].(map[string]any)
	prop, _ := props[property].(map[string]any)
	if prop == nil {
		return schema
	}
	prop["description"] = description
	return schema
}

func resourceIDSchema(resource, tool string) map[string]any {
	required := []string{"resource", "id"}
	props := map[string]any{
		"resource": map[string]any{
			"type":        "string",
			"enum":        []string{resource},
			"description": fmt.Sprintf("Canonical resource name for %s.", tool),
		},
		"id": map[string]any{
			"type":        "integer",
			"description": "ID of the selected resource.",
			"minimum":     1,
		},
	}
	var anyOf []any
	if namedResource(resource) {
		required = []string{"resource"}
		props["id_or_name"] = namedIdentifierSchema("id_or_name", "Numeric ID or resource name.")
		anyOf = []any{
			map[string]any{"required": []string{"id"}},
			map[string]any{"required": []string{"id_or_name"}},
		}
	} else if resource == "secret" {
		required = []string{"resource"}
		props["id_or_key"] = namedIdentifierSchema("id_or_key", "Numeric ID or secret key.")
		anyOf = []any{
			map[string]any{"required": []string{"id"}},
			map[string]any{"required": []string{"id_or_key"}},
		}
	}
	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             required,
		"properties":           props,
	}
	if len(anyOf) > 0 {
		schema["anyOf"] = anyOf
	}
	return schema
}

func listParamsSchema[P any]() map[string]any {
	var p P
	return structSchema(reflect.TypeOf(p))
}

func templateVersionListParamsSchema() map[string]any {
	schema := listParamsSchema[fibe.ListParams]()
	props := schema["properties"].(map[string]any)
	props["template_id_or_name"] = namedIdentifierSchema("template_id_or_name", "Template ID or name whose versions should be listed.")
	schema["required"] = []string{"template_id_or_name"}
	return schema
}

func templateVersionDeleteSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"resource", "template_id_or_name", "id"},
		"properties": map[string]any{
			"resource":            map[string]any{"type": "string", "enum": []string{"template_version"}, "description": "Canonical resource name for delete."},
			"template_id_or_name": namedIdentifierSchema("template_id_or_name", "Template ID or name whose version should be deleted."),
			"id":                  map[string]any{"type": "integer", "description": "Template version ID to delete.", "minimum": 1},
		},
	}
}

func webhookDeliveryListParamsSchema() map[string]any {
	schema := listParamsSchema[fibe.ListParams]()
	props := schema["properties"].(map[string]any)
	props["webhook_id"] = map[string]any{
		"type":        "integer",
		"description": "Webhook endpoint ID whose delivery attempts should be listed.",
		"minimum":     1,
	}
	schema["required"] = []string{"webhook_id"}
	return schema
}

func structSchema(t reflect.Type, required ...string) map[string]any {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	props := map[string]any{}
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}
			name := fieldSchemaName(field)
			if name == "" || name == "-" {
				continue
			}
			prop := schemaForType(field.Type)
			enrichPropertySchema(name, prop)
			props[name] = prop
		}
	}
	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           props,
	}
	if len(required) > 0 {
		schema["required"] = append([]string(nil), required...)
	}
	return schema
}

func enrichPropertySchema(name string, prop map[string]any) {
	if namedIdentifierField(name) && (schemaHasType(prop, "integer") || schemaHasType(prop, "number") || schemaHasType(prop, "string")) {
		convertNamedIdentifierSchema(name, prop)
	}
	if schemaFieldIsNumericID(name, prop) {
		prop["minimum"] = 1
	}
	if min, ok := schemaFieldMinimum(name, prop); ok {
		if _, exists := prop["minimum"]; !exists {
			prop["minimum"] = min
		}
	}
	if max, ok := schemaFieldMaximum(name, prop); ok {
		if _, exists := prop["maximum"]; !exists {
			prop["maximum"] = max
		}
	}
	if prop["description"] == nil {
		prop["description"] = schemaFieldDescription(name, prop)
	}
	if items, ok := prop["items"].(map[string]any); ok {
		if props, ok := items["properties"].(map[string]any); ok {
			for childName, raw := range props {
				if child, ok := raw.(map[string]any); ok {
					enrichPropertySchema(childName, child)
				}
			}
		}
	}
}

func namedResource(resource string) bool {
	switch resource {
	case "playground", "task", "spec", "repository", "host", "agent", "template", "artefact", "artefact_attachment", "template_source":
		return true
	default:
		return false
	}
}

func namedIdentifierField(name string) bool {
	switch name {
	case "agent_id",
		"playground_id", "target_playground_id", "build_in_public_playground_id",
		"task_id",
		"spec_id", "target_spec_id",
		"repository_id", "source_repository_id",
		"host_id", "ci_host_id", "target_host_id":
		return true
	default:
		return false
	}
}

func namedIdentifierSchema(name string, description string) map[string]any {
	if description == "" {
		description = schemaIDDescription(name) + " or slug-safe name."
	}
	return map[string]any{
		"oneOf": []any{
			map[string]any{"type": "integer", "minimum": 1},
			map[string]any{"type": "string", "minLength": 1},
		},
		"description": description,
	}
}

func convertNamedIdentifierSchema(name string, prop map[string]any) {
	desc, _ := prop["description"].(string)
	if desc == "" {
		desc = schemaIDDescription(name) + " or slug-safe name."
	}
	for _, key := range []string{"type", "minimum", "maximum", "format"} {
		delete(prop, key)
	}
	prop["oneOf"] = []any{
		map[string]any{"type": "integer", "minimum": 1},
		map[string]any{"type": "string", "minLength": 1},
	}
	prop["description"] = desc
}

func schemaFieldIsNumericID(name string, prop map[string]any) bool {
	if name != "id" && !strings.HasSuffix(name, "_id") {
		return false
	}
	return schemaHasType(prop, "integer") || schemaHasType(prop, "number")
}

func schemaFieldMinimum(name string, prop map[string]any) (int, bool) {
	if !(schemaHasType(prop, "integer") || schemaHasType(prop, "number")) {
		return 0, false
	}
	switch name {
	case "page", "per_page", "tail", "logs_tail", "max_lines", "max_events", "content_limit", "timeout_ms", "wait_timeout_seconds", "port":
		return 1, true
	}
	return 0, false
}

func schemaFieldMaximum(name string, prop map[string]any) (int, bool) {
	if !(schemaHasType(prop, "integer") || schemaHasType(prop, "number")) {
		return 0, false
	}
	if name == "port" {
		return 65535, true
	}
	return 0, false
}

func schemaHasType(schema map[string]any, want string) bool {
	switch typ := schema["type"].(type) {
	case string:
		return typ == want
	case []any:
		for _, value := range typ {
			if value == want {
				return true
			}
		}
	case []string:
		for _, value := range typ {
			if value == want {
				return true
			}
		}
	}
	return false
}

func schemaFieldDescription(name string, prop map[string]any) string {
	if schemaFieldIsNumericID(name, prop) {
		return schemaIDDescription(name) + "."
	}
	if desc, ok := schemaFieldDescriptions[name]; ok {
		return desc
	}
	if strings.HasSuffix(name, "_path") {
		return humanizeSchemaFieldName(name) + "."
	}
	if strings.HasSuffix(name, "_url") {
		return humanizeSchemaFieldName(name) + "."
	}
	return humanizeSchemaFieldName(name) + "."
}

func schemaIDDescription(name string) string {
	switch name {
	case "id":
		return "ID of the selected resource"
	case "api_key_id":
		return "Agent-accessible Fibe API key ID"
	case "agent_id":
		return "Agent ID"
	case "artefact_id":
		return "Artefact ID"
	case "base_version_id":
		return "Base template version ID"
	case "build_in_public_playground_id":
		return "Build-in-public Playground ID"
	case "category_id":
		return "Template category ID"
	case "ci_host_id":
		return "CI Host ID"
	case "env_pack_id":
		return "ENV pack ID"
	case "feedback_id":
		return "Feedback ID"
	case "job_env_id":
		return "Job environment variable ID"
	case "host_id", "target_host_id":
		return "Host ID"
	case "playground_id":
		return "Playground ID"
	case "spec_id", "target_spec_id":
		return "Spec ID"
	case "repository_id", "source_repository_id":
		return "Repository ID"
	case "secret_id":
		return "Secret ID"
	case "source_template_version_id":
		return "Source template version ID"
	case "template_id":
		return "Template ID"
	case "target_template_version_id", "version_id":
		return "Template version ID"
	case "task_id":
		return "Task ID"
	case "webhook_id":
		return "Webhook endpoint ID"
	default:
		return humanizeSchemaFieldName(name)
	}
}

// #nosec G101 -- these are public schema descriptions, not embedded credentials.
var schemaFieldDescriptions = map[string]string{
	"acme_http_passthrough":  "Pass ACME HTTP challenges through to the Host.",
	"acme_email":             "Contact email address for automatic ACME/Let's Encrypt TLS certificates.",
	"action_prefix":          "Filter Audit Logs by action substring (for example, playground or agent.created).",
	"agent_accessible":       "Whether the API key is accessible to Agents.",
	"auto_switch":            "Switch the target Spec to the created version after patch creation.",
	"base_compose_yaml":      "Docker Compose YAML used as the Spec base.",
	"build_in_public":        "Allow the Agent to build in a public Playground.",
	"build_overrides_yaml":   "Per-service build override YAML values.",
	"build_platform":         "Target Docker build platform.",
	"changelog":              "Human-readable changelog for the created template version.",
	"channel":                "Filter Audit Logs by channel (for example, ui, api, admin, or native).",
	"confirm_warnings":       "Set true to continue when preview warnings are present.",
	"content_base64":         "Base64-encoded file content.",
	"content_path":           "Absolute local path to read content from (local MCP only).",
	"content_type":           "MIME content type.",
	"conversation_id":        "Filter by source conversation UUID.",
	"cpu_limit":              "CPU limit for the Agent runtime.",
	"created_after":          "Return only items created at or after this ISO 8601 timestamp.",
	"created_before":         "Return only items created at or before this ISO 8601 timestamp.",
	"cli_version":            "Fibe CLI version pin for the Agent runtime.",
	"credentials":            "Provider-specific credential payload.",
	"custom_env":             "KEY=VALUE lines injected into the Agent runtime.",
	"default_branch":         "Default Git branch.",
	"description":            "Optional description.",
	"dns_credentials":        "DNS provider credentials.",
	"dns_provider":           "DNS provider name.",
	"dockerfile_path":        "Path to the Dockerfile inside the service Repository.",
	"dockerhub_auth_enabled": "Enable Docker Hub authentication.",
	"dockerhub_token":        "Docker Hub access token.",
	"dockerhub_username":     "Docker Hub username.",
	"domains_input":          "Domain list or domain configuration input.",
	"enabled":                "Whether this setting or resource is enabled.",
	"env":                    "Map of environment variable names to string values.",
	"env_file_path":          "Path to the environment file inside the service Repository.",
	"https_enabled":          "Enable HTTPS routing for the Host.",
	"env_overrides":          "Environment variable overrides for a Playground launch.",
	"event_filters":          "Webhook event filter object.",
	"events":                 "Webhook event names.",
	"except_services":        "Exclude these Compose service names from a job-mode run.",
	"expires_at":             "Expiration time. For Playgrounds, this is when the Playground is automatically deleted; for API keys, this is when the key stops working.",
	"exposure":               "HTTP routing and exposure settings for this service.",
	"filename":               "File name.",
	"tls_certificate_pem":    "Write-only TLS certificate PEM for provided Host certificates.",
	"tls_certificate_source": "Host TLS certificate source: automatic or provided.",
	"tls_private_key_pem":    "Write-only TLS private key PEM for provided Host certificates.",
	"granular_scopes":        "Map permissions to arrays of allowed resource IDs. An empty array grants no existing IDs. Raw created:<permission> markers require an empty array.",
	"include_created":        "Granted resource permissions to limit to selected IDs plus resources this key creates later. For example, [\"playgrounds:read\"] starts with no existing Playgrounds unless granular_scopes selects IDs for that permission.",
	"host":                   "Host name or IP address.",
	"image":                  "Docker image reference for a static service.",
	"include_runtime_status": "Include live Agent runtime status in list results.",
	"job_mode":               "Whether the Spec or Playground runs in job mode (Enterprise Tasks).",
	"job_watch":              "Watch this service's container exit status to determine Task completion.",
	"key":                    "Environment variable or secret key.",
	"label":                  "Human label shown for this API key.",
	"locked":                 "Filter Specs by whether editing is locked.",
	"mcp_json":               "MCP configuration JSON.",
	"memory_limit":           "Memory limit for the Agent runtime.",
	"mode":                   "Agent authentication mode.",
	"model_options":          "Provider-specific model options.",
	"mount_path":             "Container mount path.",
	"mounts":                 "Mounted file specifications.",
	"name":                   "Resource or service name.",
	"stops_at":               "Stop this Playground once at an RFC 3339 timestamp. Keeps data volumes for Start. Omit expires_at and never_expire. Not available for Tasks.",
	"never_expire":           "Set true to clear a scheduled Stop or automatic deletion.",
	"only_services":          "Limit a job-mode run to these Compose service names.",
	"page":                   "Page number.",
	"patches":                "Patch operations to preview or apply.",
	"path_rule":              "Optional URL path prefix rule for routing traffic to this service.",
	"per_page":               "Number of results per page.",
	"persist_volumes":        "Persist Docker volumes for the Spec.",
	"port":                   "Network port.",
	"post_init_script":       "Shell script run after Agent initialization.",
	"principal_id":           "Optional principal ID when issuing a key for a Team service principal.",
	"principal_type":         "Optional principal type (for example, Player or TeamServicePrincipal).",
	"private":                "Whether the Repository is private.",
	"project":                "Filter memories by source project name.",
	"provider":               "Provider name (AI provider for Agents and memories, or Git provider for Repositories).",
	"provider_api_key_mode":  "Boolean toggle that selects provider-api-key mode when true or oauth when false.",
	"provider_args":          "Provider-specific runtime arguments.",
	"provider_args_cli":      "Provider runtime arguments encoded as CLI flags.",
	"prompt":                 "Initial prompt or instructions for the Agent.",
	"public":                 "Whether the template version is public.",
	"q":                      "Search query.",
	"query":                  "Search query.",
	"readonly":               "Mount the file as read-only.",
	"regenerate_variables":   "Template variable names to regenerate.",
	"repository_url":         "Git repository URL.",
	"resource_type":          "Filter Audit Logs by resource type (for example, Playground, Agent, or Host).",
	"response_mode":          "Response detail mode: summary or full.",
	"result_status":          "Filter job-mode runs by result status (for example, succeeded or failed).",
	"scopes":                 "API key scopes.",
	"secret":                 "Whether this job environment entry is marked secret.",
	"service_subdomains":     "Per-service subdomain overrides.",
	"service":                "Compose service name.",
	"services":               "Per-service configuration.",
	"schedule_config":        "Scheduled job configuration object.",
	"settings":               "Additional provider-specific Agent settings object.",
	"sort":                   "Sort expression.",
	"source_type":            "Source object type.",
	"ssh_private_key":        "SSH private key.",
	"status":                 "Filter results by resource status.",
	"subdomain":              "Subdomain label assigned to this exposed service.",
	"sync_enabled":           "Enable Repository sync for the Agent.",
	"syscheck_enabled":       "Enable system checks for the Agent.",
	"system":                 "Filter by whether templates are built-in system templates.",
	"system_prompt":          "Custom system prompt text for the Agent.",
	"system_prompt_mode":     "System prompt mode: default, append, or override.",
	"main_md":                "Agent-specific main.md content.",
	"main_md_mode":           "main.md mode: default, append, or override.",
	"skill":                  "Expose the artefact as a skill.",
	"skill_enabled":          "Enable the artefact skill by default.",
	"skill_path":             "Generated skill filesystem path.",
	"skill_toggles":          "Per-skill enabled/disabled overrides.",
	"tags":                   "Filter memories by tag names.",
	"target_services":        "Compose service names affected by this file or operation.",
	"template_body":          "Template YAML body.",
	"tool_filters":           "Webhook tool filter object.",
	"trigger_config":         "Trigger configuration object.",
	"updated_after":          "Return only items updated at or after this ISO 8601 timestamp.",
	"updated_before":         "Return only items updated at or before this ISO 8601 timestamp.",
	"url":                    "Webhook destination HTTP or HTTPS URL.",
	"user":                   "SSH username.",
	"variables":              "Template variables used while rendering a template.",
	"version":                "Expected ENV pack version for optimistic concurrency checking.",
	"visibility":             "Service exposure visibility: internal or external.",
	"type":                   "Service type: static or dynamic.",
	"value":                  "Secret or job environment value to store.",
	"workdir":                "Working directory path inside the service container or Repository.",
	"workflow":               "Service build workflow (for example, build, production, or none).",
}

func fieldSchemaName(field reflect.StructField) string {
	if name := tagName(field.Tag.Get("url")); name != "" {
		return name
	}
	if name := tagName(field.Tag.Get("json")); name != "" {
		return name
	}
	return toSnakeCase(field.Name)
}

func schemaForType(t reflect.Type) map[string]any {
	if t.Kind() == reflect.Pointer {
		return schemaForType(t.Elem())
	}
	if t == reflect.TypeOf(time.Time{}) {
		return map[string]any{"type": "string", "format": "date-time"}
	}
	switch t.Kind() {
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": schemaForType(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object"}
	case reflect.Struct:
		return structSchema(t)
	default:
		return map[string]any{"type": "string"}
	}
}

func tagName(raw string) string {
	if raw == "" {
		return ""
	}
	name, _, _ := strings.Cut(raw, ",")
	return name
}

func toSnakeCase(s string) string {
	var b strings.Builder
	var prevLower bool
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 && prevLower {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
			prevLower = false
		} else {
			prevLower = unicode.IsLower(r) || unicode.IsDigit(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

func humanizeSchemaFieldName(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool {
		return r == '_' || r == '-'
	})
	for i, word := range words {
		switch strings.ToLower(word) {
		case "id":
			words[i] = "ID"
		case "api":
			words[i] = "API"
		case "ci":
			words[i] = "CI"
		case "cpu":
			words[i] = "CPU"
		case "dns":
			words[i] = "DNS"
		case "json":
			words[i] = "JSON"
		case "mcp":
			words[i] = "MCP"
		case "ssh":
			words[i] = "SSH"
		case "url":
			words[i] = "URL"
		default:
			if word == "" {
				continue
			}
			runes := []rune(strings.ToLower(word))
			runes[0] = unicode.ToUpper(runes[0])
			words[i] = string(runes)
		}
	}
	return strings.Join(words, " ")
}

func MarshalJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

func SortedOperationNames(resource string) []string {
	schemas, ok := registry[resource]
	if !ok {
		return nil
	}
	out := make([]string, 0, len(schemas))
	for op := range schemas {
		out = append(out, op)
	}
	sort.Strings(out)
	return out
}
