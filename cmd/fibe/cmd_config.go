package main

import (
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func configCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show CLI configuration",
		Long: `Show the resolved Fibe CLI local configuration (read-only).

Auth profiles are stored in $XDG_CONFIG_HOME/fibe/config.json (default:
~/.config/fibe/config.json) and credentials are stored separately in
$XDG_CONFIG_HOME/fibe/credentials.json (default: ~/.config/fibe/credentials.json).

FIBE_DOMAIN supplies the domain when the selected profile lacks one.
FIBE_API_KEY is a fallback when no profile is configured (no --profile flag,
active profile, or saved config or credentials entry for the selected profile).`,
		Run: func(cmd *cobra.Command, args []string) {
			resolved := resolveCLIAuth()

			if effectiveOutput() != "table" {
				outputJSON(map[string]any{
					"profile":            resolved.Profile,
					"domain":             effectiveBaseURL(resolved.Domain),
					"auth_source":        resolved.AuthSource,
					"domain_source":      resolved.DomainSource,
					"config_path":        defaultCLIConfigPath(),
					"credentials_path":   fibeCredentialPath(),
					"output":             effectiveOutput(),
					"ignored_env":        resolved.IgnoredEnv,
					"profile_configured": resolved.ProfileConfigured,
				})
				return
			}

			fmt.Println("=== Active Configuration ===")
			fmt.Printf("Profile:          %s\n", resolved.Profile)
			fmt.Printf("Domain:           %s (%s)\n", effectiveBaseURL(resolved.Domain), resolved.DomainSource)
			fmt.Printf("Auth source:      %s\n", resolved.AuthSource)
			fmt.Printf("Config path:      %s\n", defaultCLIConfigPath())
			fmt.Printf("Credentials path: %s\n", fibeCredentialPath())
			fmt.Printf("Output:           %s\n", effectiveOutput())
			if len(resolved.IgnoredEnv) > 0 {
				fmt.Printf("Ignored env:      %v\n", resolved.IgnoredEnv)
			}
		},
	}
	return cmd
}

func fibeCredentialPath() string {
	return fibe.DefaultCredentialPath()
}
