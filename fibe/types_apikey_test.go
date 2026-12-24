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

func TestAPIKeyInvalidCreatedPermissions(t *testing.T) {
	c, _ := testServer(t, func(_ http.ResponseWriter, _ *http.Request) { t.Error("unexpected request") })
	for _, p := range []APIKeyCreateParams{
		{Scopes: []string{"agents:read"}, IncludeCreated: []string{"agents:write"}},
		{Scopes: []string{"*"}, IncludeCreated: []string{"created:agents:read"}},
		{Scopes: []string{"keys:manage"}, IncludeCreated: []string{"keys:manage"}},
		{Scopes: []string{"*"}, IncludeCreated: []string{"github:repositories"}},
		{Scopes: []string{"agents:read"}, IncludeCreated: []string{"agents:read"}, GranularScopes: map[string][]int64{"created:agents:read": {1}}},
		{Scopes: []string{"agents:read"}, GranularScopes: map[string][]int64{"created:agents:read": nil}},
	} {
		if _, err := c.APIKeys.Create(t.Context(), &p); err == nil {
			t.Errorf("accepted invalid permissions %#v", p)
		}
	}
}
