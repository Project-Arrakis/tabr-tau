package web

import (
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/ops"
)

// A request body over the route's limit is answered 413 with a sentence about its size, not "invalid JSON body" (#620, D10-1).
func TestAnOversizedRequestBodyIsAnswered413WithItsLimit(t *testing.T) {
	s := newTestServer(t)
	called := false
	s.post("/api/test-oversize", func(a ops.Args) (any, error) { called = true; return map[string]any{"ok": true}, nil })
	big := `{"text":"` + strings.Repeat("x", 5<<20) + `"}` // the default limit of a route is 4 MiB
	w := postEdit(t, s, "/api/test-oversize", big)
	if w.Code != 413 {
		t.Fatalf("status %d, want 413: %.200s", w.Code, w.Body.String())
	}
	m := decodeBody(t, w)
	msg, _ := m["error"].(string)
	if m["code"] != "too_large" || !strings.Contains(msg, "4 MiB") || strings.Contains(msg, "JSON") {
		t.Fatalf("the answer must name the limit and not blame the JSON: %v", m)
	}
	if called {
		t.Fatal("the handler ran for a body it could not read")
	}
}

// A body that holds anything after its first JSON value is refused, so a handler never acts on part of what was sent (#620, D10-1).
func TestARequestBodyWithDataAfterTheObjectIsRefused(t *testing.T) {
	s := newTestServer(t)
	called := false
	s.post("/api/test-trailing", func(a ops.Args) (any, error) { called = true; return map[string]any{"ok": true}, nil })
	for _, body := range []string{`{"a":1} {"b":2}`, `{"a":1}x`, `{"a":1}{"b":2}`} {
		called = false
		w := postEdit(t, s, "/api/test-trailing", body)
		if w.Code != 400 {
			t.Errorf("%q: status %d, want 400: %s", body, w.Code, w.Body.String())
		}
		if called {
			t.Errorf("%q: the handler ran", body)
		}
	}
	// What was accepted before still is: an empty body, the object alone, and the object followed by white space.
	for _, body := range []string{``, `{}`, `{"a":1}`, "{\"a\":1}\n", "{\"a\":1} \r\n\t"} {
		if w := postEdit(t, s, "/api/test-trailing", body); w.Code != 200 {
			t.Errorf("%q: status %d, want 200: %s", body, w.Code, w.Body.String())
		}
	}
}
