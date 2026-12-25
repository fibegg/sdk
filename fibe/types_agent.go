package fibe

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	ProviderGemini      = "gemini"
	ProviderAntigravity = "antigravity"
	ProviderClaudeCode  = "claude-code"
	ProviderOpenAICodex = "openai-codex"
	ProviderOpenCode    = "opencode"
	ProviderCursor      = "cursor"
)

var ValidProviders = []string{ProviderGemini, ProviderAntigravity, ProviderClaudeCode, ProviderOpenAICodex, ProviderOpenCode}

// Agent represents an AI agent configuration.
type Agent struct {
	VPN *AgentVPN `json:"vpn,omitempty"`
	OwnershipMetadata
	ID                        int64               `json:"id"`
	Name                      string              `json:"name"`
	Description               *string             `json:"description"`
	Provider                  string              `json:"provider"`
	Status                    string              `json:"status"`
	SyncEnabled               bool                `json:"sync_enabled"`
	SyscheckEnabled           bool                `json:"syscheck_enabled"`
	BuildInPublic             bool                `json:"build_in_public"`
	BuildInPublicPlaygroundID *int64              `json:"build_in_public_playground_id"`
	ProviderAPIKeyMode        bool                `json:"provider_api_key_mode"`
	Mode                      string              `json:"mode"`
	Settings                  map[string]any      `json:"settings,omitempty"`
	Prompt                    *string             `json:"prompt"`
	SystemPrompt              *string             `json:"system_prompt"`
	SystemPromptMode          string              `json:"system_prompt_mode"`
	MainMD                    *string             `json:"main_md"`
	MainMDMode                string              `json:"main_md_mode"`
	MCPJSON                   *string             `json:"mcp_json"`
	PostInitScript            *string             `json:"post_init_script"`
	CustomEnv                 *string             `json:"custom_env"`
	CLIVersion                *string             `json:"cli_version"`
	ProviderArgs              map[string]any      `json:"provider_args,omitempty"`
	SkillToggles              map[string]any      `json:"skill_toggles,omitempty"`
	ModelOptions              *string             `json:"model_options"`
	MemoryLimit               *string             `json:"memory_limit"`
	CpuLimit                  *string             `json:"cpu_limit"`
	EffectivePrompt           *string             `json:"effective_prompt"`
	EffectiveMainMD           *string             `json:"effective_main_md"`
	EffectiveModelOptions     *string             `json:"effective_model_options"`
	EffectiveMemoryLimit      *string             `json:"effective_memory_limit"`
	EffectiveCpuLimit         *string             `json:"effective_cpu_limit"`
	EffectivePostInitScript   *string             `json:"effective_post_init_script"`
	EffectiveCLIVersion       *string             `json:"effective_cli_version"`
	EffectiveProviderArgs     map[string]any      `json:"effective_provider_args,omitempty"`
	EffectiveSkillToggles     map[string]any      `json:"effective_skill_toggles,omitempty"`
	APIKeyID                  *int64              `json:"api_key_id"`
	CreatedAt                 *time.Time          `json:"created_at"`
	UpdatedAt                 *time.Time          `json:"updated_at"`
	Authenticated             bool                `json:"authenticated"`
	ProviderLabel             string              `json:"provider_label"`
	MountedFiles              []MountedFileEntry  `json:"mounted_files,omitempty"`
	ProviderUsage             *AgentProviderUsage `json:"provider_usage,omitempty"`
	RuntimeStatus             *AgentRuntimeStatus `json:"runtime_status,omitempty"`
}

type MountedFileEntry struct {
	Name           string   `json:"name"`
	Path           string   `json:"path,omitempty"`
	ContentType    string   `json:"content_type,omitempty"`
	TargetServices []string `json:"target_services,omitempty"`
	ReadOnly       bool     `json:"readonly"`
}

type AgentCreateParams struct {
	VPN                               *AgentVPN        `json:"vpn,omitempty"`
	Name                              string           `json:"name"`
	Provider                          string           `json:"provider"`
	APIKeyID                          *int64           `json:"api_key_id,omitempty"`
	SyncEnabled                       *bool            `json:"sync_enabled,omitempty"`
	SyscheckEnabled                   *bool            `json:"syscheck_enabled,omitempty"`
	BuildInPublic                     *bool            `json:"build_in_public,omitempty"`
	BuildInPublicPlaygroundID         *int64           `json:"build_in_public_playground_id,omitempty"`
	BuildInPublicPlaygroundIdentifier string           `json:"-"`
	Description                       *string          `json:"description,omitempty"`
	ProviderAPIKeyMode                *bool            `json:"provider_api_key_mode,omitempty"`
	Mode                              *string          `json:"mode,omitempty"`
	ModelOptions                      *string          `json:"model_options,omitempty"`
	MemoryLimit                       *string          `json:"memory_limit,omitempty"`
	CpuLimit                          *string          `json:"cpu_limit,omitempty"`
	Settings                          map[string]any   `json:"settings,omitempty"`
	Prompt                            *string          `json:"prompt,omitempty"`
	SystemPrompt                      *string          `json:"system_prompt,omitempty"`
	SystemPromptMode                  *string          `json:"system_prompt_mode,omitempty"`
	MainMD                            *string          `json:"main_md,omitempty"`
	MainMDMode                        *string          `json:"main_md_mode,omitempty"`
	MCPJSON                           *string          `json:"mcp_json,omitempty"`
	PostInitScript                    *string          `json:"post_init_script,omitempty"`
	CustomEnv                         *string          `json:"custom_env,omitempty"`
	CLIVersion                        *string          `json:"cli_version,omitempty"`
	ProviderArgs                      map[string]any   `json:"provider_args,omitempty"`
	ProviderArgsCLI                   *string          `json:"provider_args_cli,omitempty"`
	SkillToggles                      map[string]bool  `json:"skill_toggles,omitempty"`
	Mounts                            []AgentMountSpec `json:"mounts,omitempty"`
}

type AgentAuthenticateParams struct {
	Code             *string `json:"code,omitempty"`
	Token            *string `json:"token,omitempty"`
	Credentials      *string `json:"credentials,omitempty"`
	OpenCodeProvider *string `json:"opencode_provider,omitempty"`
	BaseURL          *string `json:"base_url,omitempty"`
}

func (p *AgentCreateParams) Validate() error {
	v := &validator{}
	v.required("name", p.Name)
	v.required("provider", p.Provider)
	v.oneOf("provider", p.Provider, ValidProviders)
	return v.err()
}

func (p AgentCreateParams) MarshalJSON() ([]byte, error) {
	type alias AgentCreateParams
	data, err := json.Marshal(alias(p))
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	if p.BuildInPublicPlaygroundIdentifier != "" {
		body["build_in_public_playground_id"] = p.BuildInPublicPlaygroundIdentifier
	}
	return json.Marshal(body)
}

type AgentUpdateParams struct {
	VPN                               *AgentVPN           `json:"vpn,omitempty"`
	ClearVPN                          bool                `json:"-"`
	Name                              *string             `json:"name,omitempty"`
	APIKeyID                          *int64              `json:"api_key_id,omitempty"`
	SyncEnabled                       *bool               `json:"sync_enabled,omitempty"`
	SyscheckEnabled                   *bool               `json:"syscheck_enabled,omitempty"`
	BuildInPublic                     *bool               `json:"build_in_public,omitempty"`
	Description                       *string             `json:"description,omitempty"`
	ModelOptions                      *string             `json:"model_options,omitempty"`
	MemoryLimit                       *string             `json:"memory_limit,omitempty"`
	CpuLimit                          *string             `json:"cpu_limit,omitempty"`
	BuildInPublicPlaygroundID         *int64              `json:"build_in_public_playground_id,omitempty"`
	BuildInPublicPlaygroundIdentifier string              `json:"-"`
	Settings                          map[string]any      `json:"settings,omitempty"`
	Prompt                            *string             `json:"prompt,omitempty"`
	SystemPrompt                      *string             `json:"system_prompt,omitempty"`
	SystemPromptMode                  *string             `json:"system_prompt_mode,omitempty"`
	MainMD                            *string             `json:"main_md,omitempty"`
	MainMDMode                        *string             `json:"main_md_mode,omitempty"`
	MCPJSON                           *string             `json:"mcp_json,omitempty"`
	PostInitScript                    *string             `json:"post_init_script,omitempty"`
	CustomEnv                         *string             `json:"custom_env,omitempty"`
	CLIVersion                        *string             `json:"cli_version,omitempty"`
	ProviderArgs                      map[string]any      `json:"provider_args,omitempty"`
	ProviderArgsCLI                   *string             `json:"provider_args_cli,omitempty"`
	SkillToggles                      map[string]bool     `json:"skill_toggles,omitempty"`
	RenameContext                     *AgentRenameContext `json:"-"`
}

type AgentRenameContext struct {
	ConversationClientID string `json:"conversation_client_id,omitempty"`
	ConversationTitle    string `json:"conversation_title,omitempty"`
}

func (p AgentUpdateParams) MarshalJSON() ([]byte, error) {
	if p.ClearVPN && p.VPN != nil {
		return nil, fmt.Errorf("cannot both configure and clear a VPN")
	}
	type alias AgentUpdateParams
	data, err := json.Marshal(alias(p))
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	if p.BuildInPublicPlaygroundIdentifier != "" {
		body["build_in_public_playground_id"] = p.BuildInPublicPlaygroundIdentifier
	}
	if p.ClearVPN {
		body["vpn"] = nil
	}
	return json.Marshal(body)
}

type AgentMountSpec struct {
	SourceType         string   `json:"source_type,omitempty"`
	Filename           string   `json:"filename,omitempty"`
	ContentBase64      string   `json:"content_base64,omitempty"`
	ContentPath        string   `json:"content_path,omitempty"`
	ContentType        string   `json:"content_type,omitempty"`
	ArtefactID         *int64   `json:"artefact_id,omitempty"`
	ArtefactIdentifier string   `json:"-"`
	MountPath          string   `json:"mount_path,omitempty"`
	TargetServices     []string `json:"target_services,omitempty"`
	ReadOnly           *bool    `json:"readonly,omitempty"`
}

func (p AgentMountSpec) MarshalJSON() ([]byte, error) {
	type alias AgentMountSpec
	data, err := json.Marshal(alias(p))
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	if p.ArtefactIdentifier != "" {
		body["artefact_id"] = p.ArtefactIdentifier
	}
	return json.Marshal(body)
}

type AgentChatParams struct {
	Text                     string   `json:"text"`
	ConversationID           string   `json:"conversation_id,omitempty"`
	BusyPolicy               string   `json:"busy_policy,omitempty"`
	Images                   []string `json:"images,omitempty"`
	AttachmentFilenames      []string `json:"attachmentFilenames,omitempty"`
	AttachmentFilenamesSnake []string `json:"attachment_filenames,omitempty"`
}

type AgentUploadParams struct {
	FilePath       string `json:"-"`
	FileName       string `json:"filename,omitempty"`
	ConversationID string `json:"conversation_id,omitempty"`
}

type AgentUploadResult struct {
	Filename string `json:"filename"`
}

type AgentChatSession struct {
	ID             int64   `json:"id"`
	Status         string  `json:"status"`
	ChatURL        *string `json:"chat_url"`
	Subdomain      string  `json:"subdomain"`
	ComposeProject string  `json:"compose_project"`
	Operation      string  `json:"operation,omitempty"`
	RequestStatus  string  `json:"request_status,omitempty"`
}

type AgentRuntimeStatus struct {
	VPN              *AgentVPNStatus     `json:"vpn,omitempty"`
	ID               int64               `json:"id"`
	Status           string              `json:"status"`
	ChatURL          *string             `json:"chat_url"`
	Subdomain        string              `json:"subdomain"`
	ComposeProject   string              `json:"compose_project"`
	RuntimeReachable bool                `json:"runtime_reachable"`
	Authenticated    bool                `json:"authenticated"`
	IsProcessing     bool                `json:"is_processing"`
	QueueCount       int                 `json:"queue_count"`
	LastError        *string             `json:"last_error,omitempty"`
	ProviderUsage    *AgentProviderUsage `json:"provider_usage,omitempty"`
}

type AgentPoke struct {
	ID                int64      `json:"id"`
	AgentID           int64      `json:"agent_id"`
	PlayerID          int64      `json:"player_id"`
	Schedule          string     `json:"schedule"`
	Prompt            string     `json:"prompt"`
	ConversationID    *string    `json:"conversation_id,omitempty"`
	ConversationTitle *string    `json:"conversation_title,omitempty"`
	Enabled           bool       `json:"enabled"`
	NextRunAt         *time.Time `json:"next_run_at,omitempty"`
	LastRunAt         *time.Time `json:"last_run_at,omitempty"`
	LastStatus        *string    `json:"last_status,omitempty"`
	LastError         *string    `json:"last_error,omitempty"`
	SentCount         int64      `json:"sent_count"`
	CreatedAt         *time.Time `json:"created_at,omitempty"`
	UpdatedAt         *time.Time `json:"updated_at,omitempty"`
}

type AgentPokeListParams struct {
	Page    int `url:"page,omitempty"`
	PerPage int `url:"per_page,omitempty"`
}

type AgentPokeCreateParams struct {
	Schedule       string `json:"schedule"`
	Prompt         string `json:"prompt"`
	ConversationID string `json:"conversation_id,omitempty"`
	Enabled        *bool  `json:"enabled,omitempty"`
}

func (p *AgentPokeCreateParams) Validate() error {
	v := &validator{}
	if p == nil {
		v.required("schedule", "")
		v.required("prompt", "")
		return v.err()
	}
	v.required("schedule", p.Schedule)
	v.required("prompt", p.Prompt)
	return v.err()
}

type AgentPokeUpdateParams struct {
	Schedule       *string `json:"schedule,omitempty"`
	Prompt         *string `json:"prompt,omitempty"`
	ConversationID *string `json:"conversation_id,omitempty"`
	Enabled        *bool   `json:"enabled,omitempty"`
}

type AgentConversationParams struct {
	ConversationID string `json:"conversation_id,omitempty" url:"conversation_id,omitempty"`
	Title          string `json:"title,omitempty" url:"title,omitempty"`
}

type AgentDataParams struct {
	ConversationID string `url:"conversation_id,omitempty"`
	Limit          int    `url:"limit,omitempty"`
	Tail           int    `url:"tail,omitempty"`
	Since          string `url:"since,omitempty"`
}

type AgentConversationLiveState struct {
	ConversationID    string `json:"conversationId,omitempty"`
	ConversationIDAlt string `json:"conversation_id,omitempty"`
	IsProcessing      bool   `json:"isProcessing"`
	StreamText        string `json:"streamText"`
	CurrentActivityID string `json:"currentActivityId,omitempty"`
	QueuedTurns       int    `json:"queuedTurns,omitempty"`
	StartedAt         string `json:"startedAt,omitempty"`
}

type AgentData struct {
	Content any `json:"content"`
}

type GitHubToken struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
}

type GiteaToken struct {
	Token     string `json:"token"`
	GiteaHost string `json:"gitea_host"`
	Username  string `json:"username"`
}

type AgentListParams struct {
	Q                    string `url:"q,omitempty"`
	Provider             string `url:"provider,omitempty"`
	Status               string `url:"status,omitempty"`
	Name                 string `url:"name,omitempty"`
	CreatedAfter         string `url:"created_after,omitempty"`
	CreatedBefore        string `url:"created_before,omitempty"`
	Sort                 string `url:"sort,omitempty"`
	IncludeRuntimeStatus *bool  `url:"include_runtime_status,omitempty"`
	Page                 int    `url:"page,omitempty"`
	PerPage              int    `url:"per_page,omitempty"`
}
