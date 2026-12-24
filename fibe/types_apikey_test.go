package fibe

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestAPIKeyCreatedPermissions(t *testing.T) {
	params := APIKeyCreateParams{
		Label:          "preview",
		Scopes:         []string{"playgrounds:manage", "git_credentials:read"},
		GranularScopes: map[string][]int64{"playgrounds:read": {42}, "github:repositories": {8}, "github:contents:read": {8}},
		IncludeCreated: []string{"playgrounds:read", "playgrounds:write", "playgrounds:read"},
	}
	want := map[string][]int64{
		"playgrounds:read": {42}, "created:playgrounds:read": {}, "created:playgrounds:write": {},
		"github:repositories": {8}, "github:contents:read": {8},
	}
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/api_keys" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body struct {
			Key APIKeyCreateParams `json:"api_key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if body.Key.IncludeCreated != nil || !reflect.DeepEqual(body.Key.GranularScopes, want) || !reflect.DeepEqual(body.Key.Scopes, params.Scopes) {
			t.Errorf("unexpected key payload %#v", body.Key)
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"granular_scopes": want})
	})
	key, err := c.APIKeys.Create(t.Context(), &params)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(key.GranularScopes, want) {
		t.Fatalf("decoded restrictions %#v", key.GranularScopes)
	}
	if len(params.GranularScopes) != 3 || len(params.IncludeCreated) != 3 {
		t.Fatal("mutated caller's params")
	}
}

func TestAPIKeyGranularScopesDecodedOnListAndRotate(t *testing.T) {
	want := map[string][]int64{
		"agents:read":          {42},
		"agents:write":         {},
		"created:agents:read":  {},
		"created:agents:write": {},
	}
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/api_keys":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"id": 7, "label": "scoped", "scopes": []string{"agents:read", "agents:write"}, "granular_scopes": want}},
				"meta": map[string]any{"total": 1, "page": 1, "per_page": 25},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/api_keys/7/rotate":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": 8, "label": "scoped", "scopes": []string{"agents:read", "agents:write"}, "granular_scopes": want, "token": "fibe_test_rotated",
			})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	listed, err := c.APIKeys.List(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Data) != 1 || !reflect.DeepEqual(listed.Data[0].GranularScopes, want) {
		t.Fatalf("listed granular_scopes = %#v, want %#v", listed.Data, want)
	}

	rotated, err := c.APIKeys.Rotate(t.Context(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rotated.GranularScopes, want) {
		t.Fatalf("rotated granular_scopes = %#v, want %#v", rotated.GranularScopes, want)
	}
}

func TestAPIKeyIncludeCreatedWildcardAndManage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params APIKeyCreateParams
		want   map[string][]int64
	}{
		{
			name:   "manage scope opt-in",
			params: APIKeyCreateParams{Label: "m", Scopes: []string{"playgrounds:manage"}, IncludeCreated: []string{"playgrounds:manage"}},
			want:   map[string][]int64{"created:playgrounds:manage": {}},
		},
		{
			name:   "wildcard scope opt-in",
			params: APIKeyCreateParams{Label: "w", Scopes: []string{"*"}, IncludeCreated: []string{"agents:read"}},
			want:   map[string][]int64{"created:agents:read": {}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.params)
			if err != nil {
				t.Fatal(err)
			}
			var decoded struct {
				GranularScopes map[string][]int64 `json:"granular_scopes"`
				IncludeCreated json.RawMessage    `json:"include_created"`
			}
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded.IncludeCreated != nil || !reflect.DeepEqual(decoded.GranularScopes, tc.want) {
				t.Fatalf("wire = %#v, want %#v", decoded, tc.want)
			}
		})
	}
}

func TestAPIKeyInvalidCreatedPermissions(t *testing.T) {
	c, _ := testServer(t, func(_ http.ResponseWriter, _ *http.Request) { t.Error("unexpected request") })
	for _, p := range []APIKeyCreateParams{
		{Scopes: []string{"agents:read"}, IncludeCreated: []string{""}},
		{Scopes: []string{"agents:read"}, IncludeCreated: []string{"agents:write"}},
		{Scopes: []string{"*"}, IncludeCreated: []string{"created:agents:read"}},
		{Scopes: []string{"keys:manage"}, IncludeCreated: []string{"keys:manage"}},
		{Scopes: []string{"launch:write"}, IncludeCreated: []string{"launch:write"}},
		{Scopes: []string{"git_credentials:read"}, IncludeCreated: []string{"git_credentials:read"}},
		{Scopes: []string{"agent_presets:read"}, IncludeCreated: []string{"agent_presets:read"}},
		{Scopes: []string{"*"}, IncludeCreated: []string{"github:repositories"}},
		{Scopes: []string{"agents:read"}, IncludeCreated: []string{"agents:read"}, GranularScopes: map[string][]int64{"created:agents:read": {1}}},
		{Scopes: []string{"agents:read"}, GranularScopes: map[string][]int64{"created:agents:read": nil}},
		{Scopes: []string{"agents:read"}, GranularScopes: map[string][]int64{"agents:read": nil}},
	} {
		if _, err := c.APIKeys.Create(t.Context(), &p); err == nil {
			t.Errorf("accepted invalid permissions %#v", p)
		}
	}
}
