package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func TestRtru171SpecValidation(t *testing.T) {
	requireEdition(t)

	// from fibe-community/crates/fibe-specs/src/specs/registry.rs:569 publication_rejects_nul_in_either_metadata_field
	runEdition(t, "publication_rejects_nul_in_either_metadata_field", func(t *testing.T) {
		c := userClient(t)
		id := rtru171Spec(t, c)
		testContext, cancel := ctxTimeout(25 * time.Second)
		defer cancel()

		for _, fixture := range []struct{ endpoint, username string }{
			{"registry\x00.example", "user"},
			{"registry.example", "us\x00er"},
		} {
			_, err := c.Specs.AddRegistryCredential(testContext, id, &fibe.RegistryCredentialParams{
				RegistryType: "ghcr",
				RegistryURL:  fixture.endpoint,
				Username:     fixture.username,
				Secret:       "fixture-value",
			})
			requireAPIError(t, err, fibe.ErrCodeValidationFailed, http.StatusUnprocessableEntity)
		}

		published, err := c.Specs.AddRegistryCredential(testContext, id, &fibe.RegistryCredentialParams{
			RegistryType: "ghcr",
			RegistryURL:  "registry.example",
			Username:     "us\ter",
			Secret:       "fixture-value",
		})
		requireNoError(t, err, "publish a username with a tab")
		if len(published.Credentials) != 1 || published.Credentials[0].ID == "" {
			t.Fatalf("expected exactly one published credential with an ID, got %+v", published.Credentials)
		}
		credentialID := published.Credentials[0].ID
		t.Cleanup(func() {
			cleanup, cancel := ctxTimeout(5 * time.Second)
			defer cancel()
			if err := c.Specs.RemoveRegistryCredential(cleanup, id, credentialID); err != nil {
				requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
			}
		})

		spec, err := c.Specs.Get(testContext, id)
		requireNoError(t, err, "read published credential")
		credentials, ok := spec.Credentials.([]any)
		if !ok || len(credentials) != 1 {
			t.Fatalf("expected one stored credential, got %T", spec.Credentials)
		}
		credential, ok := credentials[0].(map[string]any)
		if !ok || credential["id"] != credentialID || credential["username"] != "us\ter" {
			t.Fatal("stored credential did not preserve the published ID and tab-containing username")
		}
	})
}

func rtru171Spec(t *testing.T, c *fibe.Client) int64 {
	t.Helper()
	setup, cancel := ctxTimeout(10 * time.Second)
	defer cancel()
	spec, err := c.Specs.Create(setup, &fibe.SpecCreateParams{
		Name:            uniqueName("rtr-u171-spec"),
		BaseComposeYAML: minimalComposeYAML(),
		Services:        []fibe.SpecServiceDef{{Name: "web", Type: fibe.ServiceTypeStatic}},
	})
	requireNoError(t, err, "create Spec")
	if spec.ID == nil || *spec.ID <= 0 {
		t.Fatal("create Spec returned no usable ID")
	}
	id := *spec.ID
	t.Cleanup(func() {
		cleanup, cancel := ctxTimeout(5 * time.Second)
		defer cancel()
		if err := c.Specs.Delete(cleanup, id); err != nil {
			requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
		}
	})
	return id
}
