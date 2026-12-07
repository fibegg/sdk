package main

import (
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func specsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "specs",
		Aliases: []string{"spec"},
		Short:   "Manage Specs (service definitions)",
		Long: `Manage Fibe Specs: reusable Docker Compose service definitions.

A Spec defines the Docker Compose configuration, linked Repositories, mounted
files, registry credentials, and deployment settings for Playgrounds and Tasks.

SUBCOMMANDS:
  list                                    List all Specs
  get <id-or-name>                        Show Spec details
  create                                  Create a new Spec
  update <id-or-name>                     Update Spec settings
  delete <id-or-name>                     Delete a Spec
  services <id-or-name>                   List Spec services
  validate-compose                        Validate a Docker Compose YAML
  add-mounted-file <id-or-name>           Attach a mounted file to a Spec
  update-mounted-file <id-or-name>        Update mounted file metadata
  remove-mounted-file <id-or-name>        Remove a mounted file from a Spec
  add-registry-credential <id-or-name>    Attach a Docker registry credential
  remove-registry-credential <id-or-name> Detach a Docker registry credential
  switch-template <id-or-name>            Preview or apply a template switch`,
	}

	cmd.AddCommand(
		psListCmd(), psGetCmd(), psCreateCmd(), psUpdateCmd(),
		psDeleteCmd(), psServicesCmd(), psValidateCmd(),
	)
	if initSpecExtras != nil {
		initSpecExtras(cmd)
	}
	return cmd
}

// initSpecExtras is populated by cmd_specs_extra.go in an init()
// block so the extras ride along without touching this file's main body.
var initSpecExtras func(*cobra.Command)

func psListCmd() *cobra.Command {
	var query, name, sort, createdAfter, createdBefore, jobMode, locked string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all Specs",
		Long: `List all Specs accessible to the authenticated account.

FILTERS:
  -q, --query           Search across name and description (substring match)
  --job-mode            Filter by job mode: true, false
  --locked              Filter by locked state: true, false
  --name                Filter by name (substring match)

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601)
  --created-before      Show items created on or before this date (ISO 8601)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at, name
                        Direction: asc, desc
                        Default: created_at_desc

OUTPUT:
  Columns: ID, NAME, LOCKED, JOB_MODE, PLAYGROUNDS, CREATED
  Use --output json for full details.

EXAMPLES:
  fibe specs list
  fibe specs list -q "web" --job-mode false
  fibe specs list --locked true --sort name_asc -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.SpecListParams{}
			if query != "" {
				params.Q = query
			}
			if jobMode == "true" {
				t := true
				params.JobMode = &t
			} else if jobMode == "false" {
				f := false
				params.JobMode = &f
			}
			if locked == "true" {
				t := true
				params.Locked = &t
			} else if locked == "false" {
				f := false
				params.Locked = &f
			}
			if name != "" {
				params.Name = name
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
			specs, err := c.Specs.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(specs)
				return nil
			}
			headers := []string{"ID", "NAME", "LOCKED", "JOB_MODE", "PLAYGROUNDS", "CREATED"}
			rows := make([][]string, len(specs.Data))
			for i, s := range specs.Data {
				rows[i] = []string{
					fmtInt64Ptr(s.ID), s.Name, fmtBoolPtr(s.Locked),
					fmtBoolPtr(s.JobMode), fmtInt64Ptr(s.PlaygroundCount), fmtTime(s.CreatedAt),
				}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across name and description")
	cmd.Flags().StringVar(&jobMode, "job-mode", "", "Filter by job mode (true/false)")
	cmd.Flags().StringVar(&locked, "locked", "", "Filter by locked state (true/false)")
	cmd.Flags().StringVar(&name, "name", "", "Filter by name (substring)")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc, name_asc)")
	return cmd
}

func psGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id-or-name>",
		Short: "Show Spec details",
		Long: `Get detailed information about a Spec.

Table output prints summary fields. Use --output json or yaml for full details
including services, mounted files, and registry credentials.

EXAMPLES:
  fibe specs get 3
  fibe specs get 3 --output json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			spec, err := c.Specs.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(spec)
				return nil
			}
			fmt.Printf("ID:          %s\n", fmtInt64Ptr(spec.ID))
			fmt.Printf("Name:        %s\n", spec.Name)
			fmt.Printf("Description: %s\n", fmtStr(spec.Description))
			fmt.Printf("Locked:      %s\n", fmtBoolPtr(spec.Locked))
			fmt.Printf("Job Mode:    %s\n", fmtBoolPtr(spec.JobMode))
			fmt.Printf("Playgrounds: %s\n", fmtInt64Ptr(spec.PlaygroundCount))
			return nil
		},
	}
}

func psCreateCmd() *cobra.Command {
	var name, compose, description string
	var persistVolumes, jobMode bool
	var configFlags specConfigFlags

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new Spec",
		Long: `Create a new Spec from a Docker Compose YAML definition.

CONCEPTS:
  - Static services run directly from the Docker Compose YAML.
  - Dynamic services attach a Repository (repository_id) so Fibe builds and
    tracks source commits for that service.
  - Job mode (--job-mode) configures the Spec for one-shot Tasks (Enterprise)
    instead of long-running Playgrounds.
  - Schedule and CI trigger flags automate job-mode Spec runs (Enterprise).

ROUTING NOTES:
  - When zero-downtime deployment is enabled, omit static Compose 'ports:'
    mappings and expose the container port via 'services[X].exposure.port'.
  - Path rules (path_rule) accept Traefik path matchers such as
    PathPrefix('/api') or PathRegexp(...) to share a subdomain across services.
  - Dev servers that validate the Host header (such as Vite or Webpack) need
    allowedHosts configured for the Playground domain.

REQUIRED FLAGS:
  --name              Spec name
  --compose           Docker Compose YAML content or @file path

OPTIONAL FLAGS:
  --description       Spec description
  --persist-volumes   Persist Docker volumes across recreations
  --job-mode          Job-mode Spec used by 'fibe tasks' (Enterprise)

For complex 'services' definitions, use --from-file. Schedule and trigger
configs also accept JSON or YAML through --from-file.

EXAMPLES:
  fibe specs create --name my-spec --compose @docker-compose.yml
  fibe specs create --name api --compose @docker-compose.yml --description "API server"
  fibe specs create --name ci --compose @ci.yml --job-mode
  fibe specs create --name ci --compose @ci.yml --job-mode --trigger-enabled --trigger-repository api --trigger-host ci-runner --trigger-agent-id fixer --trigger-prompt-template @ci-prompt.txt
  fibe specs create -f payload.json` + generateSchemaDoc(&fibe.SpecCreateParams{}),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.SpecCreateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}

			if cmd.Flags().Changed("name") {
				params.Name = name
			}
			if cmd.Flags().Changed("compose") {
				value, err := readTextValue(compose)
				if err != nil {
					return err
				}
				params.BaseComposeYAML = value
			}
			if cmd.Flags().Changed("description") {
				params.Description = &description
			}
			if cmd.Flags().Changed("persist-volumes") {
				params.PersistVolumes = &persistVolumes
			}
			if cmd.Flags().Changed("job-mode") {
				params.JobMode = &jobMode
			}
			if err := applySpecCreateConfigFlags(cmd, params, configFlags); err != nil {
				return err
			}

			if params.BaseComposeYAML == "" && len(rawPayload) > 0 {
				params.BaseComposeYAML = string(rawPayload)
			}

			if params.Name == "" {
				return fmt.Errorf("required field 'name' not set")
			}
			if params.BaseComposeYAML == "" {
				return fmt.Errorf("required field 'compose' not set")
			}

			spec, err := c.Specs.Create(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(spec)
				return nil
			}
			fmt.Printf("Created spec %s (%s)\n", fmtInt64Ptr(spec.ID), spec.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Spec name (required)")
	cmd.Flags().StringVar(&compose, "compose", "", "Docker Compose YAML or @file path (required)")
	cmd.Flags().StringVar(&description, "description", "", "Spec description")
	cmd.Flags().BoolVar(&persistVolumes, "persist-volumes", false, "Persist Docker volumes across recreations")
	cmd.Flags().BoolVar(&jobMode, "job-mode", false, "Job-mode Spec for Tasks (Enterprise)")
	registerSpecConfigFlags(cmd, &configFlags)
	return cmd
}

func psUpdateCmd() *cobra.Command {
	var name, description, baseCompose string
	var persistVolumes, jobMode bool
	var configFlags specConfigFlags

	cmd := &cobra.Command{
		Use:   "update <id-or-name>",
		Short: "Update Spec settings",
		Long: `Update an existing Spec's configuration.

OPTIONAL FLAGS:
  --name              New Spec name
  --description       New description
  --base-compose      New base Docker Compose YAML (use @file to read from disk)
  --persist-volumes   Update persist-volumes setting
  --job-mode          Update job-mode setting

For complex 'services' definitions, use --from-file. Schedule and trigger
configs also accept JSON or YAML through --from-file.

EXAMPLES:
  fibe specs update 42 --name new-name
  fibe specs update 42 --description "Updated description" --persist-volumes
  fibe specs update 42 --base-compose @updated-compose.yml
  fibe specs update 42 --trigger-agent-id fixer --trigger-prompt-template @ci-prompt.txt
  fibe specs update 42 -f updates.yml` + generateSchemaDoc(&fibe.SpecUpdateParams{}),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.SpecUpdateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("description") {
				params.Description = &description
			}
			if cmd.Flags().Changed("base-compose") {
				v, err := readTextValue(baseCompose)
				if err != nil {
					return err
				}
				params.BaseComposeYAML = &v
			}
			if cmd.Flags().Changed("persist-volumes") {
				params.PersistVolumes = &persistVolumes
			}
			if cmd.Flags().Changed("job-mode") {
				params.JobMode = &jobMode
			}
			if err := applySpecUpdateConfigFlags(cmd, c, args[0], params, configFlags); err != nil {
				return err
			}
			spec, err := c.Specs.UpdateByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(spec)
				return nil
			}
			fmt.Printf("Updated spec %s\n", fmtInt64Ptr(spec.ID))
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "New Spec name")
	cmd.Flags().StringVar(&description, "description", "", "New description")
	cmd.Flags().StringVar(&baseCompose, "base-compose", "", "New base Docker Compose YAML (use @file)")
	cmd.Flags().BoolVar(&persistVolumes, "persist-volumes", false, "Update persist-volumes setting")
	cmd.Flags().BoolVar(&jobMode, "job-mode", false, "Update job-mode setting")
	registerSpecConfigFlags(cmd, &configFlags)
	return cmd
}

func psDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id-or-name>",
		Short: "Delete a Spec",
		Long: `Delete a Spec. Fails if active Playgrounds still use this Spec.

EXAMPLES:
  fibe specs delete 3`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if err := c.Specs.DeleteByIdentifier(ctx(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Spec %s deleted\n", args[0])
			return nil
		},
	}
}

func psServicesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "services <id-or-name>",
		Short: "List Spec services",
		Long: `List the services defined in a Spec's Docker Compose configuration.

EXAMPLES:
  fibe specs services 3`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			svcs, err := c.Specs.ServicesByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			outputJSON(svcs)
			return nil
		},
	}
}

func psValidateCmd() *cobra.Command {
	var compose string

	cmd := &cobra.Command{
		Use:   "validate-compose",
		Short: "Validate Docker Compose YAML",
		Long: `Validate a Docker Compose YAML without creating a Spec.

Returns parsed services along with any validation errors and warnings.
Provide YAML via --compose (inline or @file) or via --from-file (-f) with a
compose_yaml field.

REQUIRED FLAGS:
  --compose   Docker Compose YAML content or @file path (or compose_yaml in --from-file)

EXAMPLES:
  fibe specs validate-compose --compose @docker-compose.yml
  fibe specs validate-compose --from-file validation.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.ComposeValidateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("compose") {
				var err error
				params.ComposeYAML, err = readTextValue(compose)
				if err != nil {
					return err
				}
			}
			if params.ComposeYAML == "" {
				return fmt.Errorf("required field 'compose_yaml' not set; use --compose or --from-file")
			}
			result, err := c.Specs.ValidateComposeWithParams(ctx(), params)
			if err != nil {
				return err
			}
			outputJSON(result)
			return nil
		},
	}

	cmd.Flags().StringVar(&compose, "compose", "", "Docker Compose YAML or @path (or compose_yaml in --from-file)")
	return cmd
}
