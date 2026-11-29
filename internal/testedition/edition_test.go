package testedition

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModes(t *testing.T) {
	for value, want := range map[string]string{"": Full, Full: Full, Enterprise: Enterprise, Community: Community} {
		mode, e := Mode(value)
		if e != nil || mode != want {
			t.Fatalf("%q: %s %v", value, mode, e)
		}
	}
	for _, value := range []string{"comunity", "Community", "enterprise ", "none"} {
		if _, e := Mode(value); e == nil {
			t.Fatalf("accepted %q", value)
		}
	}
}
func TestCommunityServerIdentity(t *testing.T) {
	for _, edition := range []string{"community", "enterprise", ""} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/route-manifest.json" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected manifest request")
			}
			_, _ = w.Write([]byte(`{"edition":"` + edition + `"}`))
		}))
		err := CheckServer(srv.URL)
		srv.Close()
		if (err == nil) != (edition == Community) {
			t.Fatalf("edition %q: %v", edition, err)
		}
	}
}
