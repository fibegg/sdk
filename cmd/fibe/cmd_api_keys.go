package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func apiKeysCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "api-keys",
		Aliases: []string{"keys"},
		Short:   "Manage API keys",
		Long: `Manage Fibe API keys for programmatic access.

API keys support granular scopes and expiration dates.
The full token is shown only once at creation time.

AVAILABLE SCOPES (Community and Enterprise):
  hosts:read, hosts:write, hosts:delete, hosts:manage
  repositories:read, repositories:write, repositories:delete
  specs:read, specs:write, specs:delete
  playgrounds:read, playgrounds:write, playgrounds:delete, playgrounds:manage
  import_templates:read
  agents:read, agents:write, agents:delete
  launch:write
  keys:manage
  git_credentials:read
  monitor:read
  * (full access, admin only)

AVAILABLE SCOPES (Enterprise only):
  import_templates:write
  artefacts:read, artefacts:write, artefacts:delete
  mutters:read, mutters:write
  feedbacks:read, feedbacks:write, feedbacks:delete
  webhooks:read, webhooks:write, webhooks:delete
  secrets:read, secrets:write, secrets:delete, secrets:manage
  job_env:read, job_env:write, job_env:delete, job_env:manage
  conversations:read, conversations:write, conversations:delete, conversations:manage
  memories:read, memories:write, memories:delete, memories:manage
  env_packs:read, env_packs:write, env_packs:delete, env_packs:manage
  agent_presets:read, agent_presets:write

SUBCOMMANDS:
  list         List all API keys
  create       Create a new API key
  delete <id>  Delete an API key`,
	}
	cmd.AddCommand(keyListCmd(), keyCreateCmd(), keyDeleteCmd())
	return cmd
}

func keyListCmd() *cobra.Command {
	var query, label, sort string
	cmd := &cobra.Command{
		Use: "list", Short: "List all API keys",
		Long: `List all API keys for the authenticated account. Token values are masked.

FILTERS:
  -q, --query           Search across label (substring match)
  --label               Filter by label (substring match)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at
                        Direction: asc, desc
                        Default: created_at_desc

OUTPUT:
  Columns: ID, LABEL, SOURCE, MASKED_TOKEN, EXPIRES, CREATED
  Use --output json for full details.

EXAMPLES:
  fibe api-keys list
  fibe keys list -q "CI"
  fibe keys list --label production --sort created_at_asc`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.APIKeyListParams{}
			if query != "" {
				params.Q = query
			}
			if label != "" {
				params.Label = label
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
			keys, err := c.APIKeys.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(keys)
				return nil
			}
			headers := []string{"ID", "LABEL", "SOURCE", "MASKED_TOKEN", "EXPIRES", "CREATED"}
			rows := make([][]string, len(keys.Data))
			for i, k := range keys.Data {
				rows[i] = []string{fmtInt64Ptr(k.ID), k.Label, k.Source, k.MaskedToken, fmtTime(k.ExpiresAt), fmtTime(k.CreatedAt)}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across label")
	cmd.Flags().StringVar(&label, "label", "", "Filter by label (substring)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc)")
	return cmd
}

func keyCreateCmd() *cobra.Command {
	var label, expiresAt string
	var scopes, granularScopes, includeCreated []string
	var agentAccessible bool
	cmd := &cobra.Command{
		Use: "create", Short: "Create a new API key",
		Long: `Create a new API key. The full token is shown only once; save it immediately.

AUTH USAGE:
  Send as 'Authorization: Bearer fibe_...' header.

REQUIRED FLAGS:
  --label                Key label or description
  --scope                Access scopes (repeatable; at least one scope required).
                         Format: resource:action (e.g. playgrounds:read, agents:write).
                         The wildcard scope '*' requires an installation admin account.

OPTIONAL FLAGS:
  --granular-scope       Restrict a scope to specific resource IDs (repeatable).
                         Format: scope_name=id1,id2,...; scope_name= allows no resources.
                         e.g. --granular-scope specs:read=12,15
  --include-created      Restrict a granted permission to selected IDs plus resources
                         this key creates later (repeatable). With no IDs selected,
                         the key starts with no existing resources for that permission.
  --expires-at           Expiration time (RFC3339, e.g. 2026-12-31T23:59:59Z)
  --agent-accessible     Allow this key to be used by Agents (default: false)

EXAMPLES:
  fibe api-keys create --label "CI/CD" --scope playgrounds:manage --scope specs:read
  fibe keys create --label "Read only" --scope playgrounds:read --scope agents:read
  fibe keys create --label "Bot key" --scope playgrounds:read --agent-accessible --expires-at 2026-12-31T23:59:59Z
  fibe keys create --label "Scoped" --scope specs:read --granular-scope specs:read=12,15
  fibe keys create --label Preview --scope playgrounds:read --granular-scope playgrounds:read=42 --include-created playgrounds:read` + generateSchemaDoc(&fibe.APIKeyCreateParams{}),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.APIKeyCreateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("label") {
				params.Label = label
			}
			if len(scopes) > 0 {
				params.Scopes = scopes
			}
			if cmd.Flags().Changed("agent-accessible") {
				params.AgentAccessible = &agentAccessible
			}
			if cmd.Flags().Changed("expires-at") {
				t, err := time.Parse(time.RFC3339, expiresAt)
				if err != nil {
					return fmt.Errorf("invalid --expires-at (must be RFC3339): %w", err)
				}
				params.ExpiresAt = &t
			}
			params.IncludeCreated = append(params.IncludeCreated, includeCreated...)
			if len(granularScopes) > 0 {
				if params.GranularScopes == nil {
					params.GranularScopes = map[string][]int64{}
				}
				for _, gs := range granularScopes {
					eq := strings.Index(gs, "=")
					if eq < 1 {
						return fmt.Errorf("invalid --granular-scope %q: expected scope=id1,id2", gs)
					}
					name := gs[:eq]
					ids := []int64{}
					if gs[eq+1:] != "" {
						for _, idStr := range strings.Split(gs[eq+1:], ",") {
							id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
							if err != nil {
								return fmt.Errorf("invalid id %q in --granular-scope %q: %w", idStr, gs, err)
							}
							ids = append(ids, id)
						}
					}
					params.GranularScopes[name] = ids
				}
			}

			if params.Label == "" {
				return fmt.Errorf("required field 'label' not set")
			}

			key, err := c.APIKeys.Create(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(key)
				return nil
			}
			fmt.Printf("Created API key %s (%s)\n", fmtInt64Ptr(key.ID), key.Label)
			if key.Token != nil {
				fmt.Printf("\nToken: %s\n", *key.Token)
				fmt.Println("\nSave this token: it will not be shown again!")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&label, "label", "", "Key label (required)")
	cmd.Flags().StringSliceVar(&scopes, "scope", nil, "Access scope (required, repeatable)")
	cmd.Flags().StringArrayVar(&includeCreated, "include-created", nil, "Include resources created by this key for a granted permission (repeatable)")
	cmd.Flags().StringArrayVar(&granularScopes, "granular-scope", nil, "Granular scope (repeatable: scope=id1,id2; scope= allows none)")
	cmd.Flags().StringVar(&expiresAt, "expires-at", "", "Expiration time (RFC3339)")
	cmd.Flags().BoolVar(&agentAccessible, "agent-accessible", false, "Allow Agents to use this key")
	return cmd
}

func keyDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id>", Short: "Delete an API key", Args: cobra.ExactArgs(1),
		Long: "Delete an API key. The key will immediately stop working.\n\nEXAMPLES:\n  fibe api-keys delete 15",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			id, err := positiveInputID(args[0], "id")
			if err != nil {
				return err
			}
			if err := c.APIKeys.Delete(ctx(), id); err != nil {
				return err
			}
			fmt.Printf("API key %d deleted\n", id)
			return nil
		},
	}
}
