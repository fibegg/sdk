package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/resourceschema"
	"github.com/mark3labs/mcp-go/mcp"
)

type templateChangeArgs struct {
	TargetType                   string                          `json:"target_type"`
	TargetIdentifier             string                          `json:"target_id_or_name"`
	Mode                         string                          `json:"mode"`
	ChangeType                   string                          `json:"change_type"`
	BaseVersionID                int64                           `json:"base_version_id,omitempty"`
	TargetTemplateVersionID      int64                           `json:"target_template_version_id,omitempty"`
	Patches                      []fibe.TemplatePatchEdit        `json:"patches,omitempty"`
	Edits                        []fibe.TemplatePatchEdit        `json:"edits,omitempty"`
	TemplateBody                 string                          `json:"template_body,omitempty"`
	TemplateBodyPath             string                          `json:"template_body_path,omitempty"`
	Changelog                    string                          `json:"changelog,omitempty"`
	Public                       *bool                           `json:"public,omitempty"`
	SwitchVariables              map[string]any                  `json:"switch_variables,omitempty"`
	RegenerateVariables          []string                        `json:"regenerate_variables,omitempty"`
	ConfirmWarnings              bool                            `json:"confirm_warnings,omitempty"`
	PostApply                    string                          `json:"post_apply,omitempty"`
	Wait                         bool                            `json:"wait,omitempty"`
	WaitTimeoutSeconds           int64                           `json:"wait_timeout_seconds,omitempty"`
	DiagnoseOnFailure            *bool                           `json:"diagnose_on_failure,omitempty"`
	ResponseMode                 string                          `json:"response_mode,omitempty"`
	ProvisionMissingRepositories string                          `json:"provision_missing_repositories,omitempty"`
	ProvisionPrivate             *bool                           `json:"provision_private,omitempty"`
	ProvisionInputs              []fibe.ProvisionRepositoryInput `json:"provision_inputs,omitempty"`
	ReuseExistingRepositories    bool                            `json:"reuse_existing_repositories,omitempty"`
}

type templateChangeTarget struct {
	templateID   int64
	specID       *int64
	playgroundID *int64
	hostID       *int64
	jobMode      bool
	baseVersion  int64
}

const templateChangeToolName = "fibe_templates_change"

func (s *Server) registerTemplateChangeTools() {
	s.registerTemplateChangeTool(templateChangeToolName, true)
}

func (s *Server) registerTemplateChangeTool(name string, hidden bool) {
	schema, _, _, _ := resourceschema.SchemaFor("template", "change")
	inputSchema, _ := schema.(map[string]any)
	description := "[MODE:BROWNFIELD] Advanced template change tool: preview or apply template patches or full-body replacements (creating a new template version), switch Specs, Playgrounds, or Tasks to existing template versions, and optionally roll out or trigger a fresh Task run. Requires confirm: true in apply mode unless the MCP server runs with --yolo."
	s.addTool(&toolImpl{
		name:        name,
		routes:      templateChangeRoutes,
		description: description,
		tier:        tierBrownfield,
		hidden:      hidden,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			if _, _, err := resourceschema.ValidatePayload("template", "change", args); err != nil {
				return nil, err
			}
			if argString(args, "mode") == "apply" && !s.cfg.Yolo && !yoloFromContext(ctx) && !argBool(args, "confirm") {
				return nil, &confirmRequiredError{tool: name}
			}
			var in templateChangeArgs
			if err := bindArgs(args, &in); err != nil {
				return nil, err
			}
			return runTemplateChange(ctx, c, &in)
		},
	}, mcp.NewTool(name,
		mcp.WithDescription(description),
		withRawInputSchema(inputSchema),
	))
}

func runTemplateChange(ctx context.Context, c *fibe.Client, in *templateChangeArgs) (any, error) {
	if err := normalizeTemplateChangeArgs(in); err != nil {
		return nil, err
	}
	target, err := resolveTemplateChangeTarget(ctx, c, in)
	if err != nil {
		return nil, err
	}
	if err := validateTemplateChangeCombination(in, target); err != nil {
		return nil, err
	}
	switch in.ChangeType {
	case "switch_existing":
		return runTemplateChangeSwitch(ctx, c, in, target)
	case "patch", "overwrite":
		return runTemplateChangePatch(ctx, c, in, target)
	default:
		return nil, fmt.Errorf("unsupported change_type %q", in.ChangeType)
	}
}

func normalizeTemplateChangeArgs(in *templateChangeArgs) error {
	if in.TargetType == "" {
		return fmt.Errorf("required field 'target_type' not set")
	}
	in.TargetIdentifier = strings.TrimSpace(in.TargetIdentifier)
	if in.TargetIdentifier == "" {
		return fmt.Errorf("required field 'target_id_or_name' not set")
	}
	if in.Mode == "" {
		return fmt.Errorf("required field 'mode' not set")
	}
	if in.Mode != "preview" && in.Mode != "apply" {
		return fmt.Errorf("mode must be preview or apply")
	}
	if in.ChangeType == "" {
		return fmt.Errorf("required field 'change_type' not set")
	}
	if in.PostApply == "" {
		in.PostApply = "none"
	}
	if in.ResponseMode == "" {
		in.ResponseMode = "summary"
	}
	if in.ResponseMode != "summary" && in.ResponseMode != "full" {
		return fmt.Errorf("response_mode must be summary or full")
	}
	if in.WaitTimeoutSeconds <= 0 {
		in.WaitTimeoutSeconds = 180
	}
	return nil
}

func resolveTemplateChangeTarget(ctx context.Context, c *fibe.Client, in *templateChangeArgs) (*templateChangeTarget, error) {
	target := &templateChangeTarget{baseVersion: in.BaseVersionID}
	switch in.TargetType {
	case "template":
		tpl, err := c.ImportTemplates.GetByIdentifier(ctx, in.TargetIdentifier)
		if err != nil {
			return nil, err
		}
		if tpl.ID == nil || *tpl.ID <= 0 {
			return nil, fmt.Errorf("template %s has no id", in.TargetIdentifier)
		}
		target.templateID = *tpl.ID
		if target.baseVersion == 0 && tpl.LatestVersionID != nil {
			target.baseVersion = *tpl.LatestVersionID
		}
	case "spec":
		ps, err := c.Specs.GetByIdentifier(ctx, in.TargetIdentifier)
		if err != nil {
			return nil, err
		}
		fillTemplateChangeTargetFromSpec(target, ps)
	case "playground":
		pg, err := c.Playgrounds.GetByIdentifier(ctx, in.TargetIdentifier)
		if err != nil {
			return nil, err
		}
		target.playgroundID = &pg.ID
		target.hostID = pg.HostID
		target.jobMode = pg.JobMode
		if pg.SpecID == nil || *pg.SpecID <= 0 {
			return nil, fmt.Errorf("%s %s has no spec_id", in.TargetType, in.TargetIdentifier)
		}
		ps, err := c.Specs.Get(ctx, *pg.SpecID)
		if err != nil {
			return nil, err
		}
		fillTemplateChangeTargetFromSpec(target, ps)
		target.jobMode = target.jobMode || boolPtrValue(ps.JobMode)
	case "task":
		pg, err := c.Tasks.GetByIdentifier(ctx, in.TargetIdentifier)
		if err != nil {
			return nil, err
		}
		target.playgroundID = &pg.ID
		target.hostID = pg.HostID
		target.jobMode = pg.JobMode
		if pg.SpecID == nil || *pg.SpecID <= 0 {
			return nil, fmt.Errorf("%s %s has no spec_id", in.TargetType, in.TargetIdentifier)
		}
		ps, err := c.Specs.Get(ctx, *pg.SpecID)
		if err != nil {
			return nil, err
		}
		fillTemplateChangeTargetFromSpec(target, ps)
		target.jobMode = target.jobMode || boolPtrValue(ps.JobMode)
		if !target.jobMode {
			return nil, fmt.Errorf("target_type task requires a job-mode playground or spec")
		}
	default:
		return nil, fmt.Errorf("unsupported target_type %q", in.TargetType)
	}
	if in.BaseVersionID > 0 {
		target.baseVersion = in.BaseVersionID
	}
	if target.templateID <= 0 && in.ChangeType != "switch_existing" {
		return nil, fmt.Errorf("target does not resolve to a source template")
	}
	if target.baseVersion <= 0 && in.ChangeType != "switch_existing" {
		return nil, fmt.Errorf("base_version_id is required because it could not be inferred from target")
	}
	return target, nil
}

func fillTemplateChangeTargetFromSpec(target *templateChangeTarget, ps *fibe.Spec) {
	if ps.ID != nil {
		target.specID = ps.ID
	}
	target.jobMode = target.jobMode || boolPtrValue(ps.JobMode)
	if target.baseVersion == 0 && ps.SourceTemplateVersionID != nil {
		target.baseVersion = *ps.SourceTemplateVersionID
	}
	if ps.SourceTemplate != nil && ps.SourceTemplate.ID != nil {
		target.templateID = *ps.SourceTemplate.ID
	}
	if target.templateID == 0 && ps.SourceTemplateVersion != nil && ps.SourceTemplateVersion.Template != nil && ps.SourceTemplateVersion.Template.ID != nil {
		target.templateID = *ps.SourceTemplateVersion.Template.ID
	}
}

func validateTemplateChangeCombination(in *templateChangeArgs, target *templateChangeTarget) error {
	switch in.PostApply {
	case "none", "rollout_target", "rollout_all", "trigger_task":
	default:
		return fmt.Errorf("post_apply must be none, rollout_target, rollout_all, or trigger_task")
	}
	if in.TargetType == "template" && in.PostApply != "none" {
		return fmt.Errorf("target_type template only supports post_apply=none")
	}
	if in.PostApply == "trigger_task" && !target.jobMode {
		return fmt.Errorf("post_apply=trigger_task requires a task or job-mode spec")
	}
	if (in.PostApply == "rollout_target" || in.PostApply == "rollout_all") && target.jobMode {
		return fmt.Errorf("job-mode tasks cannot be rolled out; use post_apply=trigger_task")
	}
	if in.PostApply == "rollout_target" && target.playgroundID == nil {
		return fmt.Errorf("post_apply=rollout_target requires target_type playground")
	}
	if in.ChangeType == "switch_existing" && in.TargetTemplateVersionID <= 0 {
		return fmt.Errorf("target_template_version_id is required for switch_existing")
	}
	if in.ChangeType == "switch_existing" && target.specID == nil {
		return fmt.Errorf("switch_existing requires target_type spec, playground, or task")
	}
	if in.ChangeType == "patch" && len(in.Patches) == 0 && len(in.Edits) == 0 {
		return fmt.Errorf("patch change_type requires patches or edits")
	}
	if in.TemplateBody != "" && in.TemplateBodyPath != "" {
		return fmt.Errorf("template_body cannot be combined with template_body_path")
	}
	if in.ChangeType == "overwrite" && in.TemplateBody == "" && in.TemplateBodyPath == "" {
		return fmt.Errorf("overwrite change_type requires template_body or template_body_path")
	}
	return nil
}

func runTemplateChangeSwitch(ctx context.Context, c *fibe.Client, in *templateChangeArgs, target *templateChangeTarget) (any, error) {
	params := &fibe.SpecTemplateVersionSwitchParams{
		TargetTemplateVersionID:      in.TargetTemplateVersionID,
		Variables:                    in.SwitchVariables,
		RegenerateVariables:          in.RegenerateVariables,
		ConfirmWarnings:              in.ConfirmWarnings,
		RolloutMode:                  rolloutModeForPostApply(in.PostApply),
		TargetPlaygroundID:           target.playgroundID,
		ResponseMode:                 in.ResponseMode,
		ProvisionMissingRepositories: in.ProvisionMissingRepositories,
		ProvisionPrivate:             in.ProvisionPrivate,
		ProvisionInputs:              in.ProvisionInputs,
		ReuseExistingRepositories:    in.ReuseExistingRepositories,
	}
	if in.Mode == "preview" {
		return c.Specs.PreviewTemplateVersionSwitch(ctx, *target.specID, params)
	}
	result, err := c.Specs.SwitchTemplateVersion(ctx, *target.specID, params)
	if err != nil {
		return nil, err
	}
	if err := fibe.VerifyTemplateVersionSwitchResult(result, in.TargetTemplateVersionID); err != nil {
		return nil, err
	}
	out := map[string]any{"result": result}
	if err := runTemplateChangePostApply(ctx, c, in, target, out, rolloutIDsFromAny(result)); err != nil {
		return nil, err
	}
	return out, nil
}

func runTemplateChangePatch(ctx context.Context, c *fibe.Client, in *templateChangeArgs, target *templateChangeTarget) (any, error) {
	body := in.TemplateBody
	if in.ChangeType == "overwrite" && body == "" {
		read, err := readInlineOrPathTextArg(map[string]any{"template_body_path": in.TemplateBodyPath}, "template_body", "template_body_path")
		if err != nil {
			return nil, err
		}
		body = read
	}
	params := &fibe.TemplateVersionPatchParams{
		BaseVersionID:       target.baseVersion,
		TemplateBody:        body,
		Patches:             in.Patches,
		Edits:               in.Edits,
		Public:              in.Public,
		TargetSpecID:        target.specID,
		TargetPlaygroundID:  target.playgroundID,
		RolloutMode:         rolloutModeForPostApply(in.PostApply),
		SwitchVariables:     in.SwitchVariables,
		RegenerateVariables: in.RegenerateVariables,
		ConfirmWarnings:     &in.ConfirmWarnings,
		ResponseMode:        in.ResponseMode,
	}
	if in.Changelog != "" {
		params.Changelog = &in.Changelog
	}
	if in.Mode == "preview" {
		return c.ImportTemplates.PatchPreview(ctx, target.templateID, params)
	}
	autoSwitch := target.specID != nil
	params.AutoSwitch = &autoSwitch
	result, err := c.ImportTemplates.PatchCreate(ctx, target.templateID, params)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"result": result}
	if err := runTemplateChangePostApply(ctx, c, in, target, out, rolloutIDsFromPatchResult(result)); err != nil {
		return nil, err
	}
	return out, nil
}

func runTemplateChangePostApply(ctx context.Context, c *fibe.Client, in *templateChangeArgs, target *templateChangeTarget, out map[string]any, rolloutIDs []int64) error {
	if in.PostApply == "trigger_task" {
		if target.specID == nil {
			return fmt.Errorf("cannot trigger task without spec_id")
		}
		task, err := c.Tasks.Trigger(ctx, &fibe.TaskTriggerParams{SpecID: *target.specID, HostID: target.hostID})
		if err != nil {
			return err
		}
		out["triggered_task"] = task
		if in.Wait {
			result := waitForSingleTemplatePatchRollout(ctx, c, task.ID, time.Duration(in.WaitTimeoutSeconds)*time.Second)
			out["wait_results"] = []map[string]any{result}
			if diagnoseTemplateChange(in) && result["success"] != true {
				refresh := true
				debug, err := c.Playgrounds.DebugWithParams(ctx, task.ID, &fibe.PlaygroundDebugParams{Mode: "summary", Refresh: &refresh, LogsTail: 50})
				if err != nil {
					out["diagnostics"] = map[string]any{fmt.Sprintf("%d", task.ID): map[string]any{"error": err.Error()}}
				} else {
					out["diagnostics"] = map[string]any{fmt.Sprintf("%d", task.ID): debug}
				}
			}
		}
		return nil
	}
	if in.Wait && len(rolloutIDs) > 0 {
		waitResults, diagnostics := waitForTemplatePatchRollouts(ctx, c, rolloutIDs, time.Duration(in.WaitTimeoutSeconds)*time.Second, diagnoseTemplateChange(in))
		out["wait_results"] = waitResults
		if len(diagnostics) > 0 {
			out["diagnostics"] = diagnostics
		}
	}
	return nil
}

func rolloutModeForPostApply(postApply string) string {
	switch postApply {
	case "rollout_target":
		return "target"
	case "rollout_all":
		return "all"
	default:
		return "none"
	}
}

func diagnoseTemplateChange(in *templateChangeArgs) bool {
	if in.DiagnoseOnFailure == nil {
		return true
	}
	return *in.DiagnoseOnFailure
}

func boolPtrValue(v *bool) bool {
	return v != nil && *v
}

func rolloutIDsFromAny(v any) []int64 {
	var m map[string]any
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil
	}
	plan, ok := m["playground_rollout_plan"].(map[string]any)
	if !ok {
		return nil
	}
	return anyInt64Slice(plan["rollout"])
}
