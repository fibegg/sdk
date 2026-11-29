package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// requireRealServer returns the active test credentials.
// Assuming requireRealServer is defined in another test file in this package (e.g. tools_templates_change_test.go)

func cliArgsWithAuth(apiKey, domain string, args ...string) []string {
	out := []string{"--api-key", apiKey, "--domain", domain}
	return append(out, args...)
}

func TestCLIParity_ListTools(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	apiKey, domain := requireRealServer(t)
	configHome := t.TempDir()

	os.Setenv("FIBE_AGENT_ID", "999999999")
	defer os.Unsetenv("FIBE_AGENT_ID")

	moduleRoot := findModuleRoot(t)
	bin := filepath.Join(t.TempDir(), "fibe")
	build := exec.Command("go", "build", "-o", bin, "./cmd/fibe")
	build.Dir = moduleRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build fibe: %v\n%s", err, out)
	}

	srv := New(Config{APIKey: apiKey, Domain: domain, AuthSource: "--api-key flag", DomainSource: "--domain flag", ToolSet: "core", Yolo: true})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	tests := []struct {
		mcpTool string
		mcpArgs map[string]any
		cliArgs []string
	}{
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "playgrounds"},
			cliArgs: []string{"playgrounds", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "agents"},
			cliArgs: []string{"agents", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "hosts"},
			cliArgs: []string{"hosts", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "repositories"},
			cliArgs: []string{"repositories", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "tasks"},
			cliArgs: []string{"tasks", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "artefacts"},
			cliArgs: []string{"artefacts", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "specs"},
			cliArgs: []string{"specs", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "secrets"},
			cliArgs: []string{"secrets", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "api_keys"},
			cliArgs: []string{"api-keys", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "webhooks"},
			cliArgs: []string{"webhooks", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "templates"},
			cliArgs: []string{"templates", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "job_envs"},
			cliArgs: []string{"job-env", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "audit_logs"},
			cliArgs: []string{"audit-logs", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "categories"},
			cliArgs: []string{"categories", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_templates_search",
			mcpArgs: map[string]any{"query": "starter"},
			cliArgs: []string{"templates", "search", "--query", "starter", "--output", "json"},
		},
		{
			mcpTool: "fibe_status",
			mcpArgs: map[string]any{},
			cliArgs: []string{"status", "--output", "json"},
		},
		{
			mcpTool: "fibe_doctor",
			mcpArgs: map[string]any{},
			cliArgs: []string{"doctor", "--output", "json"},
		},
		{
			mcpTool: "fibe_schema",
			mcpArgs: map[string]any{"resource": "list"},
			cliArgs: []string{"schema", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_repo_status_check",
			mcpArgs: map[string]any{"github_urls": []string{"https://github.com/fibegg/fibe"}},
			cliArgs: []string{"repo-status", "check", "--url", "https://github.com/fibegg/fibe", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "webhook_delivery", "params": map[string]any{"webhook_id": float64(999999)}},
			cliArgs: []string{"webhooks", "deliveries", "999999", "--output", "json"},
		},
		{
			mcpTool: "fibe_resource_list",
			mcpArgs: map[string]any{"resource": "template_version", "params": map[string]any{"template_id_or_name": float64(999999)}},
			cliArgs: []string{"templates", "versions", "list", "999999", "--output", "json"},
		},
		{
			mcpTool: "fibe_find_github_repos",
			mcpArgs: map[string]any{},
			cliArgs: []string{"installations", "find-repos", "--output", "json"},
		},
		{
			mcpTool: "fibe_monitor_list",
			mcpArgs: map[string]any{},
			cliArgs: []string{"monitor", "list", "--output", "json"},
		},
		{
			mcpTool: "fibe_feedbacks_list",
			mcpArgs: map[string]any{},
			cliArgs: []string{"feedbacks", "list", "999999999", "--output", "json"},
		},
		{
			mcpTool: "fibe_feedbacks_get",
			mcpArgs: map[string]any{"feedback_id": 999},
			cliArgs: []string{"feedbacks", "get", "999999999", "999", "--output", "json"},
		},
		{
			mcpTool: "fibe_mutters_get",
			mcpArgs: map[string]any{"id_or_name": 999999999},
			cliArgs: []string{"mutters", "get", "999999999", "--output", "json"},
		},
		{
			mcpTool: "fibe_playgrounds_logs",
			mcpArgs: map[string]any{"id_or_name": 999999999, "service": "web"},
			cliArgs: []string{"playgrounds", "logs", "999999999", "--service", "web", "--output", "json"},
		},
		{
			mcpTool: "fibe_playgrounds_debug",
			mcpArgs: map[string]any{"id_or_name": 999999999},
			cliArgs: []string{"playgrounds", "debug", "999999999", "--output", "json"},
		},
		{
			mcpTool: "fibe_local_playgrounds_info",
			mcpArgs: map[string]any{"view": "details", "id_or_name": "nonexistent_dir_for_test"},
			cliArgs: []string{"local", "playgrounds", "info", "--view", "details", "--playground", "nonexistent_dir_for_test", "--output", "json"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.mcpTool+"_"+tc.cliArgs[0], func(t *testing.T) {
			switch tc.mcpTool + "_" + tc.cliArgs[0] {
			case "fibe_resource_list_tasks", "fibe_resource_list_artefacts", "fibe_resource_list_secrets", "fibe_resource_list_webhooks", "fibe_resource_list_templates", "fibe_resource_list_job-env", "fibe_resource_list_audit-logs", "fibe_resource_list_categories", "fibe_templates_search_templates", "fibe_feedbacks_list_feedbacks", "fibe_feedbacks_get_feedbacks", "fibe_mutters_get_mutters":
				requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			}
			mcpRes, mcpErr := srv.dispatcher.dispatch(context.Background(), tc.mcpTool, tc.mcpArgs)
			var mcpBytes []byte
			if mcpErr != nil {
				code, statusCode, details, reqId := structuredToolErrorFields(mcpErr)
				errMap := map[string]any{
					"error": map[string]any{
						"message": mcpErr.Error(),
						"code":    code,
						"status":  float64(statusCode),
					},
				}
				if details != nil {
					errMap["error"].(map[string]any)["details"] = details
				}
				if reqId != "" {
					errMap["error"].(map[string]any)["request_id"] = reqId
				}
				mcpBytes, _ = json.Marshal(errMap)
			} else {
				mcpBytes, _ = json.Marshal(mcpRes)
			}

			cmd := exec.Command(bin, cliArgsWithAuth(apiKey, domain, tc.cliArgs...)...)
			cmd.Env = append(cmd.Environ(), "FIBE_API_KEY="+apiKey, "FIBE_DOMAIN="+domain, "XDG_CONFIG_HOME="+configHome)
			cliOut, cliErr := cmd.Output()
			if cliErr != nil {
				if ee, ok := cliErr.(*exec.ExitError); ok {
					cliOut = ee.Stderr
				} else {
					t.Fatalf("CLI failed: %v", cliErr)
				}
			}

			var mcpObj, cliObj any
			if err := json.Unmarshal(mcpBytes, &mcpObj); err != nil {
				t.Fatalf("unmarshal MCP bytes: %v\nBytes: %s", err, string(mcpBytes))
			}
			if err := json.Unmarshal(cliOut, &cliObj); err != nil {
				t.Fatalf("unmarshal CLI stdout: %v\nstdout: %s", err, string(cliOut))
			}

			if errMap, ok := mcpObj.(map[string]any); ok {
				if errObj, ok := errMap["error"].(map[string]any); ok {
					errObj["request_id"] = "normalized"
					errObj["message"] = "normalized"
				}
			}
			if errMap, ok := cliObj.(map[string]any); ok {
				if errObj, ok := errMap["error"].(map[string]any); ok {
					errObj["request_id"] = "normalized"
					errObj["message"] = "normalized"
				}
			}

			if mcpMap, ok := mcpObj.(map[string]any); ok {
				delete(mcpMap, "rate_limits")
				delete(mcpMap, "Data") // Ignore data to prevent race conditions across parallel test packages
				if metaMap, ok := mcpMap["Meta"].(map[string]any); ok {
					delete(metaMap, "total")
				}
				if tc.mcpTool == "fibe_status" {
					delete(mcpMap, "playgrounds")
					delete(mcpMap, "agents")
					delete(mcpMap, "repositories")
					delete(mcpMap, "specs")
					delete(mcpMap, "hosts")
					delete(mcpMap, "secrets")
					delete(mcpMap, "api_keys")
					delete(mcpMap, "resource_quotas")
				}
			}
			if cliMap, ok := cliObj.(map[string]any); ok {
				delete(cliMap, "rate_limits")
				delete(cliMap, "Data") // Ignore data to prevent race conditions across parallel test packages
				if metaMap, ok := cliMap["Meta"].(map[string]any); ok {
					delete(metaMap, "total")
				}
				if tc.mcpTool == "fibe_status" {
					delete(cliMap, "playgrounds")
					delete(cliMap, "agents")
					delete(cliMap, "repositories")
					delete(cliMap, "specs")
					delete(cliMap, "hosts")
					delete(cliMap, "secrets")
					delete(cliMap, "api_keys")
					delete(cliMap, "resource_quotas")
				}
			}

			if !reflect.DeepEqual(mcpObj, cliObj) {
				t.Errorf("Mismatch for %s.\nMCP: %s\nCLI: %s", tc.mcpTool, string(mcpBytes), string(cliOut))
			}
		})
	}
}

func TestCLIParity_GetTools(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	apiKey, domain := requireRealServer(t)

	moduleRoot := findModuleRoot(t)
	bin := filepath.Join(t.TempDir(), "fibe")
	build := exec.Command("go", "build", "-o", bin, "./cmd/fibe")
	build.Dir = moduleRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build fibe: %v\n%s", err, out)
	}

	srv := New(Config{APIKey: apiKey, Domain: domain, ToolSet: "core", Yolo: true})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	resources := []string{"playgrounds", "agents", "hosts", "repositories", "tasks", "artefacts", "specs", "secrets", "webhooks", "templates", "job_envs"}

	for _, res := range resources {
		t.Run(res, func(t *testing.T) {
			switch res {
			case "repositories", "tasks", "artefacts", "secrets", "webhooks", "templates", "job_envs":
				requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			}
			idVal, agentID := getParityFixture(t, srv, res)

			mcpRes, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
				"resource": res,
				"id":       idVal,
			})
			if err != nil {
				t.Fatalf("MCP tool GET failed: %v", err)
			}
			mcpBytes, _ := json.Marshal(mcpRes)

			idStr := ""
			switch v := idVal.(type) {
			case int:
				idStr = fmt.Sprintf("%d", v)
			default:
				idBytes, _ := json.Marshal(idVal)
				idStr = string(idBytes)
				if len(idStr) > 0 && idStr[0] == '"' {
					idStr = idStr[1 : len(idStr)-1]
				}
			}

			cliResName := res
			switch res {
			case "api_keys":
				cliResName = "api-keys"
			case "job_envs":
				cliResName = "job-env"
			}

			var cmd *exec.Cmd
			if cliResName == "artefacts" {
				var agentIDStr string
				if v, ok := agentID.(float64); ok {
					agentIDStr = fmt.Sprintf("%d", int(v))
				} else {
					agentIDStr = "1"
				}
				cmd = exec.Command(bin, cliArgsWithAuth(apiKey, domain, cliResName, "get", agentIDStr, idStr, "--output", "json")...)
			} else {
				cmd = exec.Command(bin, cliArgsWithAuth(apiKey, domain, cliResName, "get", idStr, "--output", "json")...)
			}
			cmd.Env = append(cmd.Environ(), "FIBE_API_KEY="+apiKey, "FIBE_DOMAIN="+domain)
			cliOut, err := cmd.Output()
			if err != nil {
				if ee, ok := err.(*exec.ExitError); ok {
					t.Fatalf("CLI GET failed: %v\nStderr: %s", err, ee.Stderr)
				}
				t.Fatalf("CLI GET failed: %v", err)
			}

			var mcpObj, cliObj any
			json.Unmarshal(mcpBytes, &mcpObj)
			json.Unmarshal(cliOut, &cliObj)
			normalizeGetParityObject(res, mcpObj)
			normalizeGetParityObject(res, cliObj)

			if !reflect.DeepEqual(mcpObj, cliObj) {
				t.Errorf("Mismatch for %s GET.\nMCP: %s\nCLI: %s", res, string(mcpBytes), string(cliOut))
			}
		})

		t.Run(res+"_not_found", func(t *testing.T) {
			switch res {
			case "tasks", "artefacts", "secrets", "webhooks", "templates", "job_envs":
				requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			}
			invalidID := 999999999

			_, mcpErr := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
				"resource": res,
				"id":       invalidID,
			})
			if mcpErr == nil {
				t.Fatalf("Expected MCP tool to fail for invalid ID %d", invalidID)
			}

			// Format mcpErr the same way outputError does for JSON
			code, statusCode, details, reqId := structuredToolErrorFields(mcpErr)
			mcpErrMap := map[string]any{
				"error": map[string]any{
					"message": mcpErr.Error(),
					"code":    code,
					"status":  statusCode,
				},
			}
			if details != nil {
				mcpErrMap["error"].(map[string]any)["details"] = details
			}
			if reqId != "" {
				mcpErrMap["error"].(map[string]any)["request_id"] = reqId
			}
			mcpBytes, _ := json.Marshal(mcpErrMap)

			cliResName := res
			switch res {
			case "api_keys":
				cliResName = "api-keys"
			case "job_envs":
				cliResName = "job-env"
			}

			var cmd *exec.Cmd
			if cliResName == "artefacts" {
				cmd = exec.Command(bin, cliArgsWithAuth(apiKey, domain, cliResName, "get", fmt.Sprintf("%d", invalidID), fmt.Sprintf("%d", invalidID), "--output", "json", "--explain-errors")...)
			} else {
				cmd = exec.Command(bin, cliArgsWithAuth(apiKey, domain, cliResName, "get", fmt.Sprintf("%d", invalidID), "--output", "json", "--explain-errors")...)
			}
			cmd.Env = append(cmd.Environ(), "FIBE_API_KEY="+apiKey, "FIBE_DOMAIN="+domain)
			cliOut, err := cmd.Output()
			var cliStderr []byte
			if err != nil {
				if ee, ok := err.(*exec.ExitError); ok {
					cliStderr = ee.Stderr
				} else {
					t.Fatalf("CLI GET failed unexpectedly: %v", err)
				}
			} else {
				t.Fatalf("Expected CLI to fail, but it succeeded: %s", cliOut)
			}

			var mcpObj, cliObj any
			json.Unmarshal(mcpBytes, &mcpObj)
			if err := json.Unmarshal(cliStderr, &cliObj); err != nil {
				t.Fatalf("Failed to parse CLI stderr JSON: %v\nStderr: %s", err, cliStderr)
			}

			if !reflect.DeepEqual(mcpObj, cliObj) {
				if mcpMap, ok := mcpObj.(map[string]any); ok {
					if errMap, ok := mcpMap["error"].(map[string]any); ok {
						delete(errMap, "request_id")
						errMap["message"] = "normalized"
					}
				}
				if cliMap, ok := cliObj.(map[string]any); ok {
					if errMap, ok := cliMap["error"].(map[string]any); ok {
						delete(errMap, "request_id")
						errMap["message"] = "normalized"
					}
				}

				if !reflect.DeepEqual(mcpObj, cliObj) {
					t.Errorf("Mismatch for %s GET (Not Found).\nMCP: %v\nCLI: %v", res, mcpObj, cliObj)
				}
			}
		})
	}
}

// Each fixture lives until its resource subcase finishes. Other live tests only
// clean up their own IDs; the configured Host belongs to the suite bootstrap.
// Cleanup is best-effort, like the suite seed helpers: runtime deletion is async.
func getParityFixture(t *testing.T, srv *Server, resource string) (any, any) {
	t.Helper()
	ctx := context.Background()
	client := srv.buildBaseClient()
	name := fmt.Sprintf("get-parity-%d", time.Now().UnixNano())
	create := func(resource string, payload map[string]any) int64 {
		t.Helper()
		result, err := srv.dispatcher.dispatch(ctx, "fibe_resource_mutate", map[string]any{
			"resource": resource, "operation": "create", "payload": payload,
		})
		if err != nil {
			t.Fatalf("create owned %s fixture: %v", resource, err)
		}
		data, err := json.Marshal(result)
		if err != nil {
			t.Fatalf("marshal %s fixture: %v", resource, err)
		}
		var object struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(data, &object); err != nil || object.ID <= 0 {
			t.Fatalf("create %s fixture returned no valid ID: %v", resource, err)
		}
		t.Cleanup(func() {
			if _, err := srv.dispatcher.dispatch(ctx, "fibe_resource_delete", map[string]any{
				"resource": resource, "id": object.ID, "confirm": true,
			}); err != nil {
				t.Logf("cleanup owned %s fixture: %v", resource, err)
			}
		})
		return object.ID
	}
	host := func() int64 {
		t.Helper()
		id, err := strconv.ParseInt(os.Getenv("FIBE_TEST_HOST_ID"), 10, 64)
		if err != nil || id <= 0 {
			t.Fatal("GET parity requires the suite's FIBE_TEST_HOST_ID fixture")
		}
		if _, err := client.Hosts.Get(ctx, id); err != nil {
			t.Fatalf("get suite Host fixture: %v", err)
		}
		return id
	}
	switch resource {
	case "hosts":
		return host(), nil
	case "playgrounds", "tasks", "specs":
		compose := "services:\n  web:\n    image: nginx:alpine\n"
		payload := map[string]any{"name": name + "-spec", "base_compose_yaml": compose,
			"services": []any{map[string]any{"name": "web", "type": "static"}}}
		if resource == "tasks" {
			payload["base_compose_yaml"] = "services:\n  worker:\n    image: alpine:3\n    command: [sh, -c, 'echo done']\n    labels:\n      fibe.gg/job_watch: 'true'\n"
			payload["job_mode"] = true
			payload["services"] = []any{map[string]any{"name": "worker", "type": "static", "job_watch": true}}
		}
		specID := create("specs", payload)
		if resource == "specs" {
			return specID, nil
		}
		return create("playgrounds", map[string]any{"name": name, "spec_id_or_name": specID, "host_id_or_name": host()}), nil
	case "agents", "artefacts":
		agentID := create("agents", map[string]any{"name": name, "provider": fibe.ProviderGemini})
		if resource == "agents" {
			return agentID, nil
		}
		artefact, err := client.Artefacts.Create(ctx, agentID, &fibe.ArtefactCreateParams{Name: name + ".txt"}, strings.NewReader("GET parity fixture"), name+".txt")
		if err != nil {
			t.Fatalf("create owned artefact fixture: %v", err)
		}
		return artefact.ID, float64(agentID)
	case "repositories":
		autoInit := true
		repo, err := client.GiteaRepos.Create(ctx, &fibe.GiteaRepoCreateParams{Name: name, AutoInit: &autoInit})
		if err != nil {
			t.Fatalf("create owned repository fixture: %v", err)
		}
		if repo.RepositoryID <= 0 {
			t.Fatal("Gitea fixture returned no Repository ID")
		}
		t.Cleanup(func() {
			if err := client.Repositories.Delete(ctx, repo.RepositoryID); err != nil {
				t.Logf("cleanup owned repository fixture: %v", err)
			}
		})
		return repo.RepositoryID, nil
	case "secrets", "job_envs":
		return create(resource, map[string]any{"key": fmt.Sprintf("GET_PARITY_%d", time.Now().UnixNano()), "value": "fixture"}), nil
	case "webhooks":
		return create(resource, map[string]any{"url": "https://example.com/" + name, "events": []string{"playground.created"}}), nil
	case "templates":
		categories, err := client.TemplateCategories.List(ctx, nil)
		if err != nil || len(categories.Data) == 0 {
			t.Fatalf("GET parity requires a template category fixture: %v", err)
		}
		return create(resource, map[string]any{"name": name, "category_id": categories.Data[0].ID, "template_body": "services:\n  web:\n    image: nginx:alpine\n"}), nil
	default:
		t.Fatalf("missing GET parity fixture for %s", resource)
		return nil, nil
	}
}

func normalizeGetParityObject(resource string, obj any) {
	if resource != "playgrounds" {
		return
	}
	m, ok := obj.(map[string]any)
	if !ok {
		return
	}
	delete(m, "status")
	delete(m, "time_remaining")
	delete(m, "expiration_percentage")
	if services, ok := m["services"].([]any); ok {
		for _, service := range services {
			if serviceMap, ok := service.(map[string]any); ok {
				delete(serviceMap, "status")
			}
		}
	}
}
