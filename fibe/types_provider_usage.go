package fibe

import "time"

// AgentProviderUsage is the Agent's latest provider usage snapshot.
type AgentProviderUsage struct {
	SchemaVersion   int                   `json:"schema_version"`
	Kind            string                `json:"kind"`
	Provider        string                `json:"provider"`
	Subprovider     *string               `json:"subprovider"`
	AuthMode        string                `json:"auth_mode"`
	PlanLabel       *string               `json:"plan_label"`
	Status          string                `json:"status"`
	PrimaryWindowID *string               `json:"primary_window_id"`
	Windows         []ProviderUsageWindow `json:"windows"`
	OverageStatus   *string               `json:"overage_status"`
	UsingOverage    bool                  `json:"using_overage"`
	Balance         *ProviderUsageBalance `json:"balance"`
	SessionUsage    *ProviderSessionUsage `json:"session_usage"`
	QuotaError      *string               `json:"quota_error"`
	Source          string                `json:"source"`
	ObservedAt      time.Time             `json:"observed_at"`
	Refreshable     bool                  `json:"refreshable"`
}

// ProviderUsageWindow describes a provider's rate-limit window.
type ProviderUsageWindow struct {
	ID               string     `json:"id"`
	Label            string     `json:"label"`
	WindowSeconds    int64      `json:"window_seconds"`
	UsedPercent      float64    `json:"used_percent"`
	RemainingPercent float64    `json:"remaining_percent"`
	ResetsAt         *time.Time `json:"resets_at"`
	Status           string     `json:"status"`
}

// ProviderUsageBalance describes prepaid funds or provider credits.
type ProviderUsageBalance struct {
	Currency   string     `json:"currency"`
	Remaining  *float64   `json:"remaining"`
	Limit      *float64   `json:"limit"`
	Used       *float64   `json:"used"`
	Granted    *float64   `json:"granted"`
	ToppedUp   *float64   `json:"topped_up"`
	Unlimited  bool       `json:"unlimited"`
	IsFreeTier bool       `json:"is_free_tier"`
	ResetsAt   *time.Time `json:"resets_at"`
}

// ProviderSessionUsage reports tokens and any known cost for the Agent session.
type ProviderSessionUsage struct {
	InputTokens       int64    `json:"input_tokens"`
	OutputTokens      int64    `json:"output_tokens"`
	CachedInputTokens int64    `json:"cached_input_tokens"`
	TotalCostUSD      *float64 `json:"total_cost_usd"`
}
