package mcpserver

import (
	"fmt"
	"os"
	"testing"

	"github.com/fibegg/sdk/internal/testedition"
)

func TestMain(m *testing.M) {
	if _, err := testedition.Mode(os.Getenv(testedition.Environment)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(m.Run())
}

func requireEnterprise(t *testing.T, reason string) {
	t.Helper()
	testedition.RequireEnterprise(t, reason)
}
