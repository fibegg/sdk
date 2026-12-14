package mcpserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/fibegg/sdk/internal/resourceschema"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	scopeDiscoveryTimeout       = 2 * time.Second
	scopeDiscoveryRetryInterval = 30 * time.Second
)

type scopeSet struct {
	wildcard bool
	allowed  map[string]bool
}

func newScopeSet(scopes []string) *scopeSet {
	if len(scopes) == 0 {
		return nil
	}
	ss := &scopeSet{allowed: make(map[string]bool, len(scopes))}
	for _, raw := range scopes {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if s == "*" {
			ss.wildcard = true
			continue
		}
		ss.allowed[s] = true
		for _, expanded := range expandManageScope(s) {
			ss.allowed[expanded] = true
		}
	}
	if !ss.wildcard && len(ss.allowed) == 0 {
		return nil
	}
	return ss
}

func expandManageScope(scope string) []string {
	prefix, ok := strings.CutSuffix(scope, ":manage")
	if !ok || prefix == "" {
		return nil
	}
	return []string{prefix + ":read", prefix + ":write", prefix + ":delete"}
}

func (ss *scopeSet) allowsAny(required ...string) bool {
	if ss == nil || ss.wildcard || len(required) == 0 {
		return true
	}
	for _, req := range required {
		if req == "" || ss.allowed[req] {
			return true
		}
	}
	return false
}

type scopeProbe struct {
	done    chan struct{}
	scopes  *scopeSet
	retryAt time.Time
}

type scopeDiscovery struct {
	mu     sync.Mutex
	probes map[string]*scopeProbe
	ctx    context.Context
}

func (s *Server) startScopeDiscovery(ctx context.Context) context.CancelFunc {
	ctx, cancel := context.WithCancel(ctx)
	s.scopes = &scopeDiscovery{
		ctx:    ctx,
		probes: make(map[string]*scopeProbe),
	}
	if s.baseCli != nil && s.cfg.APIKey != "" && s.baseCli.BaseURL() != "" {
		s.startScopeProbe(s.baseCli, s.cfg.APIKey)
	}
	return cancel
}

func scopeCacheKey(baseURL, apiKey string) string {
	sum := sha256.Sum256([]byte(apiKey))
	return baseURL + "|" + hex.EncodeToString(sum[:])
}

func (s *Server) startScopeProbe(c *fibe.Client, apiKey string) *scopeProbe {
	d := s.scopes
	key := scopeCacheKey(c.BaseURL(), apiKey)
	d.mu.Lock()
	defer d.mu.Unlock()
	probe := d.probes[key]
	if probe != nil && (probe.retryAt.IsZero() || time.Now().Before(probe.retryAt)) {
		return probe
	}
	probe = &scopeProbe{done: make(chan struct{})}
	d.probes[key] = probe
	go s.loadScopeProbe(d, c, probe)
	return probe
}

func (s *Server) loadScopeProbe(d *scopeDiscovery, c *fibe.Client, probe *scopeProbe) {
	reqCtx, cancel := context.WithTimeout(d.ctx, scopeDiscoveryTimeout)
	defer cancel()
	me, err := c.APIKeys.Me(reqCtx)
	d.mu.Lock()
	if err != nil || me == nil || len(me.APIKeyScopes) == 0 {
		probe.retryAt = time.Now().Add(scopeDiscoveryRetryInterval)
	} else {
		probe.scopes = newScopeSet(me.APIKeyScopes)
	}
	close(probe.done)
	d.mu.Unlock()
}

func (s *Server) sessionScopes(ctx context.Context) *scopeSet {
	if raw := strings.TrimSpace(os.Getenv("FIBE_MCP_SCOPES")); raw != "" {
		return newScopeSet(strings.Split(raw, ","))
	}
	d := s.scopes
	if d == nil {
		return nil
	}
	client, apiKey := s.resolveScopeClient(ctx)
	if client == nil || apiKey == "" || client.BaseURL() == "" {
		return nil
	}
	probe := s.startScopeProbe(client, apiKey)
	select {
	case <-ctx.Done():
		return nil
	case <-probe.done:
		return probe.scopes
	}
}

func (s *Server) resolveScopeClient(ctx context.Context) (*fibe.Client, string) {
	if key := apiKeyFromContext(ctx); key != "" {
		c, err := s.resolveClient(ctx)
		if err != nil {
			return nil, ""
		}
		return c, key
	}
	st := s.sessionFor(ctx)
	st.mu.RLock()
	key := st.apiKey
	client := st.client
	st.mu.RUnlock()
	if key != "" {
		if client != nil {
			return client, key
		}
		c, err := s.resolveClient(ctx)
		if err != nil {
			return nil, ""
		}
		return c, key
	}
	if s.baseCli != nil && s.cfg.APIKey != "" {
		return s.baseCli, s.cfg.APIKey
	}
	return nil, ""
}

func (s *Server) refreshScopes(ctx context.Context) {
	if s.scopes == nil {
		return
	}
	_ = s.sessionScopes(ctx)
	_ = s.mcp.SendNotificationToClient(ctx, mcp.MethodNotificationToolsListChanged, nil)
}

func toolRequiredScopes(name string) []string {
	switch name {
	case "fibe_playgrounds_action", "fibe_playgrounds_switch_template":
		return []string{"playgrounds:write"}
	case "fibe_playgrounds_wait", "fibe_playgrounds_debug", "fibe_playgrounds_logs", "fibe_logs_follow":
		return []string{"playgrounds:read"}
	case "fibe_launch":
		return []string{"launch:write"}
	case "fibe_greenfield_create":
		return []string{"launch:write", "playgrounds:write"}
	case "fibe_agents_send_message", "fibe_agents_start_chat", "fibe_agents_create_conversation",
		"fibe_agents_delete_conversation", "fibe_agents_interrupt", "fibe_agents_duplicate":
		return []string{"agents:write"}
	case "fibe_agents_runtime_status", "fibe_agents_live_state", "fibe_agents_messages",
		"fibe_agents_activity", "fibe_agents_wait":
		return []string{"agents:read"}
	case "fibe_agent_defaults_get":
		return []string{"agent_presets:read"}
	case "fibe_agent_defaults_update", "fibe_agent_defaults_reset":
		return []string{"agent_presets:write"}
	case "fibe_artefact_upload":
		return []string{"artefacts:write"}
	case "fibe_mutter":
		return []string{"mutters:write"}
	case "fibe_mutters_get":
		return []string{"mutters:read"}
	case "fibe_feedbacks_list", "fibe_feedbacks_get":
		return []string{"feedbacks:read"}
	case "fibe_memorize":
		return []string{"memories:write"}
	case "fibe_monitor_list", "fibe_monitor_follow":
		return []string{"monitor:read"}
	case "fibe_get_github_token", "fibe_find_github_repos":
		return []string{"git_credentials:read"}
	case "fibe_repo_status_check":
		return []string{"repositories:read", "git_credentials:read"}
	case "fibe_github_repos_create", "fibe_gitea_repos_create":
		return []string{"repositories:write"}
	case "fibe_templates_search":
		return []string{"import_templates:read"}
	case "fibe_env_pack_attachments_get":
		return []string{"env_packs:read"}
	default:
		return nil
	}
}

func resourceOperationRequiredScopes(resource, operation string) []string {
	action := "write"
	switch operation {
	case "list", "get", "watch", "event_types", "attachments_get", "validate":
		action = "read"
	case "delete":
		action = "delete"
	}
	switch resource {
	case "host":
		return []string{"hosts:" + action}
	case "repository":
		return []string{"repositories:" + action}
	case "spec", "compose":
		return []string{"specs:" + action}
	case "playground", "task":
		return []string{"playgrounds:" + action}
	case "agent", "agent_attachment", "agent_poke":
		return []string{"agents:" + action}
	case "artefact", "artefact_attachment":
		return []string{"artefacts:" + action}
	case "mutter":
		if action == "delete" {
			return []string{"mutters:write"}
		}
		return []string{"mutters:" + action}
	case "feedback":
		return []string{"feedbacks:" + action}
	case "webhook", "webhook_delivery":
		return []string{"webhooks:" + action}
	case "secret":
		return []string{"secrets:" + action}
	case "job_env":
		return []string{"job_env:" + action}
	case "conversation":
		return []string{"conversations:" + action}
	case "memory":
		return []string{"memories:" + action}
	case "env_pack":
		return []string{"env_packs:" + action}
	case "template", "template_version", "template_source", "category":
		if action == "delete" {
			return []string{"import_templates:write"}
		}
		return []string{"import_templates:" + action}
	case "audit_log":
		return []string{"monitor:read", "keys:manage"}
	case "api_key":
		return []string{"keys:manage"}
	default:
		return nil
	}
}

func (ss *scopeSet) allowsTool(name string) bool {
	if ss == nil || ss.wildcard {
		return true
	}
	if isResourceTool(name) {
		for resource := range resourceschema.Registry() {
			for _, op := range resourceschema.SortedOperationNames(resource) {
				if resourceToolSupports(name, resource, op) && ss.allowsAny(resourceOperationRequiredScopes(resource, op)...) {
					return true
				}
			}
		}
		return false
	}
	return ss.allowsAny(toolRequiredScopes(name)...)
}

func (ss *scopeSet) filterToolSchema(name string, schema map[string]any) map[string]any {
	if ss == nil || ss.wildcard || schema == nil {
		return schema
	}
	if !isResourceTool(name) && name != "fibe_schema" {
		return schema
	}
	allowedResources := map[string]bool{}
	allowedOps := map[string]bool{}
	for resource := range resourceschema.Registry() {
		for _, op := range resourceschema.SortedOperationNames(resource) {
			if resourceToolSupports(name, resource, op) && ss.allowsAny(resourceOperationRequiredScopes(resource, op)...) {
				allowedResources[resource] = true
				allowedOps[op] = true
			}
		}
	}
	out := maps.Clone(schema)
	properties, _ := schema["properties"].(map[string]any)
	properties = maps.Clone(properties)
	out["properties"] = properties
	for _, field := range []string{"resource", "operation"} {
		property, _ := properties[field].(map[string]any)
		values, _ := property["enum"].([]any)
		if values == nil {
			continue
		}
		filtered := make([]any, 0, len(values))
		for _, value := range values {
			selector, _ := value.(string)
			if field == "resource" {
				canonical, _ := resourceschema.CanonicalResource(selector)
				if allowedResources[canonical] || (name == "fibe_schema" && selector == "list") {
					filtered = append(filtered, value)
				}
			} else if allowedOps[selector] {
				filtered = append(filtered, value)
			}
		}
		property = maps.Clone(property)
		property["enum"] = filtered
		properties[field] = property
	}
	return out
}

func (s *Server) scopeTools(ctx context.Context, tools []mcp.Tool) []mcp.Tool {
	ss := s.sessionScopes(ctx)
	if ss == nil || ss.wildcard {
		return tools
	}
	out := make([]mcp.Tool, 0, len(tools))
	for _, tool := range tools {
		if !ss.allowsTool(tool.Name) {
			continue
		}
		if isResourceTool(tool.Name) || tool.Name == "fibe_schema" {
			var base map[string]any
			if len(tool.RawInputSchema) > 0 {
				_ = json.Unmarshal(tool.RawInputSchema, &base)
			}
			if base == nil {
				base = schemaForTool(s, tool.Name)
			}
			if filtered := ss.filterToolSchema(tool.Name, base); filtered != nil {
				if raw, err := json.Marshal(filtered); err == nil {
					tool.InputSchema = mcp.ToolInputSchema{}
					tool.RawInputSchema = raw
				}
			}
		}
		out = append(out, tool)
	}
	return out
}
