package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func TestEnvPacks_AndJobEnvDecodeTimestamps(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Env Packs and Job ENV.")
	scoped := createScopedKey(t, userClient(t), uniqueName("env-timestamps-key"),
		[]string{"env_packs:manage", "job_env:manage"})
	testContext, cancel := ctxTimeout(30 * time.Second)
	defer cancel()

	pack, err := scoped.EnvPacks.Create(testContext, &fibe.EnvPackCreateParams{
		Name: uniqueName("env-timestamps"),
		Env:  map[string]string{"A": "1"},
	})
	requireNoError(t, err, "create Env Pack")
	if pack.ID <= 0 {
		t.Fatal("create Env Pack returned no usable ID")
	}
	t.Cleanup(func() {
		cleanupContext, cancel := ctxTimeout(5 * time.Second)
		defer cancel()
		requireNoError(t, scoped.EnvPacks.Delete(cleanupContext, pack.ID), "delete Env Pack")
	})
	requireEnvTimestamps(t, "create Env Pack", pack.CreatedAt, pack.UpdatedAt)

	shown, err := scoped.EnvPacks.Get(testContext, pack.ID)
	requireNoError(t, err, "get Env Pack")
	if shown.ID != pack.ID {
		t.Fatalf("get Env Pack returned ID %d, want %d", shown.ID, pack.ID)
	}
	requireEnvTimestamps(t, "get Env Pack", shown.CreatedAt, shown.UpdatedAt)

	const pageSize = 100
	found := false
packPages:
	for page := 1; ; page++ {
		packs, err := scoped.EnvPacks.List(testContext, &fibe.EnvPackListParams{Page: page, PerPage: pageSize})
		requireNoError(t, err, "list Env Packs")
		for _, listed := range packs.Data {
			if listed.ID == pack.ID {
				requireEnvTimestamps(t, "list Env Packs", listed.CreatedAt, listed.UpdatedAt)
				found = true
				break packPages
			}
		}
		if len(packs.Data) == 0 || int64(page)*int64(packs.Meta.PerPage) >= packs.Meta.Total {
			break
		}
	}
	if !found {
		t.Fatalf("Env Pack ID %d was absent from list", pack.ID)
	}

	key := strings.ReplaceAll(uniqueName("SDK_COMPAT"), "-", "_")
	entry, err := scoped.JobEnv.Set(testContext, &fibe.JobEnvSetParams{Key: key, Value: "1"})
	requireNoError(t, err, "set Job ENV")
	if entry.ID == nil || *entry.ID <= 0 {
		t.Fatal("set Job ENV returned no usable ID")
	}
	id := *entry.ID
	t.Cleanup(func() {
		cleanupContext, cancel := ctxTimeout(5 * time.Second)
		defer cancel()
		requireNoError(t, scoped.JobEnv.Delete(cleanupContext, id), "delete Job ENV")
	})
	requireEnvTimestamps(t, "set Job ENV", entry.CreatedAt, entry.UpdatedAt)

	entries, err := scoped.JobEnv.List(testContext, &fibe.JobEnvListParams{Q: key, PerPage: pageSize})
	requireNoError(t, err, "list Job ENV")
	for _, listed := range entries.Data {
		if listed.ID != nil && *listed.ID == id {
			requireEnvTimestamps(t, "list Job ENV", listed.CreatedAt, listed.UpdatedAt)
			return
		}
	}
	t.Fatalf("Job ENV ID %d was absent from list", id)
}

func requireEnvTimestamps(t *testing.T, operation string, createdAt, updatedAt *time.Time) {
	t.Helper()
	if createdAt == nil {
		t.Errorf("%s: missing created_at", operation)
	}
	if updatedAt == nil {
		t.Errorf("%s: missing updated_at", operation)
	}
}
