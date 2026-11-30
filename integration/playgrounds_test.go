package integration

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"

	"github.com/fibegg/sdk/fibe"
)

var (
	testHostOnce sync.Once
	testHost     int64
	testHostErr  error
)

func testHostID(t *testing.T) int64 {
	t.Helper()
	testHostOnce.Do(func() {
		c := userClient(t)

		if v := os.Getenv("FIBE_TEST_HOST_ID"); v != "" {
			id, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				testHostErr = fmt.Errorf("invalid FIBE_TEST_HOST_ID: %w", err)
				return
			}
			if _, err := c.Hosts.Get(ctx(), id); err == nil {
				testHost = id
				return
			}
		}

		result, err := c.Hosts.List(ctx(), &fibe.HostListParams{
			Status:  "active",
			Sort:    "created_at_asc",
			PerPage: 100,
		})
		if err != nil {
			testHostErr = fmt.Errorf("discover host: %w", err)
			return
		}
		if len(result.Data) == 0 {
			return
		}
		testHost = result.Data[0].ID
	})

	if testHostErr != nil {
		t.Fatalf("%v", testHostErr)
	}
	return testHost
}

func setupPlaygroundDeps(t *testing.T, c *fibe.Client) (specID, hostID int64) {
	t.Helper()
	return seedPlaygroundSpec(t, c), testHostID(t)
}

func seedPlaygroundSpec(t *testing.T, c *fibe.Client) int64 {
	t.Helper()
	spec, err := c.Specs.Create(ctx(), &fibe.SpecCreateParams{
		Name:            uniqueName("pg-spec"),
		BaseComposeYAML: minimalComposeYAML(),
		Services:        []fibe.SpecServiceDef{{Name: "web", Type: fibe.ServiceTypeStatic}},
	})
	requireNoError(t, err, "create spec for playground")
	if spec.ID == nil || *spec.ID == 0 {
		t.Fatal("expected spec ID")
	}
	t.Cleanup(func() { c.Specs.Delete(ctx(), *spec.ID) })
	return *spec.ID
}

// TestPlaygrounds_CRUD requires a Host for its Playground creation and detail cases.
func TestPlaygrounds_CRUD(t *testing.T) {
	t.Parallel()
	c := userClient(t)
	specID, hostID := setupPlaygroundDeps(t, c)

	var pgID int64

	t.Run("create playground", func(t *testing.T) {
		// Parallel disabled: dependent sequence
		if hostID == 0 {
			t.Skip("set FIBE_TEST_HOST_ID to test playground creation")
		}
		pg, err := c.Playgrounds.Create(ctx(), &fibe.PlaygroundCreateParams{
			Name:   uniqueName("test-pg"),
			SpecID: specID,
			HostID: &hostID,
		})
		requireNoError(t, err)

		pgID = pg.ID
		if pg.Status == "" {
			t.Error("expected status")
		}
	})
	t.Cleanup(func() {
		if pgID > 0 {
			c.Playgrounds.Delete(ctx(), pgID)
		}
	})

	t.Run("list playgrounds", func(t *testing.T) {
		t.Parallel()
		result, err := c.Playgrounds.List(ctx(), nil)
		requireNoError(t, err)
		if result.Meta.Page == 0 {
			t.Error("expected meta.page > 0")
		}
	})

	t.Run("get playground detail", func(t *testing.T) {
		t.Parallel()
		if pgID == 0 {
			t.Skip("no playground created")
		}
		pg, err := c.Playgrounds.Get(ctx(), pgID)
		requireNoError(t, err)

		if pg.ID != pgID {
			t.Errorf("expected ID %d, got %d", pgID, pg.ID)
		}
	})

	t.Run("get status", func(t *testing.T) {
		t.Parallel()
		if pgID == 0 {
			t.Skip("no playground created")
		}
		status, err := c.Playgrounds.Status(ctx(), pgID)
		requireNoError(t, err)

		if status.Status == "" {
			t.Error("expected status string")
		}
	})

	t.Run("update playground", func(t *testing.T) {
		t.Parallel()
		if pgID == 0 {
			t.Skip("no playground created")
		}
		newName := uniqueName("updated-pg")
		pg, err := c.Playgrounds.Update(ctx(), pgID, &fibe.PlaygroundUpdateParams{
			Name: &newName,
		})
		requireNoError(t, err)

		if pg.Name != newName {
			t.Errorf("expected name %q, got %q", newName, pg.Name)
		}
	})

	t.Run("get nonexistent playground", func(t *testing.T) {
		t.Parallel()
		_, err := c.Playgrounds.Get(ctx(), 999999999)
		requireAPIError(t, err, fibe.ErrCodeNotFound, 404)
	})
}

func TestPlaygrounds_ScopeEnforcement(t *testing.T) {
	t.Parallel()
	c := userClient(t)
	readOnly := createScopedKey(t, c, uniqueName("pg-read"), []string{"playgrounds:read"})

	t.Run("no scope returns 403", func(t *testing.T) {
		t.Parallel()
		noScope := createScopedKey(t, c, uniqueName("no-pg"), []string{"agents:read"})
		_, err := noScope.Playgrounds.List(ctx(), nil)
		requireAPIError(t, err, fibe.ErrCodeForbidden, 403)
	})

	t.Run("read key can list", func(t *testing.T) {
		t.Parallel()
		_, err := readOnly.Playgrounds.List(ctx(), nil)
		requireNoError(t, err)
	})

	t.Run("read key cannot create", func(t *testing.T) {
		t.Parallel()
		_, err := readOnly.Playgrounds.Create(ctx(), &fibe.PlaygroundCreateParams{
			Name:   uniqueName("pg-denied"),
			SpecID: 999,
		})
		requireAPIError(t, err, fibe.ErrCodeForbidden, 403)
	})
}
