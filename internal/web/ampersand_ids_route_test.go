package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #1346: three Building Sets have a literal "&" in their template id. The page sends an id in a JSON body (never in a URL), so the "&" travels as a JSON string; these tests hold
// the routes that take an id: the three are given and written exactly, everything else with an "&" is refused (422 bad_argument) and writes nothing, and the answers, the write log
// and the exports carry the id as it is.

var ampSets = map[string]string{
	"MTX_Leto_Chair_&_Desk_pack_Patent":        "Duke Leto's Desk & Chair",
	"MTX_Reception_Light_&_Carpet_pack_Patent": "Reception Hall Light & Carpet Pack",
	"MTX_Wall_Reliefs_&_Artwork_pack_Patent":   "Wall Reliefs & Artwork Pack",
}

func ampRows(t *testing.T, path string) map[string]int64 {
	t.Helper()
	chk, err := save.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer chk.Close()
	rows, err := chk.Query(`select template_id t, count(*) n from items where template_id like '%&%' group by template_id`)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, r := range rows {
		out[r["t"].(string)] = r["n"].(int64)
	}
	return out
}

func jsonBody(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTheCatalogRouteServesTheThreeAmpersandIdsExactly(t *testing.T) {
	s := New(testsave.Empty(t), config.Dir{Path: t.TempDir()})
	h := map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token}
	w := do(t, s, "GET", "http://127.0.0.1/api/catalog/items", loop, h, nil)
	var items []struct{ ID, Name, Category, Source string }
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, it := range items {
		if strings.Contains(it.ID, "&") {
			found[it.ID] = it.Name
			if it.Category != "buildings" || it.Source != "BuildingSets" {
				t.Errorf("%+v", it)
			}
		}
	}
	if len(found) != len(ampSets) {
		t.Fatalf("%d ids with an ampersand are served, want %d: %v", len(found), len(ampSets), found)
	}
	for id, name := range ampSets {
		if found[id] != name {
			t.Errorf("%s is served as %q, want %q", id, found[id], name)
		}
	}
	// the body holds no entity: encoding/json writes the character as its own escape, which the page's JSON.parse reads back as "&"
	if strings.Contains(w.Body.String(), "&amp;") {
		t.Errorf("the catalog is JSON, not markup")
	}
}

func TestGiveItemAndTheQueueWriteTheAmpersandSetsAndLogThemByName(t *testing.T) {
	s := New(testsave.Player(t), config.Dir{Path: t.TempDir()})
	dir := t.TempDir()
	s.KeepPendingEdits(dir)
	var items []map[string]any
	for id := range ampSets {
		items = append(items, map[string]any{"template_id": id, "quantity": 1, "quality": 0})
	}
	w := postEdit(t, s, "/api/player/give-items", jsonBody(t, map[string]any{"items": items}))
	m := decodeBody(t, w)
	if w.Code != http.StatusOK || m["ok"] != true || m["outcome"] != "written" || m["given"] != float64(3) || m["requested"] != float64(3) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	got := ampRows(t, s.Save.Path)
	for id := range ampSets {
		if got[id] != 1 {
			t.Errorf("%s: %d rows in the file, want 1 (%v)", id, got[id], got)
		}
	}
	if len(got) != 3 {
		t.Errorf("only the three: %v", got)
	}
	// a single give, for each, in a save of its own
	for id, name := range ampSets {
		s1 := New(testsave.Player(t), config.Dir{Path: t.TempDir()})
		d1 := t.TempDir()
		s1.KeepPendingEdits(d1)
		w := postEdit(t, s1, "/api/player/give", jsonBody(t, map[string]any{"template_id": id, "quantity": 1}))
		if m := decodeBody(t, w); w.Code != http.StatusOK || m["outcome"] != "written" || m["given"] != float64(1) {
			t.Fatalf("%s: %d %s", id, w.Code, w.Body.String())
		}
		if g := ampRows(t, s1.Save.Path); len(g) != 1 || g[id] != 1 {
			t.Errorf("%s: %v", id, g)
		}
		b, err := os.ReadFile(filepath.Join(d1, "write-log.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		var l struct {
			Ops []string `json:"ops"`
		}
		if err := json.Unmarshal(b, &l); err != nil || len(l.Ops) != 1 || l.Ops[0] != "Give 1 x "+name+" (grade 0)" {
			t.Errorf("%s: the log line reads %v (%v) in %s", id, l.Ops, err, b)
		}
	}
}

func TestEveryRouteThatTakesAnIdRefusesAHostileAmpersandIdAndWritesNothing(t *testing.T) {
	s := New(testsave.Player(t), config.Dir{Path: t.TempDir()})
	for _, id := range []string{
		"A&B", "&", "&&", "MTX_Leto_Chair_&&_Desk_pack_Patent", "MTX_Leto_Chair_&amp;_Desk_pack_Patent", "&MTX_Leto_Chair_&_Desk_pack_Patent", "MTX_Leto_Chair_&_Desk_pack_Patent&",
		"MTX_Leto_Chair_&_Desk_pack_Patent ", "MTX_Leto_Chair_&_Desk_pack_Patent\n", "MTX_Leto_Chair_&_Desk_pack_Patent'; drop table items;--", `MTX_Leto_Chair_&_Desk_pack_Patent"`,
		"MTX_Leto_Chair_&_Desk_pack_Patent/..", `MTX_Leto_Chair_&\_Desk_pack_Patent`, "MTX_Leto_Chair_&<script>alert(1)</script>_Desk_pack_Patent", "MTX_Leto_Chair_%26_Desk_pack_Patent",
		"mtx_leto_chair_&_desk_pack_patent", "MTX_Leto_Chair_&_Desk_pack", "NotInTheCatalog_&_Pack_Patent", "SolarisCoin&SolarisCoin",
	} {
		for _, r := range []struct{ path, body string }{
			{"/api/player/give", jsonBody(t, map[string]any{"template_id": id, "quantity": 1})},
			{"/api/player/give-items", jsonBody(t, map[string]any{"items": []any{map[string]any{"template_id": id, "quantity": 1}}})},
			{"/api/items/augment-options", jsonBody(t, map[string]any{"template_id": id})},
		} {
			w := postEdit(t, s, r.path, r.body)
			if w.Code != http.StatusUnprocessableEntity && w.Code != http.StatusBadRequest {
				t.Errorf("%s %q: %d %s", r.path, id, w.Code, w.Body.String())
			}
			if m := decodeBody(t, w); m["code"] != "bad_argument" || m["outcome"] != nil {
				t.Errorf("%s %q: %s", r.path, id, w.Body.String())
			}
		}
	}
	if s.Save.Dirty() || len(s.Save.Backups()) != 0 || len(ampRows(t, s.Save.Path)) != 0 {
		t.Fatal("a refused id writes nothing and makes no backup")
	}
}

// The Database view keeps the "&" in the row, the search and both exports; the page encodes a search with encodeURIComponent, so "&" reaches the route as %26.
func TestTheDatabaseRoutesCarryTheAmpersandIdAsItIs(t *testing.T) {
	s := New(testsave.Player(t), config.Dir{Path: t.TempDir()})
	const id = "MTX_Wall_Reliefs_&_Artwork_pack_Patent"
	if w := postEdit(t, s, "/api/player/give", jsonBody(t, map[string]any{"template_id": id, "quantity": 1})); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	h := map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token}
	w := do(t, s, "GET", "http://127.0.0.1/api/db/table?name=items&q="+url.QueryEscape("Reliefs_&_Artwork")+"&limit=100", loop, h, nil)
	m := decodeBody(t, w)
	if w.Code != http.StatusOK || m["total"] != float64(1) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	for _, format := range []string{"csv", "json"} {
		w := do(t, s, "GET", "http://127.0.0.1/api/db/export?name="+url.QueryEscape("items")+"&format="+format, loop, h, nil)
		body := strings.ReplaceAll(w.Body.String(), "\\u0026", "&")
		if w.Code != http.StatusOK || !strings.Contains(body, id) || strings.Contains(body, "&amp;") {
			t.Errorf("%s: %d %.200s", format, w.Code, body)
		}
	}
}
