package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func TestEdgeCases_ErrorHandling(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("nonexistent resource returns structured error", func(t *testing.T) {
		t.Parallel()
		_, err := c.Hosts.Get(ctx(), 999999)
		apiErr := requireAPIError(t, err, fibe.ErrCodeNotFound, 404)
		if apiErr.Message == "" {
			t.Error("expected error message")
		}
	})

	t.Run("delete nonexistent playground returns 404", func(t *testing.T) {
		t.Parallel()
		err := c.Playgrounds.Delete(ctx(), 999999)
		requireAPIError(t, err, fibe.ErrCodeNotFound, 404)
	})

	t.Run("delete nonexistent repository returns 404", func(t *testing.T) {
		t.Parallel()
		err := c.Repositories.Delete(ctx(), 999999)
		requireAPIError(t, err, fibe.ErrCodeNotFound, 404)
	})

	t.Run("delete nonexistent agent returns 404", func(t *testing.T) {
		t.Parallel()
		err := c.Agents.Delete(ctx(), 999999)
		requireAPIError(t, err, fibe.ErrCodeNotFound, 404)
	})
}

func TestEdgeCases_OversizedInputs(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("oversized agent name", func(t *testing.T) {
		t.Parallel()
		prefix := uniqueName("oversized-agent")
		longName := prefix + strings.Repeat("a", 1000-len(prefix))
		agent, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
			Name:     longName,
			Provider: fibe.ProviderGemini,
		})
		if err == nil {
			t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })
			t.Error("server accepted oversized agent name (1000 chars): should reject with 422")
		}
	})

	t.Run("oversized secret value", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		bigValue := strings.Repeat("x", 100_000)
		s, err := c.Secrets.Create(ctx(), &fibe.SecretCreateParams{
			Key:   uniqueName("BIG_VAL"),
			Value: bigValue,
		})
		if err == nil {
			t.Cleanup(func() { c.Secrets.Delete(ctx(), *s.ID) })
			t.Error("server accepted oversized secret value (100KB): should reject with 422")
		}
	})
}

// Migrated from: 17-api-contract.spec.js
func TestEdgeCases_APIContract(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("list endpoints return data+meta envelope", func(t *testing.T) {
		t.Parallel()
		result, err := c.Agents.List(ctx(), nil)
		requireNoError(t, err)

		if result.Meta.Page == 0 {
			t.Error("expected meta.page > 0")
		}
		if result.Meta.PerPage == 0 {
			t.Error("expected meta.per_page > 0")
		}
	})

	t.Run("GET with wrong method returns error", func(t *testing.T) {
		t.Parallel()
		apiKey := os.Getenv("FIBE_API_KEY")
		if apiKey == "" {
			t.Skip("FIBE_API_KEY not set")
		}

		base := c.BaseURL()
		reqCtx, cancel := ctxTimeout(10 * time.Second)
		defer cancel()
		req, _ := http.NewRequestWithContext(reqCtx, "PATCH", base+"/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+apiKey)
		resp, err := http.DefaultClient.Do(req)
		requireNoError(t, err)
		resp.Body.Close()

		if resp.StatusCode == 200 {
			t.Error("PATCH /api/me should not return 200")
		}
	})

	t.Run("X-Request-Id returned on all responses", func(t *testing.T) {
		t.Parallel()
		apiKey := os.Getenv("FIBE_API_KEY")
		if apiKey == "" {
			t.Skip("FIBE_API_KEY not set")
		}

		paths := []string{"/api/me", "/api/agents", "/api/specs"}
		for _, path := range paths {
			reqCtx, cancel := ctxTimeout(10 * time.Second)
			req, _ := http.NewRequestWithContext(reqCtx, "GET", c.BaseURL()+path, nil)
			req.Header.Set("Authorization", "Bearer "+apiKey)
			resp, err := http.DefaultClient.Do(req)
			cancel()
			requireNoError(t, err)
			resp.Body.Close()

			if resp.Header.Get("X-Request-Id") == "" {
				t.Errorf("missing X-Request-Id on %s", path)
			}
		}
	})
}

func TestEdgeCases_ContentType(t *testing.T) {
	t.Parallel()
	c := userClient(t)
	apiKey := os.Getenv("FIBE_API_KEY")
	if apiKey == "" {
		t.Skip("FIBE_API_KEY not set")
	}

	t.Run("wrong content-type still processed", func(t *testing.T) {
		base := c.BaseURL()
		body := strings.NewReader(fmt.Sprintf(`{"agent":{"name":%q,"provider":"gemini"}}`, uniqueName("ct-test")))
		reqCtx, cancel := ctxTimeout(10 * time.Second)
		defer cancel()
		req, _ := http.NewRequestWithContext(reqCtx, "POST", base+"/api/agents", body)
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "text/plain")

		resp, err := http.DefaultClient.Do(req)
		requireNoError(t, err)
		defer resp.Body.Close()
		if resp.StatusCode != 201 && resp.StatusCode != 400 && resp.StatusCode != 422 && resp.StatusCode != 415 {
			t.Errorf("expected 201, 400, 422, or 415 for wrong content-type, got %d", resp.StatusCode)
		}
		if resp.StatusCode == http.StatusCreated {
			var agent fibe.Agent
			requireNoError(t, json.NewDecoder(resp.Body).Decode(&agent), "decode created agent")
			t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })
		}
	})
}
