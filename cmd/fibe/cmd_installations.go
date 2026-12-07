package main

import (
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func installationsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "installations",
		Aliases: []string{"inst"},
		Short:   "Manage GitHub App installations and tokens",
		Long: `Manage GitHub App installations linked to the authenticated account.

An installation links a Fibe account or Team with a GitHub account or
organization where the Fibe GitHub App is installed. Each installation grants
access to a set of repositories.

SUBCOMMANDS:
  list                List your installations
  find-repos          Search GitHub repositories for the selected workspace
  get-token <repo>    Get a repository-scoped GitHub installation token
  repos <id>          List repositories for a specific installation
  token <id>          Get an installation access token (explicit ID)`,
	}
	cmd.AddCommand(instListCmd(), instFindReposCmd(), instGetTokenCmd(), instReposCmd(), instTokenCmd())
	return cmd
}

func instListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List GitHub App installations",
		Long: `List all GitHub App installations linked to the authenticated account.

OUTPUT:
  Columns: ID, PROVIDER, INSTALLATION_ID, ACCOUNT, CREATED
  Use --output json for full details.

EXAMPLES:
  fibe installations list
  fibe inst list -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			result, err := c.Installations.List(ctx())
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
				return nil
			}
			headers := []string{"ID", "PROVIDER", "INSTALLATION_ID", "ACCOUNT", "CREATED"}
			rows := make([][]string, len(result.Data))
			for i, inst := range result.Data {
				account := ""
				if inst.InstallationAccount != nil {
					account = *inst.InstallationAccount
				}
				rows[i] = []string{
					fmtInt64(inst.ID),
					inst.Provider,
					fmtInt64(inst.InstallationID),
					account,
					inst.CreatedAt,
				}
			}
			outputTable(headers, rows)
			return nil
		},
	}
}

func instReposCmd() *cobra.Command {
	var query string
	cmd := &cobra.Command{
		Use:   "repos <id>",
		Short: "List repositories accessible through an installation",
		Long: `List repositories accessible through a GitHub App installation.

When --query is provided, searches repositories scoped to the installation.
Otherwise lists all repositories the installation can access.

FILTERS:
  -q, --query           Search query (repository name substring)

PAGINATION:
  --page                Page number (default: 1)
  --per-page            Items per page (default: 30, max: 100)

OUTPUT:
  Columns: ID, FULL_NAME, PRIVATE, DEFAULT_BRANCH
  Use --output json for full details (URLs, description, etc.).

EXAMPLES:
  fibe installations repos 12
  fibe installations repos 12 -q myproject
  fibe inst repos 12 --per-page 50 -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			id, err := positiveInputID(args[0], "id")
			if err != nil {
				return err
			}
			params := &fibe.InstallationReposParams{}
			if query != "" {
				params.Q = query
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			result, err := c.Installations.Repos(ctx(), id, params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
				return nil
			}
			headers := []string{"ID", "FULL_NAME", "PRIVATE", "DEFAULT_BRANCH"}
			rows := make([][]string, len(result.Data))
			for i, r := range result.Data {
				rows[i] = []string{
					fmtInt64(r.ID),
					r.FullName,
					fmt.Sprintf("%t", r.Private),
					r.DefaultBranch,
				}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search query (repository name substring)")
	return cmd
}

func instTokenCmd() *cobra.Command {
	var repo string
	cmd := &cobra.Command{
		Use:   "token <id>",
		Short: "Get an installation access token",
		Long: `Get a fresh installation access token.

When --repo is provided (in owner/name format), a repository-scoped token
is returned (the installation must have access to that repo). Otherwise
returns an installation-wide token.

Tokens are short-lived (typically 1 hour). Cache the value carefully.

OPTIONAL FLAGS:
  --repo    Scope token to a specific repository (owner/name format)

EXAMPLES:
  fibe installations token 12
  fibe installations token 12 --repo myorg/myrepo
  fibe inst token 12 -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			id, err := positiveInputID(args[0], "id")
			if err != nil {
				return err
			}
			token, err := c.Installations.Token(ctx(), id, repo)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(token)
				return nil
			}
			fmt.Printf("Token:      %s\n", token.Token)
			fmt.Printf("Expires in: %d seconds\n", token.ExpiresIn)
			return nil
		},
	}
	cmd.Flags().StringVar(&repo, "repo", "", "Scope token to a specific repository (owner/name)")
	return cmd
}

func instFindReposCmd() *cobra.Command {
	var query string
	var installationID int64
	cmd := &cobra.Command{
		Use:   "find-repos",
		Short: "Search repositories for the selected workspace",
		Long: `Search GitHub repositories accessible in the selected workspace.

Personal workspaces search across connected installations. Team workspaces use
one verified organization installation; pass --github-installation-id when
multiple are connected.

FILTERS:
  -q, --query               Search query (repository name substring)
  --github-installation-id  Verified Team GitHub installation ID

PAGINATION:
  --page                    Page number (default: 1)
  --per-page                Items per page (default: 30, max: 100)

EXAMPLES:
  fibe installations find-repos
  fibe installations find-repos -q myproject
  fibe inst find-repos -q api -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.InstallationReposParams{GitHubInstallationID: installationID}
			if query != "" {
				params.Q = query
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			result, err := c.Installations.FindGitHubRepos(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
				return nil
			}
			headers := []string{"ID", "FULL_NAME", "PRIVATE", "DEFAULT_BRANCH"}
			rows := make([][]string, len(result.Data))
			for i, r := range result.Data {
				rows[i] = []string{
					fmtInt64(r.ID),
					r.FullName,
					fmt.Sprintf("%t", r.Private),
					r.DefaultBranch,
				}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search query (repository name substring)")
	cmd.Flags().Int64Var(&installationID, "github-installation-id", 0, "Verified Team GitHub installation ID")
	return cmd
}

func instGetTokenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get-token <repo>",
		Short: "Get a repository-scoped GitHub installation token",
		Long: `Get a repository-scoped GitHub installation access token for a repository.

Resolves the verified GitHub App installation covering the repository on both
Community and Enterprise installations, so no installation ID is needed.

Requires a Personal API key with the git_credentials:read scope, a verified
GitHub owner or organization-admin connection, and repository administrator
access. The returned token is restricted to the requested repository.

EXAMPLES:
  fibe installations get-token myorg/myrepo
  fibe inst get-token owner/repo -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			token, err := c.Installations.GetGitHubToken(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(token)
				return nil
			}
			fmt.Printf("Token:      %s\n", token.Token)
			fmt.Printf("Expires in: %d seconds\n", token.ExpiresIn)
			return nil
		},
	}
	return cmd
}
