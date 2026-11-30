package web

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// "Unlock all listed" on the Not owned view (#1303) is an ordinary edit request: the route is the one that unlocks a set or one cosmetic, so the write goes through the same
// gate, the same edit in the review and the same flush after the request. These tests send the request the page sends, through the server.

const libraryRouteProps = `{"CustomizationLibraryActorComponent":{"m_UnlockedCustomizationSerializableList":{"m_UnlockedCustomizationIds":[{"m_CustomizationId":"MTX_Frameblade_Knife"}]}}}`

func libraryServer(t *testing.T) *Server {
	t.Helper()
	return New(testsave.PlayerWithSQL(t, `update actors set properties=jsonb('`+libraryRouteProps+`') where id=2;`), config.Dir{Path: t.TempDir()})
}

func libraryInFile(t *testing.T, path string) int64 {
	t.Helper()
	chk, err := save.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer chk.Close()
	r, err := chk.One(`select count(*) n from actors a, json_each(a.properties,'$.CustomizationLibraryActorComponent.m_UnlockedCustomizationSerializableList.m_UnlockedCustomizationIds') where a.id=2`)
	if err != nil || r == nil {
		t.Fatalf("%v %v", r, err)
	}
	return r["n"].(int64)
}

func listBody(t *testing.T, ids ...string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"ids": ids})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUnlockAllListedGoesThroughTheEditRouteAndIsWrittenAtOnce(t *testing.T) {
	defer save.GameAtMenuForTests()() // the game is at its main menu: the gate lets the write through
	s := libraryServer(t)
	var store string
	for _, e := range catalog.All() {
		if e.Category == "customizations" && strings.HasPrefix(e.ID, "MTX_") && len(catalog.Unlocks(e.ID)) > 0 && catalog.Unlocks(e.ID)[0] != "MTX_Frameblade_Knife" {
			store = e.ID
			break
		}
	}
	if store == "" {
		t.Fatal("need a store cosmetic with unlock data")
	}
	before := libraryInFile(t, s.Save.Path)
	w := postEdit(t, s, "/api/player/customizations/unlock", listBody(t, "B1C3_Atre_Sword", store))
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var r map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r["cosmetics"] != 2.0 || r["entitlement"] != 1.0 || r["warning"] != nil {
		t.Fatalf("the answer counts the listed cosmetics and the entitlement ones: %s", w.Body.String())
	}
	if l := s.Save.LastFlush(); l == nil || !l.Saved || len(l.Ops) != 1 || !strings.HasPrefix(l.Ops[0], "unlock ") {
		t.Fatalf("one edit, flushed by its own request: %+v", l)
	}
	if after := libraryInFile(t, s.Save.Path); after <= before+1 {
		t.Fatalf("the file holds the unlocks: %d before, %d after", before, after)
	}
}

func TestUnlockAllListedWaitsWhenAWorldIsLoadedAndASingleBadIdRefusesTheWholeRequest(t *testing.T) {
	restore := save.ActiveSessionForTests()
	defer restore()
	s := libraryServer(t)
	before := libraryInFile(t, s.Save.Path)
	if w := postEdit(t, s, "/api/player/customizations/unlock", listBody(t, "B1C3_Atre_Sword", "NotACosmetic")); w.Code != 422 {
		t.Fatalf("an unknown id refuses the request: %d %s", w.Code, w.Body.String())
	}
	if s.Save.Dirty() || s.Save.LastFlush() != nil {
		t.Fatal("a refused request changes and writes nothing")
	}
	if w := postEdit(t, s, "/api/player/customizations/unlock", listBody(t, "B1C3_Atre_Sword")); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if !s.Save.Dirty() || libraryInFile(t, s.Save.Path) != before {
		t.Fatal("with a world loaded the edit is queued and the file is untouched (the gate is the one of every edit)")
	}
}
