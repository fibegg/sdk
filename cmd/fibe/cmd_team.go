package main

import (
	"encoding/json"
	"fmt"
	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func teamCmd() *cobra.Command {
	var teamID int64
	root := &cobra.Command{
		Use:   "team",
		Short: "Manage Team principals, Repository operations, and Git installations",
		Long: `Inspect and manage Team service principals, Repository operations, and GitHub
organization installations (Enterprise).

Requires --team-id and a Team-owned human credential or profile; the server
verifies your active Team membership and admin permissions for privileged
actions.

SUBCOMMANDS:
  principals             Manage Team service principals and runtime recovery
  repository-operations  Inspect, reconcile, or adopt Team Repository operations
  git-installations      Manage connected Team GitHub organization installations`,
	}
	root.PersistentFlags().Int64Var(&teamID, "team-id", 0, "Team ID (required)")
	action := func(use, help string, nargs int, call func(*cobra.Command, []string, *fibe.Client) (any, error)) *cobra.Command {
		return &cobra.Command{Use: use, Short: help, Args: cobra.ExactArgs(nargs), RunE: func(cmd *cobra.Command, args []string) error {
			if teamID <= 0 {
				return fmt.Errorf("--team-id must be a positive Team ID")
			}
			out, err := call(cmd, args, newClient())
			if err != nil {
				return err
			}
			if out != nil {
				outputJSON(out)
			}
			return nil
		}}
	}
	principals := &cobra.Command{
		Use:   "principals",
		Short: "Manage Team service principals and runtime recovery",
		Long: `List, create, revoke, and recover Team service principals (Enterprise).

SUBCOMMANDS:
  list          List Team service principals
  create        Create a Team service principal
  revoke <id>   Revoke a Team service principal
  recover <id>  Recover a revoked runtime principal`,
	}
	principals.AddCommand(action("list", "List Team service principals", 0, func(_ *cobra.Command, _ []string, c *fibe.Client) (any, error) {
		return c.TeamServicePrincipals(ctx(), teamID)
	}))
	var name string
	create := action("create", "Create a Team service principal (requires Team admin)", 0, func(_ *cobra.Command, _ []string, c *fibe.Client) (any, error) {
		return c.CreateTeamServicePrincipal(ctx(), teamID, name)
	})
	create.Long = "Create a Team service principal (Enterprise). Requires a live human Team admin.\n\nEXAMPLES:\n  fibe team --team-id 4 principals create --name ci-deployer"
	create.Flags().StringVar(&name, "name", "", "Service principal name (required)")
	principals.AddCommand(create, action("revoke <id>", "Revoke a Team service principal", 1, func(_ *cobra.Command, args []string, c *fibe.Client) (any, error) {
		id, err := envPackID(args[0])
		if err != nil {
			return nil, err
		}
		return nil, c.RevokeTeamServicePrincipal(ctx(), teamID, id)
	}))
	var selection string
	recover := action("recover <id>", "Recover a revoked runtime principal", 1, func(cmd *cobra.Command, args []string, c *fibe.Client) (any, error) {
		id, err := envPackID(args[0])
		if err != nil {
			return nil, err
		}
		var p struct {
			ReplacementAgentIDs []int64 `json:"replacement_agent_ids"`
		}
		if err = applyFromFile(&p); err != nil {
			return nil, err
		}
		if cmd.Flags().Changed("agent-ids") {
			if err = json.Unmarshal([]byte(selection), &p.ReplacementAgentIDs); err != nil {
				return nil, fmt.Errorf("--agent-ids must be a JSON list of positive integer Agent IDs")
			}
		}
		return c.RecoverRuntimePrincipal(ctx(), teamID, id, p.ReplacementAgentIDs)
	})
	recover.Long = "Recover a revoked runtime principal (Enterprise). Identical replacement Agent\nselections replay safely; conflicting selections are rejected.\n\nEXAMPLES:\n  fibe team --team-id 4 principals recover 9 --agent-ids '[12,34]'\n  fibe team --team-id 4 principals recover 9 --agent-ids '[]'"
	recover.Flags().StringVar(&selection, "agent-ids", "", "JSON list of replacement Agent IDs, e.g. '[12,34]' or '[]' (required unless set in --from-file)")
	principals.AddCommand(recover)
	operations := &cobra.Command{
		Use:   "repository-operations",
		Short: "Inspect, reconcile, or adopt Team Repository operations",
		Long: `Inspect pending Team Repository operations and reconcile or adopt remote
destinations (Enterprise).

SUBCOMMANDS:
  list                   List Team Repository operations
  reconcile <request-id> Reconcile a pending Team Repository operation
  adopt <request-id>     Adopt a reconciled Team Repository operation locally`,
	}
	operations.AddCommand(action("list", "List Team Repository operations", 0, func(_ *cobra.Command, _ []string, c *fibe.Client) (any, error) {
		return c.TeamRepositoryOperations(ctx(), teamID)
	}))
	for _, kind := range []string{"reconcile", "adopt"} {
		var connectionID int64
		operation := kind
		command := action(operation+" <request-id>", map[string]string{
			"reconcile": "Reconcile a pending Team Repository operation with its remote destination",
			"adopt":     "Adopt a reconciled Team Repository operation locally",
		}[operation], 1, func(cmd *cobra.Command, args []string, c *fibe.Client) (any, error) {
			var connection *int64
			if cmd.Flags().Changed("connection-id") {
				connection = &connectionID
			}
			if operation == "reconcile" {
				return c.ReconcileTeamRepositoryOperation(ctx(), teamID, args[0], connection)
			}
			return c.AdoptTeamRepositoryOperation(ctx(), teamID, args[0], connection)
		})
		command.Long = map[string]string{
			"reconcile": "Reconcile a pending Team Repository operation against the remote GitHub\ndestination (Enterprise). Requires a live human Team member and active\ninstallation access.\n\nEXAMPLES:\n  fibe team --team-id 4 repository-operations reconcile req_123",
			"adopt":     "Adopt a reconciled Team Repository operation locally (Enterprise). Requires a\nlive human Team member and active installation access.\n\nEXAMPLES:\n  fibe team --team-id 4 repository-operations adopt req_123",
		}[operation]
		command.Flags().Int64Var(&connectionID, "connection-id", 0, "Team GitHub installation connection ID (optional)")
		operations.AddCommand(command)
	}
	installations := &cobra.Command{
		Use:   "git-installations",
		Short: "Manage Team GitHub organization installations",
		Long: `List, connect, or remove Team GitHub organization installations (Enterprise).

SUBCOMMANDS:
  list         List connected Team GitHub organization installations
  connect      Connect a verified GitHub organization installation to the Team
  remove <id>  Remove a Team GitHub organization installation`,
	}
	installations.AddCommand(action("list", "List connected Team GitHub organization installations", 0, func(_ *cobra.Command, _ []string, c *fibe.Client) (any, error) {
		return c.TeamGitInstallations(ctx(), teamID)
	}))
	var installationID, verificationID int64
	connect := action("connect", "Connect a verified GitHub organization installation to the Team", 0, func(_ *cobra.Command, _ []string, c *fibe.Client) (any, error) {
		return c.ConnectTeamGitInstallation(ctx(), teamID, installationID, verificationID)
	})
	connect.Long = "Verify and connect a GitHub organization installation to the Team using a\npersonal GitHub verification connection (Enterprise).\n\nEXAMPLES:\n  fibe team --team-id 4 git-installations connect --installation-id 12345 --verification-connection-id 7"
	connect.Flags().Int64Var(&installationID, "installation-id", 0, "GitHub organization installation ID (required)")
	connect.Flags().Int64Var(&verificationID, "verification-connection-id", 0, "Personal GitHub verification connection ID (required)")
	installations.AddCommand(connect, action("remove <id>", "Remove a Team GitHub organization installation (reconcile pending operations first)", 1, func(_ *cobra.Command, args []string, c *fibe.Client) (any, error) {
		id, err := envPackID(args[0])
		if err != nil {
			return nil, err
		}
		return nil, c.RemoveTeamGitInstallation(ctx(), teamID, id)
	}))
	root.AddCommand(principals, operations, installations)
	return root
}
