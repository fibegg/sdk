package fibe

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSpecServiceRoundTrip(t *testing.T) {
	const payload = `{"services":[{"name":"web","type":"dynamic","branch":"release","production":false,"zerodowntime":true,"healthcheck_path":"/ready","healthcheck_interval":"5s","healthcheck_timeout":"3s","healthcheck_retries":4,"healthcheck_start_period":"1s","create_branch":false,"base_branch":"main","start_command":"serve","build_target":"app","build_args":{"MODE":"dev"}},{"name":"db","type":"static"}]}`
	var update SpecUpdateParams
	if err := json.Unmarshal([]byte(payload), &update); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(update)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal([]byte(payload), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(wire, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("service fields changed: %s", wire)
	}
}
