package integration

import (
	"testing"

	"github.com/fibegg/sdk/internal/testedition"
)

func requireEnterprise(t *testing.T, reason string) {
	t.Helper()
	testedition.RequireEnterprise(t, reason)
}

func communityEdition() bool { return testedition.Current() == testedition.Community }
