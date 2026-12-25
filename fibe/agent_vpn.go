package fibe

import "encoding/json"

// AgentVPN specifies one private network for an Agent. Reads omit Credentials.
type AgentVPN struct {
	Provider    string                   `json:"provider"`
	Options     map[string]string        `json:"options,omitempty"`
	Credentials map[string]VPNCredential `json:"credentials,omitempty"`
}

// VPNCredential uses exactly one of Value and SecretID (Enterprise).
type VPNCredential struct {
	Value    string `json:"value,omitempty"`
	SecretID string `json:"secret_id,omitempty"`
}

type AgentVPNStatus struct {
	Provider string `json:"provider"`
	State    string `json:"state"`
	Address  string `json:"address,omitempty"`
	DeviceID string `json:"device_id,omitempty"`
}

// Preserve the distinction between an omitted setting and an explicit disconnect
// through CLI file input and MCP mutation binding.
func (p *AgentUpdateParams) UnmarshalJSON(data []byte) error {
	type plain AgentUpdateParams
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if err := json.Unmarshal(data, (*plain)(p)); err != nil {
		return err
	}
	if raw, present := fields["vpn"]; present {
		p.ClearVPN = string(raw) == "null"
	}
	return nil
}
