package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestKeyGranularScopeArguments(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flags []string
		want  map[string][]int64
	}{
		{"omitted", nil, nil},
		{"future only", []string{"--include-created", "agents:read"}, map[string][]int64{"created:agents:read": {}}},
		{"selected and future", []string{"--include-created", "monitor:read", "--granular-scope", "agents:read=12", "--include-created", "agents:read"}, map[string][]int64{"agents:read": {12}, "created:agents:read": {}, "created:monitor:read": {}}},
		{"raw marker", []string{"--granular-scope", "created:agents:read="}, map[string][]int64{"created:agents:read": {}}},
		{"explicit empty", []string{"--granular-scope", "agents:read="}, map[string][]int64{"agents:read": {}}},
		{"multiple IDs", []string{"--granular-scope", "agents:read=12,15"}, map[string][]int64{"agents:read": {12, 15}}},
		{"independent scopes", []string{"--granular-scope", "agents:read=12", "--granular-scope", "monitor:read="}, map[string][]int64{"agents:read": {12}, "monitor:read": {}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupAuthTest(t)
			called := false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				var body struct {
					APIKey struct {
						Granular map[string][]int64 `json:"granular_scopes"`
					} `json:"api_key"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(body.APIKey.Granular, tc.want) {
					t.Errorf("restrictions=%#v want=%#v", body.APIKey.Granular, tc.want)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":1,"label":"test","scopes":["agents:read"],"granular_scopes":{},"token":"synthetic"}`))
			}))
			defer server.Close()
			t.Setenv("FIBE_DOMAIN", server.URL)
			t.Setenv("FIBE_API_KEY", "synthetic")
			cmd := RootCmd()
			cmd.SetOut(&bytes.Buffer{})
			cmd.SetErr(&bytes.Buffer{})
			cmd.SetArgs(append([]string{"--output", "json", "keys", "create", "--label", "test", "--scope", "agents:read", "--scope", "monitor:read"}, tc.flags...))
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if !called {
				t.Fatal("request missing")
			}
		})
	}
}

func TestKeyIncludeCreatedFromFileAndValidation(t *testing.T) {
	setupAuthTest(t)
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		var body struct {
			APIKey struct {
				Granular       map[string][]int64 `json:"granular_scopes"`
				IncludeCreated json.RawMessage    `json:"include_created"`
			} `json:"api_key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		want := map[string][]int64{
			"agents:read":          {12},
			"created:agents:read":  {},
			"created:agents:write": {},
		}
		if body.APIKey.IncludeCreated != nil || !reflect.DeepEqual(body.APIKey.Granular, want) {
			t.Errorf("wire payload=%#v want granular=%#v", body.APIKey, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"label":"from-file","scopes":["agents:read","agents:write"],"granular_scopes":{"agents:read":[12],"created:agents:read":[],"created:agents:write":[]},"token":"synthetic"}`))
	}))
	defer server.Close()
	t.Setenv("FIBE_DOMAIN", server.URL)
	t.Setenv("FIBE_API_KEY", "synthetic")

	payloadPath := filepath.Join(t.TempDir(), "key.json")
	payload := `{"label":"from-file","scopes":["agents:read","agents:write"],"granular_scopes":{"agents:read":[12]},"include_created":["agents:read"]}`
	if err := os.WriteFile(payloadPath, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := RootCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--output", "json", "keys", "create", "--from-file", payloadPath, "--include-created", "agents:write"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("expected HTTP request for valid --from-file payload")
	}

	called = false
	badCmd := RootCmd()
	badCmd.SetOut(&bytes.Buffer{})
	badCmd.SetErr(&bytes.Buffer{})
	badCmd.SetArgs([]string{"--output", "json", "keys", "create", "--label", "bad", "--scope", "agents:read", "--include-created", "agents:delete"})
	if err := badCmd.Execute(); err == nil {
		t.Fatal("expected local validation error for ungranted --include-created scope")
	}
	if called {
		t.Fatal("invalid --include-created scope should not call the API")
	}
}
