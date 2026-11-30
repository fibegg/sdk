package integration

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// TestPlaygrounds_FullLifecycle requires a real Host to launch, restart, and read logs from a Playground.
func TestPlaygrounds_FullLifecycle(t *testing.T) {
	c := userClient(t)

	hostID := testHostID(t)
	if hostID == 0 {
		t.Skip("set FIBE_TEST_HOST_ID to run full lifecycle")
	}
	specID := seedPlaygroundSpec(t, c)
	expiresAt := time.Now().UTC().Add(2 * time.Hour)

	pg, err := c.Playgrounds.Create(ctx(), &fibe.PlaygroundCreateParams{
		Name:        uniqueName("life-pg"),
		SpecID:      specID,
		HostID:      &hostID,
		ExpiresAt:   &expiresAt,
		NeverExpire: ptr(false),
	})
	requireNoError(t, err)
	t.Cleanup(func() { c.Playgrounds.Delete(ctx(), pg.ID) })

	// 1. Immediate create response must have ID, Name, Status
	if pg.ID == 0 || pg.Name == "" || pg.Status == "" {
		t.Errorf("create response missing core fields: id=%d name=%q status=%q", pg.ID, pg.Name, pg.Status)
	}
	if pg.SpecID == nil || *pg.SpecID != specID {
		t.Errorf("expected SpecID=%d, got %v", specID, pg.SpecID)
	}

	const statusPollInterval = 500 * time.Millisecond
	var lastStatus string
	pollForRunning := func(t *testing.T) string {
		t.Helper()
		lastStatus = waitForPlaygroundStatusAtInterval(t, c, pg.ID,
			[]string{"running"}, PlaygroundLaunchWaitTimeout, statusPollInterval)
		return lastStatus
	}
	statusForLogs := func(t *testing.T) string {
		t.Helper()
		if lastStatus != "running" {
			return pollForRunning(t)
		}
		return lastStatus
	}

	t.Run("status transitions", func(t *testing.T) {
		finalStatus := pollForRunning(t)
		if finalStatus != "running" {
			t.Fatalf("playground did not reach running status: got %q", finalStatus)
		}
		t.Logf("playground final status: %s", finalStatus)
	})

	t.Run("detail has expiration and service info", func(t *testing.T) {
		readCtx, cancel := ctxTimeout(5 * time.Second)
		defer cancel()
		d, err := c.Playgrounds.Get(readCtx, pg.ID)
		requireNoError(t, err, "fetch playground detail")
		if d == nil {
			t.Fatal("expected playground detail")
		}
		if d.ExpiresAt == nil {
			t.Fatal("expected the expiration saved at creation")
		}
	})

	// 4. Compose endpoint returns usable YAML (may take time to render)
	t.Run("compose returns structured YAML", func(t *testing.T) {
		cmp, found := pollUntil(int(PlaygroundLaunchWaitTimeout/statusPollInterval), statusPollInterval, func(pollCtx context.Context) (*fibe.PlaygroundCompose, bool) {
			c2, err := c.Playgrounds.Compose(pollCtx, pg.ID)
			if err != nil {
				return nil, false
			}
			if strings.Contains(c2.ComposeYAML, "services:") {
				return c2, true
			}
			return c2, false
		})
		if !found {
			t.Fatal("compose YAML not rendered within timeout")
		}
		if !strings.Contains(cmp.ComposeYAML, "services:") {
			t.Errorf("expected services: in compose YAML")
		}
	})

	t.Run("env metadata structure", func(t *testing.T) {
		env, err := c.Playgrounds.EnvMetadata(ctx(), pg.ID)
		requireNoError(t, err)
		if env.Merged == nil || env.Metadata == nil || env.SystemKeys == nil {
			t.Errorf("expected all env fields populated: merged=%v metadata=%v system_keys=%v",
				env.Merged != nil, env.Metadata != nil, env.SystemKeys != nil)
		}
	})

	t.Run("debug returns diagnostic data", func(t *testing.T) {
		dbg, err := c.Playgrounds.Debug(ctx(), pg.ID)
		requireNoError(t, err)
		if dbg == nil {
			t.Error("expected non-nil Debug response")
		}
	})

	t.Run("extend expiration increases expiration", func(t *testing.T) {
		before, err := c.Playgrounds.Get(ctx(), pg.ID)
		requireNoError(t, err)
		hrs := 2
		ext, err := c.Playgrounds.ExtendExpiration(ctx(), pg.ID, &hrs)
		requireNoError(t, err)
		if before.ExpiresAt != nil && !ext.ExpiresAt.After(*before.ExpiresAt) {
			t.Errorf("expected new ExpiresAt > old: before=%v after=%v", before.ExpiresAt, ext.ExpiresAt)
		}
		if ext.TimeRemaining <= 0 {
			t.Errorf("expected positive TimeRemaining, got %f", ext.TimeRemaining)
		}
	})

	t.Run("update name persists", func(t *testing.T) {
		newName := uniqueName("renamed-pg")
		upd, err := c.Playgrounds.Update(ctx(), pg.ID, &fibe.PlaygroundUpdateParams{Name: &newName})
		requireNoError(t, err)
		if upd.Name != newName {
			t.Errorf("expected Name=%s, got %s", newName, upd.Name)
		}
		got, err := c.Playgrounds.Get(ctx(), pg.ID)
		requireNoError(t, err)
		if got.Name != newName {
			t.Errorf("rename did not persist: got %s", got.Name)
		}
	})

	t.Run("rollout triggers status change", func(t *testing.T) {
		// Action reports workflow success. The status endpoint reports the Playground phase.
		lastStatus = ""
		playgroundActionEventuallyAccepted(t, c, pg.ID, fibe.PlaygroundActionRollout, "rollout")
		finalStatus := pollForRunning(t)
		if finalStatus != "running" {
			t.Fatalf("playground did not return to running after rollout: got %q", finalStatus)
		}
	})

	t.Run("hard restart triggers status change", func(t *testing.T) {
		lastStatus = ""
		playgroundActionEventuallyAccepted(t, c, pg.ID, fibe.PlaygroundActionHardRestart, "hard restart")
		finalStatus := pollForRunning(t)
		if finalStatus != "running" {
			t.Fatalf("playground did not return to running after hard restart: got %q", finalStatus)
		}
	})

	// 11. Logs: canonical real SDK logs success coverage.
	t.Run("logs for web service", func(t *testing.T) {
		finalStatus := statusForLogs(t)
		if finalStatus != "running" {
			t.Fatalf("playground did not reach running before logs: got %q", finalStatus)
		}

		tail := 20
		logsCtx, cancel := ctxTimeout(15 * time.Second)
		defer cancel()
		logs, err := c.Playgrounds.Logs(logsCtx, pg.ID, "web", &tail)
		if err != nil {
			if apiErr, ok := err.(*fibe.APIError); ok {
				if apiErr.StatusCode == 404 || apiErr.StatusCode == 409 {
					t.Fatalf("logs not available: %s", apiErr.Message)
				}
			}
			requireNoError(t, err)
		}
		if logs.Service != "web" {
			t.Errorf("expected Service=web, got %s", logs.Service)
		}
	})

	// 12. CLI logs shares the same real running playground instead of
	// launching a separate playground in the broad CLI smoke.
	t.Run("cli logs for web service", func(t *testing.T) {
		finalStatus := statusForLogs(t)
		if finalStatus != "running" {
			t.Fatalf("playground did not reach running before CLI logs: got %q", finalStatus)
		}

		out, err := runCompiledCLI(t, "playgrounds", "logs", strconv.FormatInt(pg.ID, 10), "--service", "web")
		requireNoError(t, err, "failed to get CLI playground logs: "+out)
		if !strings.Contains(out, `"service": "web"`) {
			t.Errorf("expected CLI logs JSON to include service web, got: %s", out)
		}
	})

	t.Run("logs for nonexistent service returns error", func(t *testing.T) {
		_, err := c.Playgrounds.Logs(ctx(), pg.ID, "nonexistent-service", nil)
		if err == nil {
			t.Error("expected error for nonexistent service")
		}
	})
}

// TestPlaygrounds_ListFilterIntegration requires a Host assigned to two Playgrounds for the list filters.
func TestPlaygrounds_ListFilterIntegration(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	hostID := testHostID(t)
	if hostID == 0 {
		t.Skip("set FIBE_TEST_HOST_ID to test list filters")
	}

	specID := seedPlaygroundSpec(t, c)
	namePrefix := uniqueName("filter")

	pg1, err := c.Playgrounds.Create(ctx(), &fibe.PlaygroundCreateParams{
		Name:   namePrefix + "-alpha",
		SpecID: specID,
		HostID: &hostID,
	})
	requireNoError(t, err)
	t.Cleanup(func() { c.Playgrounds.Delete(ctx(), pg1.ID) })

	pg2, err := c.Playgrounds.Create(ctx(), &fibe.PlaygroundCreateParams{
		Name:   namePrefix + "-beta",
		SpecID: specID,
		HostID: &hostID,
	})
	requireNoError(t, err)
	t.Cleanup(func() { c.Playgrounds.Delete(ctx(), pg2.ID) })

	t.Run("filter by spec_id narrows results", func(t *testing.T) {
		t.Parallel()
		r, err := c.Playgrounds.List(ctx(), &fibe.PlaygroundListParams{SpecID: specID, PerPage: 50})
		requireNoError(t, err)
		if len(r.Data) < 2 {
			t.Errorf("expected >= 2 playgrounds with spec_id=%d, got %d", specID, len(r.Data))
		}
		for _, pg := range r.Data {
			if pg.SpecID == nil || *pg.SpecID != specID {
				t.Errorf("expected SpecID=%d, got %v for pg %d", specID, pg.SpecID, pg.ID)
			}
		}
	})

	t.Run("filter by host_id narrows results", func(t *testing.T) {
		t.Parallel()
		r, err := c.Playgrounds.List(ctx(), &fibe.PlaygroundListParams{HostID: hostID, PerPage: 50})
		requireNoError(t, err)
		if len(r.Data) < 2 {
			t.Errorf("expected >= 2 playgrounds with host_id=%d, got %d", hostID, len(r.Data))
		}
	})

	t.Run("filter by Q substring matches our names", func(t *testing.T) {
		t.Parallel()
		r, err := c.Playgrounds.List(ctx(), &fibe.PlaygroundListParams{Q: namePrefix, PerPage: 50})
		requireNoError(t, err)
		found := 0
		for _, pg := range r.Data {
			if strings.Contains(pg.Name, namePrefix) {
				found++
			}
		}
		if found < 2 {
			t.Errorf("expected >= 2 playgrounds matching Q=%q, found %d", namePrefix, found)
		}
	})
}
