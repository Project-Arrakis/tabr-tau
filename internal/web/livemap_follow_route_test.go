package web

import (
	"encoding/json"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The Saved map's read asks to follow the character with follow=1 (#1489): the route passes the flag on, the answer says where the character is, and the read is a GET behind the session like every other.

func TestLiveMapRouteFollowsTheCharacterOnlyWhenAskedAndOnlyWithASession(t *testing.T) {
	s := New(testsave.PlayerWithSQL(t, `update actors set map='DeepDesert' where id in (1,2,3);`), config.Dir{Path: t.TempDir()})
	h := map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token}
	read := func(query string) map[string]any {
		t.Helper()
		w := do(t, s, "GET", "http://127.0.0.1/api/livemap"+query, loop, h, nil)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", query, w.Code, w.Body.String())
		}
		var m map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatalf("%s: not JSON: %v", query, err)
		}
		return m
	}
	shown := func(m map[string]any) string { return m["config"].(map[string]any)["key"].(string) }

	m := read("?map=HaggaBasin&follow=1")
	if shown(m) != "DeepDesert" {
		t.Errorf("follow=1 opens on the character's map, got %s", shown(m))
	}
	here, _ := m["here"].(map[string]any)
	if here["map"] != "DeepDesert" || here["listed"] != true {
		t.Errorf("here: %v", m["here"])
	}
	if len(m["maps"].([]any)) != 5 {
		t.Errorf("the chooser: %v", m["maps"])
	}
	for _, q := range []string{"?map=HaggaBasin", "?map=HaggaBasin&follow=0", "?map=HaggaBasin&follow=true", "?map=HaggaBasin&follow="} {
		if k := shown(read(q)); k != "HaggaBasin" {
			t.Errorf("%s keeps the chosen map, got %s", q, k)
		}
	}
	if k := shown(read("?map=nonsense")); k != "HaggaBasin" {
		t.Errorf("an unknown key opens the Hagga Basin, got %s", k)
	}
	// no session, no answer, whatever the flag
	if w := do(t, s, "GET", "http://127.0.0.1/api/livemap?map=HaggaBasin&follow=1", loop, map[string]string{"Host": "127.0.0.1:8090"}, nil); w.Code != 403 {
		t.Errorf("without the session cookie: %d", w.Code)
	}
	// a read only: no other method is registered for the path
	if w := do(t, s, "POST", "http://127.0.0.1/api/livemap?follow=1", loop, map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token, "Content-Type": "application/json"}, []byte(`{}`)); w.Code == 200 {
		t.Errorf("POST /api/livemap must not be served")
	}
	if s.Save.Dirty() {
		t.Error("a read left the save changed")
	}
}
