package main

import (
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func repositoriesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "repositories",
		Aliases: []string{"repository", "repos"},
		Short:   "Manage linked Git Repositories",
		Long: `Manage Fibe Repositories linked to GitHub or Gitea.

Repositories connect GitHub or Gitea repositories to Fibe for syncing,
branch listing, and environment variable defaults.

PROVIDERS:
  github    GitHub repository
  gitea     Gitea repository (Enterprise)

SUBCOMMANDS:
  list                       List all Repositories
  get <id-or-name>           Show Repository details
  create                     Create a new Repository
  update <id-or-name>        Update Repository settings
  delete <id-or-name>        Delete a Repository
  attach                     Attach a GitHub repository by full name
  mirror                     Import a GitHub repository into the selected workspace (Enterprise)
  sync <id-or-name>          Trigger Repository sync
  branches <id-or-name>      List Repository branches
  env-defaults <id-or-name>  Get environment variable defaults for a branch`,
	}

	cmd.AddCommand(
		repositoryListCmd(), repositoryGetCmd(), repositoryCreateCmd(), repositoryUpdateCmd(),
		repositoryDeleteCmd(), repositoryAttachCmd(), repositoryMirrorCmd(), repositorySyncCmd(),
		repositoryBranchesCmd(), repositoryEnvDefaultsCmd(),
	)
	return cmd
}

func repositoryListCmd() *cobra.Command {
	var query, status, provider, name, sort, createdAfter, createdBefore, private string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all Repositories",
		Long: `List all Repositories accessible to the authenticated account.

FILTERS:
  -q, --query           Search across name and repository_url (substring match)
  --status              Filter by exact status. Values: active, disabled
  --provider            Filter by provider. Values: github, gitea (Enterprise)
  --name                Filter by name (substring match)
  --private             Filter by visibility. Values: true, false

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601)
  --created-before      Show items created on or before this date (ISO 8601)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at, name
                        Direction: asc, desc
                        Default: created_at_desc

OUTPUT:
  Columns: ID, NAME, URL, PROVIDER, STATUS, SYNCED
  Use --output json for full details.

EXAMPLES:
  fibe repositories list
  fibe repos list -q "fibe" --status active
  fibe repositories list --provider github --sort name_asc
  fibe repositories list --private true -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.RepositoryListParams{}
			if query != "" {
				params.Q = query
			}
			if status != "" {
				params.Status = status
			}
			if provider != "" {
				params.Provider = provider
			}
			if name != "" {
				params.Name = name
			}
			if private == "true" {
				t := true
				params.Private = &t
			} else if private == "false" {
				f := false
				params.Private = &f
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
			repositories, err := c.Repositories.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(repositories)
				return nil
			}
			headers := []string{"ID", "NAME", "URL", "PROVIDER", "STATUS", "SYNCED"}
			rows := make([][]string, len(repositories.Data))
			for i, p := range repositories.Data {
				rows[i] = []string{
					fmtInt64(p.ID), p.Name, p.RepositoryURL,
					p.Provider, p.Status, fmtTime(p.LastSyncedAt),
				}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across name and repository URL")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (active, disabled)")
	cmd.Flags().StringVar(&provider, "provider", "", "Filter by provider (github, or gitea on Enterprise)")
	cmd.Flags().StringVar(&name, "name", "", "Filter by name (substring)")
	cmd.Flags().StringVar(&private, "private", "", "Filter by visibility (true/false)")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc)")
	return cmd
}

func repositoryGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id-or-name>",
		Short: "Show Repository details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			repository, err := c.Repositories.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(repository)
				return nil
			}
			fmt.Printf("ID:       %d\n", repository.ID)
			fmt.Printf("Name:     %s\n", repository.Name)
			fmt.Printf("URL:      %s\n", repository.RepositoryURL)
			fmt.Printf("Provider: %s\n", repository.Provider)
			fmt.Printf("Branch:   %s\n", repository.DefaultBranch)
			fmt.Printf("Private:  %s\n", fmtBool(repository.Private))
			fmt.Printf("Status:   %s\n", repository.Status)
			fmt.Printf("Synced:   %s\n", fmtTime(repository.LastSyncedAt))
			return nil
		},
	}
}

func repositoryCreateCmd() *cobra.Command {
	var repoURL, name, defaultBranch, provider string
	var private bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new Repository from a Git URL",
		Long: `Link a Git repository to Fibe.

Private GitHub repositories can be attached via a GitHub App installation
(fibe repositories attach) or configured with credentials using --from-file.
Enterprise installations also support Gitea repositories (--provider gitea)
and importing GitHub repositories (fibe repositories mirror).

REQUIRED FLAGS:
  --url               Repository URL (GitHub HTTPS/SSH URL or owner/repo; Gitea URL on Enterprise)

OPTIONAL FLAGS:
  --name              Display name (defaults to repository name)
  --private           Mark as private (default: false)
  --default-branch    Default branch name (defaults to main)
  --provider          Provider: github (or gitea on Enterprise)

Use --from-file with JSON or YAML for credentials and additional fields.

EXAMPLES:
  fibe repositories create --url https://github.com/org/repo
  fibe repos create --url git@github.com:org/repo.git --name my-repo --default-branch main
  fibe repositories create --url https://gitea.example.com/org/repo --provider gitea --private` + generateSchemaDoc(&fibe.RepositoryCreateParams{}),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.RepositoryCreateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("url") {
				params.RepositoryURL = repoURL
			}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("private") {
				params.Private = &private
			}
			if cmd.Flags().Changed("default-branch") {
				params.DefaultBranch = &defaultBranch
			}
			if cmd.Flags().Changed("provider") {
				params.Provider = &provider
			}
			if params.RepositoryURL == "" {
				return fmt.Errorf("required field 'url' not set")
			}
			repository, err := c.Repositories.Create(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(repository)
				return nil
			}
			fmt.Printf("Created repository %d (%s)\n", repository.ID, repository.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&repoURL, "url", "", "Repository URL (required)")
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().BoolVar(&private, "private", false, "Mark as private")
	cmd.Flags().StringVar(&defaultBranch, "default-branch", "", "Default branch name")
	cmd.Flags().StringVar(&provider, "provider", "", "Provider (github, or gitea on Enterprise)")
	return cmd
}

func repositoryUpdateCmd() *cobra.Command {
	var name, repoURL, defaultBranch, provider string
	var private bool

	cmd := &cobra.Command{
		Use:   "update <id-or-name>",
		Short: "Update Repository settings",
		Long: `Update an existing Repository's settings.

OPTIONAL FLAGS:
  --name              New display name
  --url               New repository URL
  --private           Update private setting
  --default-branch    Update default branch
  --provider          Update provider (github, or gitea on Enterprise)

EXAMPLES:
  fibe repositories update 5 --name renamed
  fibe repositories update 5 --default-branch main --private` + generateSchemaDoc(&fibe.RepositoryUpdateParams{}),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.RepositoryUpdateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("url") {
				params.RepositoryURL = &repoURL
			}
			if cmd.Flags().Changed("private") {
				params.Private = &private
			}
			if cmd.Flags().Changed("default-branch") {
				params.DefaultBranch = &defaultBranch
			}
			if cmd.Flags().Changed("provider") {
				params.Provider = &provider
			}
			repository, err := c.Repositories.UpdateByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(repository)
				return nil
			}
			fmt.Printf("Updated repository %d (%s)\n", repository.ID, repository.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "New name")
	cmd.Flags().StringVar(&repoURL, "url", "", "New repository URL")
	cmd.Flags().BoolVar(&private, "private", false, "Update private setting")
	cmd.Flags().StringVar(&defaultBranch, "default-branch", "", "Update default branch")
	cmd.Flags().StringVar(&provider, "provider", "", "Update provider (github, or gitea on Enterprise)")
	return cmd
}

func repositoryDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id-or-name>",
		Short: "Delete a Repository",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if err := c.Repositories.DeleteByIdentifier(ctx(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Repository %s deleted\n", args[0])
			return nil
		},
	}
}

func repositoryAttachCmd() *cobra.Command {
	var repo string
	var installationID int64

	cmd := &cobra.Command{
		Use:   "attach",
		Short: "Attach a GitHub Repository by full name",
		Long: `Attach an existing GitHub repository by its full name (owner/repo).

Requires a GitHub App installation with access to the repository. Team workspaces
use a verified organization installation and never a Personal connection.

REQUIRED FLAGS:
  --repo                    GitHub repository full name (e.g., org/repo)

OPTIONAL FLAGS:
  --github-installation-id  Verified Team GitHub installation ID (required when multiple are connected)

EXAMPLES:
  fibe repositories attach --repo myorg/myrepo`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			repository, err := c.Repositories.AttachWithParams(ctx(), &fibe.RepositoryAttachParams{RepoFullName: repo, GitHubInstallationID: installationID})
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(repository)
				return nil
			}
			fmt.Printf("Attached repository %d (%s)\n", repository.ID, repository.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&repo, "repo", "", "GitHub repository full name (owner/repo, required)")
	cmd.Flags().Int64Var(&installationID, "github-installation-id", 0, "Verified Team GitHub installation ID (optional)")
	mustMarkFlagRequired(cmd, "repo")
	return cmd
}

func repositoryMirrorCmd() *cobra.Command {
	var sourceURL string
	var installationID int64

	cmd := &cobra.Command{
		Use:   "mirror",
		Short: "Import a GitHub Repository into the selected workspace",
		Long: `Import a GitHub repository into the selected workspace (Enterprise).

Personal imports use Gitea; Team imports use the verified GitHub organization
and wait for completion. Team credentials need repositories:read and
repositories:write.

REQUIRED FLAGS:
  --url                     Source GitHub repository URL

OPTIONAL FLAGS:
  --name                    Name for the imported Repository
  --github-installation-id  Verified Team GitHub installation ID (required when multiple are connected)

EXAMPLES:
  fibe repositories mirror --url https://github.com/org/repo`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			nameFlag, _ := cmd.Flags().GetString("name")
			repository, err := c.Repositories.MirrorWithParams(ctx(), &fibe.RepositoryMirrorParams{SourceURL: sourceURL, Name: nameFlag, GitHubInstallationID: installationID})
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(repository)
				return nil
			}
			if repository.MirrorStatus != "" {
				fmt.Printf("Mirroring started: repository %d (%s)\n", repository.ID, repository.Name)
			} else {
				fmt.Printf("Repository imported: %d (%s)\n", repository.ID, repository.Name)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&sourceURL, "url", "", "Source GitHub repository URL (required)")
	cmd.Flags().String("name", "", "Name for the imported Repository (optional)")
	cmd.Flags().Int64Var(&installationID, "github-installation-id", 0, "Verified Team GitHub installation ID (required when multiple are connected)")
	mustMarkFlagRequired(cmd, "url")
	return cmd
}

func repositorySyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync <id-or-name>",
		Short: "Trigger Repository sync",
		Long: `Trigger an immediate sync of a Repository.

Fetches the latest branches, commits, and file changes from the remote.

EXAMPLES:
  fibe repositories sync 7`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if err := c.Repositories.SyncByIdentifier(ctx(), args[0]); err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(map[string]any{"ok": true, "repository": args[0], "message": "sync scheduled"})
				return nil
			}
			fmt.Printf("Sync scheduled for repository %s\n", args[0])
			return nil
		},
	}
}

func repositoryBranchesCmd() *cobra.Command {
	var query string
	var limit int

	cmd := &cobra.Command{
		Use:   "branches <id-or-name>",
		Short: "List Repository branches",
		Long: `List branches of a linked Repository.

OPTIONAL FLAGS:
  -q, --query   Filter branches by name
  --limit       Maximum branches to return (default: 20, max: 50)

EXAMPLES:
  fibe repositories branches 7
  fibe repos branches 7 --query feat`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			result, err := c.Repositories.BranchesByIdentifier(ctx(), args[0], query, limit)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
				return nil
			}
			for _, b := range result.Branches {
				if b.Default {
					fmt.Printf("* %s\n", b.Name)
				} else {
					fmt.Printf("  %s\n", b.Name)
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&query, "query", "q", "", "Filter branches by name")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum branches to return (default 20, max 50)")
	return cmd
}

func repositoryEnvDefaultsCmd() *cobra.Command {
	var branch, envFile string

	cmd := &cobra.Command{
		Use:   "env-defaults <id-or-name>",
		Short: "Get environment variable defaults for a branch",
		Long: `Extract default environment variables from a Repository branch's .env file.

REQUIRED FLAGS:
  --branch     Branch name to read defaults from

OPTIONAL FLAGS:
  --env-file   Path to env file inside the repository (default: .env)

EXAMPLES:
  fibe repositories env-defaults 7 --branch main
  fibe repos env-defaults 7 --branch develop --env-file .env.example`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			result, err := c.Repositories.EnvDefaultsByIdentifier(ctx(), args[0], branch, envFile)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(result)
				return nil
			}
			for k, v := range result.Defaults {
				fmt.Printf("%s=%s\n", k, v)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&branch, "branch", "", "Branch name (required)")
	cmd.Flags().StringVar(&envFile, "env-file", ".env", "Path to env file inside the repository")
	mustMarkFlagRequired(cmd, "branch")
	return cmd
}
