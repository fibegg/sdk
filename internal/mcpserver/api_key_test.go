package mcpserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestAPIKeyIncludeCreated(t *testing.T) {
	var calls atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body struct {
			Key struct {
				Granular map[string][]int64 `json:"granular_scopes"`
				Option   json.RawMessage    `json:"include_created"`
			} `json:"api_key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		want := map[string][]int64{"agents:read": {12}, "created:agents:read": {}, "created:agents:write": {}}
		if body.Key.Option != nil || !reflect.DeepEqual(body.Key.Granular, want) {
			t.Errorf("payload %#v", body.Key)
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "granular_scopes": want})
	}))
	defer api.Close()
	srv := New(Config{APIKey: "fixture", Domain: api.URL, ToolSet: "full", Edition: "full"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"label": "preview", "scopes": []any{"agents:read", "agents:write"}, "granular_scopes": map[string]any{"agents:read": []any{float64(12)}}}
	args := map[string]any{"resource": "api_key", "operation": "create", "payload": payload, "dry_run": true}
	run := func() error { _, err := srv.dispatcher.dispatch(t.Context(), "fibe_resource_mutate", args); return err }
	payload["include_created"] = []any{"agents:delete"}
	if err := run(); err == nil {
		t.Fatal("dry run accepted ungranted scope")
	}
	payload["include_created"] = []any{"agents:read", "agents:write"}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatal("dry run made a request")
	}
	args["dry_run"] = false
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Errorf("got %d requests", calls.Load())
	}
}
