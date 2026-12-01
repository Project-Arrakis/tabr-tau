package web

import (
	"os"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// With no game config folder known (a Dir with an empty Path: LOCALAPPDATA empty or not a full path, and no --config) a write route refuses, says how to name the folder, and
// leaves the working directory alone, where a relative folder would have been made (refs #1330, #1332).
func TestAConfigWriteRouteWithNoConfigFolderRefusesAndTouchesNothing(t *testing.T) {
	work := t.TempDir()
	t.Chdir(work)
	s := New(testsave.Player(t), config.Dir{})
	for route, body := range map[string]string{
		"/api/config/create": `{"name":"ServerCustomSettings.ini"}`,
		"/api/config/set":    `{"name":"ServerCustomSettings.ini","section":"S","key":"K","value":"1"}`,
	} {
		w := postEdit(t, s, route, body)
		if w.Code == 200 || !strings.Contains(w.Body.String(), config.NoFolderMessage) {
			t.Fatalf("%s: %d %s", route, w.Code, w.Body.String())
		}
	}
	if ents, err := os.ReadDir(work); err != nil || len(ents) != 0 {
		t.Fatalf("the working directory was touched: %v %v", ents, err)
	}
}

// A Landsraad save write is refused when no config folder is known (the multipliers cannot be read, and a guess would be the wrong amounts), and the refusal tells the person to pass
// --config; nothing is granted (refs #1332).
func TestTheBoardsWriteWithNoConfigFolderIsRefusedAndSaysToPassConfig(t *testing.T) {
	s := New(testsave.PlayerWithSQL(t, landsraadChosenWorld), config.Dir{})
	w := postEdit(t, s, "/api/landsraad/apply", grantFill)
	b := w.Body.String()
	if w.Code != 422 || !strings.Contains(b, config.NoFolderMessage) || !strings.Contains(b, "--config") || !strings.Contains(b, "Nothing was changed") {
		t.Fatalf("%d %s", w.Code, b)
	}
	if solari, scrip, xp := grantTotals(t, s.Save.Path); solari != 0 || scrip != 0 || xp != 0 {
		t.Fatalf("something was granted: %d %d %d", solari, scrip, xp)
	}
	if got := landsraadMineAmounts(t, s.Save.Path); got[1] != 1300 {
		t.Fatalf("the contribution changed: %v", got)
	}
	if body := postEditGet(t, s, "/api/landsraad"); !strings.Contains(body, config.NoFolderMessage) {
		t.Fatalf("the board read does not say why a raise would be refused: %s", body)
	}
}
