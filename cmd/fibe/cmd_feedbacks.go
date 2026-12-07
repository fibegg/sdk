package main

import (
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func feedbacksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "feedbacks",
		Aliases: []string{"fb"},
		Short:   "Manage Agent feedback",
		Long: `Manage feedback attached to Agent outputs (Enterprise).

Feedback captures user annotations on Agent Artefacts and Mutters, including
text selections, comments, and surrounding context.

SUBCOMMANDS:
  list <agent-id-or-name>          List feedbacks
  get <agent-id-or-name> <id>      Show feedback details
  create <agent-id-or-name>        Create feedback
  delete <agent-id-or-name> <id>   Delete feedback`,
	}
	cmd.AddCommand(fbListCmd(), fbGetCmd(), fbCreateCmd(), fbDeleteCmd())
	return cmd
}

func fbListCmd() *cobra.Command {
	var query, sourceType, sourceID, playground, createdAfter, createdBefore, sort string
	cmd := &cobra.Command{
		Use: "list <agent-id-or-name>", Short: "List Agent feedbacks", Args: cobra.ExactArgs(1),
		Long: `List feedbacks for an Agent (Enterprise).

FILTERS:
  -q, --query           Search across comment, selected_text, and context (substring match)
  --source-type         Filter by source type (Artefact, AgentMutter)
  --source-id           Filter by source ID (exact match)
  --playground          Filter by Playground ID or name

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601)
  --created-before      Show items created on or before this date (ISO 8601)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at
                        Direction: asc, desc
                        Default: created_at_desc

EXAMPLES:
  fibe feedbacks list my-agent
  fibe feedbacks list my-agent -q "bug" --source-type Artefact
  fibe feedbacks list my-agent --playground 42 -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.FeedbackListParams{}
			if query != "" {
				params.Query = query
			}
			if sourceType != "" {
				params.SourceType = sourceType
			}
			if sourceID != "" {
				params.SourceID = sourceID
			}
			if playground != "" {
				params.PlaygroundID = playground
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
			fbs, err := c.Feedbacks.ListByAgentIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			outputJSON(fbs)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across comment, selected_text, and context")
	cmd.Flags().StringVar(&sourceType, "source-type", "", "Filter by source type (Artefact, AgentMutter)")
	cmd.Flags().StringVar(&sourceID, "source-id", "", "Filter by source ID")
	cmd.Flags().StringVar(&playground, "playground", "", "Filter by Playground ID or name")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc)")
	return cmd
}

func fbGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <agent-id-or-name> <id>", Short: "Show feedback details", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			id, err := positiveInputID(args[1], "id")
			if err != nil {
				return err
			}
			fb, err := c.Feedbacks.GetByAgentIdentifier(ctx(), args[0], id)
			if err != nil {
				return err
			}
			outputJSON(fb)
			return nil
		},
	}
}

func fbCreateCmd() *cobra.Command {
	var sourceType, comment string
	cmd := &cobra.Command{
		Use: "create <agent-id-or-name>", Short: "Create feedback", Args: cobra.ExactArgs(1),
		Long: `Create feedback attached to an Agent Artefact or Mutter (Enterprise).

Supports --from-file with JSON or YAML for full annotation fields
(source_type, source_id, selection_start, selection_end, selected_text,
comment, line_text, context, and playground_id).

REQUIRED FLAGS:
  --source-type  Feedback source type (Artefact or AgentMutter; or set in --from-file)

OPTIONAL FLAGS:
  --comment      Feedback comment text (required by the server; may also be set in --from-file)

EXAMPLES:
  fibe feedbacks create my-agent --from-file feedback.json
  fibe feedbacks create my-agent --from-file feedback.json --comment "Clarify retry logic"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.FeedbackCreateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("source-type") {
				params.SourceType = sourceType
			}
			if cmd.Flags().Changed("comment") {
				params.Comment = &comment
			}

			if params.SourceType == "" {
				return fmt.Errorf("required field 'source-type' not set")
			}

			fb, err := c.Feedbacks.CreateByAgentIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			fmt.Printf("Created feedback %s\n", fmtInt64Ptr(fb.ID))
			return nil
		},
	}
	cmd.Flags().StringVar(&sourceType, "source-type", "", "Source type: Artefact or AgentMutter (required unless set in --from-file)")
	cmd.Flags().StringVar(&comment, "comment", "", "Feedback comment text")
	return cmd
}

func fbDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <agent-id-or-name> <id>", Short: "Delete feedback", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			id, err := positiveInputID(args[1], "id")
			if err != nil {
				return err
			}
			if err := c.Feedbacks.DeleteByAgentIdentifier(ctx(), args[0], id); err != nil {
				return err
			}
			fmt.Printf("Feedback %d deleted\n", id)
			return nil
		},
	}
}
