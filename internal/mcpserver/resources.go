package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/fibegg/sdk/internal/resourceschema"
	"github.com/mark3labs/mcp-go/mcp"
)

// registerStaticResources wires the fixed URIs whose content doesn't depend
// on path parameters: fibe://me, fibe://status, fibe://pipeline/schema.
func (s *Server) registerStaticResources() {
	s.mcp.AddResource(mcp.NewResource(
		"fibe://me",
		"Authenticated user",
		mcp.WithResourceDescription("Profile of the API key currently in use. Fetches /api/me and returns the JSON."),
		mcp.WithMIMEType("application/json"),
	), func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		c, err := s.resolveClient(ctx)
		if err != nil {
			return nil, err
		}
		me, err := c.APIKeys.Me(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResource(req.Params.URI, me), nil
	})

	s.mcp.AddResource(mcp.NewResource(
		"fibe://status",
		"Account status dashboard",
		mcp.WithResourceDescription("Resource counts for the current account or Team, plus quotas and rate limits where available."),
		mcp.WithMIMEType("application/json"),
	), func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		c, err := s.resolveClient(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.sessionManifest(ctx).require("status", "StatusService.Get"); err != nil {
			return nil, err
		}
		st, err := c.Status.Get(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResource(req.Params.URI, st), nil
	})

	// fibe://schema: all schemas at once
	s.mcp.AddResource(mcp.NewResource(
		"fibe://schema",
		"All JSON Schema hints",
		mcp.WithResourceDescription("The full Fibe resource schema registry, including list, get, delete, watch, and mutation schemas."),
		mcp.WithMIMEType("application/json"),
	), func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		manifest := s.sessionManifest(ctx)
		return jsonResource(req.Params.URI, manifest.schemaNotice(manifest.schemaRegistry())), nil
	})

	// fibe://pipeline/schema: how to write a fibe_pipeline request
	s.mcp.AddResource(mcp.NewResource(
		"fibe://pipeline/schema",
		"fibe_pipeline DSL reference",
		mcp.WithResourceDescription("Envelope format for fibe_pipeline: steps, parallel, for_each, return projection, and JSONPath bindings."),
		mcp.WithMIMEType("application/json"),
	), func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		return jsonResource(req.Params.URI, pipelineDSLSchema), nil
	})
}

// registerResourceTemplates wires the parameterized URIs:
//
//	fibe://schema/{resource}          (playground, agent, ...)
//	fibe://schema/{resource}/{op}     (create, update)
//	fibe://help/{+path}                 (e.g., fibe://help/playgrounds/create)
//	fibe://pipelines/{pipeline_id}     (cached pipeline result)
func (s *Server) registerResourceTemplates() {
	// Schema per resource and operation. Register the two-segment form
	// explicitly because RFC 6570 path variables do not consume '/'.
	schemaHandler := func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		manifest := s.sessionManifest(ctx)
		resource, _ := parseURIPath(req.Params.URI, "fibe://schema/")
		if resource == "" {
			return nil, fmt.Errorf("missing resource in URI %q", req.Params.URI)
		}
		if resourceschema.NormalizeResource(resource) == "list" {
			return jsonResource(req.Params.URI, manifest.schemaCatalog()), nil
		}
		// Allow nested op: fibe://schema/<resource>/<op>
		op := ""
		if slash := strings.Index(resource, "/"); slash != -1 {
			op = resource[slash+1:]
			resource = resource[:slash]
		}
		schemas, canonical, ok := resourceschema.SchemasFor(resource)
		if !ok {
			return nil, fmt.Errorf("unknown resource %q", resource)
		}
		if op != "" {
			entry, _, op, ok := resourceschema.SchemaFor(canonical, op)
			if !ok {
				return nil, fmt.Errorf("unknown operation %q for resource %q", op, canonical)
			}
			if manifest != nil {
				entry, err := manifest.schemaForResource(canonical, op)
				if err != nil {
					return nil, err
				}
				return jsonResource(req.Params.URI, entry), nil
			}
			return jsonResource(req.Params.URI, entry), nil
		}
		if manifest != nil {
			entry, err := manifest.schemaForResource(canonical, "")
			if err != nil {
				return nil, err
			}
			return jsonResource(req.Params.URI, entry), nil
		}
		return jsonResource(req.Params.URI, schemas), nil
	}
	s.mcp.AddResourceTemplate(mcp.NewResourceTemplate(
		"fibe://schema/{resource}",
		"Fibe schema per resource",
		mcp.WithTemplateDescription("JSON Schema for operations of a specific Fibe resource. Use fibe://schema/list for the resource catalog."),
		mcp.WithTemplateMIMEType("application/json"),
	), schemaHandler)
	s.mcp.AddResourceTemplate(mcp.NewResourceTemplate(
		"fibe://schema/{resource}/{op}",
		"Fibe schema per resource operation",
		mcp.WithTemplateDescription("JSON Schema for one operation of a specific Fibe resource."),
		mcp.WithTemplateMIMEType("application/json"),
	), schemaHandler)

	s.mcp.AddResourceTemplate(mcp.NewResourceTemplate(
		"fibe://help/{+path}",
		"Fibe CLI extended help",
		mcp.WithTemplateDescription("Full CLI help for a fibe command path, including usage, flags, and examples."),
		mcp.WithTemplateMIMEType("text/plain"),
	), func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		escaped, _ := parseURIPath(req.Params.URI, "fibe://help/")
		path, err := url.PathUnescape(escaped)
		if err != nil {
			return nil, fmt.Errorf("invalid help path: %w", err)
		}
		if s.cfg.CobraRoot == nil {
			return nil, fmt.Errorf("help unavailable: server started without CobraRoot")
		}
		parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
		manifest := s.sessionManifest(ctx)
		s.helpMu.Lock()
		defer s.helpMu.Unlock()
		cmd, _, err := s.cfg.CobraRoot.Find(parts)
		if err != nil || cmd == nil {
			return nil, fmt.Errorf("unknown command %q", path)
		}
		if !manifest.offersCommand(cmd) {
			return nil, unavailable(cliPath(cmd))
		}
		help := s.renderCLIHelp(cmd, manifest)
		if manifest != nil {
			help = communityNotice + "\n" + help
		}
		return []mcp.ResourceContents{mcp.TextResourceContents{
			URI:      req.Params.URI,
			MIMEType: "text/plain",
			Text:     help,
		}}, nil
	})

	s.mcp.AddResourceTemplate(mcp.NewResourceTemplate(
		"fibe://pipelines/{pipeline_id}",
		"Cached pipeline result",
		mcp.WithTemplateDescription("Cached fibe_pipeline result for this session (5-minute TTL). Uses the same cache as fibe_pipeline_result."),
		mcp.WithTemplateMIMEType("application/json"),
	), func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		id, _ := parseURIPath(req.Params.URI, "fibe://pipelines/")
		if id == "" {
			return nil, fmt.Errorf("missing pipeline_id in URI %q", req.Params.URI)
		}
		sess := s.sessionFor(ctx)
		payload, ok := s.cache.Get(sess.sessionID, id)
		if !ok {
			return jsonResource(req.Params.URI, map[string]any{"expired": true, "pipeline_id": id}), nil
		}
		return []mcp.ResourceContents{mcp.TextResourceContents{
			URI:      req.Params.URI,
			MIMEType: "application/json",
			Text:     string(payload),
		}}, nil
	})
}

func parseURIPath(uri, prefix string) (string, bool) {
	if !strings.HasPrefix(uri, prefix) {
		return "", false
	}
	return strings.TrimPrefix(uri, prefix), true
}

func jsonResource(uri string, v any) []mcp.ResourceContents {
	data, err := json.Marshal(v)
	if err != nil {
		data = []byte(fmt.Sprintf(`{"error": %q}`, err.Error()))
	}
	return []mcp.ResourceContents{mcp.TextResourceContents{
		URI:      uri,
		MIMEType: "application/json",
		Text:     string(data),
	}}
}

// pipelineDSLSchema is the human-readable DSL reference exposed via
// fibe://pipeline/schema. It intentionally documents the envelope rather
// than imposing a strict JSON Schema, since the envelope is polymorphic
// (tool / parallel / for_each shapes).
var pipelineDSLSchema = map[string]any{
	"$description": "fibe_pipeline DSL. Compose multiple Fibe tool calls in one round trip.",
	"properties": map[string]any{
		"steps": map[string]any{
			"type":        "array",
			"description": "Ordered list of steps. Each step is a tool call, parallel block, or for_each block.",
			"items": map[string]any{
				"oneOf": []any{
					map[string]any{
						"title":    "ToolCall",
						"required": []string{"tool"},
						"properties": map[string]any{
							"id":          map[string]any{"type": "string", "description": "Step ID used as the reference prefix in later JSONPath expressions ($.step_id.field)."},
							"tool":        map[string]any{"type": "string", "description": "A registered tool name, such as fibe_resource_get. fibe_pipeline cannot be nested."},
							"args":        map[string]any{"type": "object", "description": "Tool arguments. String values starting with \"$.\" are JSONPath expressions."},
							"on_error":    map[string]any{"type": "string", "enum": []string{"abort", "continue"}, "description": "Error handling mode: abort (default) or continue."},
							"input_path":  map[string]any{"type": "string", "description": "Optional JSONPath expression to narrow args before dispatch."},
							"output_path": map[string]any{"type": "string", "description": "Optional JSONPath expression to project tool output before storing."},
						},
					},
					map[string]any{
						"title":    "ParallelBlock",
						"required": []string{"parallel"},
						"properties": map[string]any{
							"parallel": map[string]any{"type": "array", "description": "Sub-steps executed concurrently."},
						},
					},
					map[string]any{
						"title":    "ForEachBlock",
						"required": []string{"for_each", "as", "steps"},
						"properties": map[string]any{
							"id":       map[string]any{"type": "string", "description": "Optional step ID under which the collected array is stored."},
							"for_each": map[string]any{"type": "string", "description": "JSONPath expression producing an array."},
							"as":       map[string]any{"type": "string", "description": "Iteration variable name, referenced as $.var_name inside nested steps."},
							"steps":    map[string]any{"type": "array", "description": "Sub-steps executed for each item."},
							"collect":  map[string]any{"type": "string", "description": "Optional JSONPath projection applied to each iteration's final scope."},
						},
					},
				},
			},
		},
		"return":          map[string]any{"description": "Optional projection applied to the final step bindings. Accepts a JSONPath string or an object literal with JSONPath values."},
		"dry_run":         map[string]any{"type": "boolean", "description": "Validate step structure, tool names, and edition availability without executing tools."},
		"cache":           map[string]any{"type": "boolean", "description": "Default true. Set false to skip caching this pipeline result."},
		"idempotency_key": map[string]any{"type": "string", "description": "Optional key threaded through destructive steps for retry safety."},
	},
	"examples": []any{
		map[string]any{
			"description": "Create a Playground, wait until running, and fetch logs in one round trip.",
			"steps": []map[string]any{
				{"id": "pg", "tool": "fibe_resource_mutate", "args": map[string]any{"resource": "playground", "operation": "create", "payload": map[string]any{"name": "ci-test", "spec_id_or_name": "starter"}}},
				{"id": "wait", "tool": "fibe_playgrounds_wait", "args": map[string]any{"id_or_name": "$.pg.id", "status": "running"}},
				{"id": "logs", "tool": "fibe_playgrounds_logs", "args": map[string]any{"id_or_name": "$.pg.id", "tail": 100}},
			},
			"return": "$.logs.lines",
		},
	},
}
