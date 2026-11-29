package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func TestSpecs_ScopedNameLookup(t *testing.T) {
	requireEdition(t)
	owner := userClient(t)
	scoped := createScopedKey(t, owner, uniqueName("spec-name-key"),
		[]string{"specs:read", "specs:write", "specs:delete"})
	testContext, cancel := ctxTimeout(20 * time.Second)
	defer cancel()

	name := uniqueName("spec-name")
	spec, err := scoped.Specs.Create(testContext, &fibe.SpecCreateParams{
		Name:            name,
		BaseComposeYAML: minimalComposeYAML(),
		Services:        []fibe.SpecServiceDef{{Name: "web", Type: fibe.ServiceTypeStatic}},
	})
	requireNoError(t, err, "create Spec")
	if spec.ID == nil || *spec.ID <= 0 {
		t.Fatal("create Spec returned no usable ID")
	}
	id := *spec.ID
	deleted := false
	t.Cleanup(func() {
		if deleted {
			return
		}
		cleanupContext, cancel := ctxTimeout(5 * time.Second)
		defer cancel()
		err := scoped.Specs.Delete(cleanupContext, id)
		if err != nil {
			requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
		}
	})

	named, err := scoped.Specs.GetByIdentifier(testContext, name)
	requireNoError(t, err, "get Spec by name")
	if named.ID == nil || *named.ID != id {
		t.Fatalf("Spec name %q did not resolve to ID %d", name, id)
	}
	numbered, err := scoped.Specs.Get(testContext, id)
	requireNoError(t, err, "get Spec by ID")
	if numbered.ID == nil || *numbered.ID != id {
		t.Fatalf("Spec ID lookup did not return ID %d", id)
	}

	_, err = scoped.Specs.ServicesByIdentifier(testContext, name)
	requireNoError(t, err, "get services by Spec name")
	_, err = scoped.Specs.GetByIdentifier(testContext, uniqueName("missing-spec"))
	requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)

	requireNoError(t, scoped.Specs.DeleteByIdentifier(testContext, name), "delete Spec by name")
	deleted = true
	_, err = owner.Specs.Get(testContext, id)
	requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
}
