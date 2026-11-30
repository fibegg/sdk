package integration

import (
	"testing"

	"github.com/fibegg/sdk/fibe"
)

// TestLaunch_Create uses a real Host for the successful Playground and Task launch cases.
func TestLaunch_Create(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("launch parses compose and creates spec+playground", func(t *testing.T) {
		// The successful launches share the Host slot when FIBE_TEST_HOST_ID is set.
		name := uniqueName("launch-real")
		result, err := c.Launch.Create(ctx(), &fibe.LaunchParams{
			Name:        name,
			ComposeYAML: realComposeYAML(),
		})
		if err != nil {
			if apiErr, ok := err.(*fibe.APIError); ok {
				// No default host, no job_mode: backend may require HostID context
				if apiErr.StatusCode == 422 || apiErr.StatusCode == 400 {
					t.Skipf("launch requires additional context (%s): %s", apiErr.Code, apiErr.Message)
				}
			}
			requireNoError(t, err)
		}
		if result.SpecID == 0 && result.PlaygroundID == 0 && result.ID == 0 {
			t.Fatalf("launch response did not include a spec, playground, or legacy resource ID: %#v", result)
		}
		if result.SpecID != 0 {
			t.Cleanup(func() { c.Specs.Delete(ctx(), result.SpecID) })
		}
		if result.PlaygroundID != 0 {
			t.Cleanup(func() { c.Playgrounds.Delete(ctx(), result.PlaygroundID) })
			if _, err := c.Playgrounds.Get(ctx(), result.PlaygroundID); err != nil {
				t.Fatalf("created playground %d could not be fetched: %v", result.PlaygroundID, err)
			}
		}
	})

	t.Run("launch with job_mode=true creates task", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		jm := true
		result, err := c.Launch.Create(ctx(), &fibe.LaunchParams{
			Name:        uniqueName("launch-job"),
			ComposeYAML: jobComposeYAML(),
			JobMode:     &jm,
		})
		if err != nil {
			if apiErr, ok := err.(*fibe.APIError); ok && (apiErr.StatusCode == 422 || apiErr.StatusCode == 400) {
				t.Skipf("job-mode launch requires additional context (%s): %s", apiErr.Code, apiErr.Message)
			}
			requireNoError(t, err)
		}
		if result.SpecID == 0 && result.PlaygroundID == 0 && result.ID == 0 {
			t.Fatalf("job-mode launch response did not include a spec, playground, or legacy resource ID: %#v", result)
		}
		if result.SpecID != 0 {
			t.Cleanup(func() { c.Specs.Delete(ctx(), result.SpecID) })
		}
		if result.PlaygroundID != 0 {
			t.Cleanup(func() { c.Playgrounds.Delete(ctx(), result.PlaygroundID) })
		}
	})

	t.Run("launch with empty name returns validation error", func(t *testing.T) {
		t.Parallel()
		_, err := c.Launch.Create(ctx(), &fibe.LaunchParams{
			Name:        "",
			ComposeYAML: minimalComposeYAML(),
		})
		if err == nil {
			t.Error("expected validation error for empty name")
		}
	})

	t.Run("launch with empty compose returns validation error", func(t *testing.T) {
		t.Parallel()
		_, err := c.Launch.Create(ctx(), &fibe.LaunchParams{
			Name:        uniqueName("launch-bad"),
			ComposeYAML: "",
		})
		if err == nil {
			t.Error("expected validation error for empty compose")
		}
	})
}
