package main

import "github.com/spf13/cobra"

func localCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "local",
		Short: "Explore local Fibe resources on this machine",
		Long: `Explore local Fibe resources without calling the Fibe API.

SUBCOMMANDS:
  playgrounds    Inspect and link local Playgrounds
  conversations  Explore local Codex and Claude conversations
  paths          Inspect local path configuration

EXAMPLES:
  fibe local playgrounds info --view names
  fibe local conversations list
  fibe local conversations get <uuid> --chat`,
	}

	cmd.AddCommand(
		localPlaygroundsCmd(),
		localConversationsCmd(),
		localPathsCmd(),
	)

	return cmd
}
