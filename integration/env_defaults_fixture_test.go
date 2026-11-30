package integration

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// Own a real repository for the lifetime of these subtests. Borrowing another
// parallel test's Repository races its cleanup, and synthetic branch indexes can be
// overwritten by the application's normal background reindexing.
// Requires a real Gitea provider fixture.
func ownedEnvDefaultsFixture(t *testing.T, c *fibe.Client) (fibe.Repository, string) {
	t.Helper()
	token, err := os.ReadFile(os.Getenv("GITEA_ADMIN_TOKEN_FILE"))
	requireNoError(t, err, "read local Gitea fixture token")
	host := strings.TrimRight(os.Getenv("GITEA_HOST"), "/")
	httpClient := &http.Client{Timeout: 30 * time.Second}
	request := func(method, path string, body any) []byte {
		t.Helper()
		var reader io.Reader
		if body != nil {
			encoded, err := json.Marshal(body)
			requireNoError(t, err)
			reader = bytes.NewReader(encoded)
		}
		req, err := http.NewRequestWithContext(ctx(), method, host+path, reader)
		requireNoError(t, err)
		req.Header.Set("Authorization", "token "+strings.TrimSpace(string(token)))
		req.Header.Set("Content-Type", "application/json")
		res, err := httpClient.Do(req)
		requireNoError(t, err, "local Gitea fixture request")
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		requireNoError(t, err)
		if method == http.MethodDelete && res.StatusCode == http.StatusNotFound {
			return nil
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			t.Fatalf("local Gitea fixture %s %s returned HTTP %d", method, path, res.StatusCode)
		}
		return data
	}
	var repo struct {
		FullName      string `json:"full_name"`
		CloneURL      string `json:"clone_url"`
		DefaultBranch string `json:"default_branch"`
	}
	data := request(http.MethodPost, "/api/v1/user/repos", map[string]any{
		"name": uniqueName("sdk-env-defaults"), "private": false, "auto_init": true,
	})
	requireNoError(t, json.Unmarshal(data, &repo))
	if repo.FullName == "" || repo.CloneURL == "" || repo.DefaultBranch == "" {
		t.Fatal("local Gitea fixture response is incomplete")
	}
	t.Cleanup(func() { request(http.MethodDelete, "/api/v1/repos/"+repo.FullName, nil) })
	request(http.MethodPost, "/api/v1/repos/"+repo.FullName+"/contents/"+seededRepositoryEnvFile, map[string]any{
		"branch":  repo.DefaultBranch,
		"content": base64.StdEncoding.EncodeToString([]byte("FIBE_E2E=1\nRAILS_ENV=e2e\n")),
		"message": "Create environment defaults fixture",
	})
	repository, err := c.Repositories.Create(ctx(), &fibe.RepositoryCreateParams{Name: ptr(uniqueName(seededRepositoryNamePrefix)), RepositoryURL: repo.CloneURL})
	requireNoError(t, err, "attach owned environment defaults fixture")
	t.Cleanup(func() {
		requireNoError(t, c.Repositories.Delete(ctx(), repository.ID), "delete owned environment defaults fixture")
	})
	waitCtx, cancel := ctxTimeout(time.Minute)
	defer cancel()
	deadline, _ := waitCtx.Deadline()
	for time.Now().Before(deadline) {
		defaults, err := c.Repositories.EnvDefaults(waitCtx, repository.ID, repo.DefaultBranch, seededRepositoryEnvFile)
		requireNoError(t, err, "read owned environment defaults fixture")
		if defaults.Defaults["FIBE_E2E"] == "1" {
			return *repository, repo.DefaultBranch
		}
		time.Sleep(minWaitDuration(250*time.Millisecond, time.Until(deadline)))
	}
	t.Fatal("owned environment defaults fixture did not become ready")
	return fibe.Repository{}, ""
}
