package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

type vpnFlags struct {
	provider, key, secret, file string
	stdin, clear                bool
	options                     []string
}

func (v *vpnFlags) bind(c *cobra.Command, update bool) {
	f := c.Flags()
	f.StringVar(&v.provider, "vpn", "", "Private network provider (tailscale, netbird, zerotier, wireguard)")
	f.StringVar(&v.key, "vpn-credential", "", "Credential field name (defaults to the provider's key)")
	f.StringVar(&v.secret, "vpn-secret", "", "Saved VPN Secret ID or key (Enterprise)")
	f.BoolVar(&v.stdin, "vpn-token-stdin", false, "Read the VPN key or configuration from stdin")
	f.StringVar(&v.file, "vpn-config", "", "Read VPN credentials from a file, such as wg0.conf")
	f.StringArrayVar(&v.options, "vpn-option", nil, "Provider option as name=value, such as network_id=... or management_url=... (repeatable)")
	if update {
		f.BoolVar(&v.clear, "no-vpn", false, "Disconnect the private network on next deployment")
	}
}

// A redirected key file belongs to the credential reader. The normal CLI
// input loader would otherwise parse it as an Agent document.
func (v vpnFlags) readAgentInput(params any) error {
	if v.stdin {
		switch flagFromFile {
		case "-":
			return fmt.Errorf("--from-file - and --vpn-token-stdin both read stdin")
		case "":
			rawPayload = nil
			return nil
		}
	}
	return applyFromFile(params)
}

func (v vpnFlags) apply(c *cobra.Command, target **fibe.AgentVPN) error {
	sources := 0
	for _, enabled := range []bool{v.stdin, v.file != "", v.secret != ""} {
		if enabled {
			sources++
		}
	}
	if v.provider == "" && sources == 0 && v.key == "" && len(v.options) == 0 {
		if v.clear && *target != nil {
			return fmt.Errorf("cannot both configure and clear a VPN")
		}
		return nil
	}
	if v.provider == "" || v.clear || *target != nil || sources > 1 {
		return fmt.Errorf("specify one --vpn provider and at most one credential source, or --no-vpn alone")
	}
	cfg := &fibe.AgentVPN{Provider: v.provider, Options: map[string]string{}}
	for _, entry := range v.options {
		k, value, ok := strings.Cut(entry, "=")
		if !ok || k == "" || value == "" || cfg.Options[k] != "" {
			return fmt.Errorf("use a unique --vpn-option name=value")
		}
		cfg.Options[k] = value
	}
	if v.key == "" {
		v.key = map[string]string{"tailscale": "auth_key", "netbird": "setup_key", "wireguard": "config"}[v.provider]
	}
	if v.key != "" && sources == 0 {
		return fmt.Errorf("supply --vpn-token-stdin, --vpn-config or --vpn-secret")
	}
	if sources > 0 {
		if v.key == "" {
			return fmt.Errorf("specify --vpn-credential for this VPN provider")
		}
		cred := fibe.VPNCredential{SecretID: v.secret}
		if v.secret == "" {
			r := c.InOrStdin()
			if v.file != "" {
				file, err := os.Open(v.file)
				if err != nil {
					return err
				}
				defer file.Close()
				r = file
			}
			data, err := io.ReadAll(io.LimitReader(r, 32769))
			if err != nil {
				return err
			}
			cred.Value = strings.TrimSpace(string(data))
			if cred.Value == "" || len(data) > 32768 {
				return fmt.Errorf("VPN credential must contain 1 to 32768 bytes")
			}
		}
		cfg.Credentials = map[string]fibe.VPNCredential{v.key: cred}
	}
	*target = cfg
	return nil
}
