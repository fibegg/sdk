package mcpserver

import (
	"maps"
	"slices"
	"strings"

	"github.com/fibegg/sdk/internal/resourceschema"
)

func communityFieldHidden(scope, name string) bool {
	switch name {
	case "job_mode", "env_pack_attachments", "trigger_message", "trigger_config", "schedule_config":
		return true
	case "target_type":
		return scope == "compose.validate"
	}
	return false
}

func communityValueHidden(scope, name, rawValue string) bool {
	value := resourceschema.NormalizeResource(rawValue)
	switch name {
	case "provider", "git_provider", "provision_missing_repositories":
		return value == "gitea"
	case "target_type":
		return value == "task" || value == "tasks"
	case "post_apply":
		return value == "trigger_task"
	case "type":
		if scope == "fibe_monitor_list" || scope == "fibe_monitor_follow" {
			for event := range strings.SplitSeq(rawValue, ",") {
				if event = resourceschema.NormalizeResource(event); event == "mutter" || event == "artefact" {
					return true
				}
			}
		}
	case "target":
		return scope == "fibe_logs_follow" && (value == "task" || value == "tasks")
	}
	return false
}

func checkCommunityFields(scope string, payload map[string]any) error {
	keys := slices.Sorted(maps.Keys(payload))
	for _, name := range keys {
		value, _ := payload[name].(string)
		if communityFieldHidden(scope, name) || communityValueHidden(scope, name, value) {
			return unavailable(name)
		}
	}
	return nil
}

func communityResourceSchema(resource, operation string, schema any) any {
	if object, ok := schema.(map[string]any); ok {
		return communitySchema(resource+"."+operation, object)
	}
	return schema
}

func communitySchema(scope string, schema map[string]any) map[string]any {
	out := maps.Clone(schema)
	if properties, ok := schema["properties"].(map[string]any); ok {
		filtered := make(map[string]any, len(properties))
		for name, raw := range properties {
			if !communityFieldHidden(scope, name) {
				filtered[name] = raw
				if property, ok := raw.(map[string]any); ok {
					filtered[name] = communityProperty(scope, name, property)
				}
			}
		}
		out["properties"] = filtered
	}
	if required, ok := schema["required"]; ok {
		out["required"] = filterSchemaStrings(required, func(name string) bool {
			return communityFieldHidden(scope, name)
		})
	}
	if items, ok := schema["items"].(map[string]any); ok {
		out["items"] = communitySchema(scope, items)
	}
	return out
}

func communityProperty(scope, name string, property map[string]any) map[string]any {
	out := communitySchema(scope, property)
	if values, ok := property["enum"]; ok {
		out["enum"] = filterSchemaStrings(values, func(value string) bool {
			return communityValueHidden(scope, name, value)
		})
	}
	if value, ok := property["default"].(string); ok && communityValueHidden(scope, name, value) {
		delete(out, "default")
	}
	if description, ok := property["description"].(string); ok {
		out["description"] = communityDescription(description)
	}
	if name == "provision_missing_repositories" {
		out["description"] = "Provision missing GitHub repositories with github, or use off (default)."
	}
	return out
}

func filterSchemaStrings(raw any, remove func(string) bool) any {
	switch values := raw.(type) {
	case []string:
		return slices.DeleteFunc(slices.Clone(values), remove)
	case []any:
		return slices.DeleteFunc(slices.Clone(values), func(value any) bool {
			s, ok := value.(string)
			return ok && remove(s)
		})
	}
	return raw
}

var communityDescriptions = strings.NewReplacer(
	" or Task logs", " logs",
	" (target=task is Enterprise-only)", "",
	"Playground or Task numeric", "Playground numeric",
	"playground (default) or task (Enterprise-only)", "playground",
	" (message and activity; Enterprise also includes mutter and artefact)", " (message and activity)",
	" (Enterprise also supports mutter, artefact)", "",
	", variables, and job_mode", ", and variables",
	"across Task or Playground recreations", "across Playground recreations",
	"github or gitea (Community supports github only)", "github",
	"gitea or github", "github",
	" Fibe defaults Gitea greenfield repositories to private.", "",
	"Gitea or GitHub", "GitHub",
	"GitHub or Gitea", "GitHub",
	"Specs, Playgrounds, or Tasks", "Specs or Playgrounds",
	"Spec, Playground, or Task", "Spec or Playground",
	", or trigger a fresh Task run", "",
	"Tasks can use trigger_task; normal Playgrounds can use rollout_target or rollout_all.", "Use rollout_target or rollout_all for Playgrounds.",
	"rollout targets or triggered Task completion", "rollout targets",
)

func communityDescription(description string) string {
	return communityDescriptions.Replace(description)
}
