package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// keyServer records the key exchanges a --team login makes. Keys created with
// a "narrow-<owner>" token belong to that owner. rejectEnterprise makes the
// server refuse the Enterprise scope list, as a Community installation does.
type keyServer struct {
	mu               sync.Mutex
	rejectEnterprise bool
	failCreate       bool
	created          []map[string]any
	deleted          []string
	deletedWith      []string
}

func (k *keyServer) handle(t *testing.T, w http.ResponseWriter, r *http.Request) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/api_keys":
		var body struct {
			APIKey struct {
				Label  string   `json:"label"`
				Scopes []string `json:"scopes"`
			} `json:"api_key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode create: %v", err)
		}
		owner := strings.TrimPrefix(auth, "narrow-")
		k.created = append(k.created, map[string]any{"by": auth, "label": body.APIKey.Label, "scopes": len(body.APIKey.Scopes)})
		if k.failCreate || (k.rejectEnterprise && len(body.APIKey.Scopes) != len(communityLoginScopes)) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"error":{"code":"VALIDATION_FAILED","message":"invalid"}}`))
			return true
		}
		ownerType, ownerID := "Player", 4
		if owner == "team" {
			ownerType, ownerID = "Team", 3
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": 100 + len(k.created), "label": body.APIKey.Label, "scopes": body.APIKey.Scopes,
			"owner_type": ownerType, "owner_id": ownerID, "principal_type": "Player", "principal_id": 4,
			"token": "fibe_live_full_" + owner,
		})
		return true
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/api_keys/"):
		k.deleted = append(k.deleted, strings.TrimPrefix(r.URL.Path, "/api/api_keys/"))
		k.deletedWith = append(k.deletedWith, auth)
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

// deviceFlowServer fakes /cli/device_codes and its poll. The first poll is
// pending; later polls return authorized.
func deviceFlowServer(t *testing.T, authorized map[string]any, gotStart *map[string]any, keys ...*keyServer) *httptest.Server {
	t.Helper()
	var polls atomic.Int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(keys) > 0 && keys[0].handle(t, w, r) {
			return
		}
		switch r.URL.Path {
		case "/cli/device_codes":
			if err := json.NewDecoder(r.Body).Decode(gotStart); err != nil {
				t.Errorf("decode start: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"device_code": "dev-code", "user_code": "ABCD-EFGH",
				"verification_uri": "http://example.test/cli/authorize", "verification_uri_complete": "http://example.test/cli/authorize/ABCD-EFGH",
				"expires_in": 60, "interval": 0,
			})
		case "/cli/device_codes/poll":
			if polls.Add(1) == 1 {
				w.WriteHeader(http.StatusAccepted)
				_ = json.NewEncoder(w).Encode(map[string]any{"status": "authorization_pending"})
				return
			}
			_ = json.NewEncoder(w).Encode(authorized)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func setupDeviceFlowTest(t *testing.T) {
	t.Helper()
	setupAuthTest(t)
	prevFloor, prevFallback, prevOpen := devicePollFloor, devicePollFallback, openBrowserFunc
	devicePollFloor, devicePollFallback = 10*time.Millisecond, 10*time.Millisecond
	openBrowserFunc = func(string) error { return nil }
	t.Cleanup(func() { devicePollFloor, devicePollFallback, openBrowserFunc = prevFloor, prevFallback, prevOpen })
}

func mustProfile(t *testing.T, name string) *fibe.CredentialEntry {
	t.Helper()
	entry, err := fibe.NewCredentialStore(fibe.DefaultCredentialPath()).GetProfile(name)
	if err != nil || entry == nil {
		t.Fatalf("profile %s: entry=%v err=%v", name, entry, err)
	}
	return entry
}

func TestLoginTeamSavesEachChosenWorkspace(t *testing.T) {
	setupDeviceFlowTest(t)
	var start map[string]any
	keys := &keyServer{}
	srv := deviceFlowServer(t, map[string]any{
		"status": "authorized", "client": "fibe-ios",
		"credentials": []map[string]any{
			{"api_key": "narrow-personal", "api_key_id": 11, "owner_type": "Player", "owner_id": 4, "owner_name": "viktor", "principal_type": "Player", "principal_id": 4, "scopes": []string{"agents:read", "keys:manage"}},
			{"api_key": "narrow-team", "api_key_id": 12, "owner_type": "Team", "owner_id": 3, "owner_name": "Vibrez HQ", "principal_type": "Player", "principal_id": 4, "scopes": []string{"agents:read", "keys:manage"}},
		},
	}, &start, keys)
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"auth", "login", "--profile", "acme", "--domain", srv.URL, "--team", "--hostname", "laptop"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("login: %v", err)
	}

	if start["client"] != teamLoginClient {
		t.Fatalf("client = %v, want %s", start["client"], teamLoginClient)
	}
	scopes, _ := start["scopes"].([]any)
	if len(scopes) != len(teamLoginScopes) {
		t.Fatalf("requested %d scopes, want %d", len(scopes), len(teamLoginScopes))
	}
	personal := mustProfile(t, "acme")
	if personal.APIKey != "fibe_live_full_personal" || personal.APIKeyID != 101 || personal.OwnerType != "Player" || personal.OwnerID != 4 {
		t.Fatalf("personal profile = %+v", personal)
	}
	team := mustProfile(t, "acme-vibrez-hq")
	if team.APIKey != "fibe_live_full_team" || team.APIKeyID != 102 || team.OwnerType != "Team" || team.OwnerID != 3 || team.PrincipalID != 4 {
		t.Fatalf("team profile = %+v", team)
	}
	if len(keys.created) != 2 || keys.created[0]["label"] != "CLI (laptop)" || keys.created[1]["scopes"] != len(teamLoginScopes) {
		t.Fatalf("created = %v", keys.created)
	}
	if fmt.Sprint(keys.deleted) != "[11 12]" || fmt.Sprint(keys.deletedWith) != "[fibe_live_full_personal fibe_live_full_team]" {
		t.Fatalf("revoked %v with %v, want narrow keys revoked by their full keys", keys.deleted, keys.deletedWith)
	}
	if active := newCLIConfigStore(defaultCLIConfigPath()).loadActiveForTest(t); active != "acme-vibrez-hq" {
		t.Fatalf("active = %q, want acme-vibrez-hq", active)
	}
}

func TestLoginTeamSingleWorkspaceUsesRequestedProfile(t *testing.T) {
	setupDeviceFlowTest(t)
	var start map[string]any
	keys := &keyServer{rejectEnterprise: true}
	srv := deviceFlowServer(t, map[string]any{
		"status": "authorized", "client": "fibe-ios",
		"credentials": []map[string]any{
			{"api_key": "narrow-team", "api_key_id": 12, "owner_type": "Team", "owner_id": 3, "owner_name": "Vibrez", "principal_type": "Player", "principal_id": 4},
		},
	}, &start, keys)
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"login", "--profile", "vibrez", "--domain", srv.URL, "--team"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("login: %v", err)
	}
	if entry := mustProfile(t, "vibrez"); entry.OwnerType != "Team" || entry.OwnerID != 3 || entry.APIKey != "fibe_live_full_team" {
		t.Fatalf("profile = %+v, want Team 3 full key", entry)
	}
	// Community installations refuse the Enterprise scope list; the CLI retries with theirs.
	if len(keys.created) != 2 || keys.created[1]["scopes"] != len(communityLoginScopes) {
		t.Fatalf("created = %v, want an Enterprise attempt then a Community one", keys.created)
	}
	if active := newCLIConfigStore(defaultCLIConfigPath()).loadActiveForTest(t); active != "vibrez" {
		t.Fatalf("active = %q, want vibrez", active)
	}
}

func TestLoginWithoutTeamKeepsCLIProtocol(t *testing.T) {
	setupDeviceFlowTest(t)
	var start map[string]any
	srv := deviceFlowServer(t, map[string]any{
		"status": "authorized", "api_key": "fibe_live_cli_key_000000003", "api_key_id": 13,
		"owner_type": "Player", "owner_id": 4,
	}, &start)
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"auth", "login", "--profile", "plain", "--domain", srv.URL})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, ok := start["client"]; ok {
		t.Fatalf("plain login sent client %v", start["client"])
	}
	if _, ok := start["scopes"]; ok {
		t.Fatalf("plain login sent scopes")
	}
	if entry := mustProfile(t, "plain"); entry.APIKey != "fibe_live_cli_key_000000003" || entry.APIKeyID != 13 {
		t.Fatalf("profile = %+v", entry)
	}
}

func TestLoginTeamExplainsUnsupportedInstallation(t *testing.T) {
	setupDeviceFlowTest(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	}))
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"auth", "login", "--profile", "old", "--domain", srv.URL, "--team"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "does not offer workspace selection") {
		t.Fatalf("err = %v, want unsupported explanation", err)
	}
}

func TestLoginTeamRejectsAPIKey(t *testing.T) {
	setupDeviceFlowTest(t)
	cmd := RootCmd()
	cmd.SetArgs([]string{"auth", "login", "--api-key", "fibe_live_x", "--team"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "--team") {
		t.Fatalf("err = %v, want --team refusal", err)
	}
}

func TestWorkspaceProfileNames(t *testing.T) {
	creds := []deviceCredential{
		{CredentialContext: fibe.CredentialContext{OwnerContext: fibe.OwnerContext{OwnerType: "Player", OwnerID: 1}}},
		{CredentialContext: fibe.CredentialContext{OwnerContext: fibe.OwnerContext{OwnerType: "Team", OwnerID: 2}}, OwnerName: "Acme  Corp!"},
		{CredentialContext: fibe.CredentialContext{OwnerContext: fibe.OwnerContext{OwnerType: "Team", OwnerID: 3}}, OwnerName: "acme corp"},
		{CredentialContext: fibe.CredentialContext{OwnerContext: fibe.OwnerContext{OwnerType: "Team", OwnerID: 4}}, OwnerName: "Команда"},
	}
	got := workspaceProfileNames("p", creds)
	want := []string{"p", "p-acme-corp", "p-acme-corp-2", "p-team-4"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("names = %v, want %v", got, want)
		}
	}
}

func TestLoginTeamKeepsApprovedKeyWhenUpgradeFails(t *testing.T) {
	setupDeviceFlowTest(t)
	var start map[string]any
	keys := &keyServer{failCreate: true}
	srv := deviceFlowServer(t, map[string]any{
		"status": "authorized", "client": "fibe-ios",
		"credentials": []map[string]any{
			{"api_key": "narrow-team", "api_key_id": 12, "owner_type": "Team", "owner_id": 3, "owner_name": "Vibrez", "principal_type": "Player", "principal_id": 4},
		},
	}, &start, keys)
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"login", "--profile", "vibrez", "--domain", srv.URL, "--team"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("login: %v", err)
	}
	if entry := mustProfile(t, "vibrez"); entry.APIKey != "narrow-team" || entry.APIKeyID != 12 {
		t.Fatalf("profile = %+v, want the approved key", entry)
	}
	if len(keys.deleted) != 0 {
		t.Fatalf("revoked %v, want nothing revoked", keys.deleted)
	}
}
