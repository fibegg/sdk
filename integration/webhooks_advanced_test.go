package integration

import (
	"testing"

	"github.com/fibegg/sdk/fibe"
)

func TestWebhooks_EventTypes(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Audit Logs, Secret Vault, ENV packs, Tasks or outgoing webhooks, as named by this suite.")
	t.Parallel()
	c := userClient(t)

	types, err := c.WebhookEndpoints.EventTypes(ctx())
	requireNoError(t, err)

	if len(types) == 0 {
		t.Fatal("expected at least one event type")
	}

	knownEvents := map[string]bool{
		"playground.created":        false,
		"playground.status.changed": false,
	}

	for _, et := range types {
		if _, ok := knownEvents[et]; ok {
			knownEvents[et] = true
		}
	}

	for event, found := range knownEvents {
		if !found {
			t.Errorf("expected event type %q in list", event)
		}
	}
}

func TestWebhooks_DeliveryHistory(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Audit Logs, Secret Vault, ENV packs, Tasks or outgoing webhooks, as named by this suite.")
	t.Parallel()
	c := userClient(t)
	server, _ := newWebhookCaptureServer(t)

	createEndpoint := func(t *testing.T) int64 {
		t.Helper()
		ep, err := c.WebhookEndpoints.Create(ctx(), &fibe.WebhookEndpointCreateParams{
			URL:    server.URL + "/delivery-" + uniqueName(""),
			Secret: uniqueName("delivery-secret"),
			Events: []string{"playground.created"},
		})
		requireNoError(t, err)
		if ep.ID == nil {
			t.Fatal("expected webhook ID")
		}
		id := *ep.ID
		t.Cleanup(func() { c.WebhookEndpoints.Delete(ctx(), id) })
		return id
	}
	endpointID := createEndpoint(t)

	t.Run("test endpoint queues delivery", func(t *testing.T) {
		reqCtx, cancel := ctxTimeout(integrationHTTPTimeout())
		defer cancel()

		err := c.WebhookEndpoints.Test(reqCtx, endpointID)
		requireNoError(t, err)
	})

	t.Run("deliveries list returns results", func(t *testing.T) {
		historyEndpointID := createEndpoint(t)
		reqCtx, cancel := ctxTimeout(integrationHTTPTimeout())
		err := c.WebhookEndpoints.Test(reqCtx, historyEndpointID)
		cancel()
		requireNoError(t, err)

		waitCtx, cancel := ctxTimeout(webhookTimeout())
		defer cancel()
		deliveries, found := pollWebhookDeliveries(waitCtx, c, historyEndpointID, "webhook.test")
		if !found {
			t.Fatalf("expected delivery history to include a test delivery within %s", webhookTimeout())
		}

		if deliveries == nil {
			t.Error("expected deliveries data to be non-nil")
		}
	})

	t.Run("update endpoint events", func(t *testing.T) {
		reqCtx, cancel := ctxTimeout(integrationHTTPTimeout())
		defer cancel()

		updated, err := c.WebhookEndpoints.Update(reqCtx, endpointID, &fibe.WebhookEndpointUpdateParams{
			Events: []string{"playground.created", "agent.updated", "playground.destroyed"},
		})
		requireNoError(t, err)

		if len(updated.Events) != 3 {
			t.Errorf("expected 3 events after update, got %d", len(updated.Events))
		}
	})

	t.Run("disable and re-enable endpoint", func(t *testing.T) {
		reqCtx, cancel := ctxTimeout(integrationHTTPTimeout())
		_, err := c.WebhookEndpoints.Update(reqCtx, endpointID, &fibe.WebhookEndpointUpdateParams{
			Enabled: ptr(false),
		})
		cancel()
		requireNoError(t, err)

		reqCtx, cancel = ctxTimeout(integrationHTTPTimeout())
		got, err := c.WebhookEndpoints.Get(reqCtx, endpointID)
		cancel()
		requireNoError(t, err)
		if got.Enabled != nil && *got.Enabled {
			t.Error("expected disabled")
		}

		reqCtx, cancel = ctxTimeout(integrationHTTPTimeout())
		_, err = c.WebhookEndpoints.Update(reqCtx, endpointID, &fibe.WebhookEndpointUpdateParams{
			Enabled: ptr(true),
		})
		cancel()
		requireNoError(t, err)
	})
}

func TestWebhooks_SecretHandling(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Audit Logs, Secret Vault, ENV packs, Tasks or outgoing webhooks, as named by this suite.")
	t.Parallel()
	c := userClient(t)

	t.Run("secret shown on create only", func(t *testing.T) {
		t.Parallel()
		ep, err := c.WebhookEndpoints.Create(ctx(), &fibe.WebhookEndpointCreateParams{
			URL:    "https://sdk-webhook-secret.invalid/post-" + uniqueName(""),
			Secret: "visible-on-create-only",
			Events: []string{"playground.created"},
		})
		requireNoError(t, err)
		t.Cleanup(func() { c.WebhookEndpoints.Delete(ctx(), *ep.ID) })

		if ep.Secret == nil || *ep.Secret == "" {
			t.Error("secret should be visible on create")
		}

		got, err := c.WebhookEndpoints.Get(ctx(), *ep.ID)
		requireNoError(t, err)

		if got.Secret != nil && *got.Secret != "" {
			t.Error("secret should NOT be visible on get")
		}
	})
}
