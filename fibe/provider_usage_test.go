package fibe

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

const providerUsageFixture = `{
  "schema_version": 1,
  "kind": "subscription",
  "provider": "openai-codex",
  "subprovider": null,
  "auth_mode": "oauth",
  "plan_label": "ChatGPT Pro",
  "status": "warning",
  "primary_window_id": "five_hour",
  "windows": [{
    "id": "five_hour", "label": "5h", "window_seconds": 18000,
    "used_percent": 82.4, "remaining_percent": 17.6,
    "resets_at": "2026-12-09T18:30:00Z", "status": "allowed_warning"
  }],
  "overage_status": "allowed",
  "using_overage": false,
  "balance": {
    "currency": "USD", "remaining": 4.25, "limit": null, "used": 5.75,
    "granted": 10, "topped_up": 0, "unlimited": false, "is_free_tier": false, "resets_at": null
  },
  "session_usage": {
    "input_tokens": 148200, "output_tokens": 19450, "cached_input_tokens": 91200, "total_cost_usd": null
  },
  "quota_error": null,
  "source": "passive_turn",
  "observed_at": "2026-12-09T15:10:12Z",
  "refreshable": true
}`

func TestAgentProviderUsageWireContract(t *testing.T) {
	payload := []byte(`{"id":19,"provider_usage":` + providerUsageFixture + `}`)
	var agent Agent
	var runtime AgentRuntimeStatus
	if err := json.Unmarshal(payload, &agent); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload, &runtime); err != nil {
		t.Fatal(err)
	}
	for name, snapshot := range map[string]*AgentProviderUsage{"agent": agent.ProviderUsage, "runtime": runtime.ProviderUsage} {
		t.Run(name, func(t *testing.T) {
			got, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			var wantFields, gotFields any
			if err := json.Unmarshal([]byte(providerUsageFixture), &wantFields); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(got, &gotFields); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(wantFields, gotFields) {
				t.Fatalf("snapshot = %s, want %s", got, providerUsageFixture)
			}
		})
	}
}

func TestAgentsRefreshProviderUsage(t *testing.T) {
	for _, tc := range []struct {
		name, identifier, snapshot string
		status                     int
	}{
		{"id", "19", providerUsageFixture, http.StatusOK},
		{"name without a snapshot", "build agent", "null", http.StatusOK},
		{"API error", "missing", "", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/agents/"+tc.identifier+"/provider_usage/refresh" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(tc.status)
				if tc.snapshot != "" {
					_, _ = w.Write([]byte(`{"provider_usage":` + tc.snapshot + `}`))
				}
			})
			got, err := client.Agents.RefreshProviderUsage(context.Background(), tc.identifier)
			switch {
			case tc.status != http.StatusOK:
				var apiErr *APIError
				if got != nil || !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
					t.Fatalf("snapshot = %#v, error = %v, want HTTP %d", got, err, tc.status)
				}
			case tc.snapshot == "null":
				if got != nil || err != nil {
					t.Fatalf("snapshot = %#v, error = %v, want nil", got, err)
				}
			default:
				if err != nil || got == nil || got.Provider != "openai-codex" || got.SessionUsage == nil || got.SessionUsage.InputTokens != 148200 {
					t.Fatalf("snapshot = %#v, error = %v", got, err)
				}
			}
		})
	}
}

func TestCursorAgentReadsAndFilters(t *testing.T) {
	params := AgentCreateParams{Name: "existing", Provider: ProviderCursor}
	if err := params.Validate(); err == nil {
		t.Fatal("Cursor Agent creation passed validation")
	}

	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/agents" || r.URL.Query().Get("provider") != "cursor" {
			t.Errorf("unexpected list request %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":19,"provider":"cursor"}],"meta":{"total":1}}`))
	})
	result, err := client.Agents.List(context.Background(), &AgentListParams{Provider: ProviderCursor})
	if err != nil || len(result.Data) != 1 || result.Data[0].Provider != ProviderCursor {
		t.Fatalf("list = %#v, error = %v", result, err)
	}
}
