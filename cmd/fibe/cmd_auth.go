package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func fibeUserAgent() string { return "Fibe-CLI/" + version }

// deviceAuthResponse mirrors the JSON from POST /cli/device_codes.
type deviceAuthResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// devicePollResponse mirrors the JSON from POST /cli/device_codes/poll.
type devicePollResponse struct {
	fibe.CredentialContext
	Status   string   `json:"status"`
	Error    string   `json:"error"`
	APIKey   string   `json:"api_key"`
	APIKeyID int64    `json:"api_key_id"`
	Scopes   []string `json:"scopes"`
	// Client and Credentials are set when the login used the workspace-picker
	// flow (--team): one credential per workspace chosen in the browser.
	Client      string             `json:"client"`
	Credentials []deviceCredential `json:"credentials"`
}

// deviceCredential is one workspace key from a workspace-picker login.
type deviceCredential struct {
	fibe.CredentialContext
	APIKey    string   `json:"api_key"`
	APIKeyID  int64    `json:"api_key_id"`
	OwnerName string   `json:"owner_name"`
	Scopes    []string `json:"scopes"`
}

// teamLoginClient is the device-flow client kind whose approval page offers a
// workspace picker. Servers show that picker only to this client today, so
// `auth login --team` borrows it until the CLI flow gets its own picker.
const teamLoginClient = "fibe-ios"

// teamLoginScopes is every scope a --team login asks for. The browser approval
// itself grants only a fixed Agent and key-management set, so the CLI uses that
// key to issue a key with these scopes for the same workspace. Installations
// without the Enterprise scopes get communityLoginScopes instead.
var teamLoginScopes = []string{
	"hosts:read", "hosts:write", "hosts:delete", "hosts:manage",
	"repositories:read", "repositories:write", "repositories:delete",
	"specs:read", "specs:write", "specs:delete",
	"playgrounds:read", "playgrounds:write", "playgrounds:delete", "playgrounds:manage",
	"import_templates:read", "import_templates:write",
	"agents:read", "agents:write", "agents:delete",
	"artefacts:read", "artefacts:write", "artefacts:delete",
	"mutters:read", "mutters:write",
	"feedbacks:read", "feedbacks:write", "feedbacks:delete",
	"launch:write", "keys:manage", "git_credentials:read",
	"webhooks:read", "webhooks:write", "webhooks:delete",
	"secrets:read", "secrets:write", "secrets:delete", "secrets:manage",
	"job_env:read", "job_env:write", "job_env:delete", "job_env:manage",
	"conversations:read", "conversations:write", "conversations:delete", "conversations:manage",
	"memories:read", "memories:write", "memories:delete", "memories:manage",
	"monitor:read",
	"env_packs:read", "env_packs:write", "env_packs:delete", "env_packs:manage",
	"agent_presets:read", "agent_presets:write",
}

// communityLoginScopes is the scope set of installations without the Enterprise
// scopes.
var communityLoginScopes = []string{
	"hosts:read", "hosts:write", "hosts:delete", "hosts:manage",
	"repositories:read", "repositories:write", "repositories:delete",
	"specs:read", "specs:write", "specs:delete",
	"playgrounds:read", "playgrounds:write", "playgrounds:delete", "playgrounds:manage",
	"import_templates:read",
	"agents:read", "agents:write", "agents:delete",
	"launch:write", "keys:manage", "git_credentials:read",
	"monitor:read",
}

// Device-flow timing and browser launch; tests replace them.
var (
	devicePollFloor    = 3 * time.Second
	devicePollFallback = 5 * time.Second
	openBrowserFunc    = openBrowser
)

func authCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage CLI authentication profiles",
		Long: `Authenticate the Fibe CLI with named profiles.

Credentials are stored in $XDG_CONFIG_HOME/fibe/credentials.json (falling back
to ~/.config/fibe/credentials.json). Non-secret profile metadata is stored in
config.json in the same directory.

Supply --domain, configure a domain in the selected profile, or set FIBE_DOMAIN.
FIBE_API_KEY is a fallback when no auth profile is configured.

EXAMPLES:
  fibe auth login --domain fibe.example.com
  fibe login --domain fibe.example.com --api-key fibe_live_...
  fibe auth login --profile staging --domain staging.fibe.example.com --api-key fibe_live_...
  fibe auth use staging
  fibe --profile staging doctor`,
	}

	cmd.AddCommand(authLoginCmd())
	cmd.AddCommand(authListCmd())
	cmd.AddCommand(authUseCmd())
	cmd.AddCommand(authLogoutCmd())
	cmd.AddCommand(authStatusCmd())

	return cmd
}

func authLoginCmd() *cobra.Command {
	var flagHostname string
	var flagTeam bool

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate the CLI and save a named profile",
		Long: `Authenticate the CLI and save credentials to a named profile.

If --api-key is provided, the key is validated against /api/me and saved.
If --api-key is omitted, a browser device authorization flow starts instead.

The browser flow issues a Personal key by default. Pass --team to choose
workspaces (Personal and your Teams) on the approval page. When one workspace
is selected, its key is saved to --profile; when multiple are selected, the
Personal key is saved to --profile and each Team key to <profile>-<team-name>,
activating the first Team profile. The approval page is currently labeled
"Fibe for iPhone" because --team uses that client's workspace picker; the CLI
then creates a full "CLI (<hostname>)" key in each chosen workspace and revokes
the temporary approved key.

The default profile name is default. Supply --domain, reuse that profile’s
saved domain, or set FIBE_DOMAIN.

EXAMPLES:
  fibe auth login --domain fibe.example.com
  fibe login --domain fibe.example.com --api-key fibe_live_...
  fibe auth login --profile staging --domain staging.fibe.example.com --api-key fibe_live_...
  fibe auth login --profile acme --domain fibe.example.com --team`,
		RunE: func(cmd *cobra.Command, args []string) error {
			profile := loginProfileName()
			if err := validateProfileName(profile); err != nil {
				return err
			}
			if flagAPIKey != "" && flagTeam {
				return fmt.Errorf("--team chooses a workspace in the browser; it cannot be combined with --api-key")
			}
			domain := resolveCLIAuthForProfile(profile).Domain
			if domain == "" {
				return fmt.Errorf("no API domain configured. Pass --domain, set FIBE_DOMAIN, or select a profile with a saved domain")
			}
			baseURL := effectiveBaseURL(domain)

			if flagHostname == "" {
				h, err := os.Hostname()
				if err == nil {
					flagHostname = h
				} else {
					flagHostname = "unknown"
				}
			}

			store := fibe.NewCredentialStore(fibe.DefaultCredentialPath())
			if entry, err := store.GetProfile(profile); err == nil && entry != nil {
				fmt.Fprintf(os.Stderr, "Warning: overwriting existing credentials for profile %s (%s)\n", profile, entry.Domain)
			}

			if flagAPIKey != "" {
				me, err := validateAPIKey(domain, flagAPIKey)
				if err != nil {
					return fmt.Errorf("API key validation failed for %s: %w", baseURL, err)
				}
				if err := saveAuthProfile(profile, domain, flagAPIKey, 0, me.CredentialContext); err != nil {
					return fmt.Errorf("authenticated but failed to save credentials: %w", err)
				}
				fmt.Fprintf(os.Stderr, "Authenticated profile %s with %s\n", profile, baseURL)
				if me != nil && me.Username != "" {
					fmt.Fprintf(os.Stderr, "User: %s (ID: %d)\n", me.Username, me.ID)
				}
				fmt.Fprintf(os.Stderr, "Credentials saved to %s\n", fibe.DefaultCredentialPath())
				fmt.Fprintf(os.Stderr, "Active profile: %s\n", profile)
				return nil
			}

			fmt.Fprintf(os.Stderr, "Initiating authentication for profile %s with %s...\n", profile, baseURL)

			client := ""
			if flagTeam {
				client = teamLoginClient
			}
			initResp, err := initiateDeviceAuth(baseURL, flagHostname, client)
			if err != nil {
				return fmt.Errorf("failed to initiate device auth: %w", err)
			}

			fmt.Fprintln(os.Stderr)
			fmt.Fprintf(os.Stderr, "  Your code: %s\n", initResp.UserCode)
			fmt.Fprintln(os.Stderr)
			fmt.Fprintf(os.Stderr, "  Open this URL to authorize:\n")
			fmt.Fprintf(os.Stderr, "  %s\n", initResp.VerificationURIComplete)
			fmt.Fprintln(os.Stderr)
			if flagTeam {
				fmt.Fprintln(os.Stderr, "  Choose the workspaces for this CLI on that page. It is labelled")
				fmt.Fprintln(os.Stderr, "  \"Fibe for iPhone\" for now; the CLI then swaps each approved key")
				fmt.Fprintln(os.Stderr, "  for a full CLI key in the same workspace.")
				fmt.Fprintln(os.Stderr)
			}

			// Try to open browser
			if err := openBrowserFunc(initResp.VerificationURIComplete); err != nil {
				fmt.Fprintf(os.Stderr, "  (Could not open browser automatically: %v)\n\n", err)
			} else {
				fmt.Fprintln(os.Stderr, "  Browser opened. Waiting for approval...")
			}

			interval := time.Duration(initResp.Interval) * time.Second
			if interval < devicePollFloor {
				interval = devicePollFallback
			}
			deadline := time.Now().Add(time.Duration(initResp.ExpiresIn) * time.Second)

			ctx, cancel := context.WithDeadline(context.Background(), deadline)
			defer cancel()

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt)
			defer signal.Stop(sigCh)

			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			progress := newStatusLine(os.Stderr, statusLineOptions{})
			progress.Start("waiting for browser approval")
			defer progress.Stop()

			for {
				select {
				case <-sigCh:
					progress.Stop()
					fmt.Fprintln(os.Stderr, "\n\nAborted. No credentials were saved.")
					return nil
				case <-ctx.Done():
					progress.Stop()
					fmt.Fprintln(os.Stderr)
					return fmt.Errorf("timed out waiting for authorization: run `fibe auth login` again")
				case <-ticker.C:
					pollResp, httpStatus, err := pollDeviceAuth(baseURL, initResp.DeviceCode)
					if err != nil {
						if progress.IsInteractive() {
							progress.Update(fmt.Sprintf("poll error: %v (retrying...)", err))
						} else {
							fmt.Fprintf(os.Stderr, "  Poll error: %v (retrying...)\n", err)
						}
						continue
					}

					switch {
					case pollResp.Status == "authorization_pending":
						if progress.IsInteractive() {
							progress.Update("waiting for browser approval")
						} else {
							fmt.Fprint(os.Stderr, ".")
						}
						continue

					case pollResp.Status == "authorized" && len(pollResp.Credentials) > 0:
						progress.Stop()
						if !progress.IsInteractive() {
							fmt.Fprintln(os.Stderr)
						}
						creds := make([]deviceCredential, 0, len(pollResp.Credentials))
						for _, c := range pollResp.Credentials {
							creds = append(creds, upgradeWorkspaceCredential(domain, flagHostname, c))
						}
						return saveWorkspaceCredentials(profile, domain, baseURL, creds)

					case pollResp.Status == "authorized" && pollResp.APIKey != "":
						progress.Stop()
						if !progress.IsInteractive() {
							fmt.Fprintln(os.Stderr)
						}
						if err := saveAuthProfile(profile, domain, pollResp.APIKey, pollResp.APIKeyID, pollResp.CredentialContext); err != nil {
							return fmt.Errorf("authenticated but failed to save credentials: %w", err)
						}
						fmt.Fprintf(os.Stderr, "\nAuthenticated profile %s with %s\n", profile, baseURL)
						fmt.Fprintf(os.Stderr, "  Credentials saved to %s\n", fibe.DefaultCredentialPath())
						fmt.Fprintf(os.Stderr, "  Active profile: %s\n", profile)
						return nil

					case pollResp.Error == "access_denied":
						progress.Stop()
						fmt.Fprintln(os.Stderr)
						return fmt.Errorf("authorization denied by user")

					case pollResp.Error == "already_consumed":
						progress.Stop()
						fmt.Fprintln(os.Stderr)
						return fmt.Errorf("API key was already retrieved: run `fibe auth login` again")

					case pollResp.Error == "authorization_lost":
						progress.Stop()
						fmt.Fprintln(os.Stderr)
						return fmt.Errorf("the approved keys are no longer valid: run `fibe auth login` again")

					case httpStatus == http.StatusGone || pollResp.Error == "expired_token":
						progress.Stop()
						fmt.Fprintln(os.Stderr)
						return fmt.Errorf("device code expired: run `fibe auth login` again")

					default:
						progress.Stop()
						fmt.Fprintln(os.Stderr)
						return fmt.Errorf("unexpected response: %s", pollResp.Error)
					}
				}
			}
		},
	}

	cmd.Flags().StringVar(&flagHostname, "hostname", "", "Override machine hostname sent to the server (defaults to the local hostname)")
	cmd.Flags().BoolVar(&flagTeam, "team", false, "Choose Personal or Team workspaces in the browser instead of issuing only a Personal key")

	return cmd
}

func authListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List saved auth profiles",
		Long:  "List configured Fibe auth profiles, their target domains, and masked API key status.",
		RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := listAuthProfiles()
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(rows)
				return nil
			}
			if len(rows) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No auth profiles configured. Run `fibe auth login --domain <host>` to create the default profile.")
				return nil
			}
			tableRows := make([][]string, 0, len(rows))
			for _, row := range rows {
				active := ""
				if row.Active {
					active = "*"
				}
				auth := "missing"
				if row.HasKey {
					auth = row.MaskedKey
				}
				tableRows = append(tableRows, []string{active, row.Name, effectiveBaseURL(row.Domain), auth})
			}
			outputTable([]string{"ACTIVE", "PROFILE", "DOMAIN", "KEY"}, tableRows)
			return nil
		},
	}
}

func authUseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use <profile>",
		Short: "Switch the active auth profile",
		Long: `Set the active auth profile used by subsequent CLI commands.

EXAMPLES:
  fibe auth use staging`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			profile := args[0]
			if err := validateProfileName(profile); err != nil {
				return err
			}
			if !profileExists(profile) {
				return fmt.Errorf("auth profile %q does not exist; run `fibe auth list`", profile)
			}
			if err := newCLIConfigStore(defaultCLIConfigPath()).setActive(profile); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Active profile: %s\n", profile)
			return nil
		},
	}
}

func authLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove stored CLI credentials",
		Long: `Remove stored credentials for a profile.

Uses --profile when provided, otherwise the active profile. Attempts to revoke
the API key on the server when the stored API key ID is available.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			profile := selectedProfileName()
			store := fibe.NewCredentialStore(fibe.DefaultCredentialPath())

			entry, err := store.GetProfile(profile)
			if err != nil || entry == nil {
				fmt.Fprintf(cmd.OutOrStdout(), "No stored credentials for profile %s\n", profile)
				return nil
			}

			// Best-effort: revoke the key on the server
			if entry.APIKeyID > 0 {
				client := fibe.NewClient(
					fibe.WithDisableAutoConfig(),
					fibe.WithAPIKey(entry.APIKey),
					fibe.WithDomain(entry.Domain),
				)
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				if err := client.APIKeys.Delete(ctx, entry.APIKeyID); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: could not revoke key on server: %v\n", err)
				} else {
					fmt.Fprintf(os.Stderr, "API key revoked on %s\n", effectiveBaseURL(entry.Domain))
				}
			}

			if err := deleteAuthProfile(profile); err != nil {
				return fmt.Errorf("failed to remove local credentials: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Logged out profile %s\n", profile)
			return nil
		},
	}
}

func authStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current authentication status",
		Long: `Show the active auth profile, target domain, and credential source.

Switch between environments using profiles:
  fibe auth use staging
  fibe --profile staging auth status`,
		RunE: func(cmd *cobra.Command, args []string) error {
			resolved := resolveCLIAuth()
			if effectiveOutput() != "table" {
				outputJSON(map[string]any{
					"profile":             resolved.Profile,
					"domain":              effectiveBaseURL(resolved.Domain),
					"auth_source":         resolved.AuthSource,
					"domain_source":       resolved.DomainSource,
					"authenticated_local": resolved.APIKey != "",
					"ignored_env":         resolved.IgnoredEnv,
					"withheld_key":        resolved.WithheldKey,
				})
				return nil
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Profile: %s\n", resolved.Profile)
			fmt.Fprintf(out, "Domain:  %s (%s)\n", effectiveBaseURL(resolved.Domain), resolved.DomainSource)
			fmt.Fprintf(out, "Source:  %s\n", resolved.AuthSource)
			if resolved.APIKey != "" {
				fmt.Fprintf(out, "Key:     %s\n", maskKey(resolved.APIKey))
				if resolved.APIKeyID > 0 {
					fmt.Fprintf(out, "Key ID:  %d\n", resolved.APIKeyID)
				}
			} else if resolved.WithheldKey != "" {
				fmt.Fprintln(out, "Status:  not authenticated")
				fmt.Fprintf(out, "Withheld: %s\n", resolved.WithheldKey)
				fmt.Fprintf(out, "Run `fibe login --profile <name> --domain %s`, then use --profile <name>.\n", effectiveBaseURL(resolved.Domain))
			} else {
				fmt.Fprintln(out, "Status:  not authenticated")
				fmt.Fprintln(out, "Run `fibe auth login --domain <host>` and optionally pass --api-key.")
			}
			if len(resolved.IgnoredEnv) > 0 {
				fmt.Fprintf(out, "Ignored env: %s\n", strings.Join(resolved.IgnoredEnv, ", "))
			}

			return nil
		},
	}
}

func maskKey(key string) string {
	if len(key) <= 12 {
		return "***"
	}
	return key[:8] + "***" + key[len(key)-4:]
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		// #nosec G204 -- fixed executable, validated device-flow URL, argv execution without a shell.
		return exec.Command("open", url).Start()
	case "linux":
		// #nosec G204 -- fixed executable, validated device-flow URL, argv execution without a shell.
		return exec.Command("xdg-open", url).Start()
	case "windows":
		// #nosec G204 -- fixed system launcher and argv execution; no user shell string is constructed.
		return exec.Command("cmd", "/c", "start", url).Start()
	}
	return fmt.Errorf("unsupported platform %s", runtime.GOOS)
}

func deviceFlowHTTPClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func validateAPIKey(domain, apiKey string) (*fibe.Player, error) {
	client := fibe.NewClient(
		fibe.WithDisableAutoConfig(),
		fibe.WithDomain(domain),
		fibe.WithAPIKey(apiKey),
		fibe.WithMaxRetries(0),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return client.APIKeys.Me(ctx)
}

// workspaceProfileNames names the profile for each workspace credential: a
// single credential takes the requested profile; with several, Personal keeps
// it and each Team gets <profile>-<team-name>.
func workspaceProfileNames(profile string, creds []deviceCredential) []string {
	names := make([]string, len(creds))
	used := map[string]bool{}
	for i, c := range creds {
		name := profile
		if len(creds) > 1 && c.OwnerType != "Player" {
			slug := profileSlug(c.OwnerName)
			if slug == "" {
				slug = fmt.Sprintf("team-%d", c.OwnerID)
			}
			name = profile + "-" + slug
		}
		for base, n := name, 2; used[name]; n++ {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		used[name] = true
		names[i] = name
	}
	return names
}

func profileSlug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// upgradeWorkspaceCredential trades a workspace-picker key, which carries only
// Agent and key-management scopes, for a CLI key with the full scope set in the
// same workspace, then revokes the narrow key. When that fails it keeps the
// narrow key and says so.
func upgradeWorkspaceCredential(domain, hostname string, c deviceCredential) deviceCredential {
	narrow := fibe.NewClient(
		fibe.WithDisableAutoConfig(),
		fibe.WithDomain(domain),
		fibe.WithAPIKey(c.APIKey),
		fibe.WithMaxRetries(0),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	label := fmt.Sprintf("CLI (%s)", hostname)
	var key *fibe.APIKey
	var err error
	for _, scopes := range [][]string{teamLoginScopes, communityLoginScopes} {
		key, err = narrow.APIKeys.Create(ctx, &fibe.APIKeyCreateParams{Label: label, Scopes: scopes})
		if err == nil && key != nil && key.Token != nil && *key.Token != "" && key.ID != nil {
			break
		}
		if err == nil {
			err = fmt.Errorf("the server returned no key")
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not create a full CLI key for %s (%v); keeping the approved key, which can only manage Agents and API keys\n", workspaceName(c), err)
		return c
	}
	full := fibe.NewClient(
		fibe.WithDisableAutoConfig(),
		fibe.WithDomain(domain),
		fibe.WithAPIKey(*key.Token),
		fibe.WithMaxRetries(0),
	)
	if c.APIKeyID > 0 {
		if err := full.APIKeys.Delete(ctx, c.APIKeyID); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not revoke the temporary key %d for %s: %v\n", c.APIKeyID, workspaceName(c), err)
		}
	}
	upgraded := c
	upgraded.APIKey = *key.Token
	upgraded.APIKeyID = *key.ID
	upgraded.Scopes = key.Scopes
	if key.OwnerType != "" {
		upgraded.CredentialContext = key.CredentialContext
	}
	return upgraded
}

func workspaceName(c deviceCredential) string {
	if c.OwnerType == "Player" {
		return "Personal"
	}
	return c.OwnerName
}

// saveWorkspaceCredentials stores every key from a workspace-picker login and
// makes the first Team profile active (the requested profile when only
// Personal was chosen).
func saveWorkspaceCredentials(profile, domain, baseURL string, creds []deviceCredential) error {
	names := workspaceProfileNames(profile, creds)
	store := fibe.NewCredentialStore(fibe.DefaultCredentialPath())
	active := ""
	fmt.Fprintf(os.Stderr, "\nAuthenticated with %s\n", baseURL)
	for i, c := range creds {
		name := names[i]
		if err := validateProfileName(name); err != nil {
			return err
		}
		if name != profile {
			if entry, err := store.GetProfile(name); err == nil && entry != nil {
				fmt.Fprintf(os.Stderr, "Warning: overwriting existing credentials for profile %s (%s)\n", name, entry.Domain)
			}
		}
		if err := saveAuthProfile(name, domain, c.APIKey, c.APIKeyID, c.CredentialContext); err != nil {
			return fmt.Errorf("authenticated but failed to save credentials for profile %s: %w", name, err)
		}
		fmt.Fprintf(os.Stderr, "  Profile %s: %s\n", name, workspaceName(c))
		if active == "" && c.OwnerType != "Player" {
			active = name
		}
	}
	if active == "" {
		active = names[0]
	}
	if err := newCLIConfigStore(defaultCLIConfigPath()).setActive(active); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "  Credentials saved to %s\n", fibe.DefaultCredentialPath())
	fmt.Fprintf(os.Stderr, "  Active profile: %s\n", active)
	return nil
}

func initiateDeviceAuth(baseURL, hostname, client string) (*deviceAuthResponse, error) {
	payload := map[string]any{"hostname": hostname}
	if client != "" {
		payload["client"] = client
		payload["scopes"] = teamLoginScopes
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/cli/device_codes", strings.NewReader(string(encoded)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", fibeUserAgent())

	resp, err := deviceFlowHTTPClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read error: %w", err)
	}

	if resp.StatusCode != http.StatusCreated {
		if client != "" && strings.Contains(string(data), "invalid_client") {
			return nil, fmt.Errorf("this installation does not offer workspace selection for CLI logins; create a Team API key in the web app and run `fibe auth login --api-key <key>`")
		}
		return nil, fmt.Errorf("server returned %d: %s", resp.StatusCode, string(data))
	}

	var result deviceAuthResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode error: %v (body: %s)", err, string(data))
	}
	return &result, nil
}

func pollDeviceAuth(baseURL, deviceCode string) (*devicePollResponse, int, error) {
	body := strings.NewReader(fmt.Sprintf(`{"device_code":%q}`, deviceCode))
	req, err := http.NewRequest(http.MethodPost, baseURL+"/cli/device_codes/poll", body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", fibeUserAgent())

	resp, err := deviceFlowHTTPClient().Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read error: %w", err)
	}

	var result devicePollResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("decode error: %v (body: %s)", err, string(data))
	}
	return &result, resp.StatusCode, nil
}
