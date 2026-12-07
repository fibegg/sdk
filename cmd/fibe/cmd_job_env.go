package main

import (
	"fmt"
	"strings"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func jobEnvCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "job-env",
		Aliases: []string{"je"},
		Short:   "Manage job-mode environment variables and secrets",
		Long: `Manage global and Repository-scoped ENV entries injected into job-mode Tasks (Enterprise).

Keys must start with an ASCII letter or underscore, contain only ASCII letters,
digits, and underscores (up to 255 characters), and cannot start with the
reserved FIBE_ prefix.

SUBCOMMANDS:
  list           List job ENV entries
  get <id>       Show a job ENV entry
  set KEY=VALUE  Create a job ENV entry
  update <id>    Update a job ENV entry
  delete <id>    Delete a job ENV entry`,
	}
	cmd.AddCommand(jobEnvListCmd(), jobEnvGetCmd(), jobEnvSetCmd(), jobEnvUpdateCmd(), jobEnvDeleteCmd())
	return cmd
}

func jobEnvListCmd() *cobra.Command {
	var repositoryID string
	var query string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List job ENV entries",
		Long: `List global and Repository-scoped job ENV entries (Enterprise).

EXAMPLES:
  fibe job-env list
  fibe job-env list --repository my-repo -q DEPLOY`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.JobEnvListParams{}
			if repositoryID != "" {
				params.RepositoryIdentifier = repositoryID
			}
			if query != "" {
				params.Q = query
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			result, err := c.JobEnv.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
				return nil
			}
			headers := []string{"ID", "SCOPE", "KEY", "KIND", "ENABLED"}
			rows := make([][]string, len(result.Data))
			for i, entry := range result.Data {
				scope := "global"
				if entry.RepositoryID != nil {
					scope = fmt.Sprintf("repository:%d", *entry.RepositoryID)
				}
				kind := "variable"
				if entry.Secret {
					kind = "secret"
				}
				rows[i] = []string{fmtInt64Ptr(entry.ID), scope, entry.Key, kind, fmt.Sprintf("%t", entry.Enabled)}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVar(&repositoryID, "repository", "", "Filter by Repository ID or name")
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search key/description")
	return cmd
}

func jobEnvGetCmd() *cobra.Command {
	var reveal bool
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Show a job ENV entry",
		Long: `Retrieve a job ENV entry. Secret values are omitted unless --reveal is set.

EXAMPLES:
  fibe job-env get 12
  fibe job-env get 12 --reveal`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := positiveInputID(args[0], "id")
			if err != nil {
				return err
			}
			entry, err := newClient().JobEnv.Get(ctx(), id, reveal)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(entry)
				return nil
			}
			scope := "global"
			if entry.RepositoryID != nil {
				scope = fmt.Sprintf("repository:%d", *entry.RepositoryID)
			}
			kind := "variable"
			if entry.Secret {
				kind = "secret"
			}
			fmt.Printf("ID:      %s\nScope:   %s\nKey:     %s\nKind:    %s\nEnabled: %t\nDesc:    %s\n",
				fmtInt64Ptr(entry.ID), scope, entry.Key, kind, entry.Enabled, fmtStr(entry.Description))
			if !entry.Secret || reveal {
				fmt.Printf("Value:   %s\n", fmtStr(entry.Value))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&reveal, "reveal", false, "Include the plaintext value for secret entries")
	return cmd
}

func jobEnvSetCmd() *cobra.Command {
	var repositoryID string
	var secret bool
	var desc string
	cmd := &cobra.Command{
		Use:   "set KEY=VALUE",
		Short: "Create a job ENV entry",
		Long: `Create a global or Repository-scoped job ENV entry (Enterprise).

EXAMPLES:
  fibe job-env set NODE_ENV=production
  fibe job-env set API_TOKEN=secret-value --secret --repository my-repo`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value, ok := strings.Cut(args[0], "=")
			if !ok || key == "" {
				return fmt.Errorf("expected KEY=VALUE")
			}
			c := newClient()
			params := &fibe.JobEnvSetParams{Key: key, Value: value, Secret: secret}
			if repositoryID != "" {
				params.RepositoryIdentifier = repositoryID
			}
			if desc != "" {
				params.Description = &desc
			}
			entry, err := c.JobEnv.Set(ctx(), params)
			if err != nil {
				return err
			}
			outputJSON(entry)
			return nil
		},
	}
	cmd.Flags().StringVar(&repositoryID, "repository", "", "Scope to a Repository ID or name instead of global")
	cmd.Flags().BoolVar(&secret, "secret", false, "Store as secret and mask in list responses")
	cmd.Flags().StringVar(&desc, "description", "", "Optional description")
	return cmd
}

func jobEnvUpdateCmd() *cobra.Command {
	var value string
	var secret, enabled bool
	var desc string
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a job ENV entry",
		Long: `Update a job ENV entry (Enterprise). Only flags passed explicitly are modified.

EXAMPLES:
  fibe job-env update 12 --enabled=false
  fibe job-env update 12 --value new-value --description "Updated"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := positiveInputID(args[0], "id")
			if err != nil {
				return err
			}
			params := &fibe.JobEnvUpdateParams{}
			if cmd.Flags().Changed("value") {
				params.Value = &value
			}
			if cmd.Flags().Changed("secret") {
				params.Secret = &secret
			}
			if cmd.Flags().Changed("enabled") {
				params.Enabled = &enabled
			}
			if cmd.Flags().Changed("description") {
				params.Description = &desc
			}
			entry, err := newClient().JobEnv.Update(ctx(), id, params)
			if err != nil {
				return err
			}
			outputJSON(entry)
			return nil
		},
	}
	cmd.Flags().StringVar(&value, "value", "", "New value")
	cmd.Flags().BoolVar(&secret, "secret", false, "Mark or unmark entry as secret (only sent when explicitly set)")
	cmd.Flags().BoolVar(&enabled, "enabled", true, "Enable or disable entry (only sent when explicitly set)")
	cmd.Flags().StringVar(&desc, "description", "", "New description")
	return cmd
}

func jobEnvDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a job ENV entry",
		Long: `Delete a job ENV entry.

EXAMPLES:
  fibe job-env delete 12`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := positiveInputID(args[0], "id")
			if err != nil {
				return err
			}
			if err := newClient().JobEnv.Delete(ctx(), id); err != nil {
				return err
			}
			fmt.Printf("Job ENV entry %d deleted\n", id)
			return nil
		},
	}
}
