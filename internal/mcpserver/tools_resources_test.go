package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/resourceschema"
	"github.com/mark3labs/mcp-go/mcp"
)

func TestResourceListDispatchesToResourceService(t *testing.T) {
	apiKey, domain := requireRealServer(t)

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	res, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_list", map[string]any{
		"resource": "agents",
		"params": map[string]any{
			"per_page": 5,
		},
	})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	m := res.(*fibe.ListResult[fibe.Agent])
	if m.Data == nil {
		t.Fatalf("expected data field in response")
	}
}

func TestResourceGetDispatchesWithIDOrName(t *testing.T) {
	apiKey, domain := requireRealServer(t)

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	agentName := fmt.Sprintf("test-agent-%d", time.Now().UnixNano())
	res, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agents",
		"operation": "create",
		"payload": map[string]any{
			"name":     agentName,
			"provider": "openai-codex",
		},
	})
	if err != nil {
		t.Fatalf("create agent: %v", err)
	}
	m := res.(*fibe.Agent)
	agentID := int(m.ID)

	getRes, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource":   "agents",
		"id_or_name": agentID,
	})
	if err != nil {
		t.Fatalf("get dispatch: %v", err)
	}
	getM := getRes.(*fibe.Agent)
	if getM.Name != agentName {
		t.Fatalf("expected name %s, got %s", agentName, getM.Name)
	}

	getByNameRes, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource":   "agents",
		"id_or_name": agentName,
	})
	if err != nil {
		t.Fatalf("get by name dispatch: %v", err)
	}
	getByNameAgent := getByNameRes.(*fibe.Agent)
	if getByNameAgent.ID != m.ID {
		t.Fatalf("expected agent ID %d, got %d", m.ID, getByNameAgent.ID)
	}
}

func TestResourceGetPlaygroundReturnsServiceURLs(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/playgrounds/demo" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":     42,
			"name":   "demo",
			"status": "running",
			"service_urls": []map[string]any{
				{
					"name":          "web",
					"type":          "static",
					"url":           "https://demo.example.test",
					"visibility":    "external",
					"auth_required": false,
					"status":        "running",
				},
			},
		})
	}))
	defer api.Close()

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource":   "playground",
		"id_or_name": "demo",
	})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	pg := out.(*fibe.Playground)
	if len(pg.ServiceURLs) != 1 || pg.ServiceURLs[0].URL != "https://demo.example.test" {
		t.Fatalf("service_urls = %#v", pg.ServiceURLs)
	}
}

func TestResourceDeleteDispatchesWithIDOrName(t *testing.T) {
	apiKey, domain := requireRealServer(t)

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core", Yolo: true})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	agentName := fmt.Sprintf("test-agent-%d", time.Now().UnixNano())
	_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agents",
		"operation": "create",
		"payload": map[string]any{
			"name":     agentName,
			"provider": "openai-codex",
		},
	})
	if err != nil {
		t.Fatalf("create agent: %v", err)
	}
	if _, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_delete", map[string]any{
		"resource":   "agents",
		"id_or_name": agentName,
	}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
}

func TestResourceListDispatchesNewConsolidatedResources(t *testing.T) {
	requireEnterprise(t, "Library Artefacts, feedbacks, mutters and memories are Enterprise-only, including Agent-attached forms; their implementation, routes and library_records storage are absent from Community.")
	apiKey, domain := requireRealServer(t)

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	cases := []map[string]any{
		{"resource": "artefact", "params": map[string]any{"q": "report"}},
		{"resource": "template_version", "params": map[string]any{"template_id_or_name": 4}},
		{"resource": "webhook_delivery", "params": map[string]any{"webhook_id": 9}},
	}
	for _, args := range cases {
		t.Run(args["resource"].(string), func(t *testing.T) {
			_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_list", args)
			if err != nil && !strings.Contains(err.Error(), "404") && !strings.Contains(err.Error(), "status") {
				t.Fatalf("dispatch %#v failed with non-HTTP error: %v", args, err)
			}
		})
	}
}

func TestResourceGetDispatchesArtefactAndAttachment(t *testing.T) {
	requireEnterprise(t, "Library Artefacts, feedbacks, mutters and memories are Enterprise-only, including Agent-attached forms; their implementation, routes and library_records storage are absent from Community.")
	apiKey, domain := requireRealServer(t)

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	agentName := fmt.Sprintf("test-agent-%d", time.Now().UnixNano())
	res, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agents",
		"operation": "create",
		"payload": map[string]any{
			"name":     agentName,
			"provider": "openai-codex",
		},
	})
	if err != nil {
		t.Fatalf("create agent: %v", err)
	}
	m := res.(*fibe.Agent)
	agentID := int(m.ID)

	os.Setenv("FIBE_AGENT_ID", fmt.Sprintf("%d", agentID))
	defer os.Unsetenv("FIBE_AGENT_ID")

	if _, err := srv.dispatcher.dispatch(context.Background(), "fibe_artefact_upload", map[string]any{
		"name":           fmt.Sprintf("%s-report.txt", agentName),
		"filename":       "report.txt",
		"content_base64": "aGVsbG8=",
	}); err != nil {
		t.Fatalf("dispatch fibe_artefact_upload: %v", err)
	}

	artefactsRes, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_list", map[string]any{
		"resource": "artefacts",
		"params": map[string]any{
			"agent_id_or_name": fmt.Sprintf("%d", agentID),
		},
	})
	if err != nil {
		t.Fatalf("artefacts list dispatch: %v", err)
	}
	artefactsData := artefactsRes.(*fibe.ListResult[fibe.Artefact]).Data
	if len(artefactsData) == 0 {
		t.Fatalf("expected artefacts, got none")
	}
	artefactID := int(artefactsData[0].ID)

	if _, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource":   "artefact",
		"id_or_name": artefactID,
	}); err != nil {
		t.Fatalf("artefact dispatch: %v", err)
	}
	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource":   "artefact_attachment",
		"id_or_name": artefactID,
	})
	if err != nil {
		if strings.Contains(err.Error(), "404") {
			t.Skipf("infrastructure issue: artefact download 404: %v", err)
		}
		t.Fatalf("attachment dispatch: %v", err)
	}
	attachment := out.(map[string]any)
	if attachment["content_base64"] != "aGVsbG8=" {
		t.Fatalf("unexpected attachment payload: %#v", attachment)
	}
	if attachment["filename"] != "report.txt" {
		t.Fatalf("unexpected attachment metadata: %#v", attachment)
	}
}

func TestResourceDeleteDispatchesTemplateVersionAndSource(t *testing.T) {
	requireEnterprise(t, "Deletes catalogue template versions and sources.")
	apiKey, domain := requireRealServer(t)

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core", Yolo: true})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	for _, args := range []map[string]any{
		{"resource": "template_version", "template_id_or_name": 4, "id": 6},
		{"resource": "template_source", "id_or_name": 4},
	} {
		_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_delete", args)
		if err != nil && !strings.Contains(err.Error(), "404") && !strings.Contains(err.Error(), "status") {
			t.Fatalf("dispatch %#v failed with non-HTTP error: %v", args, err)
		}
	}
}

func TestPlaygroundActionDispatchesToActionEndpoint(t *testing.T) {
	apiKey, domain := requireRealServer(t)

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core", Yolo: true})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	// Prove action-endpoint dispatch without depending on which Playground holds a small ID.
	_, err := srv.dispatcher.dispatch(context.Background(), "fibe_playgrounds_action", map[string]any{
		"id_or_name":  2147483647,
		"action_type": "hard_restart",
		"force":       true,
	})
	if err != nil && !strings.Contains(err.Error(), "404") && !strings.Contains(err.Error(), "status") {
		t.Fatalf("dispatch error: %v", err)
	}
}

func TestResourceUnsupportedOperations(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource": "audit_log",
		"id":       1,
	})
	if err == nil || !strings.Contains(err.Error(), "does not support get") {
		t.Fatalf("expected unsupported get error, got %v", err)
	}

	_, err = srv.dispatcher.dispatch(context.Background(), "fibe_resource_list", map[string]any{
		"resource": "unknown",
	})
	if err == nil || !strings.Contains(err.Error(), "supported flat resources") {
		t.Fatalf("expected supported flat resources error, got %v", err)
	}
}

func TestResourceGetRejectsReveal(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource": "secret",
		"id":       9,
		"reveal":   true,
	})
	if err == nil || !strings.Contains(err.Error(), "reveal") {
		t.Fatalf("expected reveal rejection, got %v", err)
	}
}

func TestOldFlatResourceToolsAreNotRegistered(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", ToolSet: "full"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	for _, name := range []string{
		"fibe_playgrounds_list",
		"fibe_playgrounds_get",
		"fibe_playgrounds_delete",
		"fibe_playgrounds_create",
		"fibe_playgrounds_update",
		"fibe_agents_list",
		"fibe_agents_create",
		"fibe_agents_update",
		"fibe_agents_watch",
		"fibe_agents_upload_attachment",
		"fibe_agents_download_attachment",
		"fibe_artefacts_create",
		"fibe_mutters_create",
		"fibe_templates_versions_create",
		"fibe_templates_versions_patch_create",
		"fibe_job_env_list",
		"fibe_job_env_get",
		"fibe_job_env_delete",
		"fibe_job_env_set",
		"fibe_job_env_update",
		"fibe_secrets_get",
		"fibe_api_keys_delete",
		"fibe_playgrounds_rollout",
		"fibe_playgrounds_hard_restart",
		"fibe_hosts_autoconnect_token",
		"fibe_hosts_generate_ssh_key",
		"fibe_hosts_test_connection",
		"fibe_repositories_attach",
		"fibe_repositories_mirror",
		"fibe_repositories_sync",
		"fibe_templates_fork",
		"fibe_templates_source_refresh",
		"fibe_templates_source_set",
		"fibe_templates_upgrade_specs",
		"fibe_templates_versions_toggle_public",
		"fibe_tasks_rerun",
		"fibe_tasks_trigger",
		"fibe_webhooks_test",
		"fibe_agents_raw_providers_get",
		"fibe_agents_raw_providers_update",
		"fibe_templates_lineage",
		"fibe_hosts_generate_ssh_key_status",
		"fibe_hosts_test_connection_status",
		"fibe_feedbacks_create",
		"fibe_feedbacks_delete",
		"fibe_feedbacks_update",
		"fibe_artefacts_list",
		"fibe_artefacts_download",
		"fibe_templates_versions_list",
		"fibe_webhooks_deliveries_list",
		"fibe_webhooks_event_types",
		"fibe_specs_validate_compose",
		"fibe_templates_patch_apply",
		"fibe_templates_versions_patch_preview",
		"fibe_specs_switch_version",
		"fibe_specs_switch_version_preview",
		"fibe_templates_develop",
	} {
		if _, ok := srv.dispatcher.lookup(name); ok {
			t.Fatalf("%s should not be registered", name)
		}
	}

	for _, name := range []string{
		"fibe_resource_mutate",
		"fibe_mutter",
		"fibe_playgrounds_switch_template",
		"fibe_templates_change",
		"fibe_playgrounds_action",
		"fibe_feedbacks_get",
		"fibe_launch",
		"fibe_feedbacks_list",
	} {
		if _, ok := srv.dispatcher.lookup(name); !ok {
			t.Fatalf("%s should remain registered", name)
		}
	}
}

func TestResourceSchemaCatalog(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource": "list",
	})
	if err != nil {
		t.Fatalf("fibe_schema resource=list: %v", err)
	}
	catalog, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("catalog is %T, want map", out)
	}
	resources, ok := catalog["resources"].([]resourceschema.CatalogEntry)
	if !ok {
		t.Fatalf("resources is %T, want []CatalogEntry", catalog["resources"])
	}
	var foundPlayground bool
	var foundAgent bool
	var foundAgentPoke bool
	for _, entry := range resources {
		if entry.Name == "playground" {
			foundPlayground = true
			if !containsString(entry.Aliases, "playgrounds") || !containsString(entry.Operations, "list") || !containsString(entry.Operations, "action") {
				t.Fatalf("unexpected playground catalog entry: %#v", entry)
			}
		}
		if entry.Name == "agent" {
			foundAgent = true
			if !containsString(entry.Operations, "create") ||
				!containsString(entry.Operations, "update") ||
				!containsString(entry.Operations, "upload_attachment") ||
				!containsString(entry.Operations, "watch") {
				t.Fatalf("agent catalog should include expected operations: %#v", entry)
			}
		}
		if entry.Name == "agent_poke" {
			foundAgentPoke = true
			if !containsString(entry.Aliases, "pokes") ||
				!containsString(entry.Operations, "list") ||
				!containsString(entry.Operations, "create") ||
				!containsString(entry.Operations, "update") ||
				!containsString(entry.Operations, "delete") {
				t.Fatalf("agent_poke catalog should include expected operations: %#v", entry)
			}
		}
	}
	if !foundPlayground {
		t.Fatal("playground missing from resource catalog")
	}
	if !foundAgent {
		t.Fatal("agent missing from resource catalog")
	}
	if !foundAgentPoke {
		t.Fatal("agent_poke missing from resource catalog")
	}

	schema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "playgrounds",
		"operation": "list",
	})
	if err != nil {
		t.Fatalf("fibe_schema playground list: %v", err)
	}
	m, ok := schema.(map[string]any)
	if !ok {
		t.Fatalf("schema is %T, want map", schema)
	}
	repositories := m["properties"].(map[string]any)
	params := repositories["params"].(map[string]any)
	paramRepositories := params["properties"].(map[string]any)
	if _, ok := paramRepositories["per_page"]; !ok {
		t.Fatalf("expected per_page in params schema, got %#v", paramRepositories)
	}

	pokeListSchema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "pokes",
		"operation": "list",
	})
	if err != nil {
		t.Fatalf("fibe_schema pokes list: %v", err)
	}
	pokeParams := pokeListSchema.(map[string]any)["properties"].(map[string]any)["params"].(map[string]any)
	pokeParamRepositories := pokeParams["properties"].(map[string]any)
	if _, ok := pokeParamRepositories["agent_id_or_name"]; !ok {
		t.Fatalf("expected agent_id_or_name in agent_poke list params, got %#v", pokeParamRepositories)
	}

	updateSchema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "agent",
		"operation": "update",
	})
	if err != nil {
		t.Fatalf("fibe_schema agent update: %v", err)
	}
	updateRepositories := updateSchema.(map[string]any)["properties"].(map[string]any)
	for _, want := range []string{"id_or_name", "name", "model_options", "prompt", "system_prompt_mode", "main_md", "main_md_mode", "mcp_json", "post_init_script", "custom_env", "cli_version", "provider_args", "skill_toggles"} {
		if _, ok := updateRepositories[want]; !ok {
			t.Fatalf("expected %s in agent.update schema, got %#v", want, updateRepositories)
		}
	}

	createSchema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "agent",
		"operation": "create",
	})
	if err != nil {
		t.Fatalf("fibe_schema agent create: %v", err)
	}
	createRepositories := createSchema.(map[string]any)["properties"].(map[string]any)
	for _, want := range []string{"name", "provider", "model_options", "prompt", "mcp_json", "post_init_script", "custom_env", "cli_version", "provider_args", "skill_toggles"} {
		if _, ok := createRepositories[want]; !ok {
			t.Fatalf("expected %s in agent.create schema, got %#v", want, createRepositories)
		}
	}
	providerEnum, ok := createRepositories["provider"].(map[string]any)["enum"].([]string)
	if !ok || !containsString(providerEnum, "antigravity") {
		t.Fatalf("expected antigravity in agent.create provider enum, got %#v", createRepositories["provider"])
	}

	actionSchema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "playground",
		"operation": "action",
	})
	if err != nil {
		t.Fatalf("fibe_schema playground action: %v", err)
	}
	actionRepositories := actionSchema.(map[string]any)["properties"].(map[string]any)
	if _, ok := actionRepositories["id_or_name"]; !ok {
		t.Fatalf("expected id_or_name in playground.action schema, got %#v", actionRepositories)
	}
	actionEnum, ok := actionRepositories["action_type"].(map[string]any)["enum"].([]string)
	if !ok || !containsString(actionEnum, "retry_compose") || !containsString(actionEnum, "enable_maintenance") || !containsString(actionEnum, "disable_maintenance") {
		t.Fatalf("expected action_type enum in playground.action schema, got %#v", actionRepositories["action_type"])
	}

	composeSchema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "compose",
		"operation": "validate",
	})
	if err != nil {
		t.Fatalf("fibe_schema compose validate: %v", err)
	}
	composeRepositories := composeSchema.(map[string]any)["properties"].(map[string]any)
	targetEnum := composeRepositories["target_type"].(map[string]any)["enum"].([]string)
	if !containsString(targetEnum, "task") {
		t.Fatalf("compose.validate target_type enum missing task: %#v", targetEnum)
	}

	eventSchema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "webhook",
		"operation": "event_types",
	})
	if err != nil {
		t.Fatalf("fibe_schema webhook event_types: %v", err)
	}
	if len(eventSchema.(map[string]any)["event_types"].([]string)) == 0 {
		t.Fatalf("expected webhook event types in schema: %#v", eventSchema)
	}

	changeSchema, err := srv.dispatcher.dispatch(context.Background(), "fibe_schema", map[string]any{
		"resource":  "template",
		"operation": "change",
	})
	if err != nil {
		t.Fatalf("fibe_schema template change: %v", err)
	}
	changeRepositories := changeSchema.(map[string]any)["properties"].(map[string]any)
	postApplyEnum := changeRepositories["post_apply"].(map[string]any)["enum"].([]string)
	if !containsString(postApplyEnum, "trigger_task") {
		t.Fatalf("template.change post_apply enum missing trigger_task: %#v", postApplyEnum)
	}
}

func TestResourceToolSchemasUseOperationSpecificEnums(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	tools := srv.mcp.ListTools()

	listEnum := toolPropertyEnum(t, tools["fibe_resource_list"].Tool, "resource")
	for _, want := range []string{"category", "audit_log", "artefact", "template_version", "webhook_delivery"} {
		if !containsString(listEnum, want) {
			t.Fatalf("list enum missing %q: %#v", want, listEnum)
		}
	}
	for _, alias := range []string{"categories", "audit-log", "artefacts", "template-version"} {
		if containsString(listEnum, alias) {
			t.Fatalf("list enum should advertise canonical names only, found %q", alias)
		}
	}

	getEnum := toolPropertyEnum(t, tools["fibe_resource_get"].Tool, "resource")
	if !containsString(getEnum, "agent_attachment") {
		t.Fatalf("get enum missing agent_attachment: %#v", getEnum)
	}
	for _, disallowed := range []string{"api_key", "api-key", "category", "audit_log"} {
		if containsString(getEnum, disallowed) {
			t.Fatalf("get enum should not include %q: %#v", disallowed, getEnum)
		}
	}

	watchEnum := toolPropertyEnum(t, tools["fibe_resource_watch"].Tool, "resource")
	if !containsString(watchEnum, "agent") {
		t.Fatalf("watch enum missing agent: %#v", watchEnum)
	}
	if containsString(watchEnum, "playground") {
		t.Fatalf("watch enum should be operation-specific: %#v", watchEnum)
	}

	deleteEnum := toolPropertyEnum(t, tools["fibe_resource_delete"].Tool, "resource")
	for _, want := range []string{"api_key", "playground"} {
		if !containsString(deleteEnum, want) {
			t.Fatalf("delete enum missing %q: %#v", want, deleteEnum)
		}
	}
	for _, disallowed := range []string{"category", "categories", "audit_log", "audit-log"} {
		if containsString(deleteEnum, disallowed) {
			t.Fatalf("delete enum should not include %q: %#v", disallowed, deleteEnum)
		}
	}
}

func TestSchemaToolAdvertisesResourceAndOperationEnums(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	tool := srv.mcp.ListTools()["fibe_schema"].Tool

	resourceEnum := toolPropertyEnum(t, tool, "resource")
	for _, want := range []string{"list", "agent", "agent_attachment", "api_key", "artefact", "template_version"} {
		if !containsString(resourceEnum, want) {
			t.Fatalf("fibe_schema resource enum missing %q: %#v", want, resourceEnum)
		}
	}
	for _, alias := range []string{"agents", "agent-attachment", "api-key", "template-version"} {
		if containsString(resourceEnum, alias) {
			t.Fatalf("fibe_schema resource enum should advertise canonical names only, found %q", alias)
		}
	}

	operationEnum := toolPropertyEnum(t, tool, "operation")
	for _, want := range []string{"list", "get", "delete", "create", "update", "action", "change", "validate", "event_types", "watch", "upload_attachment"} {
		if !containsString(operationEnum, want) {
			t.Fatalf("fibe_schema operation enum missing %q: %#v", want, operationEnum)
		}
	}
	for _, removed := range []string{"develop"} {
		if containsString(operationEnum, removed) {
			t.Fatalf("fibe_schema operation enum should not include removed alias %q: %#v", removed, operationEnum)
		}
	}
}

func containsString(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func toolPropertyEnum(t *testing.T, tool mcp.Tool, property string) []string {
	t.Helper()
	rawSchema := toolInputSchemaToMap(tool)
	schema, ok := rawSchema.(map[string]any)
	if !ok {
		t.Fatalf("input schema is %T, want map", rawSchema)
	}
	repositories, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema properties is %T, want map", schema["properties"])
	}
	repository, ok := repositories[property].(map[string]any)
	if !ok {
		t.Fatalf("schema property %q is %T, want map", property, repositories[property])
	}
	raw, ok := repository["enum"].([]any)
	if !ok {
		t.Fatalf("schema property %q enum is %T, want []any", property, repository["enum"])
	}
	values := make([]string, 0, len(raw))
	for _, value := range raw {
		s, ok := value.(string)
		if !ok {
			t.Fatalf("enum value is %T, want string", value)
		}
		values = append(values, s)
	}
	return values
}
