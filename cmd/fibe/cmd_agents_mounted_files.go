package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func agAddMountedFileCmd() *cobra.Command {
	var filePath, mountPath string
	var artefactID int64
	var targetServices []string
	var readOnly bool
	cmd := &cobra.Command{
		Use:   "add-mounted-file <id-or-name>",
		Short: "Attach a file or Artefact snapshot to an Agent",
		Long: `Attach a mounted file to an Agent.

Use --file to upload a local file, or --artefact-id to snapshot an existing
Library Artefact (Enterprise). Pass exactly one of --file or --artefact-id.

REQUIRED FLAGS:
  --file          Local file to upload (mutually exclusive with --artefact-id)
  --artefact-id   Library Artefact ID to snapshot (Enterprise; mutually exclusive with --file)
  --mount-path    Target path inside the Agent container

OPTIONAL FLAGS:
  --services      Comma-separated target service names
  --readonly      Mount file as read-only (default: true)

EXAMPLES:
  fibe agents add-mounted-file my-agent --file ./prod.env --mount-path '%{agent_data}/.env'
  fibe agents add-mounted-file my-agent --artefact-id 123 --mount-path '%{workspace}/docs/context.md'`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if filePath == "" && artefactID == 0 {
				return fmt.Errorf("one of --file or --artefact-id is required")
			}
			if filePath != "" && artefactID != 0 {
				return fmt.Errorf("use only one of --file or --artefact-id")
			}
			readOnlyPtr := &readOnly
			p := &fibe.MountedFileParams{MountPath: mountPath, TargetServices: targetServices, ReadOnly: readOnlyPtr}
			c := newClient()
			var agent *fibe.Agent
			var err error
			if artefactID != 0 {
				agent, err = c.Agents.AddMountedFileFromArtefactByIdentifier(ctx(), args[0], artefactID, p)
			} else {
				// #nosec G304 -- filePath is an explicit mounted-file source requested by the CLI user.
				data, readErr := os.ReadFile(filePath)
				if readErr != nil {
					return fmt.Errorf("read %s: %w", filePath, readErr)
				}
				agent, err = c.Agents.AddMountedFileByIdentifier(ctx(), args[0], bytes.NewReader(data), filepath.Base(filePath), p)
			}
			if err != nil {
				return err
			}
			outputJSON(agent)
			return nil
		},
	}
	cmd.Flags().StringVar(&filePath, "file", "", "Local file path to upload (use either --file or --artefact-id)")
	cmd.Flags().Int64Var(&artefactID, "artefact-id", 0, "Library Artefact ID to snapshot (Enterprise; mutually exclusive with --file)")
	cmd.Flags().StringVar(&mountPath, "mount-path", "", "Target path inside the Agent container (e.g. %{agent_data}/.env)")
	cmd.Flags().StringSliceVar(&targetServices, "services", nil, "Comma-separated target service names")
	cmd.Flags().BoolVar(&readOnly, "readonly", true, "Mount file as read-only")
	return cmd
}

func agUpdateMountedFileCmd() *cobra.Command {
	var filename, mountPath string
	var targetServices []string
	var readOnly bool
	cmd := &cobra.Command{
		Use:   "update-mounted-file <id-or-name>",
		Short: "Update an Agent mounted file",
		Long: `Update metadata on an existing Agent mounted file.

REQUIRED FLAGS:
  --filename     Existing mounted filename

OPTIONAL FLAGS:
  --mount-path   New target path inside the Agent container
  --services     Comma-separated target service names
  --readonly     Mount file as read-only

EXAMPLES:
  fibe agents update-mounted-file my-agent --filename prod.env --mount-path '%{agent_data}/config/prod.env'`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if filename == "" {
				return fmt.Errorf("required flag --filename not set")
			}
			p := &fibe.MountedFileUpdateParams{Filename: filename, MountPath: mountPath, TargetServices: targetServices}
			if cmd.Flags().Changed("readonly") {
				p.ReadOnly = &readOnly
			}
			agent, err := newClient().Agents.UpdateMountedFileByIdentifier(ctx(), args[0], p)
			if err != nil {
				return err
			}
			outputJSON(agent)
			return nil
		},
	}
	cmd.Flags().StringVar(&filename, "filename", "", "Existing mounted filename (required)")
	cmd.Flags().StringVar(&mountPath, "mount-path", "", "New target path inside the Agent container")
	cmd.Flags().StringSliceVar(&targetServices, "services", nil, "Comma-separated target service names")
	cmd.Flags().BoolVar(&readOnly, "readonly", true, "Mount file as read-only")
	return cmd
}

func agRemoveMountedFileCmd() *cobra.Command {
	var filename string
	cmd := &cobra.Command{
		Use:   "remove-mounted-file <id-or-name>",
		Short: "Remove an Agent mounted file",
		Long: `Remove a mounted file from an Agent.

REQUIRED FLAGS:
  --filename   Mounted filename to remove

EXAMPLES:
  fibe agents remove-mounted-file my-agent --filename prod.env`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if filename == "" {
				return fmt.Errorf("required flag --filename not set")
			}
			agent, err := newClient().Agents.RemoveMountedFileByIdentifier(ctx(), args[0], filename)
			if err != nil {
				return err
			}
			outputJSON(agent)
			return nil
		},
	}
	cmd.Flags().StringVar(&filename, "filename", "", "Mounted filename to remove (required)")
	return cmd
}
