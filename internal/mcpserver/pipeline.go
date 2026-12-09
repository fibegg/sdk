package mcpserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/PaesslerAG/jsonpath"
	"github.com/fibegg/sdk/fibe"
	"github.com/mark3labs/mcp-go/mcp"
)

// registerPipelineTools wires fibe_pipeline and fibe_pipeline_result.
//
// fibe_pipeline composes multiple tool calls into one round-trip, with
// JSONPath bindings ($.step_id.field) passing data between steps. The final
// result is cached per session for 5 minutes and addressable via
// fibe_pipeline_result.
func (s *Server) registerPipelineTools() {
	s.addTool(&toolImpl{
		name: "fibe_pipeline", routes: "-", description: "[MODE:SIDEEFFECTS] Execute multiple Fibe tool calls in one round trip and pass results between them with JSONPath bindings.", tier: tierMeta,
		annotations: toolAnnotations{},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			return s.runPipeline(ctx, args)
		},
	}, mcp.NewTool("fibe_pipeline",
		mcp.WithDescription(`Execute multiple Fibe tool calls in one round trip and pass results between them with JSONPath bindings.

STEPS:
  Each step is {id, tool, args}, {parallel: [...]}, or {for_each: "$.list", as, steps, collect}.
  Args may contain JSONPath expressions beginning with "$."; they resolve against a map of
  prior step outputs. Example: "$.pg.id" references the "pg" step's result field "id".

LIMITS:
  Default max 25 steps per pipeline (configurable via FIBE_MCP_PIPELINE_MAX_STEPS).
  Default max 50 total iterations inside for_each blocks.

RETURN:
  Returns an envelope {steps, result, status, pipeline_id}, where steps maps each step ID to
  its output and result mirrors steps by default. Set "return" to a JSONPath string to project
  result, or pass an object literal with JSONPath values. Dry runs return the planned steps.

CACHING:
  The full result envelope is cached per session for 5 minutes under pipeline_id, including
  partial results from pipelines that fail mid-run. Use fibe_pipeline_result to re-query fields
  without rerunning. Successful runs have status:"completed"; mid-run failures have
  status:"partial" with an "error" block and a "completed_step_ids" array for cleanup.

SAFETY:
  Destructive tools inside a pipeline still require confirm:true unless the MCP server runs
  with --yolo. fibe_pipeline cannot be nested inside another pipeline.`),
		mcp.WithArray("steps", mcp.Required(),
			mcp.Description(`Ordered list of steps to execute.

Each step is one of:
  {"id": "step_id", "tool": "tool_name", "args": {...}}         (single tool call)
  {"parallel": [step, ...]}                                     (independent concurrent steps)
  {"id": "step_id", "for_each": "$.list", "as": "item",
    "steps": [step, ...], "collect": "$.field"}                 (fan-out)

Args may contain JSONPath references starting with "$.", resolved against the map of prior step outputs.`),
			// Gemini's schema validator requires items to be declared on
			// every array; other MCP hosts are looser. We describe steps as
			// a permissive object: the runtime validates the polymorphic
			// shape (tool / parallel / for_each) itself.
			withObjectItems(stepSchema()),
		),
		mcp.WithString("return", mcp.Description("Optional JSONPath string or object literal with JSONPath values to project the result."), func(property map[string]any) {
			delete(property, "type")
			property["anyOf"] = []map[string]string{{"type": "string"}, {"type": "object"}}
		}),
		mcp.WithBoolean("dry_run", mcp.Description("Validate step structure, tool names, and edition availability without executing tools. JSONPath references to prior step outputs are not evaluated during dry runs.")),
		mcp.WithBoolean("cache", mcp.Description("Set false to skip caching this pipeline's result (default: true).")),
		mcp.WithString("idempotency_key", mcp.Description("Optional key threaded through destructive steps for retry safety.")),
	))

	s.addTool(&toolImpl{
		name: "fibe_pipeline_result", routes: "-", description: "[MODE:DIALOG] Look up a cached result from an earlier fibe_pipeline execution.", tier: tierMeta,
		annotations: toolAnnotations{ReadOnly: true, Idempotent: true},
		handler: func(ctx context.Context, c *fibe.Client, args map[string]any) (any, error) {
			pid := argString(args, "pipeline_id")
			if pid == "" {
				return nil, fmt.Errorf("required field 'pipeline_id' not set")
			}
			path := argString(args, "path")
			sess := s.sessionFor(ctx)
			payload, ok := s.cache.Get(sess.sessionID, pid)
			if !ok {
				return map[string]any{"expired": true, "pipeline_id": pid}, nil
			}
			if path == "" {
				var out any
				if err := json.Unmarshal(payload, &out); err != nil {
					return nil, err
				}
				return out, nil
			}
			return projectCached(payload, path)
		},
	}, mcp.NewTool("fibe_pipeline_result",
		mcp.WithDescription(`Look up a cached result from an earlier fibe_pipeline execution. Results are retained per session for 5 minutes.

PATH RESOLUTION:
  path is a JSONPath expression rooted at the pipeline's step outputs (bindings).
  Example: path="$.pg.id" returns the "pg" step's "id" field.
  If the path does not resolve inside bindings, it is retried against the full cached
  response so "$.status", "$.error", and "$.completed_step_ids" also work.

Returns {"expired": true, "pipeline_id": "..."} if the ID is unknown or the entry was evicted.`),
		mcp.WithString("pipeline_id", mcp.Required(), mcp.Description("Pipeline ID returned by a prior fibe_pipeline call.")),
		mcp.WithString("path", mcp.Description("Optional JSONPath expression rooted at step bindings; falls back to the full response for fields like \"$.status\" or \"$.error\".")),
	))
}

// withObjectItems is a PropertyOption that sets the "items" schema on an
// array property. mcp-go ships WithStringItems/WithNumberItems/WithBooleanItems
// but nothing for object items: and Gemini's validator rejects arrays that
// have no items at all.
func withObjectItems(itemsSchema map[string]any) mcp.PropertyOption {
	return func(m map[string]any) {
		m["items"] = itemsSchema
	}
}

// stepSchema stays permissive while adding items to every nested array for
// Gemini's validator; runtime code validates each polymorphic step shape.
func stepSchema() map[string]any {
	// One nested level satisfies Gemini without an unbounded recursive schema.
	innerStep := map[string]any{
		"type":        "object",
		"description": "A nested pipeline step.",
		"properties": map[string]any{
			"id":          map[string]any{"type": "string", "description": "Optional step ID used to reference this step's output in later JSONPath expressions."},
			"tool":        map[string]any{"type": "string", "description": "Registered Fibe MCP tool name (fibe_pipeline cannot be nested)."},
			"args":        map[string]any{"type": "object", "description": "Arguments object for the tool call; string values starting with \"$.\" resolve via JSONPath."},
			"for_each":    map[string]any{"type": "string", "description": "JSONPath expression producing an array to iterate over."},
			"as":          map[string]any{"type": "string", "description": "Loop variable name bound to each item in a for_each step."},
			"collect":     map[string]any{"type": "string", "description": "Optional JSONPath expression projecting each for_each iteration's final scope."},
			"on_error":    map[string]any{"type": "string", "enum": []string{"abort", "continue"}, "description": "Error handling mode for this step: abort (default) or continue."},
			"input_path":  map[string]any{"type": "string", "description": "Optional JSONPath expression to narrow resolved args before dispatch."},
			"output_path": map[string]any{"type": "string", "description": "Optional JSONPath expression to project step output before storing it in bindings."},
		},
	}

	return map[string]any{
		"type":        "object",
		"description": "A pipeline step: tool call, parallel block, or for_each fan-out.",
		"properties": map[string]any{
			"id":   map[string]any{"type": "string", "description": "Optional step ID used to reference this step's output in later JSONPath expressions."},
			"tool": map[string]any{"type": "string", "description": "Registered Fibe MCP tool name (fibe_pipeline cannot be nested)."},
			"args": map[string]any{"type": "object", "description": "Arguments object for the tool call; string values starting with \"$.\" resolve via JSONPath."},
			"parallel": map[string]any{
				"type":        "array",
				"description": "Sub-steps to execute concurrently.",
				"items":       innerStep,
			},
			"for_each": map[string]any{"type": "string", "description": "JSONPath expression producing an array to iterate over."},
			"as":       map[string]any{"type": "string", "description": "Loop variable name bound to each item in a for_each step."},
			"steps": map[string]any{
				"type":        "array",
				"description": "Sub-steps executed per for_each iteration.",
				"items":       innerStep,
			},
			"collect":     map[string]any{"type": "string", "description": "Optional JSONPath expression projecting each for_each iteration's final scope."},
			"on_error":    map[string]any{"type": "string", "enum": []string{"abort", "continue"}, "description": "Error handling mode for this step: abort (default) or continue."},
			"input_path":  map[string]any{"type": "string", "description": "Optional JSONPath expression to narrow resolved args before dispatch."},
			"output_path": map[string]any{"type": "string", "description": "Optional JSONPath expression to project step output before storing it in bindings."},
		},
	}
}

// pipelineRequest is the DSL envelope.
type pipelineRequest struct {
	Steps          []pipelineStep `json:"steps"`
	Return         any            `json:"return,omitempty"` // string (JSONPath) or object literal
	DryRun         bool           `json:"dry_run,omitempty"`
	Cache          *bool          `json:"cache,omitempty"` // defaults to true
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
}

// pipelineStep is a single step. Exactly one of Tool / Parallel / ForEach
// must be set.
type pipelineStep struct {
	ID       string         `json:"id,omitempty"`
	Tool     string         `json:"tool,omitempty"`
	Args     map[string]any `json:"args,omitempty"`
	Parallel []pipelineStep `json:"parallel,omitempty"`

	// for_each semantics
	ForEach string         `json:"for_each,omitempty"`
	As      string         `json:"as,omitempty"`
	Steps   []pipelineStep `json:"steps,omitempty"`
	Collect string         `json:"collect,omitempty"` // optional JSONPath on each iteration's final output

	OnError string `json:"on_error,omitempty"` // abort (default) | continue

	// input_path/output_path filtering (Tool Chainer compatibility)
	InputPath  string `json:"input_path,omitempty"`
	OutputPath string `json:"output_path,omitempty"`
}

func (s *Server) runPipeline(ctx context.Context, raw map[string]any) (any, error) {
	// Refuse nested pipelines at the top level: a fibe_pipeline step that
	// invokes fibe_pipeline is caught by dispatcher lookup later. The
	// dispatcher will return "unknown tool" if nesting is disallowed in
	// dispatch; we handle that at step-invocation time too.

	var req pipelineRequest
	if err := bindArgs(raw, &req); err != nil {
		return nil, fmt.Errorf("invalid pipeline envelope: %w", err)
	}
	if len(req.Steps) == 0 {
		return nil, errors.New("pipeline has no steps")
	}
	var preflightFailure *pipelineFailure
	if nested, nestedPath, ok := findNestedPipelineStep(req.Steps, "steps"); ok {
		preflightFailure = newPipelineFailure(0, nested, fmt.Errorf("nested fibe_pipeline is not allowed at %s", nestedPath))
	}
	if err := s.validatePipeline(req.Steps); err != nil {
		return nil, err
	}
	if manifest := s.sessionManifest(ctx); manifest != nil {
		if err := s.preflightPipelineEdition(manifest, req.Steps); err != nil {
			return nil, err
		}
	}
	maxConcurrency := s.cfg.PipelineMaxConcurrency
	if maxConcurrency <= 0 {
		maxConcurrency = 8
	}

	runner := &pipelineRunner{
		srv:      s,
		ctx:      ctx,
		mu:       &sync.Mutex{},
		bindings: map[string]any{},
		state: &pipelineExecutionState{
			maxSteps:  s.cfg.PipelineMaxSteps,
			maxIter:   s.cfg.PipelineMaxIterations,
			semaphore: make(chan struct{}, maxConcurrency),
		},
		dryRun:         req.DryRun,
		idempotencyKey: req.IdempotencyKey,
	}

	// Execute each step. On failure, we STOP the pipeline but still return
	// whatever bindings accumulated so far so the agent can reuse the prior
	// step outputs (e.g., freshly-created IDs) for manual cleanup. Without
	// this, a create→update→delete pipeline that fails at "update" loses
	// the "create" IDs entirely and forces agents to garbage-collect blind.
	failure := preflightFailure
	if failure == nil {
		for i, step := range req.Steps {
			if err := runner.execStep(i, step, runner.bindings); err != nil {
				failure = newPipelineFailure(i, step, err)
				break
			}
		}
	}

	var final any
	if failure == nil {
		projection := req.Return
		if req.DryRun {
			projection = nil
		}
		projected, err := projectReturn(runner.bindings, projection)
		if err != nil {
			return nil, err
		}
		final = projected
	}

	// Cache if enabled. We cache both successful and partial runs so the
	// agent can re-query prior outputs via fibe_pipeline_result regardless
	// of whether the pipeline ran to completion.
	cacheOn := true
	if req.Cache != nil {
		cacheOn = *req.Cache
	}
	resp := map[string]any{
		"steps": runner.bindings,
	}
	if failure == nil {
		resp["result"] = final
		resp["status"] = "completed"
	} else {
		resp["result"] = nil
		resp["status"] = "partial"
		resp["error"] = failure.toMap()
		resp["completed_step_ids"] = collectStepIDs(req.Steps[:failure.index])
	}

	if cacheOn && !req.DryRun {
		sess := s.sessionFor(ctx)
		pid, truncated, err := s.cache.Put(sess.sessionID, resp)
		if err == nil && pid != "" {
			resp["pipeline_id"] = pid
			if truncated {
				resp["truncated"] = true
			}
		}
	}
	if req.DryRun {
		resp["dry_run"] = true
	}

	return resp, nil
}

// Preflight static operations before running earlier steps. Steps whose args
// or active profile depend on earlier results are checked at dispatch time.
func (s *Server) preflightPipelineEdition(manifest *routeManifest, steps []pipelineStep) error {
	var profileMayChange bool
	var walk func([]pipelineStep) error
	walk = func(steps []pipelineStep) error {
		for _, step := range steps {
			if profileMayChange {
				return nil
			}
			switch step.Tool {
			case "fibe_auth_set", "fibe_auth_use":
				profileMayChange = true
				continue
			case "fibe_call":
				target := argString(step.Args, "tool")
				if target == "fibe_auth_set" || target == "fibe_auth_use" || strings.HasPrefix(target, "$") {
					profileMayChange = true
					continue
				}
			}
			if tool, ok := s.dispatcher.lookup(step.Tool); ok {
				args := step.Args
				roots := map[string]bool{}
				collectJSONPathRoots(args, roots)
				if step.InputPath != "" || len(roots) > 0 {
					args = nil
				}
				if err := s.checkToolEdition(manifest, tool, args); err != nil {
					return err
				}
			}
			if err := walk(step.Parallel); err != nil {
				return err
			}
			if err := walk(step.Steps); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(steps)
}

func (s *Server) validatePipeline(steps []pipelineStep) error {
	maxDepth := s.cfg.PipelineMaxDepth
	if maxDepth <= 0 {
		maxDepth = 8
	}
	seenIDs := map[string]bool{}
	leafCount := 0
	var walk func([]pipelineStep, int, string) error
	walk = func(current []pipelineStep, depth int, path string) error {
		if depth > maxDepth {
			return fmt.Errorf("pipeline exceeds max nesting depth (%d)", maxDepth)
		}
		for i, step := range current {
			stepPath := fmt.Sprintf("%s[%d]", path, i)
			variants := 0
			if step.Tool != "" {
				variants++
			}
			if len(step.Parallel) > 0 {
				variants++
			}
			if step.ForEach != "" {
				variants++
			}
			if variants != 1 {
				return fmt.Errorf("%s must define exactly one of tool, parallel, or for_each", stepPath)
			}
			if step.OnError != "" && step.OnError != "abort" && step.OnError != "continue" {
				return fmt.Errorf("%s has invalid on_error %q", stepPath, step.OnError)
			}
			if step.ID != "" {
				if seenIDs[step.ID] {
					return fmt.Errorf("duplicate pipeline step id %q", step.ID)
				}
				seenIDs[step.ID] = true
			}
			if step.Tool != "" {
				leafCount++
				if s.cfg.PipelineMaxSteps > 0 && leafCount > s.cfg.PipelineMaxSteps {
					return fmt.Errorf("pipeline exceeds max steps (%d)", s.cfg.PipelineMaxSteps)
				}
				if _, ok := s.dispatcher.lookup(step.Tool); !ok {
					return fmt.Errorf("%s references unknown tool %q", stepPath, step.Tool)
				}
			}
			if len(step.Parallel) > 0 {
				if err := validateParallelIndependence(step.Parallel, stepPath); err != nil {
					return err
				}
				if err := walk(step.Parallel, depth+1, stepPath+".parallel"); err != nil {
					return err
				}
			}
			if step.ForEach != "" {
				if step.As == "" {
					return fmt.Errorf("%s for_each requires 'as'", stepPath)
				}
				if len(step.Steps) == 0 {
					return fmt.Errorf("%s for_each requires 'steps'", stepPath)
				}
				if !strings.HasPrefix(step.ForEach, "$") {
					return fmt.Errorf("%s for_each must be a JSONPath", stepPath)
				}
				if err := walk(step.Steps, depth+1, stepPath+".steps"); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(steps, 1, "steps")
}

func findNestedPipelineStep(steps []pipelineStep, path string) (pipelineStep, string, bool) {
	for i, step := range steps {
		stepPath := fmt.Sprintf("%s[%d]", path, i)
		if step.Tool == "fibe_pipeline" {
			return step, stepPath, true
		}
		if nested, nestedPath, ok := findNestedPipelineStep(step.Parallel, stepPath+".parallel"); ok {
			return nested, nestedPath, true
		}
		if nested, nestedPath, ok := findNestedPipelineStep(step.Steps, stepPath+".steps"); ok {
			return nested, nestedPath, true
		}
	}
	return pipelineStep{}, "", false
}

func validateParallelIndependence(steps []pipelineStep, path string) error {
	siblingIDs := map[string]bool{}
	for _, step := range steps {
		if step.ID != "" {
			siblingIDs[step.ID] = true
		}
	}
	for _, step := range steps {
		refs := map[string]bool{}
		collectJSONPathRoots(step.Args, refs)
		for ref := range refs {
			if siblingIDs[ref] {
				return fmt.Errorf("%s contains a dependency on parallel sibling %q", path, ref)
			}
		}
	}
	return nil
}

func collectJSONPathRoots(value any, roots map[string]bool) {
	switch value := value.(type) {
	case string:
		if strings.HasPrefix(value, "$") && !strings.HasPrefix(value, "$$") {
			trimmed := strings.TrimPrefix(value, "$.")
			if root := strings.FieldsFunc(trimmed, func(r rune) bool { return r == '.' || r == '[' })[0:]; len(root) > 0 {
				roots[root[0]] = true
			}
		}
	case map[string]any:
		for _, nested := range value {
			collectJSONPathRoots(nested, roots)
		}
	case []any:
		for _, nested := range value {
			collectJSONPathRoots(nested, roots)
		}
	}
}

// pipelineFailure describes the step that halted a pipeline. It surfaces
// the failed step's index, ID, tool name, and the full structured error so
// agents can decide whether to retry, clean up, or escalate.
type pipelineFailure struct {
	index  int
	stepID string
	tool   string
	err    error
}

func newPipelineFailure(index int, step pipelineStep, err error) *pipelineFailure {
	return &pipelineFailure{
		index:  index,
		stepID: step.ID,
		tool:   step.Tool,
		err:    err,
	}
}

func (f *pipelineFailure) toMap() map[string]any {
	out := map[string]any{
		"step_index": f.index,
		"step_id":    f.stepID,
		"tool":       f.tool,
		"message":    f.err.Error(),
	}
	// Preserve structured error fields so agents can branch without
	// string-matching. Mirrors the toolResultFromError surface.
	code, status, details, reqID := structuredToolErrorFields(f.err)
	if code != "UNKNOWN_ERROR" || status != 500 || details != nil || reqID != "" {
		out["code"] = code
		out["status"] = status
		if reqID != "" {
			out["request_id"] = reqID
		}
		if details != nil {
			out["details"] = details
		}
	}
	return out
}

// collectStepIDs returns the IDs of the steps that ran successfully
// (ignoring parallel/for_each blocks that don't have IDs).
func collectStepIDs(steps []pipelineStep) []string {
	ids := make([]string, 0, len(steps))
	for _, s := range steps {
		if s.ID != "" {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

// pipelineRunner holds per-invocation state.
type pipelineRunner struct {
	srv            *Server
	ctx            context.Context
	mu             *sync.Mutex
	bindings       map[string]any
	state          *pipelineExecutionState
	dryRun         bool
	idempotencyKey string
	pathPrefix     string
}

type pipelineExecutionState struct {
	mu        sync.Mutex
	stepsUsed int
	iterUsed  int
	maxSteps  int
	maxIter   int
	semaphore chan struct{}
}

func (s *pipelineExecutionState) claimStep() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.maxSteps > 0 && s.stepsUsed >= s.maxSteps {
		return fmt.Errorf("pipeline exceeds max steps (%d)", s.maxSteps)
	}
	s.stepsUsed++
	return nil
}

func (s *pipelineExecutionState) claimIteration() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.maxIter > 0 && s.iterUsed >= s.maxIter {
		return fmt.Errorf("for_each exceeded max iterations (%d)", s.maxIter)
	}
	s.iterUsed++
	return nil
}

func (s *pipelineExecutionState) acquire(ctx context.Context) error {
	select {
	case s.semaphore <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *pipelineExecutionState) release() { <-s.semaphore }

func (r *pipelineRunner) execStep(idx int, step pipelineStep, scope map[string]any) error {
	stepPath := fmt.Sprintf("%s/%d", r.pathPrefix, idx)
	switch {
	case len(step.Parallel) > 0:
		return r.execParallel(stepPath, step.Parallel, scope)
	case step.ForEach != "":
		return r.execForEach(stepPath, step, scope)
	case step.Tool != "":
		return r.execTool(stepPath, step, scope)
	}
	return fmt.Errorf("malformed step (expected tool, parallel, or for_each)")
}

func (r *pipelineRunner) execTool(stepPath string, step pipelineStep, scope map[string]any) error {
	if step.Tool == "fibe_pipeline" {
		return errors.New("nested fibe_pipeline is not allowed")
	}

	if r.dryRun {
		if err := r.state.claimStep(); err != nil {
			return err
		}
		if step.ID != "" {
			r.mu.Lock()
			r.bindings[step.ID] = map[string]any{"dry_run": true, "tool": step.Tool, "args": step.Args}
			r.mu.Unlock()
		}
		return nil
	}

	resolved, err := resolveArgs(step.Args, scope)
	if err != nil {
		return fmt.Errorf("resolve args for %q: %w", step.ID, err)
	}

	if step.InputPath != "" {
		filtered, err := projectOnMap(resolved, step.InputPath)
		if err != nil {
			return fmt.Errorf("input_path %q: %w", step.InputPath, err)
		}
		m, ok := filtered.(map[string]any)
		if !ok {
			return fmt.Errorf("input_path %q did not resolve to an object", step.InputPath)
		}
		resolved = m
	}
	if err := r.state.claimStep(); err != nil {
		return err
	}

	// If the pipeline carries an idempotency_key, derive a stable per-step
	// key and attach it to the ctx. The SDK picks this up via
	// fibe.WithIdempotencyKey; the server caches the response for 24h so a
	// pipeline retry won't re-create/rollout/hard-restart the same resource.
	stepCtx := r.ctx
	if r.idempotencyKey != "" {
		sum := sha256.Sum256([]byte(r.idempotencyKey + ":" + stepPath + ":" + step.ID))
		stepCtx = fibe.WithIdempotencyKey(r.ctx, hex.EncodeToString(sum[:16]))
	}
	if err := r.state.acquire(stepCtx); err != nil {
		return err
	}
	defer r.state.release()

	out, err := r.srv.dispatcher.dispatch(stepCtx, step.Tool, resolved)
	if err != nil {
		if step.OnError == "continue" {
			r.mu.Lock()
			if step.ID != "" {
				r.bindings[step.ID] = map[string]any{"error": err.Error()}
			}
			r.mu.Unlock()
			return nil
		}
		var unavailable unavailableOperation
		if errors.As(err, &unavailable) {
			return unavailable
		}
		return fmt.Errorf("%s: %w", step.Tool, err)
	}

	// Normalize the tool result into plain JSON values (map[string]any,
	// []any, primitives) so the PaesslerAG/jsonpath engine can walk it in
	// subsequent steps. Without this, a tool returning a typed struct
	// pointer (e.g. *fibe.Team) crashes later steps with
	//   "unsupported value type *fibe.Team for select,
	//    expected map[string]interface{} or []interface{}"
	// because jsonpath only understands the generic JSON shape.
	normalized, nerr := normalizeForJSONPath(out)
	if nerr != nil {
		return fmt.Errorf("%s: normalize result for pipeline bindings: %w", step.Tool, nerr)
	}

	// output_path projects the normalized result before storing.
	if step.OutputPath != "" {
		projected, err := projectOnMap(normalized, step.OutputPath)
		if err != nil {
			return fmt.Errorf("output_path %q: %w", step.OutputPath, err)
		}
		normalized = projected
	}

	r.mu.Lock()
	if step.ID != "" {
		r.bindings[step.ID] = normalized
	}
	r.mu.Unlock()
	return nil
}

func (r *pipelineRunner) execParallel(path string, steps []pipelineStep, scope map[string]any) error {
	var wg sync.WaitGroup
	errs := make([]error, len(steps))
	snapshot := make(map[string]any, len(scope))
	r.mu.Lock()
	for key, value := range scope {
		snapshot[key] = value
	}
	r.mu.Unlock()
	for i, st := range steps {
		i, st := i, st
		wg.Add(1)
		go func() {
			defer wg.Done()
			child := &pipelineRunner{
				srv:            r.srv,
				ctx:            r.ctx,
				mu:             r.mu,
				bindings:       r.bindings,
				state:          r.state,
				dryRun:         r.dryRun,
				idempotencyKey: r.idempotencyKey,
				pathPrefix:     path + "/parallel",
			}
			errs[i] = child.execStep(i, st, snapshot)
		}()
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

func (r *pipelineRunner) execForEach(path string, step pipelineStep, scope map[string]any) error {
	if r.dryRun {
		// validatePipeline already checked the loop body. Its iteration
		// count and bindings depend on actual tool outputs.
		if step.ID != "" {
			r.mu.Lock()
			r.bindings[step.ID] = map[string]any{"dry_run": true, "for_each": step.ForEach}
			r.mu.Unlock()
		}
		return nil
	}

	if step.As == "" {
		return errors.New("for_each requires 'as'")
	}
	if len(step.Steps) == 0 {
		return errors.New("for_each requires 'steps'")
	}

	listVal, err := projectOnMap(r.bindings, step.ForEach)
	if err != nil {
		return fmt.Errorf("for_each resolve %q: %w", step.ForEach, err)
	}
	items, ok := listVal.([]any)
	if !ok {
		return fmt.Errorf("for_each value is not an array: %q", step.ForEach)
	}

	results := make([]any, 0, len(items))
	for itemIndex, item := range items {
		if err := r.state.claimIteration(); err != nil {
			return err
		}

		iterScope := map[string]any{}
		r.mu.Lock()
		for k, v := range r.bindings {
			iterScope[k] = v
		}
		r.mu.Unlock()
		iterScope[step.As] = item

		inner := &pipelineRunner{
			srv:            r.srv,
			ctx:            r.ctx,
			mu:             r.mu,
			bindings:       iterScope,
			state:          r.state,
			dryRun:         r.dryRun,
			idempotencyKey: r.idempotencyKey,
			pathPrefix:     fmt.Sprintf("%s/for_each/%d", path, itemIndex),
		}
		for i, s := range step.Steps {
			if err := inner.execStep(i, s, iterScope); err != nil {
				return fmt.Errorf("for_each[%v]: %w", item, err)
			}
		}
		var collected any = iterScope
		if step.Collect != "" {
			projected, err := projectOnMap(iterScope, step.Collect)
			if err != nil {
				return fmt.Errorf("collect %q: %w", step.Collect, err)
			}
			collected = projected
		}
		results = append(results, collected)
	}

	r.mu.Lock()
	if step.ID != "" {
		r.bindings[step.ID] = results
	}
	r.mu.Unlock()
	return nil
}

// resolveArgs walks an args map and replaces every string value beginning
// with "$." with the JSONPath lookup result from scope. "$$." escapes to a
// literal "$." string.
func resolveArgs(args map[string]any, scope map[string]any) (map[string]any, error) {
	if args == nil {
		return map[string]any{}, nil
	}
	out := make(map[string]any, len(args))
	for k, v := range args {
		resolved, err := resolveValue(v, scope)
		if err != nil {
			return nil, err
		}
		out[k] = resolved
	}
	return out, nil
}

func resolveValue(v any, scope map[string]any) (any, error) {
	switch x := v.(type) {
	case string:
		if strings.HasPrefix(x, "$$.") {
			return "$" + x[2:], nil
		}
		if strings.HasPrefix(x, "$.") {
			return projectOnMap(scope, x)
		}
		return x, nil
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			rv, err := resolveValue(vv, scope)
			if err != nil {
				return nil, err
			}
			out[k] = rv
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			rv, err := resolveValue(vv, scope)
			if err != nil {
				return nil, err
			}
			out[i] = rv
		}
		return out, nil
	}
	return v, nil
}

// projectOnMap evaluates a JSONPath against an in-memory map.
// PaesslerAG/jsonpath supports v1 expressions.
func projectOnMap(data any, path string) (any, error) {
	return jsonpath.Get(path, data)
}

// normalizeForJSONPath converts SDK values to JSON-shaped maps, slices, and
// primitives so later pipeline steps can read projected fields consistently.
func normalizeForJSONPath(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	// Containers still need a round-trip because nested values may be structs;
	// it also normalizes numbers to the float64 form JSONPath expects.
	switch v.(type) {
	case string, bool, float64, int, int64, nil:
		return v, nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// projectCached tries step bindings first, then the full cached response so
// callers can omit the outer "steps" wrapper without losing status fields.
func projectCached(raw json.RawMessage, path string) (any, error) {
	var whole any
	if err := json.Unmarshal(raw, &whole); err != nil {
		return nil, err
	}
	if m, ok := whole.(map[string]any); ok {
		if bindings, ok := m["steps"].(map[string]any); ok {
			if v, err := jsonpath.Get(path, bindings); err == nil {
				return v, nil
			}
		}
	}
	return jsonpath.Get(path, whole)
}

// projectReturn projects req.Return against the step bindings. Return can
// be nil (→ full bindings), a string JSONPath, or an object literal with
// JSONPath values.
func projectReturn(bindings map[string]any, ret any) (any, error) {
	if ret == nil {
		return bindings, nil
	}
	switch x := ret.(type) {
	case string:
		if strings.HasPrefix(x, "$.") || x == "$" {
			return projectOnMap(bindings, x)
		}
		return x, nil
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, v := range x {
			rv, err := resolveValue(v, bindings)
			if err != nil {
				return nil, err
			}
			out[k] = rv
		}
		return out, nil
	}
	return ret, nil
}
