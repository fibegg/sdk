package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fibegg/sdk/fibe"
)

func TestLaunchArgsAcceptComposeYAML(t *testing.T) {
	params, err := launchArgs(context.Background(), nil, map[string]any{
		"name":              "todo",
		"compose_yaml":      "services:\n  web:\n    image: nginx\n",
		"create_playground": false,
		"persist_volumes":   true,
	})
	if err != nil {
		t.Fatalf("launchArgs: %v", err)
	}
	if params.Name != "todo" || params.ComposeYAML == "" {
		t.Fatalf("unexpected params: %#v", params)
	}
	if params.PersistVolumes == nil || *params.PersistVolumes != true {
		t.Fatalf("persist volumes = %#v, want true", params.PersistVolumes)
	}
}

func TestLaunchArgsAcceptGitHubRepository(t *testing.T) {
	client := githubInstallationTestClient(t)
	params, err := launchArgs(context.Background(), client, map[string]any{
		"repository_url":    "owner/repo@feature/foo",
		"config_path":       "deploy/fibe.yml",
		"create_playground": false,
	})
	if err != nil {
		t.Fatalf("launchArgs: %v", err)
	}
	if params.Name != "repo" || params.RepositoryURL != "https://github.com/owner/repo" {
		t.Fatalf("unexpected repository params: %#v", params)
	}
	if params.GitHubRef != "feature/foo" || params.ConfigPath != "deploy/fibe.yml" {
		t.Fatalf("unexpected config selector params: %#v", params)
	}
	if params.GitHubInstallationID == nil || *params.GitHubInstallationID != 123 {
		t.Fatalf("unexpected github installation: %#v", params.GitHubInstallationID)
	}
}

func githubInstallationTestClient(t *testing.T) *fibe.Client {
	t.Helper()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/installations" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":7,"provider":"github","installation_id":123,"installation_account":"owner"}],"meta":{"total":1}}`))
	}))
	t.Cleanup(api.Close)
	return fibe.NewClient(fibe.WithBaseURL(api.URL), fibe.WithAPIKey("pk_test"), fibe.WithMaxRetries(0))
}

func TestPlaygroundStopDeadline(t *testing.T) {
	const deadline = "2027-01-15T18:00:00Z"
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		pg := body["playground"]
		if pg["stops_at"] != deadline || pg["expires_at"] != nil {
			t.Errorf("wrong schedule: %v", pg)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "stops_at": deadline})
	}))
	defer api.Close()
	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "full"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	spec := map[string]any{"name": "demo", "spec_id_or_name": "1", "host_id_or_name": "2", "stops_at": deadline}
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"fibe_launch", spec},
		{"fibe_resource_mutate", map[string]any{"resource": "playground", "operation": "create", "payload": spec}},
		{"fibe_resource_mutate", map[string]any{"resource": "playground", "operation": "update", "payload": map[string]any{"id_or_name": "demo", "stops_at": deadline}}},
	} {
		if _, err := srv.dispatcher.dispatch(context.Background(), tc.tool, tc.args); err != nil {
			t.Fatalf("%s: %v", tc.tool, err)
		}
	}
}
