package web

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/layoutroll"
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

// The Saved map's Deep Desert picture is the one of the layout in the Game.ini of the config folder, through the route (#1551): the config names a picture of the folder the page can ask for and
// gets its own bytes, another layout gives another picture, and a folder with no layout line gives a plain grid with the note, in the same frame.
func TestLiveMapRouteGivesTheDeepDesertPictureOfTheLayoutInGameIni(t *testing.T) {
	dir := t.TempDir()
	line := func(n string) string {
		return layoutroll.Key + "=((\"/Game/Maps/DD\",(WorldLayoutsSettingsList=((Content=\"/Game/L00\")),WorldLayoutIndexInSingleplayer=" + n + ")))"
	}
	setLayout := func(n string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, layoutroll.FileName), []byte("["+layoutroll.Section+"]\n"+line(n)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := New(testsave.Player(t), config.Dir{Path: dir})
	h := map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token}
	read := func() map[string]any {
		t.Helper()
		w := do(t, s, "GET", "http://127.0.0.1/api/livemap?map=DeepDesert", loop, h, nil)
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		var m map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	// no layout line: no picture, the note, the frame of the picture all the same
	m := read()
	cfg := m["config"].(map[string]any)
	if cfg["image"] != "" || m["pictureNote"] == nil || cfg["minX"].(float64) != -1270000 || cfg["maxY"].(float64) != 1168400 {
		t.Fatalf("no layout line: config %v, note %v", cfg, m["pictureNote"])
	}
	seen := map[string]bool{}
	for _, n := range []string{"0", "6", "11"} {
		setLayout(n)
		m = read()
		cfg = m["config"].(map[string]any)
		img, _ := cfg["image"].(string)
		if _, has := m["pictureNote"]; has || !strings.HasPrefix(img, "/maps/relief/") || seen[img] {
			t.Fatalf("layout %s: image %q (seen before: %v), note %v", n, img, seen[img], m["pictureNote"])
		}
		seen[img] = true
		w := do(t, s, "GET", "http://127.0.0.1"+img, loop, h, nil)
		want, err := static.ReadFile("static" + img)
		if err != nil || w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) || w.Header().Get("Content-Type") != "image/webp" {
			t.Errorf("layout %s: %s served %d, type %q, its own bytes = %v (%v)", n, img, w.Code, w.Header().Get("Content-Type"), bytes.Equal(w.Body.Bytes(), want), err)
		}
	}
	// the picture that was removed is gone
	if w := do(t, s, "GET", "http://127.0.0.1/maps/deep-desert.png", loop, h, nil); w.Code != 404 {
		t.Errorf("/maps/deep-desert.png: %d, want 404", w.Code)
	}
}
