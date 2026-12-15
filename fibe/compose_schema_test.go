package fibe

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"gopkg.in/yaml.v3"
)

const testFibeComposeSchema = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "x-fibe.gg": { "version": "1" },
  "type": "object",
  "required": ["services"],
  "properties": {
    "services": {
      "type": "object",
      "additionalProperties": { "$ref": "#/$defs/service" }
    }
  },
  "additionalProperties": true,
  "$defs": {
    "service": {
      "type": "object",
      "properties": {
        "replicas": { "type": "integer" },
        "labels": { "$ref": "#/$defs/labels" }
      },
      "additionalProperties": true
    },
    "labels": {
      "type": ["object", "array"],
      "if": { "type": "array" },
      "then": { "$ref": "#/$defs/labelsArray" },
      "else": { "$ref": "#/$defs/labelsObject" }
    },
    "booleanLabel": {"anyOf": [{"type":"boolean"}, {"enum":["true","false"]}]},
    "labelsObject": {
      "properties": {
        "fibe.gg/one_shot": {"$ref":"#/$defs/booleanLabel"},
        "fibe.gg/port": {},
        "fibe.gg/visibility": {}
      },
      "type": "object",
      "propertyNames": { "$ref": "#/$defs/labelName" },
      "additionalProperties": true
    },
    "labelsArray": {
      "type": "array",
      "items": {
        "anyOf": [
          { "pattern": "^fibe\\.gg/port(?:=.*)?$" },
          { "pattern": "^fibe\\.gg/visibility(?:=.*)?$" },
          { "pattern": "^fibe\\.gg/one_shot=(true|false)$" },
          { "type": "string", "not": { "pattern": "^fibe\\.gg/" } }
        ]
      }
    },
    "labelName": {
      "anyOf": [
        { "enum": ["fibe.gg/one_shot", "fibe.gg/port", "fibe.gg/visibility"] },
        { "not": { "pattern": "^fibe\\.gg/" } }
      ]
    }
  }
}`

func TestValidateComposeWithParamsHonorsFIBESchemaURL(t *testing.T) {
	var schemaRequests atomic.Int64
	schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		schemaRequests.Add(1)
		w.Header().Set("Content-Type", "application/schema+json")
		_, _ = w.Write([]byte(testFibeComposeSchema))
	}))
	defer schemaServer.Close()
	t.Setenv("FIBE_SCHEMA_URL", schemaServer.URL)

	var apiRequests atomic.Int64
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiRequests.Add(1)
		if r.URL.Path != "/api/compose_validations" {
			t.Fatalf("unexpected API path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ComposeValidation{Valid: true})
	}))
	defer apiServer.Close()

	client := NewClient(WithAPIKey("test"), WithBaseURL(apiServer.URL), WithMaxRetries(0))
	result, err := client.Specs.ValidateCompose(context.Background(), "services:\n  web:\n    image: nginx\n")
	if err != nil {
		t.Fatalf("ValidateCompose returned error: %v", err)
	}
	if !result.Valid {
		t.Fatalf("expected valid result, got %#v", result)
	}
	if schemaRequests.Load() != 1 {
		t.Fatalf("expected one schema request, got %d", schemaRequests.Load())
	}
	if apiRequests.Load() != 1 {
		t.Fatalf("expected one API request, got %d", apiRequests.Load())
	}
}

func TestComposeSchemaURLAndBodyAreStrictlyValidated(t *testing.T) {
	client := NewClient(WithAPIKey("test"), WithBaseURL("https://fibe.gg"), WithMaxRetries(0))
	for _, raw := range []string{
		"file:///tmp/schema.json",
		"https://user:password@example.com/schema.json",
		"https://example.com/schema.json#fragment",
		"://broken",
	} {
		t.Run(raw, func(t *testing.T) {
			t.Setenv("FIBE_SCHEMA_URL", raw)
			if _, _, err := client.Specs.fetchComposeSchema(context.Background()); err == nil {
				t.Fatal("invalid schema URL accepted")
			}
		})
	}

	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "trailing", body: testFibeComposeSchema + ` {}`},
		{name: "oversized", body: `{"padding":"` + strings.Repeat("x", int(maxResponseBody)) + `"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tc.body))
			}))
			defer schemaServer.Close()
			t.Setenv("FIBE_SCHEMA_URL", schemaServer.URL)
			if _, _, err := client.Specs.fetchComposeSchema(context.Background()); err == nil {
				t.Fatal("invalid schema body accepted")
			}
		})
	}
}

func TestComposeSchemaIsFetchedEveryTimeAndCompiledByDigest(t *testing.T) {
	var requests atomic.Int64
	schema := strings.Replace(testFibeComposeSchema, `"type": "object"`, `"title": "cache-test", "type": "object"`, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(schema))
	}))
	defer server.Close()
	t.Setenv("FIBE_SCHEMA_URL", server.URL)
	client := NewClient(WithAPIKey("test"), WithBaseURL("https://fibe.gg"), WithMaxRetries(0))
	for i := 0; i < 2; i++ {
		data, schemaURL, err := client.Specs.fetchComposeSchema(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		first, err := compileComposeSchema(data, schemaURL)
		if err != nil {
			t.Fatal(err)
		}
		second, err := compileComposeSchema(data, schemaURL)
		if err != nil || first != second {
			t.Fatalf("compiled schema was not reused: first=%p second=%p err=%v", first, second, err)
		}
	}
	if requests.Load() != 2 {
		t.Fatalf("schema fetches=%d want 2", requests.Load())
	}
}

func TestValidateComposeWithParamsStopsBeforeServerOnSchemaFailure(t *testing.T) {
	schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/schema+json")
		_, _ = w.Write([]byte(testFibeComposeSchema))
	}))
	defer schemaServer.Close()
	t.Setenv("FIBE_SCHEMA_URL", schemaServer.URL)

	var apiRequests atomic.Int64
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiRequests.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer apiServer.Close()

	client := NewClient(WithAPIKey("test"), WithBaseURL(apiServer.URL), WithMaxRetries(0))
	result, err := client.Specs.ValidateCompose(context.Background(), "services:\n  web:\n    image: nginx\n    labels:\n      fibe.gg/unknown: nope\n")
	if err != nil {
		t.Fatalf("ValidateCompose returned error: %v", err)
	}
	if result.Valid {
		t.Fatalf("expected invalid schema preflight result")
	}
	if !slices.Equal(result.Errors, []string{"Service 'web': unknown label 'fibe.gg/unknown'"}) {
		t.Fatalf("unexpected schema errors: %v", result.Errors)
	}
	if apiRequests.Load() != 0 {
		t.Fatalf("expected no API requests after schema failure, got %d", apiRequests.Load())
	}
}

func TestComposeSchemaDiagnostics(t *testing.T) {
	schema := []byte(testFibeComposeSchema)
	compiled, err := compileComposeSchema(schema, "https://example.test/compose.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, input string
		want        []string
	}{
		{"mapping", "services: {seed-map: {labels: {fibe.gg/typo: hidden}}}", []string{
			"Service 'seed-map': unknown label 'fibe.gg/typo'",
		}},
		{"list", "services: {api: {labels: ['fibe.gg/typo=hidden=more', 'fibe.gg/typo=hidden']}}", []string{
			"Service 'api': unknown label 'fibe.gg/typo'",
		}},
		{"different services", "services: {web: {labels: {fibe.gg/typo: hidden, fibe.gg/one_shot: hidden}}, api: {labels: ['fibe.gg/one_shot=hidden']}}", []string{
			"Service 'api': 'fibe.gg/one_shot' must be true or false",
			"Service 'web': 'fibe.gg/one_shot' must be true or false",
			"Service 'web': unknown label 'fibe.gg/typo'",
		}},
		{"wrong type", "services: {api: {labels: hidden}}", []string{
			"/services/api/labels: expected array or object",
		}},
		{"escaped path", "services: {'foo/bar~': {replicas: hidden}}", []string{
			"/services/foo~1bar~0/replicas: expected integer",
		}},
		{"missing services", "{}", []string{"/: missing required property 'services'"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var doc any
			if err := yaml.Unmarshal([]byte(tc.input), &doc); err != nil {
				t.Fatal(err)
			}
			err := compiled.Validate(doc)
			if err == nil {
				t.Fatal("expected invalid input")
			}
			if got := validationErrorMessages(err, doc, schema); !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestComposeLabelDiagnosticsAcrossSchemaAlternatives(t *testing.T) {
	// Older schemas express the mapping/list choice with oneOf.
	var schema map[string]any
	if err := json.Unmarshal([]byte(testFibeComposeSchema), &schema); err != nil {
		t.Fatal(err)
	}
	schema["$defs"].(map[string]any)["labels"] = json.RawMessage(`{"oneOf":[{"$ref":"#/$defs/labelsObject"},{"$ref":"#/$defs/labelsArray"}]}`)
	data, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := compileComposeSchema(data, "https://example.test/alternate.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := yaml.Unmarshal([]byte("services: {api: {labels: {fibe.gg/nope: hidden}}, web: {labels: ['fibe.gg/nope=hidden']}}"), &doc); err != nil {
		t.Fatal(err)
	}
	err = compiled.Validate(doc)
	if err == nil {
		t.Fatal("expected invalid labels")
	}
	want := []string{"Service 'api': unknown label 'fibe.gg/nope'", "Service 'web': unknown label 'fibe.gg/nope'"}
	if got := validationErrorMessages(err, doc, data); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
