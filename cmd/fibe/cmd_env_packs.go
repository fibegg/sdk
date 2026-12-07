package main

import (
	"fmt"
	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
	"strconv"
)

func envPackID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("expected a positive numeric ID")
	}
	return id, nil
}
func envPacksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "env-packs",
		Aliases: []string{"env-pack"},
		Short:   "Manage ENV packs and target attachments",
		Long: `Manage reusable ENV packs and ordered target attachments (Enterprise).

ENV packs store readable key-value environment variables that can be attached
to Playgrounds and job-mode Specs. Use --from-file with JSON or YAML for pack
values and attachment lists. Omitting or passing null for attachments keeps
existing attachments; passing [] detaches every pack. Attachment changes apply
on the next explicit deploy or runtime operation.

SUBCOMMANDS:
  list         List ENV packs
  get <id>     Show an ENV pack and its values
  create       Create an ENV pack
  update <id>  Update an ENV pack
  delete <id>  Delete an ENV pack
  attachments  Manage attachments on a Playground or job-mode Spec`,
	}
	cmd.AddCommand(envPackListCmd(), envPackGetCmd(), envPackCreateCmd(), envPackUpdateCmd(), envPackDeleteCmd(), envPackAttachmentsCmd())
	return cmd
}
func envPackListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List ENV packs in the active workspace",
		Long: `List ENV packs in the active workspace (Enterprise).

EXAMPLES:
  fibe env-packs list`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out, err := newClient().EnvPacks.List(ctx(), &fibe.EnvPackListParams{Page: flagPage, PerPage: flagPerPage})
			if err != nil {
				return err
			}
			outputJSON(out)
			return nil
		}}
}
func envPackGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show an ENV pack and its values",
		Long: `Show an ENV pack and its readable environment variables (Enterprise).

EXAMPLES:
  fibe env-packs get 12`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := envPackID(args[0])
			if err != nil {
				return err
			}
			out, err := newClient().EnvPacks.Get(ctx(), id)
			if err != nil {
				return err
			}
			outputJSON(out)
			return nil
		}}
}
func envPackCreateCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an ENV pack",
		Long: `Create a new ENV pack (Enterprise). Supply pack values via --from-file JSON or YAML.

EXAMPLES:
  fibe env-packs create --name staging-env --from-file env-pack.json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			p := &fibe.EnvPackCreateParams{Env: map[string]string{}}
			if err := applyFromFile(p); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				p.Name = name
			}
			out, err := newClient().EnvPacks.Create(ctx(), p)
			if err != nil {
				return err
			}
			outputJSON(out)
			return nil
		}}
	cmd.Flags().StringVar(&name, "name", "", "Pack name")
	return cmd
}
func envPackUpdateCmd() *cobra.Command {
	var name string
	var version int64
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an ENV pack",
		Long: `Update an existing ENV pack (Enterprise). Supply updated values via --from-file;
empty string values remain empty rather than being omitted.

EXAMPLES:
  fibe env-packs update 12 --version 3 --from-file env-pack.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := envPackID(args[0])
			if err != nil {
				return err
			}
			p := &fibe.EnvPackUpdateParams{}
			if err := applyFromFile(p); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				p.Name = &name
			}
			if cmd.Flags().Changed("version") {
				p.Version = &version
			}
			out, err := newClient().EnvPacks.Update(ctx(), id, p)
			if err != nil {
				return err
			}
			outputJSON(out)
			return nil
		}}
	cmd.Flags().StringVar(&name, "name", "", "Pack name")
	cmd.Flags().Int64Var(&version, "version", 0, "Expected pack version")
	return cmd
}
func envPackDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete an ENV pack",
		Long: `Delete an ENV pack (Enterprise). Previously applied runtime snapshots remain
recoverable while the pack is removed from active use.

EXAMPLES:
  fibe env-packs delete 12 --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := envPackID(args[0])
			if err != nil {
				return err
			}
			if err := confirmDestructive("Delete ENV pack", yes); err != nil {
				return err
			}
			return newClient().EnvPacks.Delete(ctx(), id)
		}}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the deletion prompt")
	return cmd
}
func envPackAttachmentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "attachments",
		Short: "Manage ENV pack attachments on a Playground or job-mode Spec",
		Long: `Inspect and update ordered ENV pack attachments on a Playground or job-mode Spec (Enterprise).

SUBCOMMANDS:
  get <playgrounds|specs> <target-id>               Show attached ENV packs
  set <playgrounds|specs> <target-id>               Replace the ordered attachment list
  reorder <playgrounds|specs> <target-id>           Reorder attached ENV packs
  detach <playgrounds|specs> <target-id> <pack-id>  Detach an ENV pack
  retarget <playgrounds|specs> <target-id> <pack-id> Change target services for an attached ENV pack
  renew <playgrounds|specs> <target-id> <pack-id>   Renew an ENV pack attachment`,
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "get <playgrounds|specs> <target-id>",
		Short: "Show ENV pack attachments on a Playground or job-mode Spec",
		Long: `Show ENV pack attachments on a Playground or job-mode Spec.

EXAMPLES:
  fibe env-packs attachments get playgrounds 42
  fibe env-packs attachments get specs 7`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := envPackID(args[1])
			if err != nil {
				return err
			}
			out, err := newClient().EnvPacks.Attachments(ctx(), args[0], id)
			if err != nil {
				return err
			}
			outputJSON(out)
			return nil
		}})
	cmd.AddCommand(&cobra.Command{
		Use:   "set <playgrounds|specs> <target-id>",
		Short: "Replace ENV pack attachments on a Playground or job-mode Spec",
		Long: `Replace the ordered list of ENV pack attachments on a Playground or job-mode Spec.

Pass the attachment list via --from-file with JSON or YAML containing
{"env_pack_attachments": [...]}. Passing an empty array [] detaches all packs.

EXAMPLES:
  fibe env-packs attachments set playgrounds 42 --from-file attachments.json`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := envPackID(args[1])
			if err != nil {
				return err
			}
			p := &fibe.EnvPackAttachmentsParams{}
			if err := applyFromFile(p); err != nil {
				return err
			}
			out, err := newClient().EnvPacks.ReplaceAttachments(ctx(), args[0], id, p)
			if err != nil {
				return err
			}
			outputJSON(out)
			return nil
		}})
	for _, action := range []string{"reorder", "detach", "retarget", "renew"} {
		cmd.AddCommand(envPackAttachmentActionCmd(action))
	}
	return cmd
}
func envPackAttachmentActionCmd(action string) *cobra.Command {
	var order []int64
	var services []string
	var all bool
	use := action + " <playgrounds|specs> <target-id>"
	argc := 2
	if action != "reorder" {
		use += " <pack-id>"
		argc = 3
	}
	cmd := &cobra.Command{
		Use: use,
		Short: map[string]string{
			"reorder":  "Reorder attached ENV packs on a Playground or job-mode Spec",
			"detach":   "Detach an ENV pack from a Playground or job-mode Spec",
			"retarget": "Change target services for an attached ENV pack",
			"renew":    "Renew an ENV pack attachment on a Playground or job-mode Spec",
		}[action],
		Long: map[string]string{
			"reorder":  "Reorder all attached ENV packs on a Playground or job-mode Spec while preserving other attachment settings.\n\nEXAMPLES:\n  fibe env-packs attachments reorder playgrounds 42 --order 8,3",
			"detach":   "Detach one ENV pack from a Playground or job-mode Spec while preserving all other attachments.\n\nEXAMPLES:\n  fibe env-packs attachments detach playgrounds 42 8",
			"retarget": "Change which Compose services receive an attached ENV pack, while preserving all other attachments.\nPass exactly one of --all-services or --services.\n\nEXAMPLES:\n  fibe env-packs attachments retarget playgrounds 42 8 --services web,worker\n  fibe env-packs attachments retarget playgrounds 42 8 --all-services",
			"renew":    "Renew an ENV pack attachment on a Playground or job-mode Spec.\n\nEXAMPLES:\n  fibe env-packs attachments renew playgrounds 42 8",
		}[action],
		Args: cobra.ExactArgs(argc),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetID, err := envPackID(args[1])
			if err != nil {
				return err
			}
			c := newClient()
			current, err := c.EnvPacks.Attachments(ctx(), args[0], targetID)
			if err != nil {
				return err
			}
			selected := int64(0)
			if argc == 3 {
				selected, err = envPackID(args[2])
				if err != nil {
					return err
				}
			}
			rows := make([]fibe.EnvPackAttachmentInput, 0, len(current.EnvPackAttachments))
			found := false
			for _, row := range current.EnvPackAttachments {
				var names *[]string
				if row.ServiceNames != nil {
					copyNames := append([]string{}, row.ServiceNames...)
					names = &copyNames
				}
				input := fibe.EnvPackAttachmentInput{EnvPackID: row.EnvPackID, ServiceNames: names}
				if row.EnvPackID == selected {
					found = true
					switch action {
					case "renew":
						out, err := c.EnvPacks.RenewGrant(ctx(), args[0], targetID, row.ID)
						if err != nil {
							return err
						}
						outputJSON(out)
						return nil
					case "detach":
						continue
					case "retarget":
						if all == cmd.Flags().Changed("services") {
							return fmt.Errorf("retarget requires exactly one of --all-services or --services")
						}
						if all {
							input.ServiceNames = nil
						} else {
							input.ServiceNames = &services
						}
					}
				}
				rows = append(rows, input)
			}
			if argc == 3 && !found {
				return fmt.Errorf("pack is not attached to this target")
			}
			if action == "reorder" {
				if len(order) != len(rows) {
					return fmt.Errorf("--order must contain each attached pack ID exactly once")
				}
				ordered := make([]fibe.EnvPackAttachmentInput, 0, len(rows))
				seen := map[int64]bool{}
				for _, id := range order {
					if seen[id] {
						return fmt.Errorf("duplicate pack in --order")
					}
					seen[id] = true
					found = false
					for _, row := range rows {
						if row.EnvPackID == id {
							ordered = append(ordered, row)
							found = true
							break
						}
					}
					if !found {
						return fmt.Errorf("--order contains an unattached pack")
					}
				}
				rows = ordered
			}
			out, err := c.EnvPacks.ReplaceAttachments(ctx(), args[0], targetID, &fibe.EnvPackAttachmentsParams{Attachments: &rows})
			if err != nil {
				return err
			}
			outputJSON(out)
			return nil
		}}
	if action == "reorder" {
		cmd.Flags().Int64SliceVar(&order, "order", nil, "Every attached pack ID in the desired order (required, comma-separated)")
	}
	if action == "retarget" {
		cmd.Flags().StringSliceVar(&services, "services", nil, "Target Compose service names (comma-separated; mutually exclusive with --all-services)")
		cmd.Flags().BoolVar(&all, "all-services", false, "Apply to all current and future services (mutually exclusive with --services)")
	}
	return cmd
}
