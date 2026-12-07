package main

import (
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func muttersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "mutters",
		Aliases: []string{"mut"},
		Short:   "Manage Agent mutters",
		Long: `Manage mutters: structured progress and observation entries for Agents (Enterprise).

Mutters capture short entries from Agent runs, such as proof of verified work,
problems, or blockers, optionally associated with a Playground.

SUBCOMMANDS:
  get <agent-id-or-name>     Get Agent mutters
  create <agent-id-or-name>  Create a mutter item`,
	}
	cmd.AddCommand(mutterGetCmd(), mutterCreateCmd())
	return cmd
}

func mutterGetCmd() *cobra.Command {
	var playground, query, status, severity string
	cmd := &cobra.Command{
		Use: "get <agent-id-or-name>", Short: "Get Agent mutters", Args: cobra.ExactArgs(1),
		Long: `Get mutters for an Agent with optional filters (Enterprise).

FILTERS:
  -q, --query           Search across mutter values (substring match)
  --playground          Filter by Playground ID or name
  --status              Filter by status
  --severity            Filter by severity

EXAMPLES:
  fibe mutters get my-agent
  fibe mutters get my-agent --playground 42
  fibe mutters get my-agent --status error --severity high -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.MutterListParams{}
			if playground != "" {
				params.PlaygroundID = playground
			}
			if query != "" {
				params.Query = query
			}
			if status != "" {
				params.Status = status
			}
			if severity != "" {
				params.Severity = severity
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			mutter, err := c.Mutters.GetByAgentIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			outputJSON(mutter)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across mutter values")
	cmd.Flags().StringVar(&playground, "playground", "", "Filter by Playground ID or name")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status")
	cmd.Flags().StringVar(&severity, "severity", "", "Filter by severity")
	return cmd
}

func mutterCreateCmd() *cobra.Command {
	var typ, body string
	var playground string
	cmd := &cobra.Command{
		Use: "create <agent-id-or-name>", Short: "Create a mutter item", Args: cobra.ExactArgs(1),
		Long: `Append a new mutter item for an Agent (Enterprise).

REQUIRED FLAGS:
  --type        Item type (up to 64 characters; common values: proof, problem, blocker)
  --body        Item body content

OPTIONAL FLAGS:
  --playground  Associate with a Playground ID or name

EXAMPLES:
  fibe mutters create my-agent --type proof --body "Service restarted and health check passed"
  fibe mutters create my-agent --type blocker --body "Missing credentials" --playground 42`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()

			if typ == "" {
				return fmt.Errorf("required field 'type' not set")
			}
			if body == "" {
				return fmt.Errorf("required field 'body' not set")
			}

			params := &fibe.MutterItemParams{Type: typ, Body: body}
			if cmd.Flags().Changed("playground") {
				params.PlaygroundIdentifier = playground
			}
			mutter, err := c.Mutters.CreateItemByAgentIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			outputJSON(mutter)
			return nil
		},
	}
	cmd.Flags().StringVar(&typ, "type", "", "Item type, e.g. proof, problem, blocker (required)")
	cmd.Flags().StringVar(&body, "body", "", "Item body (required)")
	cmd.Flags().StringVar(&playground, "playground", "", "Associate with a Playground ID or name")
	return cmd
}
