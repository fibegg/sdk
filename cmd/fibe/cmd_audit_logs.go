package main

import (
	"errors"
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func auditLogsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "audit-logs",
		Aliases: []string{"al"},
		Short:   "View Audit Logs",
		Long: `View Fibe Audit Logs (Enterprise): records of API, UI, admin, and native actions.

SUBCOMMANDS:
  list    List Audit Logs with optional filters

EXAMPLES:
  fibe audit-logs list
  fibe audit-logs list --channel api --resource-type Playground`,
	}
	cmd.AddCommand(alListCmd())
	return cmd
}

func alListCmd() *cobra.Command {
	var query, resType, channel, prefix, sort, createdAfter, createdBefore string
	cmd := &cobra.Command{
		Use: "list", Short: "List Audit Logs",
		Long: `List Audit Logs for the authenticated account (Enterprise).

Team API keys require --resource-type. For deployment history use --resource-type Playground.

FILTERS:
  -q, --query           Search across action (substring match)
  --resource-type       Filter by resource type (e.g. Playground, Agent, Repository)
  --channel             Filter by channel. Values: api, ui, admin, native
  --action-prefix       Filter by action prefix (starts-with match)

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601)
  --created-before      Show items created on or before this date (ISO 8601)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at
                        Direction: asc, desc
                        Default: created_at_desc

OUTPUT:
  Columns: ID, ACTION, RESOURCE, CHANNEL, CREATED
  Use --output json for full details.

EXAMPLES:
  fibe audit-logs list
  fibe audit-logs list --channel api --resource-type Playground
  fibe audit-logs list -q "create" --created-after 2026-01-01
  fibe audit-logs list --resource-type Playground --action-prefix playground. -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.AuditLogListParams{}
			if query != "" {
				params.Q = query
			}
			if resType != "" {
				params.ResourceType = resType
			}
			if channel != "" {
				params.Channel = channel
			}
			if prefix != "" {
				params.ActionPrefix = prefix
			}
			if createdAfter != "" {
				params.CreatedAfter = createdAfter
			}
			if createdBefore != "" {
				params.CreatedBefore = createdBefore
			}
			if sort != "" {
				params.Sort = sort
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			logs, err := c.AuditLogs.List(ctx(), params)
			if err != nil {
				var apiErr *fibe.APIError
				if resType == "" && errors.As(err, &apiErr) && apiErr.IsForbidden() {
					return fmt.Errorf("%w. Team keys require --resource-type, for example --resource-type Playground", err)
				}
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(logs)
				return nil
			}
			headers := []string{"ID", "ACTION", "RESOURCE", "CHANNEL", "CREATED"}
			rows := make([][]string, len(logs.Data))
			for i, l := range logs.Data {
				rows[i] = []string{fmtInt64(l.ID), l.Action, l.ResourceType, l.Channel, fmtTimeVal(l.CreatedAt)}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across action")
	cmd.Flags().StringVar(&resType, "resource-type", "", "Resource type filter")
	cmd.Flags().StringVar(&channel, "channel", "", "Channel filter (api, ui, admin, native)")
	cmd.Flags().StringVar(&prefix, "action-prefix", "", "Action prefix filter (starts-with match)")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc)")
	return cmd
}
