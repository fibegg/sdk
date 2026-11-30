package integration

import (
	"testing"

	"github.com/fibegg/sdk/fibe"
)

// TestGitHubRepos_CreateFailure can contact the GitHub provider when linked.
// The fixed name bounds repository creation across repeated runs.
func TestGitHubRepos_CreateFailure(t *testing.T) {
	t.Parallel()
	skipThirdpartyIfDisabled(t)
	c := userClient(t)

	repo, err := c.GitHubRepos.Create(ctx(), &fibe.GitHubRepoCreateParams{
		Name: "fibegg-invalid",
	})
	if err == nil {
		t.Logf("GitHub repo creation succeeded (name=%q): API has active GitHub integration", repo.Name)
		return
	}

	apiErr, ok := err.(*fibe.APIError)
	if !ok {
		t.Fatalf("expected API error, got: %v", err)
	}
	validCodes := []int{400, 401, 403, 404, 422}
	found := false
	for _, code := range validCodes {
		if apiErr.StatusCode == code {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected one of %v, got %d: %v", validCodes, apiErr.StatusCode, apiErr)
	}
}

// TestGiteaRepos_CreateFailure can contact the managed Gitea provider when configured.
// The fixed name bounds repository creation across repeated runs.
func TestGiteaRepos_CreateFailure(t *testing.T) {
	requireEnterprise(t, "Managed Gitea repository, mirror or Gitea credential prerequisite.")
	t.Parallel()
	c := userClient(t)

	_, err := c.GiteaRepos.Create(ctx(), &fibe.GiteaRepoCreateParams{
		Name: "fibegg-invalid",
	})
	if err == nil {
		t.Logf("Gitea repo creation succeeded: API has active Gitea integration")
		return
	}

	apiErr, ok := err.(*fibe.APIError)
	if !ok {
		t.Fatalf("expected API error, got: %v", err)
	}
	validCodes := []int{400, 401, 403, 422, 503}
	found := false
	for _, code := range validCodes {
		if apiErr.StatusCode == code {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected one of %v, got %d: %v", validCodes, apiErr.StatusCode, apiErr)
	}
}
