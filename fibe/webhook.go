package fibe

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type WebhookPayload struct {
	Event     string         `json:"event"`
	Timestamp string         `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

// VerifyWebhookSignature verifies the HMAC-SHA256 signature on a webhook request.
// Native deliveries use X-Webhook-Signature and a flat JSON body. The returned
// Data contains that body and Event comes from X-Webhook-Event. Legacy wrapped
// deliveries signed with X-Fibe-Signature keep their original representation.
// It does NOT check payload age: use VerifyWebhookSignatureWithMaxAge for replay protection.
func VerifyWebhookSignature(r *http.Request, secret string) (*WebhookPayload, error) {
	return VerifyWebhookSignatureWithMaxAge(r, secret, 0)
}

// VerifyWebhookSignatureWithMaxAge verifies the signature and optionally rejects
// payloads older than maxAge. This prevents replay attacks where a valid signed
// payload is re-sent after the fact.
//
// Recommended maxAge: 5 * time.Minute (industry standard used by Stripe, GitHub).
func VerifyWebhookSignatureWithMaxAge(r *http.Request, secret string, maxAge time.Duration) (*WebhookPayload, error) {
	if secret == "" {
		return nil, fmt.Errorf("fibe: webhook secret is empty")
	}
	if r == nil || r.Body == nil {
		return nil, fmt.Errorf("fibe: webhook request body is missing")
	}
	signature := r.Header.Get("X-Fibe-Signature")
	native := signature == ""
	if native {
		header := r.Header.Get("X-Webhook-Signature")
		if header == "" {
			return nil, fmt.Errorf("fibe: missing webhook signature header")
		}
		var ok bool
		signature, ok = strings.CutPrefix(header, "sha256=")
		if !ok {
			return nil, fmt.Errorf("fibe: invalid signature")
		}
	}

	body, err := readLimited(r.Body, maxErrorBody, "webhook body")
	if err != nil {
		return nil, fmt.Errorf("fibe: read body: %w", err)
	}

	provided, err := hex.DecodeString(signature)
	if err != nil || len(provided) != sha256.Size {
		return nil, fmt.Errorf("fibe: invalid signature")
	}

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return nil, fmt.Errorf("fibe: invalid signature")
	}

	var payload WebhookPayload
	if native {
		if err := json.Unmarshal(body, &payload.Data); err != nil {
			return nil, fmt.Errorf("fibe: decode payload: %w", err)
		}
		if payload.Data == nil {
			return nil, fmt.Errorf("fibe: webhook payload must be an object")
		}
		payload.Event = r.Header.Get("X-Webhook-Event")
		if payload.Event == "" {
			return nil, fmt.Errorf("fibe: missing X-Webhook-Event header")
		}
		switch timestamp := payload.Data["timestamp"].(type) {
		case string:
			payload.Timestamp = timestamp
		case float64:
			seconds := int64(timestamp)
			if float64(seconds) != timestamp {
				return nil, fmt.Errorf("fibe: invalid Unix timestamp")
			}
			payload.Timestamp = time.Unix(seconds, 0).UTC().Format(time.RFC3339)
		}
	} else if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("fibe: decode payload: %w", err)
	}

	if maxAge > 0 {
		if payload.Timestamp == "" {
			return nil, fmt.Errorf("fibe: payload timestamp is required")
		}
		ts, err := time.Parse(time.RFC3339, payload.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("fibe: invalid timestamp format: %w", err)
		}
		now := time.Now()
		age := now.Sub(ts)
		if age > maxAge {
			return nil, fmt.Errorf("fibe: payload too old (%s ago, max %s)", age.Round(time.Second), maxAge)
		}
		if age < -5*time.Minute {
			return nil, fmt.Errorf("fibe: payload timestamp is too far in the future")
		}
	}

	return &payload, nil
}

// ParseWebhookData extracts the strongly typed struct from the raw WebhookPayload Data map
// depending on the event prefix (e.g., "playground.created" returns a *Playground).
func ParseWebhookData(payload *WebhookPayload) (any, error) {
	if payload == nil {
		return nil, fmt.Errorf("fibe: webhook payload is nil")
	}
	dataBytes, err := json.Marshal(payload.Data)
	if err != nil {
		return nil, fmt.Errorf("fibe: marshal webhook data: %w", err)
	}

	prefix := payload.Event
	if dot := strings.Index(prefix, "."); dot != -1 {
		prefix = prefix[:dot]
	}

	switch prefix {
	case "playground":
		var p Playground
		err = json.Unmarshal(dataBytes, &p)
		return &p, err
	case "host":
		var m Host
		err = json.Unmarshal(dataBytes, &m)
		return &m, err
	case "repository":
		var p Repository
		err = json.Unmarshal(dataBytes, &p)
		return &p, err
	case "spec":
		var p Spec
		err = json.Unmarshal(dataBytes, &p)
		return &p, err
	case "agent", "mutter":
		var a Agent
		err = json.Unmarshal(dataBytes, &a)
		return &a, err
	case "template":
		var t ImportTemplate
		err = json.Unmarshal(dataBytes, &t)
		return &t, err
	case "artefact":
		var a Artefact
		err = json.Unmarshal(dataBytes, &a)
		return &a, err
	case "feedback":
		var f Feedback
		err = json.Unmarshal(dataBytes, &f)
		return &f, err
	case "api_key":
		var k APIKey
		err = json.Unmarshal(dataBytes, &k)
		return &k, err
	case "secret":
		var s Secret
		err = json.Unmarshal(dataBytes, &s)
		return &s, err
	case "webhook_endpoint":
		var w WebhookEndpoint
		err = json.Unmarshal(dataBytes, &w)
		return &w, err
	default:
		return payload.Data, nil
	}
}
