package main

import (
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/mcpserver"
)

const (
	defaultProfile = "default"
	defaultDomain  = "fibe.gg"
)

type cliProfileConfig struct {
	Domain string `json:"domain"`
}

type cliConfigFile struct {
	ActiveProfile string                      `json:"active_profile,omitempty"`
	Profiles      map[string]cliProfileConfig `json:"profiles,omitempty"`
}

type cliConfigStore struct {
	path string
}

type resolvedAuth struct {
	CredentialContext fibe.CredentialContext
	Profile           string
	Domain            string
	APIKey            string
	APIKeyID          int64
	AuthSource        string
	DomainSource      string
	ProfileConfigured bool
	IgnoredEnv        []string
	// WithheldKey explains why a saved or environment key was not sent:
	// --domain named another installation than the one the key belongs to.
	WithheldKey string
}

type authProfileRow struct {
	Name         string
	Domain       string
	Active       bool
	HasKey       bool
	MaskedKey    string
	APIKeyID     int64
	CredSource   string
	DomainSource string
}

func defaultCLIConfigPath() string {
	return fibe.DefaultAuthProfilePath()
}

func newCLIConfigStore(path string) *cliConfigStore {
	return &cliConfigStore{path: path}
}

func (s *cliConfigStore) load() (*cliConfigFile, error) {
	cfg, err := fibe.NewAuthProfileStore(s.path).Load()
	if err != nil {
		return nil, err
	}
	out := &cliConfigFile{ActiveProfile: cfg.ActiveProfile, Profiles: make(map[string]cliProfileConfig, len(cfg.Profiles))}
	for name, profile := range cfg.Profiles {
		out.Profiles[name] = cliProfileConfig{Domain: profile.Domain}
	}
	return out, nil
}

func (s *cliConfigStore) setProfile(profile, domain string) error {
	return fibe.NewAuthProfileStore(s.path).SetProfile(profile, normalizeDomainInput(domain))
}

func (s *cliConfigStore) setActive(profile string) error {
	return fibe.NewAuthProfileStore(s.path).SetActive(profile)
}

func (s *cliConfigStore) deleteProfile(profile string) error {
	return fibe.NewAuthProfileStore(s.path).DeleteProfile(profile)
}

func validateProfileName(profile string) error {
	if strings.TrimSpace(profile) == "" {
		return fmt.Errorf("profile name cannot be empty")
	}
	if strings.ContainsAny(profile, " \t\r\n") {
		return fmt.Errorf("profile name %q cannot contain whitespace", profile)
	}
	return nil
}

func selectedProfileName() string {
	if flagProfile != "" {
		return flagProfile
	}
	cfg, err := newCLIConfigStore(defaultCLIConfigPath()).load()
	if err == nil && cfg.ActiveProfile != "" {
		return cfg.ActiveProfile
	}
	return defaultProfile
}

func loginProfileName() string {
	if flagProfile != "" {
		return flagProfile
	}
	return defaultProfile
}

func resolveCLIAuth() resolvedAuth {
	cfg, _ := newCLIConfigStore(defaultCLIConfigPath()).load()
	creds := fibe.NewCredentialStore(fibe.DefaultCredentialPath())

	profile := flagProfile
	if profile == "" && cfg != nil && cfg.ActiveProfile != "" {
		profile = cfg.ActiveProfile
	}
	if profile == "" {
		profile = defaultProfile
	}

	var cfgDomain string
	var cfgHasProfile bool
	if cfg != nil {
		if p, ok := cfg.Profiles[profile]; ok {
			cfgDomain = p.Domain
			cfgHasProfile = true
		}
	}

	entry, _ := creds.GetProfile(profile)
	credHasProfile := entry != nil
	profileConfigured := flagProfile != "" || (cfg != nil && cfg.ActiveProfile != "") || cfgHasProfile || credHasProfile

	domain := defaultDomain
	domainSource := "default"
	if cfgDomain != "" {
		domain = cfgDomain
		domainSource = "profile " + profile
	} else if entry != nil && entry.Domain != "" {
		domain = entry.Domain
		domainSource = "profile " + profile
	}

	var apiKey string
	var apiKeyID int64
	authSource := "none"
	// keyDomain is the installation the selected key belongs to. An empty
	// value means the key was paired with the address on purpose.
	var keyDomain string
	if entry != nil && entry.APIKey != "" {
		apiKey = entry.APIKey
		apiKeyID = entry.APIKeyID
		authSource = "profile " + profile
		keyDomain = domain
	}

	envDomain := strings.TrimSpace(os.Getenv("FIBE_DOMAIN"))
	envKey := strings.TrimSpace(os.Getenv("FIBE_API_KEY"))
	if !profileConfigured {
		if envDomain != "" {
			domain = envDomain
			domainSource = "FIBE_DOMAIN env"
		}
		if envKey != "" {
			apiKey = envKey
			authSource = "FIBE_API_KEY env"
			keyDomain = domain
		}
	}

	if flagDomain != "" {
		domain = flagDomain
		domainSource = "--domain flag"
	}
	if runKey := strings.TrimSpace(os.Getenv(mcpserver.RunAPIKeyEnv)); runKey != "" && flagAPIKey == "" {
		apiKey = runKey
		apiKeyID = 0
		authSource = "fibe_run session"
		keyDomain = strings.TrimSpace(os.Getenv(mcpserver.RunDomainEnv))
	}
	if flagAPIKey != "" {
		apiKey = flagAPIKey
		apiKeyID = 0
		authSource = "--api-key flag"
		keyDomain = ""
	}

	// --domain changes the address only. A key saved for one installation
	// is never sent to another; --api-key pairs a key with the address.
	var withheld string
	if flagDomain != "" && apiKey != "" && keyDomain != "" && !sameInstallation(flagDomain, keyDomain) {
		withheld = fmt.Sprintf("the %s key belongs to %s, not %s", authSource, effectiveBaseURL(keyDomain), effectiveBaseURL(flagDomain))
		apiKey = ""
		apiKeyID = 0
		authSource = "none"
	}

	var ignored []string
	if profileConfigured {
		if envDomain != "" && domainSource != "FIBE_DOMAIN env" && flagDomain == "" {
			ignored = append(ignored, "FIBE_DOMAIN")
		}
		if envKey != "" && authSource != "FIBE_API_KEY env" && flagAPIKey == "" {
			ignored = append(ignored, "FIBE_API_KEY")
		}
	}

	return resolvedAuth{
		CredentialContext: resolvedCredentialContext(entry, authSource, profile),
		Profile:           profile,
		Domain:            normalizeDomainInput(domain),
		APIKey:            apiKey,
		APIKeyID:          apiKeyID,
		AuthSource:        authSource,
		DomainSource:      domainSource,
		ProfileConfigured: profileConfigured,
		IgnoredEnv:        ignored,
		WithheldKey:       withheld,
	}
}

// sameInstallation reports whether two domain inputs name the same API origin.
func sameInstallation(a, b string) bool {
	return strings.EqualFold(effectiveBaseURL(a), effectiveBaseURL(b))
}

// withheldKeyHint tells the user how to reach the --domain installation.
func withheldKeyHint(resolved resolvedAuth) string {
	return fmt.Sprintf("fibe: no API key sent: %s. Sign in to that installation with `fibe login --profile <name> --domain %s`, then use --profile <name>, or pass --api-key.",
		resolved.WithheldKey, effectiveBaseURL(resolved.Domain))
}

func saveAuthProfile(profile, domain, apiKey string, apiKeyID int64, metadata ...fibe.CredentialContext) error {
	if err := validateProfileName(profile); err != nil {
		return err
	}
	domain = normalizeDomainInput(domain)
	if err := newCLIConfigStore(defaultCLIConfigPath()).setProfile(profile, domain); err != nil {
		return err
	}
	var context fibe.CredentialContext
	if len(metadata) > 0 {
		context = metadata[0]
	}
	if err := fibe.NewCredentialStore(fibe.DefaultCredentialPath()).SetProfile(profile, &fibe.CredentialEntry{
		CredentialContext: context,
		APIKey:            apiKey,
		APIKeyID:          apiKeyID,
		Domain:            domain,
	}); err != nil {
		return err
	}
	return newCLIConfigStore(defaultCLIConfigPath()).setActive(profile)
}

func resolvedCredentialContext(entry *fibe.CredentialEntry, source, profile string) fibe.CredentialContext {
	if entry != nil && source == "profile "+profile {
		return entry.CredentialContext
	}
	ownerType := os.Getenv("FIBE_OWNER_TYPE")
	ownerID, _ := strconv.ParseInt(os.Getenv("FIBE_OWNER_ID"), 10, 64)
	principalID, _ := strconv.ParseInt(os.Getenv("FIBE_PRINCIPAL_ID"), 10, 64)
	version, _ := strconv.Atoi(os.Getenv("FIBE_AUTHORIZATION_VERSION"))
	return fibe.CredentialContext{OwnerContext: fibe.OwnerContext{OwnerType: ownerType, OwnerID: ownerID},
		PrincipalType: os.Getenv("FIBE_PRINCIPAL_TYPE"), PrincipalID: principalID, AuthorizationVersion: version}
}

func deleteAuthProfile(profile string) error {
	if err := fibe.NewCredentialStore(fibe.DefaultCredentialPath()).DeleteProfile(profile); err != nil {
		return err
	}
	return newCLIConfigStore(defaultCLIConfigPath()).deleteProfile(profile)
}

func profileExists(profile string) bool {
	if profile == defaultProfile {
		return true
	}
	cfg, _ := newCLIConfigStore(defaultCLIConfigPath()).load()
	if cfg != nil {
		if _, ok := cfg.Profiles[profile]; ok {
			return true
		}
	}
	entry, _ := fibe.NewCredentialStore(fibe.DefaultCredentialPath()).GetProfile(profile)
	return entry != nil
}

func listAuthProfiles() ([]authProfileRow, error) {
	cfg, err := newCLIConfigStore(defaultCLIConfigPath()).load()
	if err != nil {
		return nil, err
	}
	creds := fibe.NewCredentialStore(fibe.DefaultCredentialPath())
	credProfiles, err := creds.ListProfiles()
	if err != nil {
		return nil, err
	}

	names := map[string]bool{}
	for name := range cfg.Profiles {
		names[name] = true
	}
	for name := range credProfiles {
		names[name] = true
	}
	if cfg.ActiveProfile != "" {
		names[cfg.ActiveProfile] = true
	}

	rows := make([]authProfileRow, 0, len(names))
	for name := range names {
		domain := ""
		domainSource := ""
		if p, ok := cfg.Profiles[name]; ok {
			domain = p.Domain
			domainSource = "config"
		}
		entry := credProfiles[name]
		if domain == "" && entry != nil {
			domain = entry.Domain
			domainSource = "credentials"
		}
		if domain == "" && name == defaultProfile {
			domain = defaultDomain
			domainSource = "default"
		}
		row := authProfileRow{
			Name:         name,
			Domain:       normalizeDomainInput(domain),
			Active:       cfg.ActiveProfile == name || (cfg.ActiveProfile == "" && name == defaultProfile),
			DomainSource: domainSource,
		}
		if entry != nil && entry.APIKey != "" {
			row.HasKey = true
			row.MaskedKey = maskKey(entry.APIKey)
			row.APIKeyID = entry.APIKeyID
			row.CredSource = "credentials"
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Active != rows[j].Active {
			return rows[i].Active
		}
		return rows[i].Name < rows[j].Name
	})
	return rows, nil
}

func normalizeDomainInput(domain string) string {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return defaultDomain
	}
	domain = strings.TrimRight(domain, "/")
	if strings.HasPrefix(domain, "http://") || strings.HasPrefix(domain, "https://") {
		if u, err := url.Parse(domain); err == nil && u.Host != "" {
			return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
		}
	}
	return domain
}

func effectiveBaseURL(domain string) string {
	return fibe.NewClient(
		fibe.WithDisableAutoConfig(),
		fibe.WithDomain(normalizeDomainInput(domain)),
	).BaseURL()
}
