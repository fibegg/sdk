// Package testedition provides edition checks for live SDK tests.
package testedition

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

const Environment = "FIBE_TEST_EDITION"

const (
	Full       = "full"
	Community  = "community"
	Enterprise = "enterprise"
)

func Mode(value string) (string, error) {
	if value == "" {
		return Full, nil
	}
	if value != Full && value != Community && value != Enterprise {
		return "", fmt.Errorf("unknown %s %q: use full, enterprise or community", Environment, value)
	}
	return value, nil
}

// Current returns the configured target edition. Community runs verify the
// installation against its public route manifest before using live fixtures.
func Current() string {
	edition, err := Mode(os.Getenv(Environment))
	if err != nil {
		panic(err)
	}
	return edition
}

func RequireEnterprise(t *testing.T, reason string) {
	t.Helper()
	if Current() == Community {
		t.Skipf("edition=community: Enterprise prerequisite (%s)", reason)
	}
}

var verifyOnce sync.Once
var verifyError error

// VerifyServer prevents a Community qualification against an Enterprise executable.
// It uses the public edition manifest and never sends credentials.
func VerifyServer(t *testing.T, domain string) {
	t.Helper()
	if Current() != Community {
		return
	}
	verifyOnce.Do(func() { verifyError = CheckServer(domain) })
	if verifyError != nil {
		t.Fatal(verifyError)
	}
}
func CheckServer(domain string) error {
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(strings.TrimRight(domain, "/") + "/route-manifest.json")
	if err != nil {
		return fmt.Errorf("verify Community server: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("route manifest for Community returned HTTP %d", resp.StatusCode)
	}
	var manifest struct {
		Edition string `json:"edition"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&manifest); err != nil {
		return fmt.Errorf("read Community route manifest: %w", err)
	}
	if manifest.Edition != Community {
		return fmt.Errorf("tests targeting Community require edition=community, server reports %q", manifest.Edition)
	}
	return nil
}
