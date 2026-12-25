package main

import (
	"strings"
	"testing"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func TestAgentVPNFlags(t *testing.T) {
	for _, test := range []struct {
		args  string
		valid bool
		key   string
	}{
		{"--vpn tailscale --vpn-token-stdin", true, "auth_key"},
		{"--vpn netbird --vpn-secret 7 --vpn-option management_url=https://example.invalid", true, "setup_key"},
		{"--vpn wireguard --vpn-token-stdin", true, "config"},
		{"--vpn zerotier --vpn-option network_id=1234567890abcdef", true, ""},
		{"--vpn tailscale --vpn-token-stdin --vpn-secret a", false, ""},
		{"--vpn tailscale --no-vpn", false, ""},
		{"--no-vpn", true, ""},
	} {
		cmd := &cobra.Command{}
		var v vpnFlags
		v.bind(cmd, true)
		cmd.SetIn(strings.NewReader("fake-vpn-value\n"))
		if err := cmd.ParseFlags(strings.Fields(test.args)); err != nil {
			t.Fatal(err)
		}
		var cfg *fibe.AgentVPN
		if err := v.apply(cmd, &cfg); (err == nil) != test.valid {
			t.Fatalf("%s: %v", test.args, err)
		}
		if test.key != "" {
			key := cfg.Credentials[test.key]
			if key.Value != "fake-vpn-value" && key.SecretID != "7" {
				t.Fatal(test.args)
			}
		}
		if test.args == "--no-vpn" && (!v.clear || cfg != nil) {
			t.Fatal("expected disconnect")
		}
	}
}

func TestAgentVPNStdinHasASingleReader(t *testing.T) {
	previous := flagFromFile
	t.Cleanup(func() { flagFromFile = previous })
	flagFromFile = "-"
	vpn := vpnFlags{stdin: true}
	if vpn.readAgentInput(&fibe.AgentCreateParams{}) == nil {
		t.Fatal("expected conflicting stdin options to be rejected")
	}
}
