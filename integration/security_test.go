package integration

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/fibegg/sdk/fibe"
)

// Migrated from: 14-security-injection.spec.js
func TestSecurity_SQLInjection(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	injections := []string{
		"'; DROP TABLE players; --",
		"1 OR 1=1",
		"' UNION SELECT * FROM api_keys --",
		"1; DELETE FROM playgrounds",
	}

	t.Run("agent name SQL injection", func(t *testing.T) {
		t.Parallel()
		for _, payload := range injections {
			agent, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
				Name:     payload,
				Provider: fibe.ProviderGemini,
			})
			if err != nil {
				continue // API rejected payload: acceptable
			}
			t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })

			if agent.Name != payload {
				t.Errorf("SQL injection payload was modified: sent %q, got %q", payload, agent.Name)
			}

			fetched, err := c.Agents.Get(ctx(), agent.ID)
			if err != nil {
				t.Errorf("failed to re-fetch agent after SQL injection payload: %v", err)
			} else if fetched.Name != payload {
				t.Errorf("stored SQL payload was corrupted on re-fetch: expected %q, got %q", payload, fetched.Name)
			}
		}
	})

	t.Run("secret key SQL injection", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		for _, payload := range injections {
			s, err := c.Secrets.Create(ctx(), &fibe.SecretCreateParams{
				Key:   uniqueName("SQL_TEST"),
				Value: payload,
			})
			if err != nil {
				continue // API rejected payload: acceptable
			}
			t.Cleanup(func() { c.Secrets.Delete(ctx(), *s.ID) })

			fetched, err := c.Secrets.Get(ctx(), *s.ID, true)
			if err != nil {
				t.Errorf("failed to re-fetch secret after SQL injection payload: %v", err)
			} else if fetched.Value != nil && *fetched.Value != payload {
				t.Errorf("stored SQL payload was corrupted: expected %q, got %q", payload, *fetched.Value)
			}
		}
	})

	t.Run("search param injection", func(t *testing.T) {
		t.Parallel()
		result, err := c.Monitor.List(ctx(), &fibe.MonitorListParams{Q: "' OR '1'='1"})
		if err != nil {
			return // API rejected: acceptable
		}
		if len(result.Data) > 100 {
			t.Errorf("SQL injection in search may have bypassed filtering: got %d results", len(result.Data))
		}
	})
}

// Migrated from: 14-security-injection.spec.js
func TestSecurity_XSS(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	xssPayloads := []string{
		"<script>alert('xss')</script>",
		"<img src=x onerror=alert(1)>",
		"javascript:alert(1)",
	}

	t.Run("agent name XSS stored literally", func(t *testing.T) {
		t.Parallel()
		for _, payload := range xssPayloads {
			agent, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
				Name:     payload,
				Provider: fibe.ProviderGemini,
			})
			if err != nil {
				continue // API rejected payload: acceptable
			}
			t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })

			if agent.Name != payload {
				t.Errorf("XSS payload was modified: sent %q, got %q", payload, agent.Name)
			}

			fetched, err := c.Agents.Get(ctx(), agent.ID)
			if err != nil {
				t.Errorf("failed to re-fetch agent after XSS payload: %v", err)
			} else if fetched.Name != payload {
				t.Errorf("stored XSS payload was corrupted on re-fetch: expected %q, got %q", payload, fetched.Name)
			}
		}
	})
}

// Migrated from: 45-security-idor.spec.js
func TestSecurity_IDOR(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	resources := []struct {
		name string
		fn   func(int64) error
	}{
		{"playground", func(id int64) error { _, e := c.Playgrounds.Get(ctx(), id); return e }},
		{"agent", func(id int64) error { _, e := c.Agents.Get(ctx(), id); return e }},
		{"spec", func(id int64) error { _, e := c.Specs.Get(ctx(), id); return e }},
		{"repository", func(id int64) error { _, e := c.Repositories.Get(ctx(), id); return e }},
		{"secret", func(id int64) error { _, e := c.Secrets.Get(ctx(), id, false); return e }},
		{"webhook", func(id int64) error { _, e := c.WebhookEndpoints.Get(ctx(), id); return e }},
	}

	for _, r := range resources {
		r := r
		t.Run(r.name+" returns 404 for nonexistent ID", func(t *testing.T) {
			switch r.name {
			case "secret", "webhook":
				requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			}
			t.Parallel()
			err := r.fn(999999999)
			requireAPIError(t, err, fibe.ErrCodeNotFound, 404)
		})
	}
}

// Migrated from: 21-owasp-security.spec.js
func TestSecurity_OWASP_BrokenAccessControl(t *testing.T) {
	requireEnterprise(t, "Uses Secret Vault fixtures, resources or scopes.")
	t.Parallel()
	c := userClient(t)

	t.Run("different scoped keys cannot cross-access", func(t *testing.T) {
		t.Parallel()
		secretsOnly := createScopedKey(t, c, "secrets-only", []string{"secrets:read"})
		agentsOnly := createScopedKey(t, c, "agents-only", []string{"agents:read"})

		_, err := secretsOnly.Agents.List(ctx(), nil)
		requireAPIError(t, err, fibe.ErrCodeForbidden, 403)

		_, err = agentsOnly.Secrets.List(ctx(), nil)
		requireAPIError(t, err, fibe.ErrCodeForbidden, 403)
	})
}

// Migrated from: 21-owasp-security.spec.js
func TestSecurity_OWASP_CryptographicFailures(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("API key token not exposed in list", func(t *testing.T) {
		t.Parallel()
		keys, err := c.APIKeys.List(ctx(), nil)
		requireNoError(t, err)

		for _, k := range keys.Data {
			if k.Token != nil {
				t.Error("token should NEVER be exposed in list response")
			}
		}
	})

	t.Run("secret value not in list", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		s, err := c.Secrets.Create(ctx(), &fibe.SecretCreateParams{
			Key: uniqueName("CRYPTO_TEST"), Value: "super-secret",
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.Secrets.Delete(ctx(), *s.ID) })

		list, err := c.Secrets.List(ctx(), nil)
		requireNoError(t, err)

		for _, item := range list.Data {
			if item.Value != nil {
				t.Error("value should NOT be in list response")
			}
		}
	})
}

func TestSecurity_AuthHardening(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("invalid token returns 401", func(t *testing.T) {
		t.Parallel()
		bad := c.WithKey("completely-invalid-token")
		_, err := bad.APIKeys.Me(ctx())
		requireAPIError(t, err, fibe.ErrCodeUnauthorized, 401)
	})

	t.Run("empty token returns 401", func(t *testing.T) {
		t.Parallel()
		bad := c.WithKey("")
		_, err := bad.APIKeys.Me(ctx())
		requireAPIError(t, err, fibe.ErrCodeUnauthorized, 401)
	})

	t.Run("malformed bearer token", func(t *testing.T) {
		t.Parallel()
		apiKey := os.Getenv("FIBE_API_KEY")
		if apiKey == "" {
			t.Skip("FIBE_API_KEY not set")
		}
		base := c.BaseURL()

		tokens := []string{
			"Basic " + apiKey,
			"Token " + apiKey,
			apiKey,
		}

		for _, tok := range tokens {
			req, _ := http.NewRequestWithContext(context.Background(), "GET", base+"/api/me", nil)
			req.Header.Set("Authorization", tok)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				continue
			}
			resp.Body.Close()
			if resp.StatusCode == 200 {
				t.Errorf("token format %q should not authenticate", tok[:min(20, len(tok))])
			}
		}
	})

	t.Run("no error details leak in 401", func(t *testing.T) {
		bad := c.WithKey("invalid")
		_, err := bad.APIKeys.Me(ctx())
		var apiErr *fibe.APIError
		if errors.As(err, &apiErr) {
			msg := strings.ToLower(apiErr.Message)
			if strings.Contains(msg, "stack") || strings.Contains(msg, "trace") || strings.Contains(msg, "bcrypt") {
				t.Errorf("error message should not leak internals: %q", apiErr.Message)
			}
		}
	})
}

func TestSecurity_RateLimitHeaders(t *testing.T) {
	c := userClient(t)
	apiKey := os.Getenv("FIBE_API_KEY")
	if apiKey == "" {
		t.Skip("FIBE_API_KEY not set")
	}

	base := c.BaseURL()
	req, _ := http.NewRequestWithContext(ctx(), "GET", base+"/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	requireNoError(t, err)
	resp.Body.Close()

	if resp.Header.Get("X-Ratelimit-Limit") == "" {
		t.Skip("Rate limiting disabled on server (no X-RateLimit-Limit header)")
	}

	t.Run("X-RateLimit-Limit present", func(t *testing.T) {
		if resp.Header.Get("X-Ratelimit-Limit") == "" {
			t.Error("expected X-RateLimit-Limit header")
		}
	})

	t.Run("X-RateLimit-Remaining present", func(t *testing.T) {
		if resp.Header.Get("X-Ratelimit-Remaining") == "" {
			t.Error("expected X-RateLimit-Remaining header")
		}
	})

	t.Run("X-RateLimit-Reset present", func(t *testing.T) {
		if resp.Header.Get("X-Ratelimit-Reset") == "" {
			t.Error("expected X-RateLimit-Reset header")
		}
	})

	t.Run("SDK tracks rate limits", func(t *testing.T) {
		c := fibe.NewClient(fibe.WithAPIKey(apiKey), fibe.WithBaseURL(base))
		c.APIKeys.Me(ctx())
		rl := c.RateLimit()
		if rl.Limit == 0 {
			t.Error("expected non-zero rate limit after request")
		}
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
