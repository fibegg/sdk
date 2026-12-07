package main

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func templatesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "templates",
		Aliases: []string{"tpl"},
		Short:   "Manage import templates",
		Long: `Manage Fibe import templates: reusable Spec configurations.

Templates can be published publicly or kept private, and each template can have
multiple versions.

SUBCOMMANDS:
  list                                         List all templates
  get <id-or-name>                             Show template with versions
  create                                       Create a new template
  update <id-or-name>                          Update template metadata
  delete <id-or-name>                          Delete a template
  search                                       Search templates
  versions <id-or-name>                        List template versions
  versions list <id-or-name>                   List template versions
  versions create <id-or-name>                 Create a new version
  versions destroy <id-or-name> <ver-id>       Delete a version
  versions toggle-public <id-or-name> <ver-id> Toggle version public visibility
  source set <id-or-name>                      Track a Repository file as template source
  source refresh <id-or-name>                  Refresh tracked source now
  source clear <id-or-name>                    Clear tracked source
  upgrade-specs <id-or-name>                   Upgrade linked job Specs to a version
  fork <id-or-name>                            Fork a template into your workspace
  upload-image <id-or-name>                    Upload a cover image`,
	}
	cmd.AddCommand(
		tplListCmd(), tplGetCmd(), tplCreateCmd(), tplUpdateCmd(), tplDeleteCmd(),
		tplSearchCmd(), tplVersionsCmd(),
		tplCreateVersionCmd(), tplDestroyVersionCmd(), tplTogglePublicCmd(),
		tplSourceCmd(), tplUpgradeSpecsCmd(),
		tplForkCmd(), tplUploadImageCmd(),
	)
	return cmd
}

func tplListCmd() *cobra.Command {
	var query, name, sort string
	var category string
	var system string
	cmd := &cobra.Command{
		Use: "list", Short: "List all templates",
		Long: `List all import templates accessible to the authenticated account.

FILTERS:
  -q, --query           Search across name and description (substring, word-prefix, and trigram similarity)
  --name                Filter by name (substring match)
  --category            Filter by category ID, name, or slug
  --system              Filter system templates: true, false

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: updated_at, name, created_at
                        Direction: asc, desc
                        Default: updated_at_desc

OUTPUT:
  Columns: ID, NAME, AUTHOR, CATEGORY
  Use --output json for full details.

EXAMPLES:
  fibe templates list
  fibe tpl list -q "node"
  fibe tpl list --category web --sort name_asc
  fibe tpl list --system true -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.ImportTemplateListParams{}
			if query != "" {
				params.Q = query
			}
			if name != "" {
				params.Name = name
			}
			if category != "" {
				id, err := resolveCategoryID(c, category)
				if err != nil {
					return err
				}
				params.CategoryID = id
			}
			if system == "true" {
				t := true
				params.System = &t
			} else if system == "false" {
				f := false
				params.System = &f
			} else if cmd.Flags().Changed("system") {
				return fmt.Errorf("--system must be true or false")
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
			tpls, err := c.ImportTemplates.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(tpls)
				return nil
			}
			headers := []string{"ID", "NAME", "AUTHOR", "CATEGORY"}
			rows := make([][]string, len(tpls.Data))
			for i, t := range tpls.Data {
				rows[i] = []string{fmtInt64Ptr(t.ID), t.Name, fmtStr(t.Author), fmtStr(t.Category)}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across name and description")
	cmd.Flags().StringVar(&name, "name", "", "Filter by name (substring)")
	cmd.Flags().StringVar(&category, "category", "", "Filter by category ID, name, or slug")
	cmd.Flags().StringVar(&system, "system", "", "Filter system templates (true/false)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. updated_at_desc)")
	return cmd
}

func tplGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id-or-name>", Short: "Show template details", Args: cobra.ExactArgs(1),
		Long: `Show detailed metadata and version information for an import template.

EXAMPLES:
  fibe templates get starter-app
  fibe tpl get 12 -o yaml`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			tpl, err := c.ImportTemplates.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			outputJSON(tpl)
			return nil
		},
	}
}

func tplCreateCmd() *cobra.Command {
	var name, desc, body string
	var category string
	cmd := &cobra.Command{
		Use: "create", Short: "Create a new template",
		Long: `Create a new import template from a Fibe template YAML definition.

Templates are reusable YAML definitions used to launch Specs and Playgrounds.
Pass --body @file to read the YAML from disk, or supply fields with --from-file (-f).

REQUIRED FLAGS:
  --name          Template name
  --body          Template YAML body or @file path

OPTIONAL FLAGS:
  --category      Category ID, name, or slug (defaults to "Uncategorized" when omitted)
  --description   Template description

EXAMPLES:
  fibe templates create --name "Node.js" --body @template.yml
  fibe templates create --name "Node.js" --category web --body @template.yml`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.ImportTemplateCreateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = name
			}
			if cmd.Flags().Changed("description") {
				params.Description = desc
			}
			if cmd.Flags().Changed("category") {
				id, err := resolveCategoryID(c, category)
				if err != nil {
					return err
				}
				params.CategoryID = id
			}
			if cmd.Flags().Changed("body") {
				var err error
				params.TemplateBody, err = readTextValue(body)
				if err != nil {
					return err
				}
			}

			if params.Name == "" {
				return fmt.Errorf("required field 'name' not set")
			}
			if params.TemplateBody == "" {
				return fmt.Errorf("required field 'body' not set")
			}

			tpl, err := c.ImportTemplates.Create(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(tpl)
				return nil
			}
			fmt.Printf("Created template %s (%s)\n", fmtInt64Ptr(tpl.ID), tpl.Name)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Template name (required)")
	cmd.Flags().StringVar(&desc, "description", "", "Template description")
	cmd.Flags().StringVar(&category, "category", "", "Category ID, name, or slug (defaults to Uncategorized)")
	cmd.Flags().StringVar(&body, "body", "", "Template YAML body or @path (required)")
	return cmd
}

func tplUpdateCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use: "update <id-or-name>", Short: "Update template metadata", Args: cobra.ExactArgs(1),
		Long: `Update metadata on an existing import template.

Use --name for a quick rename, or pass a JSON/YAML payload with --from-file (-f)
to update additional metadata fields.

EXAMPLES:
  fibe templates update starter-app --name starter-app-v2
  fibe tpl update 12 -f template-update.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			identifier := args[0]
			params := &fibe.ImportTemplateUpdateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			tpl, err := c.ImportTemplates.UpdateByIdentifier(ctx(), identifier, params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(tpl)
				return nil
			}
			fmt.Printf("Updated template %s\n", identifier)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New template name")
	return cmd
}

func tplDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "delete <id-or-name>", Short: "Delete a template", Args: cobra.ExactArgs(1),
		Long: `Delete an import template and its versions.

Prompts for confirmation unless --yes (-y) is passed.

EXAMPLES:
  fibe templates delete starter-app
  fibe tpl delete 12 --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			identifier := args[0]
			if err := confirmDestructive(fmt.Sprintf("Delete template %s", identifier), yes); err != nil {
				return err
			}
			if err := c.ImportTemplates.DeleteByIdentifier(ctx(), identifier); err != nil {
				return err
			}
			fmt.Printf("Template %s deleted\n", identifier)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip interactive confirmation")
	return cmd
}

func tplSearchCmd() *cobra.Command {
	var query string
	var regex bool
	cmd := &cobra.Command{
		Use: "search", Short: "Search templates",
		Long: `Search templates by name or description.

Use --regex to treat --query as a case-insensitive regular expression (max 160
characters). Regex queries must include at least one literal token of 3 or more
characters so the server can prefilter candidates before matching.

REQUIRED FLAGS:
  --query   Search query

OPTIONAL FLAGS:
  --regex   Treat --query as a case-insensitive regular expression

EXAMPLES:
  fibe templates search --query node
  fibe templates search --query 'starter-.*' --regex`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			results, err := c.ImportTemplates.SearchWithParams(ctx(), &fibe.ImportTemplateSearchParams{Query: query, Regex: regex})
			if err != nil {
				return err
			}
			outputJSON(results)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search query (required)")
	cmd.Flags().BoolVar(&regex, "regex", false, "Treat query as a case-insensitive regular expression (requires a 3+ character literal token)")
	mustMarkFlagRequired(cmd, "query")
	return cmd
}

func tplVersionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "versions [list|create|destroy|toggle-public] <id-or-name> ...",
		Short: "Manage template versions (list, create, destroy, toggle-public)",
		Long: `Manage versions of an import template.

Without a subcommand, lists versions for the given template ID or name
(equivalent to "versions list <id-or-name>") for backward compatibility.

SUBCOMMANDS:
  list <id-or-name>                  List versions of a template
  create <id-or-name>                Create a new version (--body required)
  destroy <id-or-name> <ver-id>      Delete a version
  toggle-public <id-or-name> <ver-id> Flip a version's public visibility

EXAMPLES:
  fibe templates versions rails-starter
  fibe templates versions list rails-starter
  fibe templates versions create rails-starter --body @template.yaml --public
  fibe templates versions destroy rails-starter 12
  fibe templates versions toggle-public rails-starter 12`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return cmd.Help()
			}
			c := newClient()
			versions, err := c.ImportTemplates.ListVersionsByIdentifier(ctx(), args[0], nil)
			if err != nil {
				return err
			}
			outputJSON(versions)
			return nil
		},
	}
	cmd.AddCommand(
		tplVersionsListCmd(),
		tplVersionsCreateCmd(),
		tplVersionsDestroyCmd(),
		tplVersionsTogglePublicCmd(),
	)
	return cmd
}

func tplVersionsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <template-id-or-name>",
		Short: "List template versions",
		Long: `List all versions of an import template.

EXAMPLES:
  fibe templates versions list starter-app`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			versions, err := c.ImportTemplates.ListVersionsByIdentifier(ctx(), args[0], nil)
			if err != nil {
				return err
			}
			outputJSON(versions)
			return nil
		},
	}
}

func tplVersionsCreateCmd() *cobra.Command {
	var body string
	var changelog string
	var public bool
	cmd := &cobra.Command{
		Use:   "create <template-id-or-name>",
		Short: "Create a new version for an import template",
		Long: `Create a new version of an existing template.

Parameters may also be supplied via --from-file (-f).

REQUIRED FLAGS:
  --body        Template YAML body (use @path/to/file to read from disk)

OPTIONAL FLAGS:
  --public      Mark version as publicly visible (default: false)
  --changelog   Release note or changelog for this version
  --from-file   Load parameters from a JSON or YAML file (or - for stdin)

EXAMPLES:
  fibe templates versions create rails-starter --body @template.yaml
  fibe templates versions create rails-starter --body @template.yaml --public --changelog "Add worker service"
  fibe templates versions create rails-starter -f version.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.ImportTemplateVersionCreateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("body") {
				var err error
				params.TemplateBody, err = readTextValue(body)
				if err != nil {
					return err
				}
			}
			if cmd.Flags().Changed("public") {
				params.Public = &public
			}
			if cmd.Flags().Changed("changelog") {
				params.Changelog = &changelog
			}
			if params.TemplateBody == "" {
				return fmt.Errorf("required field 'body' not set")
			}
			version, err := c.ImportTemplates.CreateVersionByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			outputJSON(version)
			return nil
		},
	}
	cmd.Flags().StringVar(&body, "body", "", "Template YAML body (required, use @path to read file)")
	cmd.Flags().BoolVar(&public, "public", false, "Mark version as public")
	cmd.Flags().StringVar(&changelog, "changelog", "", "Optional changelog for this version")
	return cmd
}

func tplSourceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "source",
		Short: "Manage tracked template source",
		Long: `Link an import template to a YAML file in a Repository for automatic refreshes and CI workflow sync.

SUBCOMMANDS:
  set <template-id-or-name>       Track a Repository YAML file as template source
  refresh <template-id-or-name>   Refresh the tracked source immediately
  clear <template-id-or-name>     Remove the tracked source link`,
	}
	cmd.AddCommand(tplSourceSetCmd(), tplSourceRefreshCmd(), tplSourceClearCmd())
	return cmd
}

func tplSourceSetCmd() *cobra.Command {
	var repositoryID, ciHostID, hostID string
	var path, ref string
	var autoRefresh, autoUpgrade, ciEnabled bool
	cmd := &cobra.Command{
		Use:   "set <template-id-or-name>",
		Short: "Track a YAML file from a Repository",
		Long: `Bind an import template to a YAML file in a Repository.

REQUIRED FLAGS:
  --repository     Source Repository ID or name
  --path           Path to the template YAML file inside the Repository

OPTIONAL FLAGS:
  --ref            Git branch or ref to track
  --auto-refresh   Refresh template versions on matching pushes (default: true)
  --auto-upgrade   Auto-upgrade linked job Specs (default: true)
  --ci-enabled     Enable CI workflow sync for this template source (alias: --ci)
  --ci-host        Host ID or name used by CI workflow sync (alias: --host)

EXAMPLES:
  fibe templates source set my-template --repository app-repo --path fibe-ci.yml --ref main
  fibe templates source set my-template --repository app-repo --path fibe-ci.yml --ci-enabled --ci-host ci-host`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			templateIdentifier := args[0]
			if repositoryID == "" {
				return fmt.Errorf("required field 'repository' not set")
			}
			if path == "" {
				return fmt.Errorf("required field 'path' not set")
			}
			params := &fibe.ImportTemplateSourceParams{
				SourceRepositoryIdentifier: repositoryID,
				SourcePath:                 path,
				SourceRef:                  ref,
			}
			if cmd.Flags().Changed("auto-refresh") {
				params.SourceAutoRefresh = &autoRefresh
			}
			if cmd.Flags().Changed("auto-upgrade") {
				params.SourceAutoUpgrade = &autoUpgrade
			}
			if cmd.Flags().Changed("ci-enabled") || cmd.Flags().Changed("ci") {
				params.CIEnabled = &ciEnabled
			}
			if cmd.Flags().Changed("ci-host") {
				params.CIHostIdentifier = ciHostID
			} else if cmd.Flags().Changed("host") {
				params.CIHostIdentifier = hostID
			}
			result, err := newClient().ImportTemplates.SetSourceByIdentifier(ctx(), templateIdentifier, params)
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}
	cmd.Flags().StringVar(&repositoryID, "repository", "", "Source Repository ID or name (required)")
	cmd.Flags().StringVar(&path, "path", "", "Source YAML path in the Repository, e.g. fibe-ci.yml (required)")
	cmd.Flags().StringVar(&ref, "ref", "", "Source Git ref or branch")
	cmd.Flags().BoolVar(&autoRefresh, "auto-refresh", true, "Refresh versions from matching pushes")
	cmd.Flags().BoolVar(&autoUpgrade, "auto-upgrade", true, "Auto-upgrade linked job Specs")
	cmd.Flags().BoolVar(&ciEnabled, "ci-enabled", false, "Enable CI workflow sync for this template source")
	cmd.Flags().BoolVar(&ciEnabled, "ci", false, "Alias for --ci-enabled")
	cmd.Flags().StringVar(&ciHostID, "ci-host", "", "Host ID or name used by CI workflow sync")
	cmd.Flags().StringVar(&hostID, "host", "", "Alias for --ci-host")
	return cmd
}

func tplSourceRefreshCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "refresh <template-id-or-name>",
		Short: "Refresh tracked template source now",
		Long: `Pull the latest YAML from a template's tracked Repository source immediately.

EXAMPLES:
  fibe templates source refresh my-template`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
			progress.Start("refreshing template source " + args[0] + "...")
			defer progress.Stop()
			result, err := newClient(fibe.WithProgress(progress.Progress("refreshing template source "+args[0]))).ImportTemplates.RefreshSourceByIdentifier(ctx(), args[0])
			progress.Stop()
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}
}

func tplSourceClearCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clear <template-id-or-name>",
		Short: "Clear tracked template source",
		Long: `Remove the tracked Repository source configuration from an import template.

EXAMPLES:
  fibe templates source clear my-template`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := newClient().ImportTemplates.ClearSourceByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}
}

func tplUpgradeSpecsCmd() *cobra.Command {
	var versionID int64
	cmd := &cobra.Command{
		Use:   "upgrade-specs <template-id-or-name>",
		Short: "Upgrade linked job Specs to a template version",
		Long: `Upgrade linked job-mode Specs created from a template to a target template version.

REQUIRED FLAGS:
  --target-version-id   Target template version ID

EXAMPLES:
  fibe templates upgrade-specs my-template --target-version-id 42`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if versionID <= 0 {
				return fmt.Errorf("required field 'target-version-id' not set")
			}
			progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
			progress.Start("upgrading linked specs for template " + args[0] + "...")
			defer progress.Stop()
			result, err := newClient(fibe.WithProgress(progress.Progress("upgrading linked specs for template "+args[0]))).ImportTemplates.UpgradeLinkedSpecsByIdentifier(ctx(), args[0], versionID)
			progress.Stop()
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}
	cmd.Flags().Int64Var(&versionID, "target-version-id", 0, "Target template version ID (required)")
	return cmd
}

func tplVersionsDestroyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "destroy <template-id-or-name> <version-id>",
		Short: "Delete a template version",
		Long: `Delete a specific version of a template.

If this is the last version, the template itself will also be deleted.

EXAMPLES:
  fibe templates versions destroy rails-starter 12`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			versionID, err := positiveInputID(args[1], "versionID")
			if err != nil {
				return err
			}
			if err := c.ImportTemplates.DestroyVersionByIdentifier(ctx(), args[0], versionID); err != nil {
				return err
			}
			fmt.Printf("Version %d deleted from template %s\n", versionID, args[0])
			return nil
		},
	}
}

func tplVersionsTogglePublicCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "toggle-public <template-id-or-name> <version-id>",
		Short: "Toggle a version's public visibility",
		Long: `Toggle a template version between public and private.

EXAMPLES:
  fibe templates versions toggle-public rails-starter 12`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			versionID, err := positiveInputID(args[1], "versionID")
			if err != nil {
				return err
			}
			version, err := c.ImportTemplates.TogglePublicByIdentifier(ctx(), args[0], versionID)
			if err != nil {
				return err
			}
			outputJSON(version)
			return nil
		},
	}
}

func tplCreateVersionCmd() *cobra.Command {
	cmd := tplVersionsCreateCmd()
	cmd.Use = "create-version <template-id-or-name>"
	cmd.Short = "Create a new version (alias of \"versions create\")"
	cmd.Hidden = true
	return cmd
}

func tplDestroyVersionCmd() *cobra.Command {
	cmd := tplVersionsDestroyCmd()
	cmd.Use = "destroy-version <template-id-or-name> <version-id>"
	cmd.Short = "Delete a template version (alias of \"versions destroy\")"
	cmd.Hidden = true
	return cmd
}

func tplTogglePublicCmd() *cobra.Command {
	cmd := tplVersionsTogglePublicCmd()
	cmd.Use = "toggle-public <template-id-or-name> <version-id>"
	cmd.Short = "Toggle a version's public visibility (alias of \"versions toggle-public\")"
	cmd.Hidden = true
	return cmd
}

func tplForkCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "fork <id-or-name>",
		Short: "Fork a template into your workspace",
		Long: `Create an editable copy (fork) of an existing template in your current workspace.

The forked template can be edited and versioned independently of the original.

EXAMPLES:
  fibe templates fork rails-starter`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			tpl, err := c.ImportTemplates.ForkByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			outputJSON(tpl)
			return nil
		},
	}
}

func tplUploadImageCmd() *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:   "upload-image <id-or-name>",
		Short: "Upload a cover image for a template",
		Long: `Upload a cover image for an import template.

The file is read from disk, base64-encoded, and sent to the server along
with the filename and detected content type.

REQUIRED FLAGS:
  --file    Path to image file (PNG, JPEG, GIF, etc.)

EXAMPLES:
  fibe templates upload-image rails-starter --file logo.png`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if file == "" {
				return fmt.Errorf("required field 'file' not set")
			}
			// #nosec G304 -- file is an explicit local input requested by the CLI user.
			data, err := os.ReadFile(file)
			if err != nil {
				return fmt.Errorf("read image file: %w", err)
			}
			contentType := http.DetectContentType(data)
			params := &fibe.UploadImageParams{
				Filename:    filepath.Base(file),
				ImageData:   base64.StdEncoding.EncodeToString(data),
				ContentType: contentType,
			}
			tpl, err := c.ImportTemplates.UploadImageByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			outputJSON(tpl)
			return nil
		},
	}
	cmd.Flags().StringVar(&file, "file", "", "Path to image file (required)")
	return cmd
}
