package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// deviceFlowServer fakes /cli/device_codes and its poll. The first poll is
// pending; later polls return authorized. Any unexpected API call (such as a
// post-approval key mint/revoke workaround) fails the test immediately.
func deviceFlowServer(t *testing.T, authorized map[string]any, gotStart *map[string]any) *httptest.Server {
	t.Helper()
	var polls atomic.Int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cli/device_codes":
			if err := json.NewDecoder(r.Body).Decode(gotStart); err != nil {
				t.Errorf("decode start: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"device_code":               "dev-code",
				"user_code":                 "ABCD-EFGH",
				"verification_uri":          "http://example.test/cli/authorize",
				"verification_uri_complete": "http://example.test/cli/authorize?user_code=ABCD-EFGH",
				"expires_in":                60,
				"interval":                  0,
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

func setupDeviceFlowTest(t *testing.T, openedURL ...*string) {
	t.Helper()
	setupAuthTest(t)
	prevFloor, prevFallback, prevOpen := devicePollFloor, devicePollFallback, openBrowserFunc
	devicePollFloor, devicePollFallback = 10*time.Millisecond, 10*time.Millisecond
	openBrowserFunc = func(raw string) error {
		if len(openedURL) > 0 && openedURL[0] != nil {
			*openedURL[0] = raw
		}
		return nil
	}
	t.Cleanup(func() {
		devicePollFloor, devicePollFallback, openBrowserFunc = prevFloor, prevFallback, prevOpen
	})
}

func mustProfile(t *testing.T, name string) *fibe.CredentialEntry {
	t.Helper()
	entry, err := fibe.NewCredentialStore(fibe.DefaultCredentialPath()).GetProfile(name)
	if err != nil || entry == nil {
		t.Fatalf("profile %s: entry=%v err=%v", name, entry, err)
	}
	return entry
}

func TestLoginTeamSavesEachChosenWorkspaceDirectly(t *testing.T) {
	var opened string
	setupDeviceFlowTest(t, &opened)
	var start map[string]any
	srv := deviceFlowServer(t, map[string]any{
		"status": "authorized",
		"client": "cli",
		"credentials": []map[string]any{
			{
				"api_key":        "fibe_live_cli_personal",
				"api_key_id":     11,
				"owner_type":     "Player",
				"owner_id":       4,
				"owner_name":     "Personal",
				"principal_type": "Player",
				"principal_id":   4,
				"scopes":         []string{"hosts:read", "specs:read"},
			},
			{
				"api_key":        "fibe_live_cli_team",
				"api_key_id":     12,
				"owner_type":     "Team",
				"owner_id":       3,
				"owner_name":     "Vibrez HQ",
				"principal_type": "Player",
				"principal_id":   4,
				"scopes":         []string{"hosts:read", "specs:read"},
			},
		},
	}, &start)
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"auth", "login", "--profile", "acme", "--domain", srv.URL, "--team", "--hostname", "laptop"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("login: %v", err)
	}

	if start["client"] != "cli" {
		t.Fatalf("client = %v, want cli", start["client"])
	}
	if start["hostname"] != "laptop" {
		t.Fatalf("hostname = %v, want laptop", start["hostname"])
	}
	if _, ok := start["scopes"]; ok {
		t.Fatalf("team login should let the browser select scopes, sent %v", start["scopes"])
	}
	parsed, err := url.Parse(opened)
	if err != nil {
		t.Fatalf("parse opened URL %q: %v", opened, err)
	}
	if parsed.Query().Get("user_code") != "ABCD-EFGH" || parsed.Query().Get("team") != "1" {
		t.Fatalf("opened URL = %q, want user_code=ABCD-EFGH and team=1", opened)
	}

	personal := mustProfile(t, "acme")
	if personal.APIKey != "fibe_live_cli_personal" || personal.APIKeyID != 11 || personal.OwnerType != "Player" || personal.OwnerID != 4 {
		t.Fatalf("personal profile = %+v", personal)
	}
	team := mustProfile(t, "acme-vibrez-hq")
	if team.APIKey != "fibe_live_cli_team" || team.APIKeyID != 12 || team.OwnerType != "Team" || team.OwnerID != 3 || team.PrincipalID != 4 {
		t.Fatalf("team profile = %+v", team)
	}
	if active := newCLIConfigStore(defaultCLIConfigPath()).loadActiveForTest(t); active != "acme-vibrez-hq" {
		t.Fatalf("active = %q, want acme-vibrez-hq", active)
	}
}

func TestLoginTeamSingleWorkspaceUsesRequestedProfile(t *testing.T) {
	setupDeviceFlowTest(t)
	var start map[string]any
	srv := deviceFlowServer(t, map[string]any{
		"status":         "authorized",
		"client":         "cli",
		"api_key":        "fibe_live_cli_team_only",
		"api_key_id":     12,
		"owner_type":     "Team",
		"owner_id":       3,
		"principal_type": "Player",
		"principal_id":   4,
		"credentials": []map[string]any{
			{
				"api_key":        "fibe_live_cli_team_only",
				"api_key_id":     12,
				"owner_type":     "Team",
				"owner_id":       3,
				"owner_name":     "Vibrez",
				"principal_type": "Player",
				"principal_id":   4,
				"scopes":         []string{"hosts:read"},
			},
		},
	}, &start)
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"login", "--profile", "vibrez", "--domain", srv.URL, "--team"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("login: %v", err)
	}
	if entry := mustProfile(t, "vibrez"); entry.OwnerType != "Team" || entry.OwnerID != 3 || entry.APIKey != "fibe_live_cli_team_only" || entry.APIKeyID != 12 {
		t.Fatalf("profile = %+v, want Team 3 CLI key", entry)
	}
	if active := newCLIConfigStore(defaultCLIConfigPath()).loadActiveForTest(t); active != "vibrez" {
		t.Fatalf("active = %q, want vibrez", active)
	}
}

func TestLoginWithoutTeamKeepsCLIProtocol(t *testing.T) {
	var opened string
	setupDeviceFlowTest(t, &opened)
	var start map[string]any
	srv := deviceFlowServer(t, map[string]any{
		"status":     "authorized",
		"api_key":    "fibe_live_cli_key_000000003",
		"api_key_id": 13,
		"owner_type": "Player",
		"owner_id":   4,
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
	if strings.Contains(opened, "team=") {
		t.Fatalf("plain login URL %q should not set team=1", opened)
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
