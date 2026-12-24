package integration

import (
	"reflect"
	"testing"

	"github.com/fibegg/sdk/fibe"
)

// Migrated from: 10-scope-enforcement.spec.js
func TestScopeEnforcement_ReadOnlyKey(t *testing.T) {
	t.Parallel()
	c := userClient(t)
	readOnly := createScopedKey(t, c, uniqueName("readonly-enforcement"), []string{"hosts:read"})

	t.Run("can list hosts", func(t *testing.T) {
		t.Parallel()
		_, err := readOnly.Hosts.List(ctx(), nil)
		requireNoError(t, err)
	})

	t.Run("denied write to hosts", func(t *testing.T) {
		t.Parallel()
		_, err := readOnly.Hosts.Create(ctx(), &fibe.HostCreateParams{
			Name: uniqueName("readonly-host-denied"), Host: "1.2.3.4", Port: 22, User: "root", SSHPrivateKey: "key",
		})
		requireAPIError(t, err, fibe.ErrCodeForbidden, 403)
	})

	t.Run("denied access to other resource types", func(t *testing.T) {
		// Let the parent release its parallel slot before waiting for these nested checks.
		t.Parallel()
		endpoints := []struct {
			name string
			fn   func() error
		}{
			{"specs", func() error { _, e := readOnly.Specs.List(ctx(), nil); return e }},
			{"repositories", func() error { _, e := readOnly.Repositories.List(ctx(), nil); return e }},
			{"playgrounds", func() error { _, e := readOnly.Playgrounds.List(ctx(), nil); return e }},
			{"templates", func() error { _, e := readOnly.ImportTemplates.List(ctx(), nil); return e }},
			{"keys", func() error { _, e := readOnly.APIKeys.List(ctx(), nil); return e }},
		}

		for _, ep := range endpoints {
			ep := ep
			t.Run(ep.name, func(t *testing.T) {
				switch ep.name {
				case "templates":
					requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
				}
				t.Parallel()
				requireAPIError(t, ep.fn(), fibe.ErrCodeForbidden, 403)
			})
		}
	})
}

// Migrated from: 10-scope-enforcement.spec.js
func TestScopeEnforcement_AdminWildcardKey(t *testing.T) {
	t.Parallel()
	c := superAdminClient(t)
	wildcard := createScopedKey(t, c, "wildcard-enforcement", []string{"*"})

	endpoints := []struct {
		name string
		fn   func() error
	}{
		{"hosts", func() error { _, e := wildcard.Hosts.List(ctx(), nil); return e }},
		{"specs", func() error { _, e := wildcard.Specs.List(ctx(), nil); return e }},
		{"repositories", func() error { _, e := wildcard.Repositories.List(ctx(), nil); return e }},
		{"playgrounds", func() error { _, e := wildcard.Playgrounds.List(ctx(), nil); return e }},
		{"templates", func() error { _, e := wildcard.ImportTemplates.List(ctx(), nil); return e }},
		{"keys", func() error { _, e := wildcard.APIKeys.List(ctx(), nil); return e }},
		{"secrets", func() error { _, e := wildcard.Secrets.List(ctx(), nil); return e }},
		{"agents", func() error { _, e := wildcard.Agents.List(ctx(), nil); return e }},
		{"webhooks", func() error { _, e := wildcard.WebhookEndpoints.List(ctx(), nil); return e }},
		{"audit_logs", func() error { _, e := wildcard.AuditLogs.List(ctx(), nil); return e }},
	}

	for _, ep := range endpoints {
		ep := ep
		t.Run(ep.name+" accessible with wildcard", func(t *testing.T) {
			switch ep.name {
			case "templates", "secrets", "webhooks", "audit_logs":
				requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			}
			t.Parallel()
			requireNoError(t, ep.fn())
		})
	}
}

// Migrated from: 10-scope-enforcement.spec.js
func TestScopeEnforcement_InvalidScopes(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("reject nonexistent scope", func(t *testing.T) {
		t.Parallel()
		_, err := c.APIKeys.Create(ctx(), &fibe.APIKeyCreateParams{
			Label:  uniqueName("bad-scope"),
			Scopes: []string{"nonexistent:scope"},
		})
		requireAPIError(t, err, fibe.ErrCodeValidationFailed, 422)
	})

	t.Run("reject empty label", func(t *testing.T) {
		t.Parallel()
		_, err := c.APIKeys.Create(ctx(), &fibe.APIKeyCreateParams{
			Label:  "",
			Scopes: []string{"agents:read"},
		})
		if err == nil {
			t.Error("expected error for empty label")
		}
	})

	t.Run("reject empty scopes", func(t *testing.T) {
		t.Parallel()
		_, err := c.APIKeys.Create(ctx(), &fibe.APIKeyCreateParams{
			Label:  uniqueName("empty-scopes"),
			Scopes: []string{},
		})
		if err == nil {
			t.Error("expected error for empty scopes")
		}
	})
}

func TestScopeEnforcement_AgentSubResources(t *testing.T) {
	requireEnterprise(t, "Library Artefacts, feedbacks, mutters and memories are Enterprise-only, including Agent-attached forms; their implementation, routes and library_records storage are absent from Community.")
	t.Parallel()
	c := userClient(t)

	agent, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
		Name:     uniqueName("scope-sub-agent"),
		Provider: fibe.ProviderGemini,
	})
	requireNoError(t, err)
	t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })

	t.Run("agents:read can read feedbacks", func(t *testing.T) {
		t.Parallel()
		readOnly := createScopedKey(t, c, uniqueName("agent-read-fb"), []string{"agents:read", "feedbacks:read"})
		_, err := readOnly.Feedbacks.List(ctx(), agent.ID, nil)
		requireNoError(t, err)
	})

	t.Run("no feedbacks scope gets 403", func(t *testing.T) {
		t.Parallel()
		noFeedback := createScopedKey(t, c, uniqueName("no-fb"), []string{"agents:read"})
		_, err := noFeedback.Feedbacks.List(ctx(), agent.ID, nil)
		requireAPIError(t, err, fibe.ErrCodeForbidden, 403)
	})
}

func TestScopeEnforcement_GranularScopes(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	agent, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
		Name:     uniqueName("granular-agent"),
		Provider: fibe.ProviderGemini,
	})
	requireNoError(t, err)
	t.Cleanup(func() { c.Agents.Delete(ctx(), agent.ID) })

	t.Run("agent-accessible key", func(t *testing.T) {
		t.Parallel()
		key, err := c.APIKeys.Create(ctx(), &fibe.APIKeyCreateParams{
			Label:           uniqueName("agent-key"),
			Scopes:          []string{"agents:read"},
			AgentAccessible: ptr(true),
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.APIKeys.Delete(ctx(), *key.ID) })

		if !key.AgentAccessible {
			t.Error("expected agent_accessible=true")
		}
	})

	t.Run("selected and future agents", func(t *testing.T) {
		key, err := c.APIKeys.Create(ctx(), &fibe.APIKeyCreateParams{
			Label:          uniqueName("future-agents"),
			Scopes:         []string{"agents:read", "agents:write"},
			GranularScopes: map[string][]int64{"agents:read": {agent.ID}},
			IncludeCreated: []string{"agents:read", "agents:write"},
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.APIKeys.Delete(ctx(), *key.ID) })
		wantGranular := map[string][]int64{
			"agents:read":          {agent.ID},
			"agents:write":         {},
			"created:agents:read":  {},
			"created:agents:write": {},
		}
		if !reflect.DeepEqual(key.GranularScopes, wantGranular) {
			t.Fatalf("create granular_scopes = %#v, want %#v", key.GranularScopes, wantGranular)
		}
		scoped := c.WithKey(*key.Token)
		before, err := scoped.Agents.List(ctx(), nil)
		requireNoError(t, err)
		if len(before.Data) != 1 || before.Data[0].ID != agent.ID {
			t.Fatal("expected only the selected agent")
		}
		if _, err := scoped.Agents.Update(ctx(), agent.ID, &fibe.AgentUpdateParams{Description: ptr("denied")}); err == nil {
			t.Fatal("expected write to read-only selected agent to be denied")
		}
		created, err := scoped.Agents.Create(ctx(), &fibe.AgentCreateParams{
			Name: uniqueName("future-agent"), Provider: fibe.ProviderGemini,
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.Agents.Delete(ctx(), created.ID) })
		_, err = scoped.Agents.Get(ctx(), created.ID)
		requireNoError(t, err)
		_, err = scoped.Agents.Update(ctx(), created.ID, &fibe.AgentUpdateParams{Description: ptr("allowed")})
		requireNoError(t, err)
		other, err := c.Agents.Create(ctx(), &fibe.AgentCreateParams{
			Name: uniqueName("other-agent"), Provider: fibe.ProviderGemini,
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.Agents.Delete(ctx(), other.ID) })
		if _, err := scoped.Agents.Get(ctx(), other.ID); err == nil {
			t.Fatal("expected agent created by another key to be inaccessible")
		}
		after, err := scoped.Agents.List(ctx(), nil)
		requireNoError(t, err)
		if len(after.Data) != 2 {
			t.Fatalf("expected selected and created agents, got %d", len(after.Data))
		}
		for _, item := range after.Data {
			if item.ID != agent.ID && item.ID != created.ID {
				t.Errorf("unexpected agent %d", item.ID)
			}
		}
		rotated, err := c.APIKeys.Rotate(ctx(), *key.ID)
		requireNoError(t, err)
		t.Cleanup(func() { c.APIKeys.Delete(ctx(), *rotated.ID) })
		if !reflect.DeepEqual(rotated.GranularScopes, wantGranular) {
			t.Fatalf("rotated granular_scopes = %#v, want %#v", rotated.GranularScopes, wantGranular)
		}
		rotatedClient := c.WithKey(*rotated.Token)
		_, err = rotatedClient.Agents.Get(ctx(), created.ID)
		requireNoError(t, err)
		if _, err := rotatedClient.Agents.Get(ctx(), other.ID); err == nil {
			t.Fatal("expected rotated key to remain isolated from other agents")
		}
	})

	t.Run("granular scope restricts access", func(t *testing.T) {
		t.Parallel()
		key, err := c.APIKeys.Create(ctx(), &fibe.APIKeyCreateParams{
			Label:  uniqueName("granular-key"),
			Scopes: []string{"agents:read"},
			GranularScopes: map[string][]int64{
				"agents:read": {agent.ID},
			},
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.APIKeys.Delete(ctx(), *key.ID) })

		granular := c.WithKey(*key.Token)

		got, err := granular.Agents.Get(ctx(), agent.ID)
		requireNoError(t, err)
		if got.ID != agent.ID {
			t.Error("should access the allowed agent")
		}
	})
}
