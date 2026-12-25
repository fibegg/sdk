package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestAgentVPNMutation(t *testing.T) {
	got := make(chan map[string]any, 4)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/agents/7" && r.URL.Path != "/api/agents" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		var body struct {
			Agent map[string]any `json:"agent"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		got <- body.Agent
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "name": "builder"})
	}))
	defer api.Close()
	srv := New(Config{APIKey: "pk_test", Domain: api.URL, ToolSet: "core"})
	if err := srv.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		op      string
		payload map[string]any
	}{
		{"create", map[string]any{"name": "builder", "provider": "gemini", "vpn": map[string]any{"provider": "wireguard", "credentials": map[string]any{"config": map[string]any{"value": "fake-vpn-material"}}}}},
		{"update", map[string]any{"id_or_name": "7", "vpn": map[string]any{"provider": "netbird", "credentials": map[string]any{"setup_key": map[string]any{"secret_id": "9"}}}}},
		{"update", map[string]any{"id_or_name": "7", "vpn": nil}},
		{"update", map[string]any{"id_or_name": "7", "name": "new-name"}},
	} {
		args := map[string]any{"resource": "agent", "operation": test.op, "payload": test.payload}
		redacted, _ := json.Marshal(redactSensitive(args))
		if strings.Contains(string(redacted), "fake-vpn-material") {
			t.Fatal("MCP audit contains the VPN credential")
		}
		want, present := test.payload["vpn"]
		if _, err := srv.dispatcher.dispatch(context.Background(), "fibe_resource_mutate", args); err != nil {
			t.Fatal(err)
		}
		select {
		case agent := <-got:
			v, ok := agent["vpn"]
			if present != ok || !reflect.DeepEqual(want, v) {
				t.Fatalf("incorrect VPN mutation in %s", test.op)
			}
		default:
			t.Fatal("no Agent mutation")
		}
	}
}
