package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func TestResolveLaunchHostIdentifierUsesEnv(t *testing.T) {
	t.Setenv("FIBE_HOST_ID", "42")

	id, err := resolveLaunchHostIdentifier(nil, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "42" {
		t.Fatalf("id=%q want 42", id)
	}
}

func TestParseGreenfieldVars(t *testing.T) {
	vars, err := parseGreenfieldVars([]string{"app_name=Tower", "tier=dev", "--subdomain=x1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vars["app_name"] != "Tower" || vars["tier"] != "dev" || vars["subdomain"] != "x1" {
		t.Fatalf("unexpected vars: %#v", vars)
	}
}

func TestParseGreenfieldServiceSubdomains(t *testing.T) {
	subdomains, err := parseGreenfieldStringMapFlags([]string{"app=tower", "admin=tower-admin"}, "service-subdomain")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if subdomains["app"] != "tower" || subdomains["admin"] != "tower-admin" {
		t.Fatalf("unexpected subdomains: %#v", subdomains)
	}

	if _, err := parseGreenfieldStringMapFlags([]string{"broken"}, "service-subdomain"); err == nil {
		t.Fatal("expected malformed service-subdomain error")
	}
}

func TestApplyGreenfieldFromFileTreatsRawComposeAsTemplateBody(t *testing.T) {
	oldFlag := flagFromFile
	oldRaw := rawPayload
	defer func() {
		flagFromFile = oldFlag
		rawPayload = oldRaw
	}()

	body := "services:\n  web:\n    image: nginx\n"
	path := filepath.Join(t.TempDir(), "template.yml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write temp template: %v", err)
	}
	flagFromFile = path

	params := &fibe.GreenfieldCreateParams{Name: "todo"}
	if err := applyGreenfieldFromFile(params); err != nil {
		t.Fatalf("applyGreenfieldFromFile: %v", err)
	}
	if params.TemplateBody != body {
		t.Fatalf("template_body=%q want %q", params.TemplateBody, body)
	}
}

func TestNormalizeTemplateBodyValueExpandsNewlines(t *testing.T) {
	got := normalizeTemplateBodyValue(`services:\n  web:\n    image: nginx\n`)
	want := "services:\n  web:\n    image: nginx\n"
	if got != want {
		t.Fatalf("body=%q want %q", got, want)
	}
}

func TestWaitForPlaygroundReachesRunning(t *testing.T) {
	statusCalls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/playgrounds/7/status":
			statusCalls++
			status := "in_progress"
			payload := map[string]any{"id": 7, "status": status}
			if statusCalls >= 2 {
				payload["status"] = "running"
				payload["services"] = []map[string]any{{"name": "web", "status": "running", "health": "healthy", "running": true}}
			}
			_ = json.NewEncoder(w).Encode(payload)
		case "/api/playgrounds/7":
			_ = json.NewEncoder(w).Encode(fibe.Playground{ID: 7, Name: "tower-defence", Status: "running"})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c := fibe.NewClient(fibe.WithDomain(srv.URL), fibe.WithAPIKey("pk_test"), fibe.WithMaxRetries(0))
	pg, err := waitForPlayground(context.Background(), c, 7, "running", time.Second, time.Millisecond, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pg.ID != 7 || pg.Status != "running" {
		t.Fatalf("unexpected playground: %#v", pg)
	}
	if statusCalls != 2 {
		t.Fatalf("statusCalls=%d want 2", statusCalls)
	}
}

func TestWaitForPlaygroundWaitsForServiceReadiness(t *testing.T) {
	statusCalls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/playgrounds/7/status":
			statusCalls++
			payload := map[string]any{
				"id":     7,
				"status": "running",
				"services": []map[string]any{{
					"name":    "api",
					"status":  "stopped",
					"running": false,
				}},
			}
			if statusCalls >= 2 {
				payload["services"] = []map[string]any{{
					"name":    "api",
					"status":  "running",
					"health":  "healthy",
					"running": true,
				}}
			}
			_ = json.NewEncoder(w).Encode(payload)
		case "/api/playgrounds/7":
			_ = json.NewEncoder(w).Encode(fibe.Playground{ID: 7, Name: "tower-defence", Status: "running"})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c := fibe.NewClient(fibe.WithDomain(srv.URL), fibe.WithAPIKey("pk_test"), fibe.WithMaxRetries(0))
	var progress []string
	pg, err := waitForPlayground(context.Background(), c, 7, "running", time.Second, time.Millisecond, func(status string) {
		progress = append(progress, status)
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pg.ID != 7 || statusCalls != 2 {
		t.Fatalf("pg=%#v statusCalls=%d, want final playground after second poll", pg, statusCalls)
	}
	if len(progress) < 2 || !strings.Contains(progress[0], "services not ready") || progress[len(progress)-1] != "running" {
		t.Fatalf("progress=%#v", progress)
	}
}

func TestWaitForPlaygroundTerminalStateIncludesDetails(t *testing.T) {
	message := "compose up failed"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/playgrounds/7/status":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                  7,
				"status":              "error",
				"error_message":       message,
				"error_step":          "compose_up",
				"error_step_label":    "Starting Containers",
				"failure_diagnostics": map[string]any{"compose_error": "bad image"},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c := fibe.NewClient(fibe.WithDomain(srv.URL), fibe.WithAPIKey("pk_test"), fibe.WithMaxRetries(0))
	_, err := waitForPlayground(context.Background(), c, 7, "running", time.Second, time.Millisecond, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	got := err.Error()
	for _, want := range []string{"playground reached terminal state: error", "error_message: compose up failed", "error_step: compose_up (Starting Containers)", "failure_diagnostics", "bad image"} {
		if !strings.Contains(got, want) {
			t.Fatalf("error %q does not contain %q", got, want)
		}
	}
}

func TestTemplateBodyPreservesShellEscapes(t *testing.T) {
	body := `services:
  auth:
    healthcheck:
      test: ["CMD-SHELL", "printf 'GET /health HTTP/1.1\\r\\nHost: localhost\\r\\n\\r\\n' | grep -q '\"UP\"'"]
`
	file := filepath.Join(t.TempDir(), "template.yaml")
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"@" + file, body} {
		got, err := readTemplateBody(input)
		if err != nil || got != body {
			t.Fatalf("body=%q want %q err=%v", got, body, err)
		}
	}
}
