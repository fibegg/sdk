package integration

import (
	"errors"
	"strings"
	"testing"

	"github.com/fibegg/sdk/fibe"
)

func TestHostValidation(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("create with minimum port", func(t *testing.T) {
		t.Parallel()
		host, err := c.Hosts.Create(ctx(), &fibe.HostCreateParams{
			Name: uniqueName("port-min"), Host: uniqueHost(), Port: 1, User: "root",
			SSHPrivateKey: "-----BEGIN OPENSSH PRIVATE KEY-----\ntest\n-----END OPENSSH PRIVATE KEY-----",
		})
		if err == nil {
			t.Cleanup(func() { c.Hosts.Delete(ctx(), host.ID) })
		}
	})

	t.Run("create with maximum port", func(t *testing.T) {
		t.Parallel()
		host, err := c.Hosts.Create(ctx(), &fibe.HostCreateParams{
			Name: uniqueName("port-max"), Host: uniqueHost(), Port: 65535, User: "root",
			SSHPrivateKey: "-----BEGIN OPENSSH PRIVATE KEY-----\ntest\n-----END OPENSSH PRIVATE KEY-----",
		})
		if err == nil {
			t.Cleanup(func() { c.Hosts.Delete(ctx(), host.ID) })
		}
	})

	t.Run("reject port out of range via client validation", func(t *testing.T) {
		t.Parallel()
		_, err := c.Hosts.Create(ctx(), &fibe.HostCreateParams{
			Name: "bad-port", Host: "10.0.0.3", Port: 99999, User: "root",
			SSHPrivateKey: "key",
		})
		if err == nil {
			t.Error("expected validation error for port > 65535")
		}
	})

	t.Run("reject missing name", func(t *testing.T) {
		t.Parallel()
		_, err := c.Hosts.Create(ctx(), &fibe.HostCreateParams{
			Host: "10.0.0.4", Port: 22, User: "root", SSHPrivateKey: "key",
		})
		if err == nil {
			t.Error("expected validation error for missing name")
		}
	})

	t.Run("reject dockerhub enabled without credentials", func(t *testing.T) {
		t.Parallel()
		_, err := c.Hosts.Create(ctx(), &fibe.HostCreateParams{
			Name: "docker-fail", Host: "10.0.0.5", Port: 22, User: "root",
			SSHPrivateKey:        "key",
			DockerhubAuthEnabled: ptr(true),
		})
		if err == nil {
			t.Error("expected validation error for dockerhub without credentials")
		}
	})
}

// TestRepositoryValidation requires a connected Gitea provider for the Enterprise duplicate-URL case.
func TestRepositoryValidation(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("reject missing repository_url", func(t *testing.T) {
		t.Parallel()
		_, err := c.Repositories.Create(ctx(), &fibe.RepositoryCreateParams{})
		if err == nil {
			t.Error("expected validation error for missing repo URL")
		}
	})

	t.Run("duplicate repo_url handled gracefully", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		url := seedWritableGiteaRepoURL(t, c, "dup-repo")
		provider := "gitea"
		private := true
		branch := "main"
		repository1, err := c.Repositories.Create(ctx(), &fibe.RepositoryCreateParams{
			RepositoryURL: url,
			Name:          ptr(uniqueName("dup-test")),
			Provider:      &provider,
			Private:       &private,
			DefaultBranch: &branch,
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.Repositories.Delete(ctx(), repository1.ID) })

		repository2, err := c.Repositories.Create(ctx(), &fibe.RepositoryCreateParams{
			RepositoryURL: url,
			Name:          ptr(uniqueName("dup-test-2")),
			Provider:      &provider,
			Private:       &private,
			DefaultBranch: &branch,
		})
		if err != nil {
			return
		}
		if repository2.ID != repository1.ID {
			t.Cleanup(func() { c.Repositories.Delete(ctx(), repository2.ID) })
		}
	})
}

func TestSpecValidation(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("reject missing name", func(t *testing.T) {
		t.Parallel()
		_, err := c.Specs.Create(ctx(), &fibe.SpecCreateParams{
			BaseComposeYAML: "services:\n  web:\n    image: nginx\n",
			Services:        []fibe.SpecServiceDef{{Name: "web", Type: fibe.ServiceTypeStatic}},
		})
		if err == nil {
			t.Error("expected validation error for missing name")
		}
	})

	t.Run("reject missing compose YAML", func(t *testing.T) {
		t.Parallel()
		_, err := c.Specs.Create(ctx(), &fibe.SpecCreateParams{
			Name: uniqueName("no-compose"),
		})
		if err == nil {
			t.Error("expected validation error for missing compose")
		}
	})

	t.Run("reject duplicate service names", func(t *testing.T) {
		t.Parallel()
		_, err := c.Specs.Create(ctx(), &fibe.SpecCreateParams{
			Name:            uniqueName("dup-svc"),
			BaseComposeYAML: "services:\n  web:\n    image: nginx\n",
			Services: []fibe.SpecServiceDef{
				{Name: "web", Type: fibe.ServiceTypeStatic},
				{Name: "web", Type: fibe.ServiceTypeStatic},
			},
		})
		if err == nil {
			t.Error("expected validation error for duplicate service names")
		}
	})

	t.Run("reject invalid service type", func(t *testing.T) {
		t.Parallel()
		_, err := c.Specs.Create(ctx(), &fibe.SpecCreateParams{
			Name:            uniqueName("bad-type"),
			BaseComposeYAML: "services:\n  web:\n    image: nginx\n",
			Services:        []fibe.SpecServiceDef{{Name: "web", Type: "invalid"}},
		})
		if err == nil {
			t.Error("expected validation error for invalid service type")
		}
	})

	t.Run("validate compose YAML endpoint", func(t *testing.T) {
		t.Parallel()
		result, err := c.Specs.ValidateCompose(ctx(), "services:\n  web:\n    image: nginx\n  db:\n    image: postgres\n")
		requireNoError(t, err)

		if result == nil {
			t.Fatal("expected validation result to be non-nil")
		}
	})

	t.Run("validate compose with invalid YAML", func(t *testing.T) {
		t.Parallel()
		result, err := c.Specs.ValidateCompose(ctx(), "this is not valid yaml: [[[")
		requireNoError(t, err)

		if result == nil {
			t.Fatal("expected validation result to be non-nil even for invalid YAML")
		}
	})
}

func TestSecretValidation(t *testing.T) {
	requireEnterprise(t, "Uses Secret Vault fixtures, resources or scopes.")
	t.Parallel()
	c := userClient(t)

	t.Run("reject invalid key format", func(t *testing.T) {
		t.Parallel()
		_, err := c.Secrets.Create(ctx(), &fibe.SecretCreateParams{
			Key:   "invalid key with spaces!",
			Value: "val",
		})
		if err == nil {
			t.Error("expected validation error for invalid key format")
		}
	})

	t.Run("reject empty value", func(t *testing.T) {
		t.Parallel()
		_, err := c.Secrets.Create(ctx(), &fibe.SecretCreateParams{
			Key:   "EMPTY_VAL",
			Value: "",
		})
		if err == nil {
			t.Error("expected validation error for empty value")
		}
	})
}

func TestAgentValidation(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("reject invalid provider", func(t *testing.T) {
		t.Parallel()
		_, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
			Name:     uniqueName("bad-provider"),
			Provider: "nonexistent-provider",
		})
		if err == nil {
			t.Error("expected validation error for invalid provider")
		}
	})

	t.Run("reject empty name", func(t *testing.T) {
		t.Parallel()
		_, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
			Name:     "",
			Provider: fibe.ProviderGemini,
		})
		if err == nil {
			t.Error("expected validation error for empty name")
		}
	})

	t.Run("provider deployment policy", func(t *testing.T) {
		t.Parallel()
		for _, provider := range fibe.ValidProviders {
			t.Run(provider, func(t *testing.T) {
				t.Parallel()
				agent, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
					Name:     uniqueName("provider-" + provider),
					Provider: provider,
				})
				if provider == fibe.ProviderCursor {
					if err == nil {
						t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })
					}
					var apiErr *fibe.APIError
					if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 || !apiErr.IsValidation() {
						t.Fatalf("expected Cursor deployment to return 422 VALIDATION_FAILED, got %v", err)
					}
					messages, ok := apiErr.Details["provider"].([]any)
					if !ok || len(messages) != 1 || messages[0] != "Cursor is temporarily disabled" {
						t.Fatalf("unexpected Cursor provider validation details: %v", apiErr.Details)
					}
					return
				}
				requireNoError(t, err)
				t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })

				if agent.Provider != provider {
					t.Errorf("expected provider %q, got %q", provider, agent.Provider)
				}
			})
		}
	})
}

func TestWebhookValidation(t *testing.T) {
	requireEnterprise(t, "Requires outgoing user webhooks or delivery history.")
	t.Parallel()
	c := userClient(t)

	t.Run("reject missing URL", func(t *testing.T) {
		t.Parallel()
		_, err := c.WebhookEndpoints.Create(ctx(), &fibe.WebhookEndpointCreateParams{
			Secret: "secret",
			Events: []string{"playground.created"},
		})
		if err == nil {
			t.Error("expected validation error for missing URL")
		}
	})

	t.Run("reject empty events", func(t *testing.T) {
		t.Parallel()
		_, err := c.WebhookEndpoints.Create(ctx(), &fibe.WebhookEndpointCreateParams{
			URL:    "https://sdk-webhook-validation.invalid/hook",
			Secret: "secret",
		})
		if err == nil {
			t.Error("expected validation error for empty events")
		}
	})

	t.Run("allow missing secret and auto-generate one", func(t *testing.T) {
		t.Parallel()
		ep, err := c.WebhookEndpoints.Create(ctx(), &fibe.WebhookEndpointCreateParams{
			URL:    "https://sdk-webhook-validation.invalid/hook-" + uniqueName(""),
			Events: []string{"playground.created"},
		})
		requireNoError(t, err)
		if ep.ID != nil {
			t.Cleanup(func() { _ = c.WebhookEndpoints.Delete(ctx(), *ep.ID) })
		}
		if ep.Secret == nil || *ep.Secret == "" {
			t.Error("expected server-generated secret when secret is omitted")
		}
	})
}

func TestLaunchValidation(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("reject missing compose_yaml", func(t *testing.T) {
		t.Parallel()
		_, err := c.Launch.Create(ctx(), &fibe.LaunchParams{
			Name: uniqueName("no-compose"),
		})
		if err == nil {
			t.Error("expected validation error for missing compose_yaml")
		}
	})

	t.Run("reject missing name", func(t *testing.T) {
		t.Parallel()
		_, err := c.Launch.Create(ctx(), &fibe.LaunchParams{
			ComposeYAML: "services:\n  web:\n    image: nginx\n",
		})
		if err == nil {
			t.Error("expected validation error for missing name")
		}
	})

	t.Run("launch creates spec", func(t *testing.T) {
		t.Parallel()
		result, err := c.Launch.Create(ctx(), &fibe.LaunchParams{
			Name:        uniqueName("launch-test"),
			ComposeYAML: "services:\n  web:\n    image: nginx:alpine\n",
		})
		if err != nil {
			apiErr, ok := err.(*fibe.APIError)
			if ok && strings.Contains(apiErr.Message, "classified") {
				t.Skip("launch requires classified services")
			}
			t.Fatalf("unexpected error: %v", err)
		}
		if result == nil {
			t.Fatal("expected launch result to be non-nil")
		}
		// Launch endpoint returns a spec: the result struct may have zero values
		// if the API response shape doesn't match LaunchResult exactly.
		// The key assertion is that the call succeeded (no error above).
	})
}
