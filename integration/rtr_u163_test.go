package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func rtru163SpecWriteClient(t *testing.T, owner *fibe.Client) *fibe.Client {
	t.Helper()
	createContext, cancel := ctxTimeout(10 * time.Second)
	defer cancel()
	key, err := owner.APIKeys.Create(createContext, &fibe.APIKeyCreateParams{
		Label:  uniqueName("rtru163-compose-key"),
		Scopes: []string{"specs:write"},
	})
	requireNoError(t, err, "issue Spec write key")
	if key == nil || key.ID == nil || *key.ID <= 0 {
		t.Fatal("issue Spec write key returned no usable ID")
	}
	id := *key.ID
	t.Cleanup(func() {
		cleanupContext, cancel := ctxTimeout(5 * time.Second)
		defer cancel()
		if err := owner.APIKeys.Delete(cleanupContext, id); err != nil {
			requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
		}
	})
	if key.Token == nil || *key.Token == "" {
		t.Fatal("issue Spec write key returned no token")
	}
	return owner.WithKey(*key.Token)
}

// from fibe-community/crates/fibe-compose-core/src/parser.rs:337 parses_minimal_valid_compose
func TestRtru163_ParsesMinimalValidCompose(t *testing.T) {
	requireEdition(t)
	client := rtru163SpecWriteClient(t, userClient(t))
	ctx, cancel := ctxTimeout(20 * time.Second)
	defer cancel()

	result, err := client.Specs.ValidateCompose(ctx, "services:\n  web:\n    image: nginx\n")
	requireNoError(t, err, "validate minimal Compose")
	if !result.Valid {
		t.Fatalf("expected valid Compose, got errors %v", result.Errors)
	}
	if len(result.Services) != 1 {
		t.Fatalf("expected one service, got %d", len(result.Services))
	}
	service, ok := result.Services[0].(map[string]any)
	if !ok {
		t.Fatalf("expected a service object, got %T", result.Services[0])
	}
	if service["name"] != "web" || service["image"] != "nginx" {
		t.Fatalf("expected service web with image nginx, got name %v and image %v", service["name"], service["image"])
	}
}

// from fibe-community/crates/fibe-compose-core/src/parser.rs:369 passes_image_and_build_to_compose
func TestRtru163_PassesImageAndBuildToCompose(t *testing.T) {
	requireEdition(t)
	client := rtru163SpecWriteClient(t, userClient(t))
	ctx, cancel := ctxTimeout(20 * time.Second)
	defer cancel()

	result, err := client.Specs.ValidateCompose(ctx, "services:\n  svc:\n    image: x\n    build: .\n    labels: {fibe.gg/repo_url: 'https://github.com/example/app'}\n")
	requireNoError(t, err, "validate Compose with image and build")
	if !result.Valid {
		t.Fatalf("expected valid image and build, got errors %v", result.Errors)
	}
}
