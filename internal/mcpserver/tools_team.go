package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerTeamTools() {
	id := func(description string) map[string]any {
		return map[string]any{"type": "integer", "minimum": 1, "description": description}
	}
	add := func(name, description string, routes operationRoutes, read, destructive bool, fields map[string]any, required []string, handler func(context.Context, *fibe.Client, int64, map[string]any) (any, error)) {
		fields["team_id"] = id("Target Team ID that owns the resource (verified against the caller's authority; does not grant access).")
		required = append([]string{"team_id"}, required...)
		if destructive {
			fields["confirm"] = map[string]any{"type": "boolean", "description": "Set true to confirm this destructive operation unless the MCP server runs with --yolo."}
		}
		schema := map[string]any{"type": "object", "properties": fields, "required": required, "additionalProperties": false}
		s.addTool(&toolImpl{name: name, routes: routes, description: "[MODE:DIALOG] " + description, tier: tierOther, annotations: toolAnnotations{ReadOnly: read, Destructive: destructive, Idempotent: read}, handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			for field := range args {
				if _, supported := fields[field]; !supported {
					return nil, fmt.Errorf("unsupported Team operation field %q", field)
				}
			}
			team, err := requiredPositiveID(args, "team_id")
			if err != nil {
				return nil, err
			}
			return handler(ctx, c, team, args)
		}}, mcp.NewTool(name, mcp.WithDescription(description), withRawInputSchema(schema)))
	}
	add("fibe_team_principals_list", "List Team service principals.", "Client.TeamServicePrincipals", true, false, map[string]any{}, nil, func(ctx context.Context, c *fibe.Client, team int64, _ map[string]any) (any, error) {
		return c.TeamServicePrincipals(ctx, team)
	})
	add("fibe_team_principal_create", "Create a Team service principal (requires live human Team admin authority).", "Client.CreateTeamServicePrincipal", false, false, map[string]any{"name": map[string]any{"type": "string", "minLength": 1, "description": "Display name for the Team service principal."}}, []string{"name"}, func(ctx context.Context, c *fibe.Client, team int64, args map[string]any) (any, error) {
		return c.CreateTeamServicePrincipal(ctx, team, argString(args, "name"))
	})
	add("fibe_team_principal_revoke", "Revoke a Team service principal (requires live human Team admin authority).", "Client.RevokeTeamServicePrincipal", false, true, map[string]any{"principal_id": id("Service principal ID to revoke.")}, []string{"principal_id"}, func(ctx context.Context, c *fibe.Client, team int64, args map[string]any) (any, error) {
		principal, err := requiredPositiveID(args, "principal_id")
		if err != nil {
			return nil, err
		}
		return nil, c.RevokeTeamServicePrincipal(ctx, team, principal)
	})
	add("fibe_team_runtime_principal_recover", "Recover a revoked Team runtime principal (requires live human Team admin authority). Pass an empty replacement_agent_ids list [] to create a replacement without rebinding Agents; replaying an identical completed selection succeeds, while changing the selection returns a conflict. Returns adoption states without exposing runtime key IDs or tokens.", "Client.RecoverRuntimePrincipal", false, true, map[string]any{"principal_id": id("Revoked runtime principal ID to recover."), "replacement_agent_ids": map[string]any{"type": "array", "uniqueItems": true, "description": "Explicit list of unique Agent IDs to rebind to the replacement principal (pass [] to recover without rebinding Agents).", "items": id("Agent ID.")}}, []string{"principal_id", "replacement_agent_ids"}, func(ctx context.Context, c *fibe.Client, team int64, args map[string]any) (any, error) {
		principal, err := requiredPositiveID(args, "principal_id")
		if err != nil {
			return nil, err
		}
		var selection struct {
			IDs []int64 `json:"replacement_agent_ids"`
		}
		encoded, encodeErr := json.Marshal(args["replacement_agent_ids"])
		if encodeErr != nil {
			return nil, fmt.Errorf("replacement_agent_ids must be an explicit list of integer Agent IDs")
		}
		if err = json.Unmarshal(encoded, &selection.IDs); err != nil {
			return nil, err
		}
		return c.RecoverRuntimePrincipal(ctx, team, principal, selection.IDs)
	})
	add("fibe_team_repository_operations_list", "List Team Repository operation receipts, including pending and unknown outcomes.", "Client.TeamRepositoryOperations", true, false, map[string]any{}, nil, func(ctx context.Context, c *fibe.Client, team int64, _ map[string]any) (any, error) {
		return c.TeamRepositoryOperations(ctx, team)
	})
	for _, action := range []string{"reconcile", "adopt"} {
		operation := action
		routes := operationRoutes("Client.ReconcileTeamRepositoryOperation")
		description := "Reconcile a pending or unknown Team Repository operation against its remote GitHub destination (requires a live human credential and verified Team GitHub installation; never overwrites or deletes an unknown destination)."
		if operation == "adopt" {
			routes = "Client.AdoptTeamRepositoryOperation"
			description = "Adopt a verified remote GitHub destination from a Team Repository operation into a Fibe Team Repository (requires a live human credential and verified Team GitHub installation; never overwrites or deletes an unknown destination)."
		}
		add("fibe_team_repository_operation_"+operation, description, routes, false, operation == "adopt", map[string]any{"request_id": map[string]any{"type": "string", "minLength": 1, "description": "Exact Team Repository operation request ID from fibe_team_repository_operations_list."}, "connection_id": id("Optional verified Team GitHub installation connection ID.")}, []string{"request_id"}, func(ctx context.Context, c *fibe.Client, team int64, args map[string]any) (any, error) {
			var connection *int64
			if _, present := args["connection_id"]; present {
				id, err := requiredPositiveID(args, "connection_id")
				if err != nil {
					return nil, err
				}
				connection = &id
			}
			if operation == "reconcile" {
				return c.ReconcileTeamRepositoryOperation(ctx, team, argString(args, "request_id"), connection)
			}
			return c.AdoptTeamRepositoryOperation(ctx, team, argString(args, "request_id"), connection)
		})
	}
	add("fibe_team_git_installations_list", "List verified Team GitHub organization installations and their authority status without exporting tokens.", "Client.TeamGitInstallations", true, false, map[string]any{}, nil, func(ctx context.Context, c *fibe.Client, team int64, _ map[string]any) (any, error) {
		return c.TeamGitInstallations(ctx, team)
	})
	add("fibe_team_git_installation_connect", "Connect and verify a Team GitHub organization installation (requires live human GitHub organization-admin authority; never exports tokens).", "Client.ConnectTeamGitInstallation", false, false, map[string]any{"installation_id": id("GitHub App installation ID to connect."), "verification_connection_id": id("Human GitHub connection ID used to verify organization-admin authority.")}, []string{"installation_id", "verification_connection_id"}, func(ctx context.Context, c *fibe.Client, team int64, args map[string]any) (any, error) {
		installation, err := requiredPositiveID(args, "installation_id")
		if err != nil {
			return nil, err
		}
		verification, err := requiredPositiveID(args, "verification_connection_id")
		if err != nil {
			return nil, err
		}
		return c.ConnectTeamGitInstallation(ctx, team, installation, verification)
	})
	add("fibe_team_git_installation_remove", "Remove a Team GitHub installation (requires live human authority; reconcile any held Repository operations first).", "Client.RemoveTeamGitInstallation", false, true, map[string]any{"connection_id": id("Team GitHub installation connection ID to remove.")}, []string{"connection_id"}, func(ctx context.Context, c *fibe.Client, team int64, args map[string]any) (any, error) {
		connection, err := requiredPositiveID(args, "connection_id")
		if err != nil {
			return nil, err
		}
		return nil, c.RemoveTeamGitInstallation(ctx, team, connection)
	})
}
