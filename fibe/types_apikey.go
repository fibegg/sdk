package fibe

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

type APIKey struct {
	CredentialContext
	ID                   *int64     `json:"id"`
	Label                string     `json:"label"`
	Scopes               []string   `json:"scopes"`
	ExpiresAt            *time.Time `json:"expires_at"`
	ClientID             string     `json:"client_id"`
	CreatedAt            *time.Time `json:"created_at"`
	RateLimitRPHOverride *int64     `json:"rate_limit_rph_override"`
	MaskedToken          string     `json:"masked_token"`
	AgentAccessible      bool       `json:"agent_accessible"`
	Source               string     `json:"source"`
	Token                *string    `json:"token,omitempty"`
	// Configured IDs and created: markers, excluding dynamically earned IDs.
	GranularScopes map[string][]int64 `json:"granular_scopes,omitempty"`
}

type APIKeyCreateParams struct {
	PrincipalType   string             `json:"principal_type,omitempty"`
	PrincipalID     *int64             `json:"principal_id,omitempty"`
	Label           string             `json:"label"`
	ExpiresAt       *time.Time         `json:"expires_at,omitempty"`
	AgentAccessible *bool              `json:"agent_accessible,omitempty"`
	Scopes          []string           `json:"scopes,omitempty"`
	GranularScopes  map[string][]int64 `json:"granular_scopes,omitempty"`
	// IncludeCreated restricts each listed permission to selected IDs plus
	// resources subsequently created by this key. It never grants a scope.
	IncludeCreated []string `json:"include_created,omitempty"`
}

// MarshalJSON translates the client option into the API's empty-array markers.
// Leave absent companion lists to the server, which also expands manage scopes.
func (p APIKeyCreateParams) MarshalJSON() ([]byte, error) {
	type wire APIKeyCreateParams
	if len(p.IncludeCreated) > 0 {
		p.GranularScopes = maps.Clone(p.GranularScopes)
		if p.GranularScopes == nil {
			p.GranularScopes = make(map[string][]int64)
		}
		for _, scope := range p.IncludeCreated {
			marker := "created:" + scope
			if _, exists := p.GranularScopes[marker]; !exists {
				p.GranularScopes[marker] = []int64{}
			}
		}
		p.IncludeCreated = nil
	}
	for name, ids := range p.GranularScopes {
		if ids == nil {
			return nil, fmt.Errorf("granular_scopes[%q] must be an array", name)
		}
		if scope, ok := strings.CutPrefix(name, "created:"); ok {
			if len(ids) != 0 {
				return nil, fmt.Errorf("granular_scopes[%q] must be empty", name)
			}
			if err := p.validateCreatedScope(scope); err != nil {
				return nil, err
			}
		}
	}
	return json.Marshal(wire(p))
}

// Edition-specific permission availability is checked by the server.
func (p APIKeyCreateParams) validateCreatedScope(scope string) error {
	resource, action, ok := strings.Cut(scope, ":")
	if !ok || resource == "" || strings.ContainsAny(scope, " \t\n\r") ||
		!slices.Contains([]string{"read", "write", "delete", "manage"}, action) ||
		slices.Contains([]string{"github", "keys", "launch", "git_credentials", "agent_presets"}, resource) {
		return fmt.Errorf("include_created requires a resource permission, got %q", scope)
	}
	if !slices.Contains(p.Scopes, scope) && !slices.Contains(p.Scopes, resource+":manage") && !slices.Contains(p.Scopes, "*") {
		return fmt.Errorf("include_created permission %q is missing from scopes", scope)
	}
	return nil
}

type Player struct {
	CredentialContext
	ID            int64         `json:"id"`
	Username      string        `json:"username"`
	GithubHandle  *string       `json:"github_handle"`
	Email         *string       `json:"email"`
	AvatarURL     *string       `json:"avatar_url"`
	AgentDefaults AgentDefaults `json:"agent_defaults,omitempty"`
	APIKeyScopes  []string      `json:"api_key_scopes,omitempty"`
}

type APIKeyListParams struct {
	Q       string `url:"q,omitempty"`
	Label   string `url:"label,omitempty"`
	Sort    string `url:"sort,omitempty"`
	Page    int    `url:"page,omitempty"`
	PerPage int    `url:"per_page,omitempty"`
}
