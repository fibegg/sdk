package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show account status dashboard",
		Long: `Show a summary of workspace resources in a single request.

Personal accounts return counts for Playgrounds (total, active, stopped),
Agents (total, authenticated), Repositories, Specs, Hosts, API keys, and
(on Enterprise) Secrets, along with rate limits and Enterprise quotas in
JSON/YAML output. Team workspaces return Playgrounds and Hosts counts.

EXAMPLES:
  fibe status
  fibe status -o yaml --only playgrounds,agents`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			status, err := c.Status.Get(ctx())
			if err != nil {
				return err
			}

			switch effectiveOutput() {
			case "table":
				fmt.Println("=== Account Status ===")
				fmt.Printf("Playgrounds:  %d total, %d active, %d stopped\n",
					status.Playgrounds.Total, status.Playgrounds.Active, status.Playgrounds.Stopped)
				fmt.Printf("Agents:       %d total, %d authenticated\n",
					status.Agents.Total, status.Agents.Authenticated)
				fmt.Printf("Repositories:        %d\n", status.Repositories)
				fmt.Printf("Specs:    %d\n", status.Specs)
				fmt.Printf("Hosts:     %d\n", status.Hosts)
				fmt.Printf("Secrets:      %d\n", status.Secrets)
				fmt.Printf("API Keys:     %d\n", status.APIKeys)
			default:
				output(status)
			}
			return nil
		},
	}
}
