package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/fibegg/sdk/internal/localconversations"
	"github.com/fibegg/sdk/internal/localplaygrounds"
	"github.com/mark3labs/mcp-go/mcp"
)

func TestProgressTokenFromContextRoundTrip(t *testing.T) {
	ctx := withProgressToken(context.Background(), "tok-42")
	if got := progressTokenFromCtx(ctx); got != "tok-42" {
		t.Fatalf("progressTokenFromCtx = %#v, want tok-42", got)
	}
	if got := progressTokenFromCtx(context.Background()); got != nil {
		t.Fatalf("empty ctx progressTokenFromCtx = %#v, want nil", got)
	}
}

func TestResponseShapeOmittedFromNonReadSchemasButAcceptedAtRuntime(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", Domain: "https://example.test", ToolSet: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	for _, writeTool := range []string{"fibe_playgrounds_action", "fibe_mutter", "fibe_pipeline", "fibe_resource_delete", "fibe_update_name"} {
		props, _ := srv.toolSchemas[writeTool]["properties"].(map[string]any)
		if _, ok := props["only"]; ok {
			t.Fatalf("%s schema should not advertise only", writeTool)
		}
		if _, ok := props["output_path"]; ok {
			t.Fatalf("%s schema should not advertise output_path", writeTool)
		}
	}
	for _, readTool := range []string{"fibe_resource_list", "fibe_resource_get", "fibe_playgrounds_debug", "fibe_agents_messages"} {
		props, _ := srv.toolSchemas[readTool]["properties"].(map[string]any)
		if _, ok := props["only"]; !ok {
			t.Fatalf("%s schema should advertise only", readTool)
		}
		if _, ok := props["output_path"]; !ok {
			t.Fatalf("%s schema should advertise output_path", readTool)
		}
	}
}

func TestAgentToolProfileExcludesAdminAndAuthTools(t *testing.T) {
	for _, tc := range []struct {
		name    string
		toolSet string
		env     string
	}{
		{name: "explicit agent toolset", toolSet: "agent"},
		{name: "env profile with core toolset", toolSet: "core", env: "agent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FIBE_MCP_TOOL_PROFILE", tc.env)
			srv := New(Config{APIKey: "pk_test", Domain: "https://example.test", ToolSet: tc.toolSet, PipelineCacheSize: 4})
			if err := srv.RegisterAll(); err != nil {
				t.Fatalf("RegisterAll: %v", err)
			}
			adv := advertisedToolNames(srv)
			for excluded := range agentProfileExcludedTools {
				if adv[excluded] {
					t.Fatalf("agent profile advertised excluded tool %q", excluded)
				}
				if _, ok := srv.dispatcher.lookup(excluded); !ok {
					t.Fatalf("excluded tool %q should remain registered in dispatcher for fibe_call", excluded)
				}
			}
			for _, kept := range []string{"fibe_resource_list", "fibe_playgrounds_action", "fibe_pipeline", "fibe_call"} {
				if !adv[kept] {
					t.Fatalf("agent profile should advertise %q", kept)
				}
			}
		})
	}
}

func TestPipelineCompactModeWithCatalog(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", Domain: "https://example.test", ToolSet: "full", PipelineCacheSize: 8})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	// compact=true with return: omits steps, keeps result and caches full steps.
	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_pipeline", map[string]any{
		"steps": []any{
			map[string]any{"id": "cat", "tool": "fibe_tools_catalog", "args": map[string]any{"name_pattern": "fibe_doctor"}},
		},
		"return":  "$.cat.count",
		"compact": true,
	})
	if err != nil {
		t.Fatalf("pipeline compact+return: %v", err)
	}
	resp := out.(map[string]any)
	if _, hasSteps := resp["steps"]; hasSteps {
		t.Fatalf("compact+return should omit steps, got %#v", resp)
	}
	if resp["result"] != float64(1) {
		t.Fatalf("result = %#v, want 1", resp["result"])
	}
	pid, _ := resp["pipeline_id"].(string)
	if pid == "" {
		t.Fatalf("expected pipeline_id for cached lookup")
	}
	cached, err := srv.dispatcher.dispatch(context.Background(), "fibe_pipeline_result", map[string]any{
		"pipeline_id": pid,
		"path":        "$.cat.count",
	})
	if err != nil || cached != float64(1) {
		t.Fatalf("cached step lookup failed: val=%#v err=%v", cached, err)
	}

	// compact=true without return: omits duplicate result.
	out2, err := srv.dispatcher.dispatch(context.Background(), "fibe_pipeline", map[string]any{
		"steps": []any{
			map[string]any{"id": "cat", "tool": "fibe_tools_catalog", "args": map[string]any{"name_pattern": "fibe_doctor"}},
		},
		"compact": true,
	})
	if err != nil {
		t.Fatalf("pipeline compact without return: %v", err)
	}
	resp2 := out2.(map[string]any)
	if _, hasResult := resp2["result"]; hasResult {
		t.Fatalf("compact without return should omit duplicate result: %#v", resp2)
	}
	if _, hasSteps := resp2["steps"]; !hasSteps {
		t.Fatalf("compact without return should keep steps: %#v", resp2)
	}
}

func TestLogsFollowFormatModes(t *testing.T) {
	api := logsFollowAPIServer(t, []string{
		`{"message":{"type":"log","stream":"stdout","service":"web","line":"hello"}}`,
		`{"message":{"type":"status","status":"running"}}`,
	}, 0, func(map[string]any) {})
	t.Cleanup(api.Close)

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	linesOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_logs_follow", map[string]any{
		"id_or_name": "demo",
		"service":    "web",
		"format":     "lines",
		"max_lines":  1,
		"duration":   "2s",
	})
	if err != nil {
		t.Fatalf("logs_follow lines: %v", err)
	}
	m := linesOut.(map[string]any)
	if _, hasEvents := m["events"]; hasEvents {
		t.Fatalf("format=lines should omit events: %#v", m)
	}
	if m["line_count"] != 1 {
		t.Fatalf("line_count = %#v, want 1", m["line_count"])
	}

	api2 := logsFollowAPIServer(t, []string{
		`{"message":{"type":"log","stream":"stdout","service":"web","line":"hello"}}`,
		`{"message":{"type":"status","status":"running"}}`,
	}, 0, func(map[string]any) {})
	t.Cleanup(api2.Close)
	srv2 := New(Config{APIKey: "pk_test", Domain: api2.URL, ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv2.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	eventsOut, err := srv2.dispatcher.dispatch(context.Background(), "fibe_logs_follow", map[string]any{
		"id_or_name": "demo",
		"service":    "web",
		"format":     "events",
		"max_lines":  1,
		"duration":   "2s",
	})
	if err != nil {
		t.Fatalf("logs_follow events: %v", err)
	}
	em := eventsOut.(map[string]any)
	if _, hasLines := em["lines"]; hasLines {
		t.Fatalf("format=events should omit lines: %#v", em)
	}
	if em["count"].(int) < 1 {
		t.Fatalf("count = %#v, want >= 1", em["count"])
	}
}

func TestPlaygroundsActionWaitAndDiagnoseOnFailure(t *testing.T) {
	var polls atomic.Int32
	var failMode atomic.Bool
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/operations"):
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "status": "reconciling"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/status"):
			n := polls.Add(1)
			if failMode.Load() {
				_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "status": "error", "state_reason": "container crashed"})
				return
			}
			status := "reconciling"
			if n >= 2 {
				status = "running"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "status": status})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/debug"):
			_ = json.NewEncoder(w).Encode(map[string]any{"playground_id": 7, "summary": "web exited 1"})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(api.Close)

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "full", Edition: "full", Yolo: true, PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_playgrounds_action", map[string]any{
		"id_or_name":    "demo",
		"action_type":   "rollout",
		"wait":          true,
		"readiness":     "lifecycle",
		"wait_interval": "10ms",
		"wait_timeout":  "2s",
	})
	if err != nil {
		t.Fatalf("action+wait: %v", err)
	}
	res := out.(map[string]any)
	if res["wait_target"] != "running" || res["runtime_status"] == nil {
		t.Fatalf("unexpected action+wait result: %#v", res)
	}

	failMode.Store(true)
	failOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_playgrounds_action", map[string]any{
		"id_or_name":          "demo",
		"action_type":         "rollout",
		"wait":                true,
		"wait_interval":       "10ms",
		"wait_timeout":        "2s",
		"diagnose_on_failure": true,
	})
	if err != nil {
		t.Fatalf("action+wait diagnose should return structured diagnostics: %v", err)
	}
	fres := failOut.(map[string]any)
	if fres["diagnostics"] == nil || fres["wait_error"] == nil {
		t.Fatalf("expected diagnostics and wait_error: %#v", fres)
	}
}

func TestResourceGetAttachmentSaveToPath(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Disposition", `attachment; filename="report.txt"`)
		_, _ = w.Write([]byte("hello attachment"))
	}))
	t.Cleanup(api.Close)

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	dest := filepath.Join(t.TempDir(), "sub", "report.txt")
	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource":     "artefact_attachment",
		"id_or_name":   "42",
		"save_to_path": dest,
	})
	if err != nil {
		t.Fatalf("artefact_attachment save_to_path: %v", err)
	}
	m := out.(map[string]any)
	if m["saved_path"] != dest || m["size"] != 16 {
		t.Fatalf("unexpected save_to_path result: %#v", m)
	}
	if _, hasB64 := m["content_base64"]; hasB64 {
		t.Fatalf("save_to_path should omit content_base64: %#v", m)
	}
	gotBytes, err := os.ReadFile(dest)
	if err != nil || string(gotBytes) != "hello attachment" {
		t.Fatalf("saved file mismatch: %q err=%v", string(gotBytes), err)
	}

	// HTTP mode without AllowLocalAccess must block save_to_path.
	srv.httpMode = true
	if _, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_get", map[string]any{
		"resource":     "artefact_attachment",
		"id_or_name":   "42",
		"save_to_path": dest,
	}); err == nil || !strings.Contains(err.Error(), "local access") {
		t.Fatalf("expected HTTP local-access refusal for save_to_path, got %v", err)
	}
}

func TestAgentsMessagesTailLimitAndWaitOptions(t *testing.T) {
	var statusPolls, livePolls atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/messages"):
			// Server returns messages newest-first and honors tail/since.
			if got := r.URL.Query().Get("tail"); got != "" && got != "2" && got != "1" {
				t.Errorf("unexpected tail query: %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"content": []any{
					map[string]any{"id": "5", "body": "e"},
					map[string]any{"id": "4", "body": "d"},
					map[string]any{"id": "3", "body": "c"},
					map[string]any{"id": "2", "body": "b"},
					map[string]any{"id": "1", "body": "a"},
				},
			})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/chats"):
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "starting"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/runtime_status"):
			n := statusPolls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                1,
				"status":            "running",
				"runtime_reachable": n >= 2,
				"authenticated":     true,
			})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/messages"):
			_ = json.NewEncoder(w).Encode(map[string]any{"accepted": true, "message_id": "m-1"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/live_state"):
			n := livePolls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"content": map[string]any{
					"isProcessing": n < 2,
					"queuedTurns":  0,
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(api.Close)

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	msgOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_agents_messages", map[string]any{
		"id_or_name": "worker",
		"tail":       2,
		"since":      "2026-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("agents_messages tail: %v", err)
	}
	data, _ := json.Marshal(msgOut)
	if !strings.Contains(string(data), `"id":"5"`) || !strings.Contains(string(data), `"id":"4"`) || strings.Contains(string(data), `"id":"1"`) {
		t.Fatalf("expected newest 2 items, got %s", data)
	}

	waitIdleOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_agents_wait", map[string]any{
		"id_or_name": "worker",
		"target":     "idle",
		"interval":   "10ms",
		"timeout":    "2s",
	})
	if err != nil {
		t.Fatalf("agents_wait idle: %v", err)
	}
	if waitIdleOut.(map[string]any)["live_state"] == nil || waitIdleOut.(map[string]any)["last_message"] == nil {
		t.Fatalf("expected live_state and last_message from fibe_agents_wait: %#v", waitIdleOut)
	}

	waitReachOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_agents_wait", map[string]any{
		"id_or_name": "worker",
		"target":     "reachable",
		"interval":   "10ms",
		"timeout":    "2s",
	})
	if err != nil {
		t.Fatalf("agents_wait reachable: %v", err)
	}
	if waitReachOut == nil {
		t.Fatalf("expected runtime status from fibe_agents_wait reachable")
	}

	startOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_agents_start_chat", map[string]any{
		"id_or_name":      "worker",
		"host_id_or_name": "host-1",
		"wait":            true,
		"interval":        "10ms",
		"timeout":         "2s",
	})
	if err != nil {
		t.Fatalf("agents_start_chat wait: %v", err)
	}
	if startOut.(map[string]any)["runtime_status"] == nil {
		t.Fatalf("expected runtime_status: %#v", startOut)
	}

	sendOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_agents_send_message", map[string]any{
		"id_or_name": "worker",
		"text":       "hello",
		"wait":       true,
		"interval":   "10ms",
		"timeout":    "2s",
	})
	if err != nil {
		t.Fatalf("agents_send_message wait: %v", err)
	}
	sm := sendOut.(map[string]any)
	if sm["live_state"] == nil || sm["last_message"] == nil {
		t.Fatalf("expected live_state and last_message: %#v", sm)
	}
}

func TestLocalPlaygroundsSummaryView(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOST_ROOT", root)
	linkDir := t.TempDir()
	t.Setenv("PLAYGROUNDS_DIR", linkDir)
	state := localplaygrounds.CurrentState{
		ID:      "11",
		Name:    "demo",
		DirName: "demo--11",
		Repos:   []localplaygrounds.RepoEntry{{Service: "web", LinkPath: filepath.Join(linkDir, "web")}},
		URLs:    []localplaygrounds.URLEntry{{Service: "web", URL: "https://demo.example.test"}},
	}
	raw, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(linkDir, ".current_playground.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	srv := New(Config{ToolSet: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_local_playgrounds_info", map[string]any{"view": "summary"})
	if err != nil {
		t.Fatalf("summary view: %v", err)
	}
	m := out.(map[string]any)
	if m["current"] == nil || m["repos"] == nil || m["urls"] == nil {
		t.Fatalf("expected current, repos, urls in summary: %#v", m)
	}
}

func TestResourceMutateValidationErrorIncludesExpectedSchema(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", Domain: "https://example.test", ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	_, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", map[string]any{
		"resource":  "secret",
		"operation": "create",
		"payload":   map[string]any{},
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
	code, status, details, _ := structuredToolErrorFields(err)
	if code != "VALIDATION_FAILED" || status != 422 {
		t.Fatalf("got code=%q status=%d, want VALIDATION_FAILED/422", code, status)
	}
	if details["expected_schema"] == nil {
		t.Fatalf("expected details.expected_schema, got %#v", details)
	}
}

func TestPipelineCompactDefaultsTrueAndOptOutFalse(t *testing.T) {
	srv := New(Config{APIKey: "pk_test", Domain: "https://example.test", ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	// Default compact=true with return omits steps.
	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_pipeline", map[string]any{
		"steps":  []any{map[string]any{"id": "s1", "tool": "fibe_schema", "args": map[string]any{"resource": "list"}}},
		"return": "$.s1",
	})
	if err != nil {
		t.Fatalf("default compact pipeline: %v", err)
	}
	m := out.(map[string]any)
	if _, hasSteps := m["steps"]; hasSteps {
		t.Fatalf("expected steps omitted by default when return is set: %#v", m)
	}
	if _, hasResult := m["result"]; !hasResult {
		t.Fatalf("expected result present: %#v", m)
	}

	// Explicit compact=false returns both steps and result.
	verboseOut, err := srv.dispatcher.dispatch(context.Background(), "fibe_pipeline", map[string]any{
		"steps":   []any{map[string]any{"id": "s1", "tool": "fibe_schema", "args": map[string]any{"resource": "list"}}},
		"return":  "$.s1",
		"compact": false,
	})
	if err != nil {
		t.Fatalf("compact=false pipeline: %v", err)
	}
	vm := verboseOut.(map[string]any)
	if _, hasSteps := vm["steps"]; !hasSteps {
		t.Fatalf("expected steps present when compact=false: %#v", vm)
	}
	if _, hasResult := vm["result"]; !hasResult {
		t.Fatalf("expected result present when compact=false: %#v", vm)
	}
}

func TestLocalPlaygroundsLinkReturnsStructuredStateInProcess(t *testing.T) {
	root := t.TempDir()
	pgDir := filepath.Join(root, "demo--11")
	srcDir := filepath.Join(root, "src-web")
	if err := os.MkdirAll(pgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	compose := "services:\n  web:\n    image: nginx:alpine\n    volumes:\n      - " + srcDir + ":/app\n    labels:\n      - com.fibe.playground_id=11\n      - com.fibe.spec=demo\n      - com.fibe.repo=web-repo\n      - com.fibe.branch=main\n"
	if err := os.WriteFile(filepath.Join(pgDir, "compose.yml"), []byte(compose), 0o600); err != nil {
		t.Fatal(err)
	}
	linkDir := t.TempDir()
	t.Setenv("HOST_ROOT", root)
	t.Setenv("PLAYGROUNDS_DIR", linkDir)
	t.Setenv("HOST_ROOT_DOMAIN", "example.test")

	srv := New(Config{APIKey: "pk_test", Domain: "https://example.test", ToolSet: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_local_playgrounds_link", map[string]any{
		"id_or_name": "demo",
	})
	if err != nil {
		t.Fatalf("fibe_local_playgrounds_link: %v", err)
	}
	m := out.(map[string]any)
	if m["current"] == nil || m["repos"] == nil || m["mounts"] == nil || m["link_dir"] != linkDir {
		t.Fatalf("expected structured link state, got %#v", m)
	}
	if _, hasStdout := m["stdout"]; hasStdout {
		t.Fatalf("expected in-process structured result without cobra stdout wrapper: %#v", m)
	}
}

func TestLocalConversationArchivePayloadOmitsRawContent(t *testing.T) {
	detail := &localconversations.ConversationDetail{
		Messages: []localconversations.ConversationMessage{{Position: 1, Role: "user", Text: "hello"}},
	}
	detail.Provider = "claude"
	detail.UUID = "conv-1"
	payload := localConversationArchivePayload(detail)
	if _, hasRaw := payload["raw_content"]; hasRaw {
		t.Fatalf("expected raw_content omitted from memorize archive payload: %#v", payload)
	}
}

func TestPlaygroundsWaitWakesOnActionCablePush(t *testing.T) {
	var polls atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/cable":
			conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
				Subprotocols: []string{"actioncable-v1-json"},
			})
			if err != nil {
				return
			}
			defer conn.Close(websocket.StatusNormalClosure, "")
			_, _, _ = conn.Read(r.Context()) // subscribe command
			_ = conn.Write(r.Context(), websocket.MessageText, []byte(`{"type":"confirm_subscription"}`))
			time.Sleep(30 * time.Millisecond)
			_ = conn.Write(r.Context(), websocket.MessageText, []byte(`{"message":{"resource":"Playground","id":7,"status":"running"}}`))
			<-r.Context().Done()
		case strings.HasSuffix(r.URL.Path, "/status"):
			n := polls.Add(1)
			status := "starting"
			if n >= 2 {
				status = "running"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       7,
				"name":     "demo",
				"status":   status,
				"services": []any{},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(api.Close)

	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	start := time.Now()
	// Use a 30s polling interval so the test only finishes quickly if /cable push wakes runWait!
	out, err := srv.dispatcher.dispatch(context.Background(), "fibe_playgrounds_wait", map[string]any{
		"id_or_name": "demo",
		"status":     "running",
		"readiness":  "lifecycle",
		"interval":   "30s",
		"timeout":    "3s",
	})
	if err != nil {
		t.Fatalf("playgrounds_wait cable push: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("expected ActionCable push wakeup well under 2s, took %s", elapsed)
	}
	if out == nil {
		t.Fatalf("expected playground runtime status payload")
	}
}

func TestScopeBasedToolAdvertisementFiltering(t *testing.T) {
	t.Setenv("FIBE_MCP_SCOPES", "playgrounds:read")
	srv := New(Config{APIKey: "pk_test", Domain: "https://example.test", ToolSet: "full", Edition: "full", PipelineCacheSize: 4})
	if err := srv.RegisterAll(); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	all := make([]mcp.Tool, 0, len(srv.mcp.ListTools()))
	for _, st := range srv.mcp.ListTools() {
		all = append(all, st.Tool)
	}
	filtered := srv.scopeTools(context.Background(), all)
	byName := map[string]mcp.Tool{}
	for _, tool := range filtered {
		byName[tool.Name] = tool
	}
	if _, ok := byName["fibe_playgrounds_wait"]; !ok {
		t.Fatalf("expected fibe_playgrounds_wait advertised for playgrounds:read")
	}
	if _, ok := byName["fibe_playgrounds_action"]; ok {
		t.Fatalf("expected fibe_playgrounds_action hidden without playgrounds:write")
	}
	if _, ok := byName["fibe_resource_delete"]; ok {
		t.Fatalf("expected fibe_resource_delete hidden without any :delete scope")
	}
	if listTool, ok := byName["fibe_resource_list"]; !ok {
		t.Fatalf("expected fibe_resource_list advertised for playgrounds:read")
	} else {
		listEnum := toolPropertyEnum(t, listTool, "resource")
		if !containsString(listEnum, "playground") {
			t.Fatalf("expected playground in filtered list enum: %#v", listEnum)
		}
		if containsString(listEnum, "secret") || containsString(listEnum, "host") {
			t.Fatalf("expected ungranted resources removed from list enum: %#v", listEnum)
		}
	}
}
