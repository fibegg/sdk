package mcpserver

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/testedition"
)

func testCLIBinary(t *testing.T) string {
	t.Helper()
	if bin := os.Getenv("FIBE_E2E_CLI_BIN"); bin != "" {
		if !filepath.IsAbs(bin) {
			t.Fatal("FIBE_E2E_CLI_BIN must be an absolute path")
		}
		return bin
	}

	moduleRoot := findModuleRoot(t)
	bin := filepath.Join(t.TempDir(), "fibe")
	build := exec.Command("go", "build", "-o", bin, "./cmd/fibe")
	build.Dir = moduleRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build fibe: %v\n%s", err, out)
	}
	return bin
}

func requireRealServer(t *testing.T) (string, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	apiKey := os.Getenv("FIBE_API_KEY")
	domain := os.Getenv("FIBE_DOMAIN")
	if apiKey == "" || domain == "" {
		t.Skip("FIBE_API_KEY and FIBE_DOMAIN must be set for this test")
	}
	testedition.VerifyServer(t, fibe.NewClient(fibe.WithDomain(domain)).BaseURL())
	return apiKey, domain
}

func mockServerConfig() Config {
	return Config{
		APIKey:  "pk_test_mock",
		Domain:  "http://127.0.0.1:65535", // A blackhole port that will refuse connection if hit
		ToolSet: "core",
	}
}
