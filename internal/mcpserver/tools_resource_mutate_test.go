package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func TestResourceMutateDispatchesCreateAndUpdate(t *testing.T) {
	apiKey, domain := requireRealServer(t)
	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	name := fmt.Sprintf("test-builder-%d", time.Now().UnixNano())
	res, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agents",
		"operation": "create",
		"payload": map[string]any{
			"name":     name,
			"provider": "openai-codex",
		},
	})
	if err != nil {
		t.Fatalf("create dispatch: %v", err)
	}
	m := res.(*fibe.Agent)
	idFloat := m.ID

	if _, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agent",
		"operation": "update",
		"payload": map[string]any{
			"id_or_name": int(idFloat),
			"name":       name + "-renamed",
		},
	}); err != nil {
		t.Fatalf("update dispatch: %v", err)
	}
}

func TestResourceMutateRejectsInvalidPayloadBeforeAPI(t *testing.T) {
	srv := New(mockServerConfig())
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "api_key",
		"operation": "update",
		"payload": map[string]any{
			"api_key_id": 1,
			"label":      "bad",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "does not support operation") {
		t.Fatalf("expected unsupported operation error, got %v", err)
	}

	_, err = srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agent",
		"operation": "create",
		"payload": map[string]any{
			"name": "missing provider",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "provider is required") {
		t.Fatalf("expected local required-field error, got %v", err)
	}
}

func TestResourceMutateDryRunValidatesWithoutAPI(t *testing.T) {
	srv := New(mockServerConfig())
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "repositories",
		"operation": "attach",
		"dry_run":   true,
		"payload": map[string]any{
			"repo_full_name": "octocat/Hello-World",
		},
	})
	if err != nil {
		t.Fatalf("dry run dispatch: %v", err)
	}
	result := out.(map[string]any)
	if result["resource"] != "repository" || result["operation"] != "attach" || result["dry_run"] != true || result["valid"] != true {
		t.Fatalf("unexpected dry run result: %#v", result)
	}

	out, err = srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "job_env",
		"operation": "create",
		"dry_run":   true,
		"payload": map[string]any{
			"key":   "SERVICES_ONLY",
			"value": "",
		},
	})
	if err != nil {
		t.Fatalf("empty job env dry run dispatch: %v", err)
	}
	result = out.(map[string]any)
	if result["resource"] != "job_env" || result["operation"] != "create" || result["dry_run"] != true || result["valid"] != true {
		t.Fatalf("unexpected empty job env dry run result: %#v", result)
	}
}

func TestResourceMutatePlaygroundActionRequiresConfirm(t *testing.T) {
	srv := New(mockServerConfig())
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "playground",
		"operation": "action",
		"payload": map[string]any{
			"id_or_name":  42,
			"action_type": "retry_compose",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "confirm:true") {
		t.Fatalf("expected confirm:true error, got %v", err)
	}
}

func TestResourceMutateDispatchesPlaygroundActionWithConfirm(t *testing.T) {
	var hit bool
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/playgrounds/42/operations" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		hit = true
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["action_type"] != "retry_compose" || body["force"] != true {
			t.Fatalf("unexpected body: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "status": "queued"})
	}))
	defer api.Close()

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	res, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "playground",
		"operation": "action",
		"confirm":   true,
		"payload": map[string]any{
			"id_or_name":  42,
			"action_type": "retry_compose",
			"force":       true,
		},
	})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	status := res.(*fibe.PlaygroundStatus)
	if !hit || status.ID != 42 || status.Status != "queued" {
		t.Fatalf("unexpected result hit=%v status=%#v", hit, status)
	}
}

func TestResourceMutateDispatchesAgentRestartChat(t *testing.T) {
	var hit bool
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/agents/my-agent/restarts" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		hit = true
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "status": "pending", "chat_url": "https://chat.example.test"})
	}))
	defer api.Close()

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	res, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agent",
		"operation": "restart_chat",
		"payload": map[string]any{
			"id_or_name": "my-agent",
		},
	})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	session := res.(*fibe.AgentChatSession)
	if !hit || session.ID != 7 || session.Status != "pending" {
		t.Fatalf("unexpected result hit=%v session=%#v", hit, session)
	}
}

func TestResourceMutateDispatchesAgentPokeCreateAndUpdate(t *testing.T) {
	step := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step++
		switch step {
		case 1:
			if r.Method != http.MethodPost || r.URL.Path != "/api/agents/builder/pokes" {
				t.Fatalf("unexpected create request %s %s", r.Method, r.URL.Path)
			}
			var body map[string]map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode create: %v", err)
			}
			if body["agent_poke"]["schedule"] != "*/5 * * * *" || body["agent_poke"]["prompt"] != "keep going" {
				t.Fatalf("unexpected create body: %#v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "schedule": "*/5 * * * *", "prompt": "keep going", "enabled": true})
		case 2:
			if r.Method != http.MethodPatch || r.URL.Path != "/api/agents/builder/pokes/7" {
				t.Fatalf("unexpected update request %s %s", r.Method, r.URL.Path)
			}
			var body map[string]map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode update: %v", err)
			}
			if body["agent_poke"]["enabled"] != false || body["agent_poke"]["conversation_id"] != "" {
				t.Fatalf("unexpected update body: %#v", body)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "schedule": "*/5 * * * *", "prompt": "keep going", "enabled": false})
		default:
			t.Fatalf("unexpected extra request %d: %s %s", step, r.Method, r.URL.String())
		}
	}))
	defer api.Close()

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	created, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "pokes",
		"operation": "create",
		"payload": map[string]any{
			"agent_id_or_name": "builder",
			"schedule":         "*/5 * * * *",
			"prompt":           "keep going",
		},
	})
	if err != nil {
		t.Fatalf("create dispatch: %v", err)
	}
	if created.(*fibe.AgentPoke).ID != 7 {
		t.Fatalf("unexpected create result: %#v", created)
	}

	updated, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "agent_poke",
		"operation": "update",
		"payload": map[string]any{
			"agent_id_or_name": "builder",
			"poke_id":          7,
			"enabled":          false,
			"conversation_id":  "",
		},
	})
	if err != nil {
		t.Fatalf("update dispatch: %v", err)
	}
	if updated.(*fibe.AgentPoke).Enabled {
		t.Fatalf("expected disabled update result: %#v", updated)
	}
}

func TestResourceMutateDispatchesScopedActions(t *testing.T) {
	apiKey, domain := requireRealServer(t)
	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	// Credential and chat actions target records this test owns, never a shared numeric ID.
	ctx := context.Background()
	client := srv.buildBaseClient()
	suffix := time.Now().UnixNano()
	hostName := fmt.Sprintf("test-mutate-host-%d", suffix)
	acmeEmail := "test@example.com"
	domains := hostName + ".test.local"
	disabled := "disabled"
	host, err := client.Hosts.Create(ctx, &fibe.HostCreateParams{
		Name:          hostName,
		Host:          fmt.Sprintf("10.255.%d.%d", (suffix>>8)%256, suffix%256),
		Port:          2222,
		User:          "testuser",
		SSHPrivateKey: "dummy_key",
		AcmeEmail:     &acmeEmail,
		DomainsInput:  &domains,
		Status:        &disabled,
	})
	if err != nil {
		t.Fatalf("create host: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Hosts.Delete(ctx, host.ID); err != nil {
			t.Errorf("delete host %d: %v", host.ID, err)
		}
	})
	agent, err := client.Agents.Create(ctx, &fibe.AgentCreateParams{
		Name:     fmt.Sprintf("test-mutate-agent-%d", suffix),
		Provider: "openai-codex",
	})
	if err != nil {
		t.Fatalf("create agent: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Agents.Delete(ctx, agent.ID); err != nil {
			t.Errorf("delete agent %d: %v", agent.ID, err)
		}
	})

	cases := []struct {
		resource  string
		operation string
		payload   map[string]any
	}{
		{resource: "agent", operation: "restart_chat", payload: map[string]any{"id_or_name": agent.ID}},
		{resource: "host", operation: "autoconnect_token", payload: map[string]any{"ssl_mode": "http"}},
		{resource: "host", operation: "generate_ssh_key", payload: map[string]any{"id_or_name": host.ID}},
		{resource: "host", operation: "test_connection", payload: map[string]any{"id_or_name": host.ID}},
		{resource: "repository", operation: "attach", payload: map[string]any{"repo_full_name": "octocat/Hello-World"}},
		{resource: "repository", operation: "mirror", payload: map[string]any{"source_url": "https://github.com/octocat/Hello-World", "name": "mirror"}},
		{resource: "repository", operation: "sync", payload: map[string]any{"id_or_name": 3}},
		{resource: "template", operation: "fork", payload: map[string]any{"id_or_name": 4}},
		{resource: "template", operation: "source_refresh", payload: map[string]any{"id_or_name": 4}},
		{resource: "template", operation: "source_set", payload: map[string]any{"template_id_or_name": 4, "source_repository_id_or_name": 3, "source_path": "template.yml", "ci_host_id_or_name": 3}},
		{resource: "template", operation: "upgrade_specs", payload: map[string]any{"template_id_or_name": 4, "version_id": 5}},
		{resource: "template_version", operation: "toggle_public", payload: map[string]any{"template_id_or_name": 4, "version_id": 5}},
		{resource: "task", operation: "trigger", payload: map[string]any{"spec_id_or_name": 7, "host_id_or_name": 3, "name": "task"}},
		{resource: "task", operation: "rerun", payload: map[string]any{"id_or_name": 8}},
		{resource: "webhook", operation: "test", payload: map[string]any{"webhook_id": 9}},
	}

	for _, tc := range cases {
		t.Run(tc.resource+"."+tc.operation, func(t *testing.T) {
			switch tc.resource + "." + tc.operation {
			case "repository.mirror", "template.fork", "template.source_refresh", "template.source_set", "template.upgrade_specs", "template_version.toggle_public", "task.trigger", "task.rerun", "webhook.test":
				requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			}
			res, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
				"resource":  tc.resource,
				"operation": tc.operation,
				"payload":   tc.payload,
			})
			if tc.resource+"."+tc.operation == "host.generate_ssh_key" {
				if err != nil {
					t.Fatalf("generate_ssh_key on owned host %d: %v", host.ID, err)
				}
				if res.(*fibe.SSHKeyResult).PublicKey == "" {
					t.Fatal("expected non-empty public_key")
				}
				return
			}
			if err != nil && !strings.Contains(err.Error(), "404") && !strings.Contains(err.Error(), "403") && !strings.Contains(err.Error(), "422") && !strings.Contains(err.Error(), "status") {
				t.Fatalf("dispatch error not standard: %v", err)
			}
		})
	}
}

func TestResourceMutateScopedActionValidationBeforeAPI(t *testing.T) {
	srv := New(mockServerConfig())
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	for _, tc := range []struct {
		name      string
		resource  string
		operation string
		payload   map[string]any
		want      string
	}{
		{name: "bad id", resource: "template", operation: "source_refresh", payload: map[string]any{"id_or_name": 0}, want: "greater than or equal to 1"},
		{name: "unknown field", resource: "repository", operation: "mirror", payload: map[string]any{"source_url": "https://github.com/o/r", "extra": true}, want: "unsupported field"},
		{name: "old repository alias rejected", resource: "repository", operation: "attach", payload: map[string]any{"repository_url": "https://github.com/o/r"}, want: "repo_full_name is required"},
		{name: "old template id alias rejected", resource: "template", operation: "source_set", payload: map[string]any{"id": 1, "source_repository_id": 2, "source_path": "template.yml"}, want: "template_id_or_name is required"},
		{name: "unsupported pair", resource: "webhook", operation: "source_set", payload: map[string]any{"webhook_id": 1}, want: "does not support operation"},
		{name: "dedicated mutter tool", resource: "mutter", operation: "create", payload: map[string]any{"type": "proof", "body": "done"}, want: "does not support mutation operations"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
				"resource":  tc.resource,
				"operation": tc.operation,
				"payload":   tc.payload,
			})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q error, got %v", tc.want, err)
			}
		})
	}
}

func TestResourceMutateListedConcreteToolsRemoved(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", ToolSet: "full"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	for _, name := range []string{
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
		"fibe_job_env_set",
		"fibe_agents_raw_providers_get",
		"fibe_agents_raw_providers_update",
		"fibe_templates_lineage",
		"fibe_hosts_generate_ssh_key_status",
		"fibe_hosts_test_connection_status",
		"fibe_feedbacks_create",
		"fibe_feedbacks_delete",
		"fibe_feedbacks_update",
		"fibe_mutters_create",
	} {
		if _, ok := srv.dispatcher.lookup(name); ok {
			t.Fatalf("%s should not be registered", name)
		}
	}

	for _, name := range []string{
		"fibe_launch",
		"fibe_feedbacks_get",
		"fibe_feedbacks_list",
		"fibe_mutter",
	} {
		if _, ok := srv.dispatcher.lookup(name); !ok {
			t.Fatalf("%s should remain registered", name)
		}
	}
}
