package web

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/settings"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #866, #1270: the pass's own flush finds nothing pending when another flush (the autosave tick, a request of the page) wrote the pass's edit first, or a discard dropped it. The empty
// Flush has no reason and no queue: the note must not say "could not save it yet: ." or "It is queued", and must not claim the edit was saved either.
func TestTheAutomaticPassNoteReadsAnEmptyFlushAsNothingWaiting(t *testing.T) {
	for _, c := range []struct {
		name    string
		between func(s *Server)
		written bool
	}{
		{"an autosave tick wrote the edit first", func(s *Server) { s.Save.Flush() }, true},
		{"a discard dropped the edit", func(s *Server) { _, _ = s.Save.DiscardReport() }, false},
	} {
		s := New(testsave.PlayerWithSQL(t, cisternSQL), config.Dir{Path: t.TempDir()})
		s.SettingsPath = filepath.Join(t.TempDir(), "settings.json")
		if err := settings.Save(s.SettingsPath, settings.Settings{AutoRefillOnOpen: true}); err != nil {
			t.Fatal(err)
		}
		s.afterPass = func() { c.between(s) }
		s.RunStartupTasks()
		note, warn := s.takeStartup()
		if !strings.Contains(note, "Automatic refill prepared 1 Water Cistern") || !strings.Contains(note, ". Nothing is waiting to be written now.") {
			t.Fatalf("%s: note %q", c.name, note)
		}
		for _, bad := range []string{"could not save it yet", "queued", "It is queued", ": .", "saved 1 Water Cistern"} {
			if strings.Contains(note, bad) {
				t.Fatalf("%s: the note says %q: %s", c.name, bad, note)
			}
		}
		if warn || len(s.Save.Pending()) != 0 || s.Save.Dirty() {
			t.Fatalf("%s: warn %v, pending %d", c.name, warn, len(s.Save.Pending()))
		}
		reopened, err := save.Open(s.Save.Path)
		if err != nil {
			t.Fatal(err)
		}
		row, _ := reopened.One(`select json_extract(components,'$.FWaterStorageComponent[1].m_WaterStored') w from fgl_entities where entity_id=-901`)
		reopened.Close()
		if got := row["w"].(int64) == 5000; got != c.written {
			t.Fatalf("%s: the cistern in the file is %v: written %v, want %v", c.name, row["w"], got, c.written)
		}
	}
}
