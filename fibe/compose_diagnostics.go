package fibe

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// Both label syntaxes use the same names and value rules. Resolve them from
// the selected edition's schema only after validation fails.
type composeLabelRules map[string]struct {
	Ref string `json:"$ref"`
}

func validationErrorMessages(err error, doc any, schema []byte) []string {
	root, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return []string{err.Error()}
	}
	var metadata struct {
		Defs struct {
			LabelsObject struct {
				Properties composeLabelRules `json:"properties"`
			} `json:"labelsObject"`
		} `json:"$defs"`
	}
	// A custom schema without Fibe definitions still gets field diagnostics.
	_ = json.Unmarshal(schema, &metadata)
	rules := metadata.Defs.LabelsObject.Properties
	var messages []string
	var visit func(*jsonschema.ValidationError, []string)
	visit = func(e *jsonschema.ValidationError, parent []string) {
		loc := e.InstanceLocation
		// propertyNames validates a standalone key and loses the parent path.
		if prop, ok := e.ErrorKind.(*kind.PropertyNames); ok {
			if isServiceLabels(parent) {
				messages = append(messages, unknownLabel(parent[1], prop.Property))
			} else {
				messages = append(messages, fmt.Sprintf("%s: invalid property '%s'", composePointer(parent), prop.Property))
			}
			return
		}
		if len(loc) == 4 && isServiceLabels(loc[:3]) {
			if msg := rules.diagnostic(doc, loc[1], loc[3]); msg != "" {
				messages = append(messages, msg)
				return
			}
		}
		switch e.ErrorKind.(type) {
		case *kind.AnyOf, *kind.OneOf:
			// A union can have dozens of incompatible alternatives for one field.
			// Prefer a field-specific problem over errors from unrelated branches.
			details := false
			for _, cause := range e.Causes {
				for len(cause.Causes) == 1 {
					if _, ref := cause.ErrorKind.(*kind.Reference); !ref {
						break
					}
					cause = cause.Causes[0]
				}
				_, keyError := cause.ErrorKind.(*kind.PropertyNames)
				if keyError || len(cause.InstanceLocation) > len(loc) {
					visit(cause, loc)
					details = true
				}
			}
			if details {
				return
			}
		default:
			if len(e.Causes) > 0 {
				for _, cause := range e.Causes {
					visit(cause, loc)
				}
				return
			}
		}
		messages = append(messages, composePointer(loc)+": "+composeConstraint(e))
	}
	visit(root, nil)
	slices.Sort(messages)
	return slices.Compact(messages)
}

func isServiceLabels(loc []string) bool {
	return len(loc) == 3 && loc[0] == "services" && loc[2] == "labels"
}

func unknownLabel(service, key string) string {
	key, _, _ = strings.Cut(key, "=")
	return fmt.Sprintf("Service '%s': unknown label '%s'", service, key)
}

func (rules composeLabelRules) diagnostic(doc any, service, field string) string {
	root, _ := doc.(map[string]any)
	services, _ := root["services"].(map[string]any)
	config, _ := services[service].(map[string]any)
	if list, ok := config["labels"].([]any); ok {
		i, err := strconv.Atoi(field)
		if err != nil || i < 0 || i >= len(list) {
			return ""
		}
		item, _ := list[i].(string)
		field, _, _ = strings.Cut(item, "=")
	}
	if !strings.HasPrefix(field, "fibe.gg/") || len(rules) == 0 {
		return ""
	}
	rule, known := rules[field]
	if !known {
		return unknownLabel(service, field)
	}
	constraint := map[string]string{
		"booleanLabel":         "must be true or false",
		"portLabel":            "must be a port number from 1 to 65535",
		"visibilityLabel":      "must be internal or external",
		"durationLabel":        "must be a duration in ms, s or m",
		"positiveIntegerLabel": "must be a positive integer",
		"httpPathLabel":        "must be a path starting with /",
	}[strings.TrimPrefix(rule.Ref, "#/$defs/")]
	if constraint == "" {
		constraint = "has an invalid value"
	}
	return fmt.Sprintf("Service '%s': '%s' %s", service, field, constraint)
}

func composePointer(loc []string) string {
	escaped := make([]string, len(loc))
	for i, token := range loc {
		escaped[i] = strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
	}
	return "/" + strings.Join(escaped, "/")
}

// Only render schema constraints. Many library messages quote the input value.
func composeConstraint(e *jsonschema.ValidationError) string {
	switch k := e.ErrorKind.(type) {
	case *kind.Type:
		return "expected " + strings.Join(k.Want, " or ")
	case *kind.Required:
		return "missing required property '" + strings.Join(k.Missing, "', '") + "'"
	case *kind.AdditionalProperties:
		return "unknown property '" + strings.Join(k.Properties, "', '") + "'"
	case *kind.AnyOf, *kind.OneOf:
		return "does not match any allowed format"
	case *kind.Minimum:
		return "must be at least " + k.Want.RatString()
	case *kind.Maximum:
		return "must be at most " + k.Want.RatString()
	case *kind.Enum, *kind.Const, *kind.MinItems, *kind.MaxItems, *kind.MinLength, *kind.MaxLength:
		return e.BasicOutput().Error.String()
	}
	return "invalid value for schema constraint " + strings.Join(e.ErrorKind.KeywordPath(), "/")
}
