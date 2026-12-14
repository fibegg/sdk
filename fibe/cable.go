package fibe

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/coder/websocket"
)

const (
	actionCableProtocol = "actioncable-v1-json"
	// #nosec G101 -- this is a WebSocket subprotocol prefix, not a credential.
	apiKeyProtocolPrefix = "fibe-api-key."
)

type CableService struct {
	client *Client
}

type CableEvent struct {
	Resource   string          `json:"resource"`
	Message    any             `json:"message"`
	Raw        json.RawMessage `json:"raw,omitempty"`
	ReceivedAt time.Time       `json:"received_at"`
}

func (s *CableService) SubscribeResource(ctx context.Context, resource string) (<-chan CableEvent, <-chan error) {
	events := make(chan CableEvent)
	errs := make(chan error, 1)
	go func() {
		defer close(events)
		defer close(errs)
		if resource == "" {
			errs <- fmt.Errorf("resource is required")
			return
		}
		identifier := map[string]any{
			"channel":  "ApiResourceChannel",
			"resource": resource,
		}
		if err := s.subscribeCable(ctx, resource, identifier, 0, events); err != nil && ctx.Err() == nil {
			errs <- err
		}
	}()
	return events, errs
}

func (s *CableService) SubscribePlayground(ctx context.Context, playgroundID int64) (<-chan CableEvent, <-chan error) {
	events := make(chan CableEvent, 16)
	errs := make(chan error, 1)
	go func() {
		defer close(events)
		defer close(errs)
		if playgroundID <= 0 {
			errs <- fmt.Errorf("playground id is required")
			return
		}
		identifier := map[string]any{
			"channel":     "ResourceChannel",
			"resource":    "Playground",
			"resource_id": playgroundID,
		}
		if err := s.subscribeCable(ctx, "Playground", identifier, 0, events); err != nil && ctx.Err() == nil {
			errs <- err
		}
	}()
	return events, errs
}

func (s *CableService) SubscribeLogStream(ctx context.Context, playgroundID int64, service string, opts *LogsStreamOptions) (<-chan LogStreamEvent, <-chan error) {
	events := make(chan LogStreamEvent, 64)
	errs := make(chan error, 1)
	go func() {
		defer close(events)
		defer close(errs)
		if err := s.subscribeLogStream(ctx, playgroundID, service, opts, events); err != nil && ctx.Err() == nil {
			errs <- err
		}
	}()
	return events, errs
}

func (s *CableService) subscribeLogStream(ctx context.Context, playgroundID int64, service string, opts *LogsStreamOptions, events chan<- LogStreamEvent) error {
	if playgroundID <= 0 {
		return fmt.Errorf("playground id is required")
	}
	identifier := map[string]any{
		"channel":       "PlaygroundLogsChannel",
		"playground_id": playgroundID,
		"subscriber_id": logSubscriberID(),
	}
	if service != "" {
		identifier["channel"] = "ContainerLogsChannel"
		identifier["service_name"] = service
	}
	if opts != nil && opts.Tail > 0 {
		identifier["tail"] = opts.Tail
	}

	cableEvents := make(chan CableEvent, 64)
	errs := make(chan error, 1)
	go func() {
		defer close(cableEvents)
		defer close(errs)
		if err := s.subscribeCable(ctx, "LogStream", identifier, 15*time.Second, cableEvents); err != nil && ctx.Err() == nil {
			errs <- err
		}
	}()

	for cableEvents != nil || errs != nil {
		select {
		case ev, ok := <-cableEvents:
			if !ok {
				cableEvents = nil
				continue
			}
			var logEvent LogStreamEvent
			if err := json.Unmarshal(ev.Raw, &logEvent); err != nil {
				return err
			}
			logEvent.ReceivedAt = ev.ReceivedAt
			select {
			case events <- logEvent:
			case <-ctx.Done():
				return ctx.Err()
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (s *CableService) subscribeCable(ctx context.Context, label string, identifier map[string]any, heartbeatInterval time.Duration, events chan<- CableEvent) error {
	if s.client.cfg.apiKey == "" {
		return fmt.Errorf("api key is required")
	}
	origin, err := s.client.cableOrigin()
	if err != nil {
		return err
	}
	if owner := s.client.cfg.expectedOwner; owner != nil {
		if owner.OwnerID <= 0 || (owner.OwnerType != "Player" && owner.OwnerType != "Team") {
			return fmt.Errorf("invalid owner context")
		}
		identifier["owner_type"] = owner.OwnerType
		identifier["owner_id"] = strconv.FormatInt(owner.OwnerID, 10)
	}

	conn, _, err := websocket.Dial(ctx, s.client.cableURL(), &websocket.DialOptions{
		HTTPClient: s.client.http,
		HTTPHeader: http.Header{
			"Authorization": []string{"Bearer " + s.client.cfg.apiKey},
			"Origin":        []string{origin},
		},
		Subprotocols: []string{
			actionCableProtocol,
			apiKeyProtocolPrefix + base64.RawURLEncoding.EncodeToString([]byte(s.client.cfg.apiKey)),
		},
	})
	if err != nil {
		return err
	}
	defer conn.Close(websocket.StatusNormalClosure, "closing")
	conn.SetReadLimit(maxResponseBody)

	identifierJSON, err := json.Marshal(identifier)
	if err != nil {
		return err
	}
	subscribeBody, err := json.Marshal(map[string]string{
		"command":    "subscribe",
		"identifier": string(identifierJSON),
	})
	if err != nil {
		return err
	}
	if err := conn.Write(ctx, websocket.MessageText, subscribeBody); err != nil {
		return err
	}
	heartbeatCtx, stopHeartbeat := context.WithCancel(ctx)
	defer stopHeartbeat()
	heartbeatErr := make(chan error, 1)
	if heartbeatInterval > 0 {
		go func() {
			if err := sendCableHeartbeats(heartbeatCtx, conn, string(identifierJSON), heartbeatInterval); err != nil {
				heartbeatErr <- err
				_ = conn.CloseNow()
			}
		}()
	}

	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			select {
			case heartbeatFailure := <-heartbeatErr:
				return heartbeatFailure
			default:
			}
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure {
				return nil
			}
			return err
		}
		if typ != websocket.MessageText && typ != websocket.MessageBinary {
			continue
		}
		event, ok, err := parseCableFrame(label, data)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case events <- event:
		}
	}
}

func sendCableHeartbeats(ctx context.Context, conn *websocket.Conn, identifier string, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			data, err := json.Marshal(map[string]string{"action": "heartbeat"})
			if err != nil {
				return err
			}
			body, err := json.Marshal(map[string]string{
				"command":    "message",
				"identifier": identifier,
				"data":       string(data),
			})
			if err != nil {
				return err
			}
			if err := conn.Write(ctx, websocket.MessageText, body); err != nil {
				return fmt.Errorf("cable heartbeat: %w", err)
			}
		}
	}
}

func logSubscriberID() string {
	return fmt.Sprintf("sdk-%d", time.Now().UnixNano())
}

func (c *Client) cableURL() string {
	u, err := url.Parse(c.cfg.baseURL())
	if err != nil {
		return c.cfg.baseURL() + "/cable"
	}
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	default:
		u.Scheme = "wss"
	}
	u.Path = "/cable"
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

// Native WebSocket clients send the same API origin that a browser would use.
// Proxy transport addresses and API paths never become an origin claim.
func (c *Client) cableOrigin() (string, error) {
	base, err := resolveBaseURL(c.cfg.domain)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String(), nil
}

func parseCableFrame(resource string, data []byte) (CableEvent, bool, error) {
	var frame struct {
		Type    string          `json:"type"`
		Message json.RawMessage `json:"message"`
	}
	if err := json.Unmarshal(data, &frame); err != nil {
		return CableEvent{}, false, err
	}
	switch frame.Type {
	case "welcome", "ping", "confirm_subscription":
		return CableEvent{}, false, nil
	case "reject_subscription":
		return CableEvent{}, false, fmt.Errorf("cable subscription rejected")
	}
	if len(frame.Message) == 0 || string(frame.Message) == "null" {
		return CableEvent{}, false, nil
	}
	var message any
	if err := json.Unmarshal(frame.Message, &message); err != nil {
		return CableEvent{}, false, err
	}
	return CableEvent{
		Resource:   resource,
		Message:    message,
		Raw:        append(json.RawMessage(nil), frame.Message...),
		ReceivedAt: time.Now().UTC(),
	}, true, nil
}
