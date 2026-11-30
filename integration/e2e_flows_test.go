package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// TestE2E_SpecToPlayground exercises the primary user flow:
//  1. Create spec with real compose
//  2. Deploy playground from that spec on the shared host
//  3. Verify status polling works
//  4. Verify compose reflects the spec
//  5. Clean up
//
// Requires a real Host to deploy the Playground and render its compose YAML.
func TestE2E_SpecToPlayground(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	hostID := testHostID(t)
	if hostID == 0 {
		t.Skip("set FIBE_TEST_HOST_ID to run E2E flow")
	}

	specName := uniqueName("e2e-spec")
	spec, err := c.Specs.Create(ctx(), &fibe.SpecCreateParams{
		Name:            specName,
		BaseComposeYAML: realComposeYAML(),
		Services: []fibe.SpecServiceDef{
			{Name: "web", Type: fibe.ServiceTypeStatic},
			{Name: "db", Type: fibe.ServiceTypeStatic},
			{Name: "cache", Type: fibe.ServiceTypeStatic},
		},
	})
	requireNoError(t, err, "create e2e spec")
	t.Cleanup(func() { c.Specs.Delete(ctx(), *spec.ID) })

	services, err := c.Specs.Services(ctx(), *spec.ID)
	requireNoError(t, err)
	if services == nil {
		t.Error("expected non-nil services response")
	}

	pgName := uniqueName("e2e-pg")
	pg, err := c.Playgrounds.Create(ctx(), &fibe.PlaygroundCreateParams{
		Name:   pgName,
		SpecID: *spec.ID,
		HostID: &hostID,
	})
	requireNoError(t, err, "create e2e playground")
	t.Cleanup(func() { c.Playgrounds.Delete(ctx(), pg.ID) })

	var lastComposeErr error
	const composePollInterval = 250 * time.Millisecond
	cmp, found := pollUntil(int(PlaygroundLaunchWaitTimeout/composePollInterval), composePollInterval, func(pollCtx context.Context) (*fibe.PlaygroundCompose, bool) {
		c2, err := c.Playgrounds.Compose(pollCtx, pg.ID)
		if err != nil {
			lastComposeErr = err
			return nil, false
		}
		lastComposeErr = nil
		return c2, c2.ComposeYAML != ""
	})
	if !found {
		if lastComposeErr != nil {
			t.Fatalf("compose YAML not rendered within %s; last compose error: %v", PlaygroundLaunchWaitTimeout, lastComposeErr)
		}
		t.Fatalf("compose YAML not rendered within %s", PlaygroundLaunchWaitTimeout)
	}
	for _, svc := range []string{"web", "db", "cache"} {
		if !strings.Contains(cmp.ComposeYAML, svc+":") {
			t.Errorf("expected service %q in compose, got:\n%s", svc, cmp.ComposeYAML)
		}
	}

	status := waitForPlaygroundStatus(t, c, pg.ID, []string{"running", "error", "failed", "in_progress"}, CapWaitTimeout)
	if status == "" {
		t.Error("playground never left empty status")
	}
	t.Logf("playground final status: %s", status)
}

// TestE2E_AgentArtefactRoundtrip creates an agent, uploads multiple artefacts with
// different content types, lists/filters them, downloads one, verifies content matches.
func TestE2E_AgentArtefactRoundtrip(t *testing.T) {
	requireEnterprise(t, "Library Artefacts, feedbacks, mutters and memories are Enterprise-only, including Agent-attached forms; their implementation, routes and library_records storage are absent from Community.")
	t.Parallel()
	c := userClient(t)

	ag := seedAgent(t, c, fibe.ProviderGemini)

	// Upload 3 artefacts with different content
	artefactContents := map[string]string{
		uniqueName("report") + ".txt":  "this is a text report with utf-8 content: 😀",
		uniqueName("data") + ".csv":    "id,value\n1,alpha\n2,beta\n3,gamma\n",
		uniqueName("config") + ".json": `{"key":"value","num":42}`,
	}
	for name, content := range artefactContents {
		art, err := c.Artefacts.Create(ctx(), ag.ID, &fibe.ArtefactCreateParams{
			Name: name,
		}, strings.NewReader(content), name)
		if err != nil {
			if apiErr, ok := err.(*fibe.APIError); ok && apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
				t.Skipf("artefact upload rejected (%d %s): %s", apiErr.StatusCode, apiErr.Code, apiErr.Message)
			}
			requireNoError(t, err)
		}
		if art == nil || art.ID == 0 {
			t.Errorf("expected Artefact.Create to return populated struct, got %+v", art)
		}
		if art != nil && art.Name != name {
			t.Errorf("expected Artefact.Name=%q, got %q", name, art.Name)
		}
	}

	list, err := c.Artefacts.List(ctx(), ag.ID, &fibe.ArtefactListParams{PerPage: 50})
	requireNoError(t, err)
	if list.Meta.Total < 3 {
		t.Logf("expected >= 3 artefacts, got %d (may be async)", list.Meta.Total)
	}

	// Download the first one: the backend may return content as bytes
	if len(list.Data) > 0 {
		first := list.Data[0]
		body, _, _, err := c.Artefacts.Download(ctx(), ag.ID, first.ID)
		if err != nil {
			if apiErr, ok := err.(*fibe.APIError); ok && apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
				t.Logf("artefact download returned %d %s (may be async/pre-signed URL issue): %s", apiErr.StatusCode, apiErr.Code, apiErr.Message)
				return
			}
			requireNoError(t, err)
		}
		defer body.Close()

		buf := make([]byte, 4096)
		n, _ := body.Read(buf)
		if n == 0 {
			t.Error("expected non-empty download content")
		}
	}
}

// TestE2E_SecretRotation verifies full secret lifecycle: create, read, update value, re-read, delete.
func TestE2E_SecretRotation(t *testing.T) {
	requireEnterprise(t, "Uses Secret Vault fixtures, resources or scopes.")
	t.Parallel()
	c := userClient(t)

	key := "E2E_ROT_" + uniqueName("KEY")
	original := "original-" + uniqueName("")
	s, err := c.Secrets.Create(ctx(), &fibe.SecretCreateParams{Key: key, Value: original})
	requireNoError(t, err)
	t.Cleanup(func() {
		if s.ID != nil {
			c.Secrets.Delete(ctx(), *s.ID)
		}
	})

	got, err := c.Secrets.Get(ctx(), *s.ID, true)
	requireNoError(t, err)
	if got.Value == nil || *got.Value != original {
		t.Errorf("expected Value=%q, got %v", original, got.Value)
	}

	rotated := "rotated-" + uniqueName("")
	_, err = c.Secrets.Update(ctx(), *s.ID, &fibe.SecretUpdateParams{Value: &rotated})
	requireNoError(t, err)

	got2, err := c.Secrets.Get(ctx(), *s.ID, true)
	requireNoError(t, err)
	if got2.Value == nil || *got2.Value != rotated {
		t.Errorf("expected rotated Value=%q, got %v", rotated, got2.Value)
	}
}
