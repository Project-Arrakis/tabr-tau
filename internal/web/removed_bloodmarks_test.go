package web

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// Blood Marks was removed by operator decision (#1392): its request is not routed any more, and the player answer carries no figure for it.
func TestTheRemovedBloodMarksRequestIsNotRoutedAndNothingIsWritten(t *testing.T) {
	s := New(testsave.Player(t), config.Dir{Path: t.TempDir()})
	for _, method := range []string{"POST", "GET"} {
		var w = postEdit(t, s, "/api/player/blood-marks", `{"amount":500}`)
		if method == "GET" {
			h := map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token}
			w = do(t, s, "GET", "http://127.0.0.1/api/player/blood-marks", loop, h, nil)
		}
		if w.Code != http.StatusNotFound && w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /api/player/blood-marks answered %d %s", method, w.Code, w.Body.String())
		}
	}
	if s.Save.Dirty() {
		t.Fatal("the removed request wrote something")
	}
}

func TestThePlayerAnswerCarriesNoBloodMarksFigure(t *testing.T) {
	s := New(testsave.Player(t), config.Dir{Path: t.TempDir()})
	h := map[string]string{"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token}
	w := do(t, s, "GET", "http://127.0.0.1/api/player", loop, h, nil)
	if w.Code != 200 {
		t.Fatalf("status %d %s", w.Code, w.Body.String())
	}
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"bloodMarks", "bloodMarksMax"} {
		if _, has := m[k]; has {
			t.Errorf("the player answer still carries %s", k)
		}
	}
	if _, has := m["solari"]; !has {
		t.Error("the player answer lost its other fields")
	}
}
