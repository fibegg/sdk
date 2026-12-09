package integration

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/stretchr/testify/require"
)

const (
	// Attempts remain bounded by the shared 90-second response deadline.
	agentChatProbeAttempts = 50
	agentChatProbeDelay    = 2 * time.Second
	agentChatProbeTimeout  = 5 * time.Second
)

func isTransientAgentChatError(err error) bool {
	if err == nil {
		return false
	}
	errText := err.Error()
	if err == context.DeadlineExceeded || strings.Contains(errText, context.DeadlineExceeded.Error()) {
		return true
	}
	apiErr, ok := err.(*fibe.APIError)
	if !ok {
		return false
	}
	if apiErr.StatusCode == http.StatusNotFound || apiErr.StatusCode == http.StatusConflict {
		return true
	}
	if apiErr.StatusCode != http.StatusUnprocessableEntity {
		return false
	}
	return strings.Contains(apiErr.Message, "AGENT_BUSY") ||
		(strings.Contains(errText, "AGENT_COMMUNICATION_FAILED") && strings.Contains(errText, "HTTP 5")) ||
		strings.Contains(apiErr.Message, "Agent unreachable") ||
		strings.Contains(apiErr.Message, "No running AgentChat") ||
		strings.Contains(apiErr.Message, "Agent is not currently running")
}

func sendAgentChatWithTimeout(c *fibe.Client, agentID int64, params *fibe.AgentChatParams, timeout time.Duration) (map[string]any, error) {
	reqCtx, cancel := ctxTimeout(timeout)
	defer cancel()
	return c.Agents.Chat(reqCtx, agentID, params)
}

func chatEventuallyAcceptedResult(c *fibe.Client, agentID int64, params *fibe.AgentChatParams, attempts int, delay, timeout time.Duration) (map[string]any, error) {
	deadline := time.Now().Add(90 * time.Second)
	var lastErr error
	for attempt := 1; attempt <= attempts && time.Now().Before(deadline); attempt++ {
		result, err := sendAgentChatWithTimeout(c, agentID, params, minWaitDuration(timeout, time.Until(deadline)))
		if err == nil {
			return result, nil
		}
		lastErr = err
		if !isTransientAgentChatError(err) {
			return nil, err
		}
		if attempt < attempts {
			time.Sleep(minWaitDuration(delay, time.Until(deadline)))
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("agent chat did not become ready")
	}
	return nil, fmt.Errorf("agent chat did not become ready after %d attempts: %w", attempts, lastErr)
}

func chatEventuallyAccepted(c *fibe.Client, agentID int64, params *fibe.AgentChatParams, attempts int, delay, timeout time.Duration) error {
	_, err := chatEventuallyAcceptedResult(c, agentID, params, attempts, delay, timeout)
	return err
}

func bootstrapOpencodeChat(t *testing.T, c *fibe.Client) *fibe.Agent {
	t.Helper()

	skipThirdpartyIfDisabled(t)

	hostID := testHostID(t)
	if hostID == 0 {
		t.Skip("set FIBE_TEST_HOST_ID to bootstrap an agent chat")
	}

	secret, modelOptions, opencodeProvider, credentialSource := opencodeChatCredential(t)
	providerAPIKeyMode := true
	params := &fibe.AgentCreateParams{
		Name:               uniqueName("fx-agent"),
		Provider:           fibe.ProviderOpenCode,
		ProviderAPIKeyMode: &providerAPIKeyMode,
	}
	if modelOptions != "" {
		params.ModelOptions = &modelOptions
	}

	ag, err := c.Agents.Create(ctx(), params)
	requireNoError(t, err, "seed opencode agent")
	t.Cleanup(func() { cleanupAgentRuntimeMatrixCase(t, c, ag.ID) })
	t.Logf("using OpenCode credential from %s", credentialSource)

	authParams := &fibe.AgentAuthenticateParams{Token: &secret, OpenCodeProvider: &opencodeProvider}
	authenticated, err := c.Agents.AuthenticateWithParams(ctx(), ag.ID, authParams)
	requireNoError(t, err)
	if !authenticated.Authenticated {
		t.Fatal("expected authenticated opencode agent")
	}

	chat, err := c.Agents.StartChat(ctx(), ag.ID, hostID)
	requireNoError(t, err)
	if chat.ChatURL == nil || *chat.ChatURL == "" {
		t.Fatal("expected started chat to expose chat_url")
	}

	waitForAgentRuntimeStatus(t, c, ag.ID, agentRuntimeReadyTimeout, time.Second, "agent chat runtime to become running and idle", func(status *fibe.AgentRuntimeStatus) bool {
		return status.Status == "running" && status.RuntimeReachable && status.Authenticated && !status.IsProcessing && status.QueueCount == 0
	})

	return ag
}

func opencodeChatCredential(t *testing.T) (string, string, string, string) {
	t.Helper()

	cases := selectedOpencodeChatCases()
	if len(cases) == 0 {
		t.Skipf("no OpenCode agent chat cases selected by CHAT_E2E_CASE=%q CHAT_E2E_CASE_EXCEPT=%q", os.Getenv("CHAT_E2E_CASE"), os.Getenv("CHAT_E2E_CASE_EXCEPT"))
	}

	var names []string
	for _, tc := range cases {
		if secret, source := lookupAgentRuntimeCredential(tc); secret != "" {
			return secret, tc.modelOptions, tc.opencodeProvider, source
		}
		names = append(names, agentRuntimeCredentialEnvNames(tc)...)
	}

	t.Skipf("set one of %s to bootstrap an OpenCode agent chat", strings.Join(names, ", "))
	return "", "", "", ""
}

func selectedOpencodeChatCases() []agentRuntimeMatrixCase {
	caseFilters := agentRuntimeCaseFilters(os.Getenv("CHAT_E2E_CASE"))
	caseExcludeFilters := agentRuntimeCaseFilters(os.Getenv("CHAT_E2E_CASE_EXCEPT"))
	cases := opencodeChatCases()
	selectedCases := make([]agentRuntimeMatrixCase, 0, len(cases))
	for _, tc := range cases {
		if agentRuntimeCaseSelected(tc, caseFilters, caseExcludeFilters) {
			selectedCases = append(selectedCases, tc)
		}
	}
	return selectedCases
}

func opencodeChatCases() []agentRuntimeMatrixCase {
	return []agentRuntimeMatrixCase{
		{
			name:               "OpenCode OpenRouter",
			provider:           fibe.ProviderOpenCode,
			providerAPIKeyMode: true,
			modelOptions:       "google/gemini-2.5-flash-lite",
			credentialEnv:      "OPENROUTER_API_KEY",
			opencodeProvider:   "openrouter",
		},
		{
			name:               "OpenCode Anthropic",
			provider:           fibe.ProviderOpenCode,
			providerAPIKeyMode: true,
			modelOptions:       "anthropic/claude-haiku-4-5",
			credentialEnv:      "ANTHROPIC_API_KEY",
			opencodeProvider:   "anthropic",
		},
		{
			name:               "OpenCode OpenAI",
			provider:           fibe.ProviderOpenCode,
			providerAPIKeyMode: true,
			modelOptions:       "openai/gpt-5-mini",
			credentialEnv:      "OPENAI_API_KEY",
			opencodeProvider:   "openai",
		},
		{
			name:               "OpenCode Gemini",
			provider:           fibe.ProviderOpenCode,
			providerAPIKeyMode: true,
			modelOptions:       "google/gemini-2.5-flash-lite",
			credentialEnv:      "GEMINI_API_KEY",
			opencodeProvider:   "gemini",
		},
	}
}

func TestSelectedOpencodeChatCasesHonorsChatFilters(t *testing.T) {
	t.Run("excludes matching OpenCode case", func(t *testing.T) {
		t.Setenv("CHAT_E2E_CASE", "")
		t.Setenv("CHAT_E2E_CASE_EXCEPT", "OpenCode Anthropic")

		names := strings.Join(opencodeChatCaseNames(selectedOpencodeChatCases()), ",")
		want := "OpenCode OpenRouter,OpenCode OpenAI,OpenCode Gemini"
		if names != want {
			t.Fatalf("selected OpenCode chat cases = %q, want %q", names, want)
		}
	})

	t.Run("non OpenCode include selects no chat cases", func(t *testing.T) {
		t.Setenv("CHAT_E2E_CASE", "Codex API key")
		t.Setenv("CHAT_E2E_CASE_EXCEPT", "")

		if got := selectedOpencodeChatCases(); len(got) != 0 {
			t.Fatalf("selected %d OpenCode chat cases for Codex-only filter: %v", len(got), opencodeChatCaseNames(got))
		}
	})
}

func TestOpencodeChatCredentialIgnoresExcludedCredentials(t *testing.T) {
	clearOpencodeChatCredentialEnv(t)
	t.Setenv("CHAT_E2E_CASE", "")
	t.Setenv("CHAT_E2E_CASE_EXCEPT", "OpenCode Anthropic")
	t.Setenv("ANTHROPIC_API_KEY", "anthropic-secret")
	t.Setenv("OPENAI_API_KEY", "openai-secret")

	secret, modelOptions, opencodeProvider, credentialSource := opencodeChatCredential(t)
	if secret != "openai-secret" {
		t.Fatalf("secret source value = %q, want openai-secret", secret)
	}
	if modelOptions != "openai/gpt-5-mini" {
		t.Fatalf("model options = %q, want openai/gpt-5-mini", modelOptions)
	}
	if opencodeProvider != "openai" {
		t.Fatalf("OpenCode provider = %q, want openai", opencodeProvider)
	}
	if credentialSource != "OPENAI_API_KEY" {
		t.Fatalf("credential source = %q, want OPENAI_API_KEY", credentialSource)
	}
}

func opencodeChatCaseNames(cases []agentRuntimeMatrixCase) []string {
	names := make([]string, 0, len(cases))
	for _, tc := range cases {
		names = append(names, tc.name)
	}
	return names
}

func clearOpencodeChatCredentialEnv(t *testing.T) {
	t.Helper()

	for _, tc := range opencodeChatCases() {
		for _, envName := range agentRuntimeCredentialEnvNames(tc) {
			t.Setenv(envName, "")
		}
	}
}

// TestAgents_Chat requires a real Host, Agent runtime and OpenCode provider for chat accepts text message.
func TestAgents_Chat(t *testing.T) {
	c := userClient(t)

	t.Run("chat accepts text message", func(t *testing.T) {
		t.Parallel()
		ag := bootstrapOpencodeChat(t, c)
		params := &fibe.AgentChatParams{
			Text: "hello from integration test",
		}
		err := chatEventuallyAccepted(c, ag.ID, params, agentChatProbeAttempts, agentChatProbeDelay, agentChatProbeTimeout)
		requireNoError(t, err)
	})

	t.Run("chat with empty text is rejected server-side", func(t *testing.T) {
		t.Parallel()
		ag := seedAgent(t, c, fibe.ProviderGemini)
		_, err := c.Agents.Chat(ctx(), ag.ID, &fibe.AgentChatParams{Text: ""})
		if err == nil {
			t.Error("expected error for empty text")
		}
	})
}

func TestAgents_Authenticate(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("authenticate accepts arbitrary token without create-time validation", func(t *testing.T) {
		t.Parallel()
		ag := seedAgent(t, c, fibe.ProviderGemini)
		bogus := "not-a-real-oauth-token"
		authenticated, err := c.Agents.Authenticate(ctx(), ag.ID, nil, &bogus)
		requireNoError(t, err)
		if !authenticated.Authenticated {
			t.Fatal("expected arbitrary credential to mark agent authenticated")
		}
	})

	t.Run("authenticate without code or token is idempotent noop or 4xx", func(t *testing.T) {
		t.Parallel()
		ag := seedAgent(t, c, fibe.ProviderGemini)
		_, err := c.Agents.Authenticate(ctx(), ag.ID, nil, nil)
		// Backend behavior: may be a no-op (returns current agent) or 4xx validation.
		// What we want to guard against is a 500.
		if err != nil {
			if apiErr, ok := err.(*fibe.APIError); ok && apiErr.StatusCode >= 500 {
				t.Errorf("expected 2xx/4xx, got 5xx: %v", err)
			}
		}
	})
}

func TestAgents_RevokeGitHubToken(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	ag := seedAgent(t, c, fibe.ProviderGemini)

	t.Run("revoke on fresh agent returns graceful response or error", func(t *testing.T) {
		_, err := c.Agents.RevokeGitHubToken(ctx(), ag.ID)
		if err != nil {
			if apiErr, ok := err.(*fibe.APIError); ok {
				if apiErr.StatusCode >= 500 {
					t.Errorf("expected 2xx/4xx, got 5xx: %v", err)
				}
			}
		}
	})
}

func TestAgents_UpdateActivity(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	ag := seedAgent(t, c, fibe.ProviderGemini)

	t.Run("update activity with JSON and read back", func(t *testing.T) {
		payload := `[{"id":"run-1","type":"run","timestamp":"2026-01-01T00:00:00Z","status":"ok"}]`
		err := c.Agents.UpdateActivity(ctx(), ag.ID, payload)
		requireNoError(t, err)
		data, err := c.Agents.GetActivity(ctx(), ag.ID)
		requireNoError(t, err)
		rows, ok := data.Content.([]any)
		require.True(t, ok, "expected activity records, got %T", data.Content)
		require.Len(t, rows, 1)
		row, ok := rows[0].(map[string]any)
		require.True(t, ok, "expected an activity object")
		require.Equal(t, "run-1", row["id"])
		require.Equal(t, "run", row["activity_type"])
		require.Equal(t, "ok", row["status"])
	})
}
