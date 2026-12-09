package integration

import (
	"net/http"
	"os"
	"strconv"
	"testing"
)

func TestMutiJob_SpecConfig(t *testing.T) {
	requireEnterprise(t, "Requires the Enterprise Spec API.")
	t.Parallel()
	c := userClient(t)
	actor := &envPackActor{client: c, key: os.Getenv("FIBE_API_KEY")}
	repository := seedWritableGiteaRepository(t, c, "muti-repository")

	// Exercise old callers directly while keeping Muti out of SDK types.
	status, created := envPackRaw(t, actor, http.MethodPost, "/api/specs", map[string]any{
		"spec": map[string]any{
			"name":              uniqueName("muti-spec"),
			"base_compose_yaml": "services:\n  app:\n    image: alpine:latest\n",
			"services":          []map[string]string{{"name": "app", "type": "static"}},
			"muti_config":       map[string]any{"enabled": true, "repository_id": repository.ID, "agent_id": nil},
		},
	})
	id, ok := created["id"].(float64)
	if status != http.StatusCreated || !ok || id <= 0 {
		t.Fatalf("create returned %d: %#v", status, created)
	}
	specID := int64(id)
	t.Cleanup(func() { c.Specs.Delete(ctx(), specID) })

	detail, err := c.Specs.Get(ctx(), specID)
	requireNoError(t, err)
	if detail.ID == nil || *detail.ID != specID {
		t.Fatalf("read returned an unexpected Spec ID: %v", detail.ID)
	}
	status, raw := envPackRaw(t, actor, http.MethodGet, "/api/specs/"+strconv.FormatInt(specID, 10), nil)
	if status != http.StatusOK || raw["id"] != id {
		t.Fatalf("raw read returned %d: %#v", status, raw)
	}
	if raw["muti_config"] != nil || raw["muti_mode"] == true {
		t.Errorf("retired Muti state must not be persisted: mode=%v config=%v", raw["muti_mode"], raw["muti_config"])
	}
}
