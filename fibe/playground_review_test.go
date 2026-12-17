package fibe

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestServerInfoOmitsCredentialsWithoutWeakeningPrivateRequests(t *testing.T) {
	_, server := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/up.json" {
			for _, k := range []string{"Authorization", "X-Fibe-Expected-Owner-Type", "X-Fibe-Expected-Owner-ID"} {
				if r.Header.Get(k) != "" {
					t.Errorf("public request included %s", k)
				}
			}
			json.NewEncoder(w).Encode(ServerInfo{Status: "ok"})
		} else {
			if r.Header.Get("Authorization") == "" || r.Header.Get("X-Fibe-Expected-Owner-ID") != "2" {
				t.Error("private request lost owner")
			}
			json.NewEncoder(w).Encode(map[string]int{"id": 2})
		}
	})
	for _, owner := range []string{"Player", "Team"} {
		client := NewClient(WithAPIKey("example"), WithBaseURL(server.URL), WithOwnerContext(OwnerContext{OwnerType: owner, OwnerID: 2}))
		result, err := client.ServerInfo.Get(t.Context())
		if err != nil || result.Status != "ok" {
			t.Fatalf("%v %v", result, err)
		}
		if err := client.Ping(t.Context()); err == nil {
			t.Fatal("missing response owner accepted")
		}
	}
}

func TestSwitchDraftAndFailedRollout(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/playgrounds/7":
			w.Write([]byte(`{"id":7,"spec_id":9}`))
		case "/api/specs/9":
			w.Write([]byte(`{"id":9,"source_template_version_id":1}`))
		case "/api/specs/9/template_switch_previews":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["target_template_version_id"] != nil || body["draft"] == nil {
				t.Errorf("unexpected draft request %v", body)
			}
			w.Write([]byte(`{"target_template_version":{"draft":true}}`))
		case "/api/specs/9/template_switches":
			w.Write([]byte(`{"status":"success","target_template_version":{"id":2},"spec":{"id":9,"source_template_version_id":2}}`))
		case "/api/playgrounds/7/status":
			w.Write([]byte(`{"id":7,"status":"error"}`))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(400)
		}
	})
	for _, id := range []int64{0, 10} {
		result, err := c.SwitchPlaygroundTemplate(t.Context(), &PlaygroundTemplateSwitchParams{Mode: "preview", PlaygroundID: 7, TemplateBody: "services: {}", TemplateID: id})
		if err != nil || !result.SwitchResult.TargetTemplateVersion.Draft {
			t.Fatalf("%v %v", result, err)
		}
	}
	no := false
	result, err := c.SwitchPlaygroundTemplate(t.Context(), &PlaygroundTemplateSwitchParams{PlaygroundID: 7, TemplateVersionID: 2, Wait: true, DiagnoseOnFailure: &no})
	var failed *RolloutWaitError
	if !errors.As(err, &failed) || failed.Result != result || result.SwitchResult == nil || result.WaitResults[0]["status"] != "error" {
		t.Fatalf("%v %v", result, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	if r := waitForTemplateSwitchRollout(ctx, c, 7, 0); r["timed_out"] != true || r["success"] != false {
		t.Fatal(r)
	}
}

func TestCancelDeploymentUsesExactOperation(t *testing.T) {
	c, s := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if r.Method != "POST" || r.URL.Path != "/api/playgrounds/7/operations" || json.NewDecoder(r.Body).Decode(&body) != nil || body["action_type"] != "cancel" || body["operation_id"] != "original" {
			t.Errorf("bad cancel %s %v", r.URL.Path, body)
		}
		w.WriteHeader(202)
		json.NewEncoder(w).Encode(DeploymentCancellation{PlaygroundID: 7, OperationID: "original", State: "cancellation_pending"})
	})
	defer s.Close()
	if _, err := c.Playgrounds.CancelDeployment(context.Background(), "7", " "); err == nil {
		t.Fatal("missing operation accepted")
	}
	result, err := c.Playgrounds.CancelDeployment(context.Background(), "7", "original")
	if err != nil || result.State != "cancellation_pending" {
		t.Fatalf("cancel %v %v", result, err)
	}
}

func TestRolloutDeadlineIncludesInFlightStatusRead(t *testing.T) {
	entered := make(chan struct{}, 1)
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-r.Context().Done()
	})
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	got := waitForTemplateSwitchRollout(ctx, c, 7, 250*time.Millisecond)
	if len(entered) == 0 || got["timed_out"] != true || got["success"] != false {
		t.Fatalf("expected timeout during status request: %v", got)
	}
}

func TestPublicServerInfoPreservesFailures(t *testing.T) {
	for _, code := range []int{200, 403} {
		c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code); w.Write([]byte("{")) })
		if _, err := c.ServerInfo.Get(t.Context()); err == nil {
			t.Fatalf("accepted malformed response with status %d", code)
		}
	}
}

func TestPlaygroundStopDeadline(t *testing.T) {
	at := time.Date(2027, 1, 15, 18, 0, 0, 0, time.UTC)
	never := true
	create := PlaygroundCreateParams{Name: "demo", SpecID: 1, StopsAt: &at}
	update := PlaygroundUpdateParams{StopsAt: &at}
	if create.Validate() != nil || update.Validate() != nil {
		t.Fatal("valid Stop rejected")
	}
	create.ExpiresAt = &at
	update.NeverExpire = &never
	if create.Validate() == nil || update.Validate() == nil {
		t.Fatal("conflicting deadlines accepted")
	}
	var pg Playground
	if err := json.Unmarshal([]byte(`{"stops_at":"2027-01-15T18:00:00Z","expires_at":null}`), &pg); err != nil || pg.StopsAt == nil || !pg.StopsAt.Equal(at) || pg.ExpiresAt != nil {
		t.Fatalf("unexpected schedule: %+v, %v", pg, err)
	}
}
