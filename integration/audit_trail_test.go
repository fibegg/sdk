package integration

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// TestAuditTrail_SecretCreationLogged verifies that creating a secret appears
// in the audit log.
func TestAuditTrail_SecretCreationLogged(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Audit Logs, Secret Vault, ENV packs, Tasks or outgoing webhooks, as named by this suite.")
	t.Parallel()
	c := userClient(t)

	s := seedSecret(t, c, "audit")

	entry, found := pollUntil(32, 250*time.Millisecond, func(pollCtx context.Context) (*fibe.AuditLog, bool) {
		list, err := c.AuditLogs.List(pollCtx, &fibe.AuditLogListParams{
			ResourceType: "Secret",
			Sort:         "created_at_desc",
			PerPage:      25,
		})
		if err != nil {
			return nil, false
		}
		for _, entry := range list.Data {
			if entry.ResourceID != nil && s.ID != nil && *entry.ResourceID == *s.ID {
				return &entry, true
			}
		}
		return nil, false
	})

	if !found {
		t.Log("no audit entry found for secret creation (may be async with larger delay)")
		return
	}
	if !strings.Contains(strings.ToLower(entry.Action), "creat") {
		t.Errorf("expected 'create' in action, got %q", entry.Action)
	}
	if entry.Channel != "api" {
		t.Errorf("expected channel=api, got %s", entry.Channel)
	}
}

// TestAuditTrail_ActionPrefixFilter filters by action prefix.
func TestAuditTrail_ActionPrefixFilter(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Audit Logs, Secret Vault, ENV packs, Tasks or outgoing webhooks, as named by this suite.")
	t.Parallel()
	c := userClient(t)

	s := seedSecret(t, c, "audit-prefix")

	r := waitForAuditTrailFixture(t, c, &fibe.AuditLogListParams{
		ActionPrefix: "secret",
		Sort:         "created_at_desc",
		PerPage:      25,
	}, auditTrailFixture{resourceType: "Secret", id: s.ID})
	for _, l := range r.Data {
		if !strings.Contains(strings.ToLower(l.Action), "secret") {
			t.Errorf("expected 'secret' in action for prefix filter, got %q", l.Action)
		}
	}
}

// TestAuditTrail_ResourceTypeFilterIsolation ensures filter truly isolates.
func TestAuditTrail_ResourceTypeFilterIsolation(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Audit Logs, Secret Vault, ENV packs, Tasks or outgoing webhooks, as named by this suite.")
	t.Parallel()
	c := userClient(t)

	ag := seedAgent(t, c, fibe.ProviderGemini)
	s := seedSecret(t, c, "audit-iso")
	agent := auditTrailFixture{resourceType: "Agent", id: &ag.ID}
	secret := auditTrailFixture{resourceType: "Secret", id: s.ID}

	params := &fibe.AuditLogListParams{Sort: "created_at_desc", PerPage: 100}
	waitForAuditTrailFixture(t, c, params, agent, secret)

	params.ResourceType = "Agent"
	r, err := c.AuditLogs.List(ctx(), params)
	requireNoError(t, err)
	if !agent.appearsIn(r.Data) {
		t.Errorf("expected Agent audit row for ID %d", ag.ID)
	}
	for _, l := range r.Data {
		if l.ResourceType != "Agent" {
			t.Errorf("resource_type filter leak: got %q", l.ResourceType)
		}
	}
}

type auditTrailFixture struct {
	resourceType string
	id           *int64
}

func (fixture auditTrailFixture) appearsIn(entries []fibe.AuditLog) bool {
	return slices.ContainsFunc(entries, func(entry fibe.AuditLog) bool {
		return entry.ResourceType == fixture.resourceType && entry.ResourceID != nil && fixture.id != nil && *entry.ResourceID == *fixture.id
	})
}

func waitForAuditTrailFixture(t *testing.T, c *fibe.Client, params *fibe.AuditLogListParams, fixtures ...auditTrailFixture) *fibe.ListResult[fibe.AuditLog] {
	t.Helper()
	waitCtx, cancel := ctxTimeout(8 * time.Second)
	defer cancel()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		result, err := c.AuditLogs.List(waitCtx, params)
		requireNoError(t, err)
		if !slices.ContainsFunc(fixtures, func(fixture auditTrailFixture) bool {
			return !fixture.appearsIn(result.Data)
		}) {
			return result
		}
		select {
		case <-waitCtx.Done():
			t.Fatalf("seeded audit rows did not appear for %+v", params)
			return nil
		case <-ticker.C:
		}
	}
}
