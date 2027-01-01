package contractmanifest

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestCurrentPublicAPIManifestIsExact(t *testing.T) {
	root := repositoryRoot(t)
	generated, err := Generate(filepath.Join(root, "fibe"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(root, "contracts", "go-public-api.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generated, want) {
		t.Fatal("public Go API manifest is stale; run go run ./internal/cmd/apimanifest")
	}
}

func TestV03PreservesExistingAPIOutsideApprovedFeatures(t *testing.T) {
	root := repositoryRoot(t)
	baseline, err := Read(filepath.Join(root, "contracts", "go-public-api-v0.2.45.json"))
	if err != nil {
		t.Fatal(err)
	}
	currentData, err := Generate(filepath.Join(root, "fibe"))
	if err != nil {
		t.Fatal(err)
	}
	currentPath := filepath.Join(t.TempDir(), "current.json")
	if err := os.WriteFile(currentPath, currentData, 0o600); err != nil {
		t.Fatal(err)
	}
	current, err := Read(currentPath)
	if err != nil {
		t.Fatal(err)
	}
	// The v0.2.45 artifact is the unmodified generator output for that tag.
	// Translate only the approved v0.3 domain break in this historical check;
	// runtime code does not recognise these names. Exact additive Teams and
	// ENV-pack fields are projected out below; existing APIs stay checked.
	// The frozen baseline also predates the approved removal of hosted billing.
	// Exclude those historical declarations and fields from this comparison only.
	var declarations []Declaration
	for _, declaration := range baseline.Declarations {
		declaration.ID = canonicalDomainDeclaration(declaration.ID)
		if declaration.ID == "const.ErrCodeHostNotFunded" || declaration.ID == "method.APIError.IsHostNotFunded" {
			continue
		}
		signature := canonicalDomainDeclaration(declaration.Signature)
		switch declaration.ID {
		case "method.LaunchResult.UnmarshalJSON", "method.CredentialStore.Get", "method.CredentialStore.Set", "method.CredentialStore.List", "method.CredentialStore.Delete":
			// v0.4.16 dropped domain-only credential storage and obsolete launch decoding.
			continue
		case "type.LaunchResult":
			signature = strings.Replace(signature, "\tStatus string `json:\"status,omitempty\"`\n\tName   string `json:\"name,omitempty\"`\n", "", 1)
		case "const.DefaultProfileDomain":
			signature = strings.Replace(signature, `"fibe.gg"`, `""`, 1)
		case "var.ValidProviders":
			signature = strings.Replace(signature, ", ProviderCursor}", "}", 1)
		}
		if declaration.ID == "type.Host" {
			var lines []string
			for _, line := range strings.Split(signature, "\n") {
				field := strings.Fields(line)
				if len(field) > 0 && (field[0] == "PaidUntil" || field[0] == "BillingRequestedUntil" || field[0] == "BillingRuntimeActive") {
					continue
				}
				lines = append(lines, line)
			}
			signature = strings.Join(lines, "\n")
		}
		if declaration.ID == "type.Status" {
			signature = strings.Replace(signature, "\tSubscription struct {\n\t\tPlan            string `json:\"plan\"`\n\t\tPlaygroundLimit int    `json:\"playground_limit\"`\n\t} `json:\"subscription\"`\n", "", 1)
		}
		// D65 removed the Muti fields from Spec reads and writes.
		switch declaration.ID {
		case "type.Spec", "type.SpecCreateParams", "type.SpecUpdateParams":
			var lines []string
			for _, line := range strings.Split(signature, "\n") {
				switch strings.Join(strings.Fields(line), " ") {
				case "MutiMode *bool `json:\"muti_mode\"`",
					"MutiConfig map[string]any `json:\"muti_config,omitempty\"`":
					continue
				}
				lines = append(lines, line)
			}
			signature = strings.Join(lines, "\n")
		}
		declaration.Signature = strings.Join(strings.Fields(signature), " ")
		declarations = append(declarations, declaration)
	}
	baseline.Declarations = declarations
	for i := range current.Declarations {
		declaration := &current.Declarations[i]
		signature := withoutApprovedFeatureFields(*declaration)
		if declaration.ID == "var.WebhookKnownEvents" {
			// The Enterprise event catalogue added six events and accepts a wildcard.
			const additions = "\t\"playground.maintenance.changed\",\n" +
				"\t\"playground.playguard.compose_retry\",\n" +
				"\t\"mutter.destroyed\",\n" +
				"\t\"task.created\",\n\t\"task.updated\",\n\t\"task.completed\",\n" +
				"\t\"*\",\n}"
			if original, ok := strings.CutSuffix(signature, additions); ok {
				signature = original + "}"
			}
		}
		declaration.Signature = strings.Join(strings.Fields(signature), " ")
	}
	if problems := CompatibilityErrors(baseline, current); len(problems) > 0 {
		t.Fatalf("unexpected changes outside the approved v0.3 features:\n%s", strings.Join(problems, "\n"))
	}
}

// Match the whole field declaration, including its type and JSON contract. A
// changed existing field or an unapproved addition still fails compatibility.
func withoutApprovedFeatureFields(declaration Declaration) string {
	allowed := make(map[string]bool)
	switch declaration.ID {
	case "type.ImportTemplateLaunchParams":
		allowed["GitHubInstallationID *int64 `json:\"github_installation_id,omitempty\"`"] = true
	case "type.PlaygroundCreateParams":
		allowed["Revisions map[string]string `json:\"revisions,omitempty\"`"] = true
	case "type.SpecServiceDef":
		allowed["BaseBranch *string `json:\"base_branch,omitempty\"`"] = true
		allowed["Branch *string `json:\"branch,omitempty\"`"] = true
		allowed["BuildArgs map[string]string `json:\"build_args,omitempty\"`"] = true
		allowed["BuildTarget *string `json:\"build_target,omitempty\"`"] = true
		allowed["CreateBranch *bool `json:\"create_branch,omitempty\"`"] = true
		allowed["HealthcheckInterval *string `json:\"healthcheck_interval,omitempty\"`"] = true
		allowed["HealthcheckPath *string `json:\"healthcheck_path,omitempty\"`"] = true
		allowed["HealthcheckRetries *uint32 `json:\"healthcheck_retries,omitempty\"`"] = true
		allowed["HealthcheckStartPeriod *string `json:\"healthcheck_start_period,omitempty\"`"] = true
		allowed["HealthcheckTimeout *string `json:\"healthcheck_timeout,omitempty\"`"] = true
		allowed["Production *bool `json:\"production,omitempty\"`"] = true
		allowed["StartCommand *string `json:\"start_command,omitempty\"`"] = true
		allowed["Zerodowntime *bool `json:\"zerodowntime,omitempty\"`"] = true
	case "type.TaskTriggerParams":
		allowed["Revisions map[string]string `json:\"revisions,omitempty\"`"] = true
	case "type.AgentUpdateParams":
		allowed["ClearVPN bool `json:\"-\"`"] = true
		fallthrough
	case "type.Agent", "type.AgentCreateParams":
		allowed["VPN *AgentVPN `json:\"vpn,omitempty\"`"] = true
	case "type.AgentRuntimeStatus":
		allowed["VPN *AgentVPNStatus `json:\"vpn,omitempty\"`"] = true
	}
	switch declaration.ID {
	case "type.Agent", "type.Artefact", "type.Feedback", "type.Host",
		"type.ImportTemplate", "type.ImportTemplateVersion", "type.JobEnvEntry",
		"type.Memory", "type.Mutter", "type.Playground", "type.Repository",
		"type.Secret", "type.Spec", "type.WebhookEndpoint":
		allowed["OwnershipMetadata"] = true
	case "type.APIKey":
		allowed["CredentialContext"] = true
		allowed["GranularScopes map[string][]int64 `json:\"granular_scopes,omitempty\"`"] = true
	case "type.CredentialEntry", "type.Player":
		allowed["CredentialContext"] = true
	case "type.APIKeyCreateParams":
		allowed["IncludeCreated []string `json:\"include_created,omitempty\"`"] = true
		allowed["PrincipalType string `json:\"principal_type,omitempty\"`"] = true
		allowed["PrincipalID *int64 `json:\"principal_id,omitempty\"`"] = true
	case "type.Client":
		allowed["EnvPacks *EnvPackService"] = true
	case "type.GitHubRepoCreateParams":
		allowed["GitHubInstallationID int64 `json:\"github_installation_id,omitempty\"`"] = true
	case "type.InstallationReposParams":
		allowed["GitHubInstallationID int64 `url:\"github_installation_id,omitempty\"`"] = true
	}
	switch declaration.ID {
	case "type.Playground", "type.Spec":
		allowed["EnvPackAttachments []EnvPackAttachment `json:\"env_pack_attachments,omitempty\"`"] = true
		allowed["EnvPacks map[string]any `json:\"env_packs,omitempty\"`"] = true
	case "type.PlaygroundCreateParams", "type.PlaygroundUpdateParams",
		"type.SpecCreateParams", "type.SpecUpdateParams", "type.TaskTriggerParams",
		"type.LaunchParams", "type.ImportTemplateLaunchParams", "type.GreenfieldCreateParams":
		allowed["EnvPackAttachments *[]EnvPackAttachmentInput `json:\"env_pack_attachments,omitempty\"`"] = true
	}
	switch declaration.ID {
	case "type.Playground", "type.PlaygroundCreateParams", "type.PlaygroundUpdateParams", "type.PlaygroundExtendResult":
		allowed["StopsAt *time.Time `json:\"stops_at,omitempty\"`"] = true
	case "type.Agent", "type.AgentRuntimeStatus":
		allowed["ProviderUsage *AgentProviderUsage `json:\"provider_usage,omitempty\"`"] = true
	case "type.Host", "type.HostCreateParams", "type.HostUpdateParams":
		allowed["AcmeHttpPassthrough *bool `json:\"acme_http_passthrough,omitempty\"`"] = true
	case "type.AgentDataParams":
		allowed["Limit int `url:\"limit,omitempty\"`"] = true
		allowed["Tail int `url:\"tail,omitempty\"`"] = true
		allowed["Since string `url:\"since,omitempty\"`"] = true
	}
	// Keep the historical signature check exact outside the approved diagnostics
	// and inline preview additions. Only draft preview omits the zero target.
	switch declaration.ID {
	case "type.LogEntry":
		allowed["Stream string `json:\"stream,omitempty\"`"] = true
		allowed["Timestamp string `json:\"timestamp,omitempty\"`"] = true
		allowed["ContainerID string `json:\"container_id,omitempty\"`"] = true
	case "type.LogStreamEvent":
		allowed["ContainerID string `json:\"container_id,omitempty\"`"] = true
	case "type.PlaygroundLogs":
		allowed["EmptyReason string `json:\"empty_reason,omitempty\"`"] = true
		allowed["Services []map[string]any `json:\"services,omitempty\"`"] = true
		allowed["ObservedAt int64 `json:\"observed_at,omitempty\"`"] = true
	case "type.PlaygroundRuntimeServiceInfo":
		allowed["ContainerID string `json:\"container_id,omitempty\"`"] = true
		allowed["Generation int64 `json:\"generation,omitempty\"`"] = true
		allowed["StartedAt string `json:\"started_at,omitempty\"`"] = true
		allowed["FinishedAt string `json:\"finished_at,omitempty\"`"] = true
		allowed["RestartCount *int64 `json:\"recent_restart_count,omitempty\"`"] = true
	case "type.TemplateVersionRef":
		allowed["Draft bool `json:\"draft,omitempty\"`"] = true
		allowed["DraftName string `json:\"name,omitempty\"`"] = true
		allowed["DraftTemplateID *int64 `json:\"template_id,omitempty\"`"] = true
	case "type.SpecTemplateVersionSwitchParams":
		allowed["Draft *TemplateSwitchDraft `json:\"draft,omitempty\"`"] = true
		declaration.Signature = strings.Replace(declaration.Signature, "json:\"target_template_version_id,omitempty\"", "json:\"target_template_version_id\"", 1)
	}
	var lines []string
	for _, line := range strings.Split(declaration.Signature, "\n") {
		if !allowed[strings.Join(strings.Fields(line), " ")] {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func TestTeamInstallationCompatibilityProjectionIsExact(t *testing.T) {
	for _, feature := range []struct{ id, tag string }{
		{"type.GitHubRepoCreateParams", "json"},
		{"type.InstallationReposParams", "url"},
	} {
		t.Run(feature.id, func(t *testing.T) {
			field := "GitHubInstallationID int64 `" + feature.tag + ":\"github_installation_id,omitempty\"`"
			if got := withoutApprovedFeatureFields(Declaration{ID: feature.id, Signature: field}); got != "" {
				t.Fatalf("approved additive field was not projected: %s", got)
			}
			for _, changed := range []string{
				strings.Replace(field, "int64", "string", 1),
				strings.Replace(field, ",omitempty", "", 1),
				strings.Replace(field, "github_installation_id", "installation_id", 1),
			} {
				if got := withoutApprovedFeatureFields(Declaration{ID: feature.id, Signature: changed}); got != changed {
					t.Fatalf("unapproved field change escaped compatibility checking: %s", changed)
				}
			}
			if got := withoutApprovedFeatureFields(Declaration{ID: "type.Unrelated", Signature: field}); got != field {
				t.Fatal("Team field projection escaped its declared types")
			}
		})
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test location")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// canonicalDomainDeclaration projects the approved v0.3 rename only for the
// historical API compatibility test; the published baseline stays unchanged.
func canonicalDomainDeclaration(value string) string {
	replacements := strings.NewReplacer(
		"Marquees", "Hosts", "Marquee", "Host", "marquees", "hosts", "marquee", "host",
		"Playspecs", "Specs", "Playspec", "Spec", "playspecs", "specs", "playspec", "spec",
		"Tricks", "Tasks", "Trick", "Task", "tricks", "tasks", "trick", "task",
		"MARQUEE", "HOST", "PLAYSPEC", "SPEC", "PROP_", "REPOSITORY_", "TRICK", "TASK",
	)
	value = replacements.Replace(value)
	value = strings.ReplaceAll(value, "prop_", "repository_")
	value = strings.ReplaceAll(value, "props_", "repositories_")
	value = strings.ReplaceAll(value, "_props", "_repositories")
	value = strings.ReplaceAll(value, "_prop", "_repository")
	value = regexp.MustCompile(`Props([A-Z]|\b)`).ReplaceAllString(value, `Repositories${1}`)
	value = regexp.MustCompile(`Prop([A-Z]|\b)`).ReplaceAllString(value, `Repository${1}`)
	value = regexp.MustCompile(`(^|_)prop_`).ReplaceAllString(value, `${1}repository_`)
	value = regexp.MustCompile(`\bprops\b`).ReplaceAllString(value, "repositories")
	value = regexp.MustCompile(`\bprop\b`).ReplaceAllString(value, "repository")
	value = regexp.MustCompile(`\bprop([A-Z])`).ReplaceAllString(value, `repository${1}`)
	return value
}
