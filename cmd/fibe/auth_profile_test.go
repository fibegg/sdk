package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/mcpserver"
)

func TestResolveCLIAuthRequiresConfiguredDomain(t *testing.T) {
	setupAuthTest(t)

	got := resolveCLIAuth()
	if got.Profile != "default" {
		t.Fatalf("profile = %q, want default", got.Profile)
	}
	if got.Domain != "" || got.DomainSource != "none" {
		t.Fatalf("domain = %q from %q, want empty/none", got.Domain, got.DomainSource)
	}
	if got.APIKey != "" || got.AuthSource != "none" {
		t.Fatalf("auth = %q from %q, want empty/none", got.APIKey, got.AuthSource)
	}
	for _, args := range [][]string{{"agents", "list"}, {"auth", "login"}} {
		root := RootCmd()
		root.SetArgs(args)
		if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "Pass --domain, set FIBE_DOMAIN") {
			t.Fatalf("%v returned %v, want domain configuration guidance", args, err)
		}
	}
}

func TestResolveCLIAuthUsesEnvOnlyWhenNoProfileConfigured(t *testing.T) {
	setupAuthTest(t)
	t.Setenv("FIBE_API_KEY", "fibe_test_env")
	t.Setenv("FIBE_DOMAIN", "next.fibe.live")

	got := resolveCLIAuth()
	if got.APIKey != "fibe_test_env" || got.AuthSource != "FIBE_API_KEY env" {
		t.Fatalf("auth = %q from %q, want env", got.APIKey, got.AuthSource)
	}
	if got.Domain != "next.fibe.live" || got.DomainSource != "FIBE_DOMAIN env" {
		t.Fatalf("domain = %q from %q, want env domain", got.Domain, got.DomainSource)
	}
}

func TestResolveCLIAuthPreservesExplicitHTTPEnvDomain(t *testing.T) {
	setupAuthTest(t)
	t.Setenv("FIBE_API_KEY", "fibe_test_env")
	t.Setenv("FIBE_DOMAIN", "http://app-playwright-web:3001")

	got := resolveCLIAuth()
	if got.Domain != "http://app-playwright-web:3001" {
		t.Fatalf("domain = %q, want explicit HTTP domain", got.Domain)
	}
	if base := effectiveBaseURL(got.Domain); base != "http://app-playwright-web:3001" {
		t.Fatalf("base URL = %q, want http://app-playwright-web:3001", base)
	}
}

func TestResolveCLIAuthProfileBeatsEnv(t *testing.T) {
	setupAuthTest(t)
	if err := saveAuthProfile("staging", "next.fibe.live", "fibe_test_profile", 42); err != nil {
		t.Fatalf("save profile: %v", err)
	}
	t.Setenv("FIBE_API_KEY", "fibe_test_env")
	t.Setenv("FIBE_DOMAIN", "env.example.com")

	got := resolveCLIAuth()
	if got.Profile != "staging" {
		t.Fatalf("profile = %q, want staging", got.Profile)
	}
	if got.APIKey != "fibe_test_profile" || got.AuthSource != "profile staging" {
		t.Fatalf("auth = %q from %q, want profile", got.APIKey, got.AuthSource)
	}
	if got.Domain != "next.fibe.live" {
		t.Fatalf("domain = %q, want next.fibe.live", got.Domain)
	}
	if strings.Join(got.IgnoredEnv, ",") != "FIBE_DOMAIN,FIBE_API_KEY" {
		t.Fatalf("ignored env = %#v", got.IgnoredEnv)
	}
}

func TestResolveCLIAuthProfileFlagSelectsNamedProfile(t *testing.T) {
	setupAuthTest(t)
	if err := saveAuthProfile("default", "fibe.gg", "fibe_live_default", 1); err != nil {
		t.Fatalf("save default: %v", err)
	}
	if err := saveAuthProfile("staging", "next.fibe.live", "fibe_test_staging", 2); err != nil {
		t.Fatalf("save staging: %v", err)
	}
	if err := newCLIConfigStore(defaultCLIConfigPath()).setActive("default"); err != nil {
		t.Fatalf("set active: %v", err)
	}
	flagProfile = "staging"

	got := resolveCLIAuth()
	if got.Profile != "staging" || got.APIKey != "fibe_test_staging" || got.Domain != "next.fibe.live" {
		t.Fatalf("resolved = %#v, want staging profile", got)
	}
}

func TestRootLoginAPIKeyCreatesDefaultProfile(t *testing.T) {
	setupAuthTest(t)
	const key = "fibe_test_login_key"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/me" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+key {
			t.Fatalf("authorization = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "username": "alice"})
	}))
	defer srv.Close()

	cmd := RootCmd()
	cmd.SetArgs([]string{"login", "--api-key", key, "--domain", srv.URL})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("login: %v", err)
	}

	entry, err := fibe.NewCredentialStore(fibe.DefaultCredentialPath()).GetProfile("default")
	if err != nil {
		t.Fatalf("get profile: %v", err)
	}
	if entry == nil || entry.APIKey != key {
		t.Fatalf("entry = %#v, want key", entry)
	}
	if active := newCLIConfigStore(defaultCLIConfigPath()).loadActiveForTest(t); active != "default" {
		t.Fatalf("active = %q, want default", active)
	}
}

func TestAuthUseSwitchesActiveProfile(t *testing.T) {
	setupAuthTest(t)
	if err := saveAuthProfile("staging", "next.fibe.live", "fibe_test_profile", 42); err != nil {
		t.Fatalf("save profile: %v", err)
	}
	if err := newCLIConfigStore(defaultCLIConfigPath()).setActive("default"); err != nil {
		t.Fatalf("set active: %v", err)
	}

	cmd := authUseCmd()
	cmd.SetArgs([]string{"staging"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("auth use: %v", err)
	}

	got := resolveCLIAuth()
	if got.Profile != "staging" {
		t.Fatalf("profile = %q, want staging", got.Profile)
	}
}

func setupAuthTest(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("FIBE_API_KEY", "")
	t.Setenv("FIBE_DOMAIN", "")
	t.Setenv(mcpserver.RunAPIKeyEnv, "")
	t.Setenv(mcpserver.RunDomainEnv, "")

	prevAPIKey, prevDomain, prevProfile := flagAPIKey, flagDomain, flagProfile
	prevOutput, prevOnly, prevFromFile := flagOutput, flagOnly, flagFromFile
	flagAPIKey = ""
	flagDomain = ""
	flagProfile = ""
	flagOutput = ""
	flagOnly = nil
	flagFromFile = ""
	t.Cleanup(func() {
		flagAPIKey = prevAPIKey
		flagDomain = prevDomain
		flagProfile = prevProfile
		flagOutput = prevOutput
		flagOnly = prevOnly
		flagFromFile = prevFromFile
	})
}

func (s *cliConfigStore) loadActiveForTest(t *testing.T) string {
	t.Helper()
	cfg, err := s.load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	return cfg.ActiveProfile
}

func TestResolvedCredentialContextMatchesSharedMetadataFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "fibe", "testdata", "owner_context_metadata_v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != "4aecc6625d01c2566752c3e33819ed91aa286988411d09d5b59433ab9b5a772b" {
		t.Fatalf("shared owner-context fixture digest = %s (update every repository together)", got)
	}
	var document struct {
		Cases []struct {
			Name         string                 `json:"name"`
			Credential   fibe.CredentialContext `json:"credential"`
			ContainerEnv map[string]string      `json:"container_env"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &document); err != nil || len(document.Cases) != 4 {
		t.Fatalf("fixture cases = %d, err = %v", len(document.Cases), err)
	}
	for _, entry := range document.Cases {
		t.Run(entry.Name, func(t *testing.T) {
			for _, name := range []string{"FIBE_OWNER_TYPE", "FIBE_OWNER_ID", "FIBE_PRINCIPAL_TYPE", "FIBE_PRINCIPAL_ID", "FIBE_AUTHORIZATION_VERSION"} {
				t.Setenv(name, entry.ContainerEnv[name])
			}
			got := resolvedCredentialContext(nil, "environment", "default")
			want := entry.Credential
			if got.OwnerContext != want.OwnerContext || got.PrincipalType != want.PrincipalType ||
				got.PrincipalID != want.PrincipalID || got.AuthorizationVersion != want.AuthorizationVersion {
				t.Fatalf("resolved %+v, want %+v", got, want)
			}
		})
	}
}

func TestResolveCLIAuthUsesFibeRunSessionKeyOverProfile(t *testing.T) {
	setupAuthTest(t)
	if err := saveAuthProfile("staging", "next.fibe.live", "fibe_test_profile", 42); err != nil {
		t.Fatalf("save profile: %v", err)
	}
	t.Setenv(mcpserver.RunAPIKeyEnv, "fibe_test_session")
	flagDomain = "session.example.com"

	got := resolveCLIAuth()
	if got.APIKey != "fibe_test_session" || got.APIKeyID != 0 || got.AuthSource != "fibe_run session" {
		t.Fatalf("auth = %q (id %d) from %q, want fibe_run session key", got.APIKey, got.APIKeyID, got.AuthSource)
	}
	if got.Domain != "session.example.com" {
		t.Fatalf("domain = %q, want session.example.com", got.Domain)
	}
}

func TestResolveCLIAuthAPIKeyFlagBeatsFibeRunSessionKey(t *testing.T) {
	setupAuthTest(t)
	t.Setenv(mcpserver.RunAPIKeyEnv, "fibe_test_session")
	flagAPIKey = "fibe_test_flag"

	got := resolveCLIAuth()
	if got.APIKey != "fibe_test_flag" || got.AuthSource != "--api-key flag" {
		t.Fatalf("auth = %q from %q, want --api-key flag", got.APIKey, got.AuthSource)
	}
}

func TestResolveCLIAuthDomainFlagKeepsKeysAtTheirInstallation(t *testing.T) {
	cases := []struct {
		name         string
		setup        func(t *testing.T)
		domain       string
		wantKey      string
		wantSource   string
		wantWithheld bool
	}{
		{
			name:         "profile key is not sent to another --domain",
			setup:        func(t *testing.T) { mustSaveProfile(t, "default", "fibe.gg", "fibe_live_default") },
			domain:       "https://untrusted.example",
			wantSource:   "none",
			wantWithheld: true,
		},
		{
			name:       "profile key goes to its own installation however --domain is written",
			setup:      func(t *testing.T) { mustSaveProfile(t, "work", "https://fibe.example.net", "fibe_live_work") },
			domain:     "https://Fibe.Example.Net/settings",
			wantKey:    "fibe_live_work",
			wantSource: "profile work",
		},
		{
			name:       "bare domain matches the https origin it resolves to",
			setup:      func(t *testing.T) { mustSaveProfile(t, "default", "https://fibe.gg", "fibe_live_default") },
			domain:     "fibe.gg",
			wantKey:    "fibe_live_default",
			wantSource: "profile default",
		},
		{
			name: "FIBE_API_KEY is not sent to another --domain",
			setup: func(t *testing.T) {
				t.Setenv("FIBE_API_KEY", "fibe_test_env")
				t.Setenv("FIBE_DOMAIN", "https://ci.example.net")
			},
			domain:       "https://untrusted.example",
			wantSource:   "none",
			wantWithheld: true,
		},
		{
			name:       "FIBE_API_KEY may be paired with an explicit --domain",
			setup:      func(t *testing.T) { t.Setenv("FIBE_API_KEY", "fibe_test_env") },
			domain:     "https://fibe.gg",
			wantKey:    "fibe_test_env",
			wantSource: "FIBE_API_KEY env",
		},
		{
			name: "--api-key pairs the key with --domain on purpose",
			setup: func(t *testing.T) {
				mustSaveProfile(t, "default", "fibe.gg", "fibe_live_default")
				flagAPIKey = "fibe_test_flag"
			},
			domain:     "https://other.example",
			wantKey:    "fibe_test_flag",
			wantSource: "--api-key flag",
		},
		{
			name: "fibe_run session key is not sent to another --domain",
			setup: func(t *testing.T) {
				t.Setenv(mcpserver.RunAPIKeyEnv, "fibe_test_session")
				t.Setenv(mcpserver.RunDomainEnv, "https://session.example")
			},
			domain:       "https://untrusted.example",
			wantSource:   "none",
			wantWithheld: true,
		},
		{
			name: "fibe_run session key goes to its own installation",
			setup: func(t *testing.T) {
				t.Setenv(mcpserver.RunAPIKeyEnv, "fibe_test_session")
				t.Setenv(mcpserver.RunDomainEnv, "https://session.example")
			},
			domain:     "https://session.example",
			wantKey:    "fibe_test_session",
			wantSource: "fibe_run session",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupAuthTest(t)
			tc.setup(t)
			flagDomain = tc.domain

			got := resolveCLIAuth()
			if got.APIKey != tc.wantKey || got.AuthSource != tc.wantSource {
				t.Fatalf("auth = %q from %q, want %q from %q", got.APIKey, got.AuthSource, tc.wantKey, tc.wantSource)
			}
			if (got.WithheldKey != "") != tc.wantWithheld {
				t.Fatalf("withheld = %q, want withheld %v", got.WithheldKey, tc.wantWithheld)
			}
			if got.Domain != normalizeDomainInput(tc.domain) || got.DomainSource != "--domain flag" {
				t.Fatalf("domain = %q from %q, want the --domain address", got.Domain, got.DomainSource)
			}
			if tc.wantWithheld && (strings.Contains(got.WithheldKey, "fibe_live") || strings.Contains(got.WithheldKey, "fibe_test")) {
				t.Fatalf("withheld reason names a key: %q", got.WithheldKey)
			}
		})
	}
}

func TestDomainFlagSendsNoProfileKeyToAnotherInstallation(t *testing.T) {
	setupAuthTest(t)
	var gotAuth []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = append(gotAuth, r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	mustSaveProfile(t, "default", "fibe.gg", "fibe_live_default")
	flagDomain = server.URL

	_, _ = newClient().APIKeys.Me(t.Context())
	if len(gotAuth) == 0 {
		t.Fatal("the --domain address received no request")
	}
	for _, header := range gotAuth {
		if header != "" {
			t.Fatalf("Authorization = %q sent to the --domain address, want none", header)
		}
	}
}

func TestAuthStatusExplainsWithheldKey(t *testing.T) {
	setupAuthTest(t)
	mustSaveProfile(t, "default", "fibe.gg", "fibe_live_default")
	flagDomain = "https://untrusted.example"

	var out strings.Builder
	cmd := authStatusCmd()
	cmd.SetOut(&out)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("auth status: %v", err)
	}
	text := out.String()
	for _, want := range []string{"Status:  not authenticated", "Withheld: the profile default key belongs to https://fibe.gg, not https://untrusted.example"} {
		if !strings.Contains(text, want) {
			t.Fatalf("auth status output misses %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "fibe_live") {
		t.Fatalf("auth status printed the key:\n%s", text)
	}
}

func mustSaveProfile(t *testing.T, profile, domain, key string) {
	t.Helper()
	if err := saveAuthProfile(profile, domain, key, 1); err != nil {
		t.Fatalf("save profile %s: %v", profile, err)
	}
	if err := newCLIConfigStore(defaultCLIConfigPath()).setActive(profile); err != nil {
		t.Fatalf("set active %s: %v", profile, err)
	}
}
