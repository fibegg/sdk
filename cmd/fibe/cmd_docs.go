package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func docsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "docs",
		Short: "Print full CLI help for every visible command",
		Long: `Print the complete --help output for every visible CLI command in one pass.

Useful for generating documentation or piping into search tools. Each command
is preceded by a section banner; hidden commands, "help", and "docs" itself
are omitted.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return walkCommands(cmd.Root(), os.Stdout)
		},
	}
}

func walkCommands(cmd *cobra.Command, w io.Writer) error {
	fmt.Fprintf(w, "\n%s\n%s\n%s\n\n",
		strings.Repeat("=", 80),
		cmd.CommandPath(),
		strings.Repeat("=", 80))

	cmd.SetOut(w)
	if err := cmd.Help(); err != nil {
		return err
	}

	// Recurse into children, skipping:
	// - hidden commands (aliases etc)
	// - "help" (built-in, excludes itself)
	// - "docs" (this command: avoid self-inclusion)
	for _, child := range cmd.Commands() {
		if child.Hidden || child.Name() == "help" || child.Name() == "docs" {
			continue
		}
		if err := walkCommands(child, w); err != nil {
			return err
		}
	}
	return nil
}
