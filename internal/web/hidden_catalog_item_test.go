package web

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #1392: the catalog the page lists from marks HalloweenCoin (Blood Marks) "hidden": true, once, with its name; the page leaves it out of every picker. Nothing else about the item
// changes: a give of it by id is the ordinary give, so the write paths are as they were.
func TestTheCatalogRouteMarksBloodMarksHiddenAndNothingElse(t *testing.T) {
	s := New(testsave.Empty(t), config.Dir{Path: t.TempDir()})
	h := map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token}
	w := do(t, s, "GET", "http://127.0.0.1/api/catalog/items", loop, h, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var items []struct {
		ID, Name string
		Hidden   bool
	}
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	var hidden []string
	var coin bool
	for _, it := range items {
		if it.Hidden {
			hidden = append(hidden, it.ID)
		}
		if it.ID == "HalloweenCoin" {
			coin = true
			if it.Name != "Blood Marks" || !it.Hidden {
				t.Errorf("%+v", it)
			}
		}
	}
	if !coin {
		t.Error("HalloweenCoin left the catalog; the name and the write paths need it there")
	}
	if len(hidden) != 1 || hidden[0] != "HalloweenCoin" {
		t.Errorf("hidden entries %v, want only HalloweenCoin", hidden)
	}
}

func TestGiveItemStillWritesBloodMarksByIdAsBefore(t *testing.T) {
	s := New(testsave.Player(t), config.Dir{Path: t.TempDir()})
	s.KeepPendingEdits(t.TempDir())
	w := postEdit(t, s, "/api/player/give", `{"template_id":"HalloweenCoin","quantity":5}`)
	if m := decodeBody(t, w); w.Code != http.StatusOK || m["outcome"] != "written" || m["given"] != float64(5) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}
