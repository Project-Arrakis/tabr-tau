package web

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/settings"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #1262: the pass the countdown starts reads the save file again before it builds its edit, and the real launch order (held by the editor's watch of the file, then written by the
// retry) is run with the real watch and a clock the test moves, with the log showing a session that ended and with it showing no session line at all.

// an empty Literjon that the game picked up while the editor was open: it is not in the copy the editor read at start
const pickedUpWhileOpenSQL = `
insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values
  (230,1,1,5,'Literjon',0,1790000000,'{"FItemStackAndDurabilityStats":[[],{}]}',0);`

// theGameSavedWith puts a valid save that holds the same rows as the editor's plus extraSQL in place of the file, as the game does while it runs.
func theGameSavedWith(t *testing.T, s *Server, extraSQL string) {
	t.Helper()
	other := testsave.PlayerWithSQL(t, autoPassSQL+extraSQL)
	b, err := os.ReadFile(other.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Save.Path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if !s.Save.ChangedOnDisk() {
		t.Fatal("the test needs the file to differ from what the editor loaded")
	}
}

// literjonAmount is how much the Literjon with this id holds in the written file (0 when it holds nothing).
func literjonAmount(t *testing.T, path string, id int) float64 {
	t.Helper()
	chk, err := save.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer chk.Close()
	r, err := chk.One(fmt.Sprintf(`select coalesce(json_extract(stats,'$.FFillableItemStats[1].CurrentAmount'),0) v from items where id=%d`, id))
	if err != nil || r == nil {
		t.Fatalf("item %d: %v %v", id, r, err)
	}
	switch v := r["v"].(type) {
	case float64:
		return v
	case int64:
		return float64(v)
	}
	t.Fatalf("item %d: %T", id, r["v"])
	return 0
}

// runTheCountdown starts the countdown the way the page does (the first status call starts the clock) with a short real delay, and waits until the pass it starts has finished.
func runTheCountdown(t *testing.T, s *Server) {
	t.Helper()
	s.ScheduleLaunchPass(20*time.Millisecond, false)
	s.launchStatus()
	deadline := time.Now().Add(20 * time.Second)
	for {
		s.launch.mu.Lock()
		done := s.launch.phase == launchRan && !s.launch.busy
		s.launch.mu.Unlock()
		if done {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the countdown did not start the pass")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// The regression: the file changed after the editor read it (the game saved a Literjon the editor does not hold). The pass of the countdown works from the file as it is now:
// it is written, and it fills the new Literjon too. Before, it built on the old rows, and its write was refused because the file had changed.
func TestThePassTheCountdownStartsReadsTheFileAgainFirst(t *testing.T) {
	s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	theGameSavedWith(t, s, pickedUpWhileOpenSQL)
	runTheCountdown(t, s)
	note, warn := s.takeStartup()
	if warn || !strings.Contains(note, "Automatic refill saved ") {
		t.Fatalf("note %q warn %v", note, warn)
	}
	if s.Save.Dirty() || len(s.Save.Backups()) != 1 || len(logLines(t, dir)) != 1 {
		t.Fatal("the pass did not write once")
	}
	if got := autoPassFile(t, s.Save.Path); got["water"] != int64(5000) || got["gear"] != 100.0 {
		t.Fatalf("the written file: %v", got)
	}
	if a := literjonAmount(t, s.Save.Path, 230); a <= 0 {
		t.Fatalf("the Literjon the game added after the editor started was not filled: %v", a)
	}
}

// The pass of the countdown and the pass asked for by hand each read the file again once (#1269); a retry has just read the file, so it does not read it twice.
func TestEachPassReadsTheFileAgainOnce(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	reloads := 0
	s.afterReload = func() { reloads++ }
	runTheCountdown(t, s)
	if reloads != 1 {
		t.Fatalf("the countdown pass read the file again %d times, want once", reloads)
	}
	s2, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	reloads = 0
	s2.afterReload = func() { reloads++ }
	s2.runPass(true)
	if reloads != 1 {
		t.Fatalf("the pass asked for by hand read the file again %d times, want once", reloads)
	}
	s3, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	restore := save.GameJustLeftWorldForTests()
	s3.RunStartupTasks() // held back by the gate
	restore()
	defer save.GameAtMenuForTests()()
	reloads = 0
	s3.afterReload = func() { reloads++ }
	s3.retryWaitingPass()
	if reloads != 1 {
		t.Fatalf("the retry read the file %d times, want once", reloads)
	}
}

// With edits waiting in the queue the pass of the countdown is skipped and the file is not read again over them.
func TestThePassTheCountdownStartsDoesNotReadOverQueuedEdits(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	queuePassEdit(t, s)
	s.afterReload = func() { t.Fatal("the file was read again over a queue") }
	s.RunStartupTasks()
	if note, warn := s.takeStartup(); !warn || !strings.Contains(note, "still waiting to be written") {
		t.Fatalf("note %q warn %v", note, warn)
	}
	if !s.Save.Dirty() {
		t.Fatal("the queue was dropped")
	}
}

// The real launch order, with the editor's real watch of the save file (not switched off as in the other tests) and a clock the test moves: the countdown pass finds the game open
// and the editor only just watching, so it queues and writes nothing; the autosave's ticks keep the watch unbroken; the retry that comes once the file has been watched quiet for
// the whole wait reads the file again and writes. Run with the log showing a session that ended an hour ago, and with the log showing no session line at all.
func TestTheRealLaunchOrderIsHeldByTheWatchThenWrittenByTheRetry(t *testing.T) {
	for _, tc := range []struct {
		name          string
		noSessionLine bool
	}{{"the log shows a session that ended", false}, {"the log shows no session line", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
			advance, restore := save.GameAtMenuOnAClockForTests(tc.noSessionLine)
			defer restore()
			theGameSavedWith(t, s, pickedUpWhileOpenSQL) // the editor's copy is out of date when the retry comes
			before, _ := os.ReadFile(s.Save.Path)

			runTheCountdown(t, s)
			note, warn := s.takeStartup()
			if warn || !strings.HasPrefix(note, "Automatic refill queued: the editor has only just started watching the save file") || !isWaiting(s) {
				t.Fatalf("the first evaluation must hold the pass: %q warn %v waiting %v", note, warn, isWaiting(s))
			}
			held := func(at string) {
				t.Helper()
				if after, _ := os.ReadFile(s.Save.Path); !bytes.Equal(before, after) || s.Save.Dirty() || len(s.Save.Backups()) != 0 || len(logLines(t, dir)) != 0 || !isWaiting(s) {
					t.Fatalf("%s: the pass wrote, queued an edit or stopped waiting", at)
				}
			}
			held("at the start")
			for sec := 10; sec < 60; sec += 10 { // the autosave's ticks: the watch is kept, the retry asks again
				advance(10 * time.Second)
				s.Save.KeepObserving()
				s.retryWaitingPass()
				held(fmt.Sprintf("%d seconds in", sec))
			}
			advance(10 * time.Second) // 60 seconds watched
			s.Save.KeepObserving()
			s.retryWaitingPass()
			if isWaiting(s) {
				t.Fatalf("the retry after the whole wait did not run the pass: %q", s.autoWaitWhy)
			}
			if note, _ := s.takeStartup(); !strings.Contains(note, "Automatic refill saved ") {
				t.Fatalf("note %q", note)
			}
			if got := autoPassFile(t, s.Save.Path); got["water"] != int64(5000) || got["gear"] != 100.0 {
				t.Fatalf("the written file: %v", got)
			}
			if literjonAmount(t, s.Save.Path, 230) <= 0 || s.Save.Dirty() || len(s.Save.Backups()) != 1 || len(logLines(t, dir)) != 1 {
				t.Fatal("the pass was not written once on the file as the game left it")
			}
		})
	}
}

// #1262 review: a file that cannot be read when the countdown ends does not drop the pass for the run. Nothing is written, the working copy stays usable, the note names the reason
// without the folder of the save, and the pass waits and runs on the fresh file at the next tick.
func TestAnUnreadableFileAtTheCountdownMakesThePassWaitThenRunAtTheNextTick(t *testing.T) {
	s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	theGameSavedWith(t, s, pickedUpWhileOpenSQL)
	moved := s.Save.Path + ".away"
	s.beforeReload = func() { // the file is not there when the pass reads it
		if err := os.Rename(s.Save.Path, moved); err != nil {
			t.Fatal(err)
		}
	}
	runTheCountdown(t, s)
	note, warn := s.takeStartup()
	if warn || !strings.HasPrefix(note, "Automatic refill queued: the editor could not read the save again") || !isWaiting(s) {
		t.Fatalf("note %q warn %v waiting %v", note, warn, isWaiting(s))
	}
	if strings.Contains(note, filepath.Dir(s.Save.Path)) || strings.Contains(s.autoWaitWhy, filepath.Dir(s.Save.Path)) {
		t.Fatalf("the note shows the folder of the save: %q", note)
	}
	if s.Save.Dirty() || len(s.Save.Backups()) != 0 || len(logLines(t, dir)) != 0 {
		t.Fatal("something was written or queued")
	}
	s.beforeReload = nil
	s.retryWaitingPass() // still unreadable: it waits
	if !isWaiting(s) {
		t.Fatal("the pass stopped waiting while the file is still not there")
	}
	if err := os.Rename(moved, s.Save.Path); err != nil { // readable again
		t.Fatal(err)
	}
	s.retryWaitingPass()
	if isWaiting(s) {
		t.Fatalf("the next tick did not run the pass: %q", s.autoWaitWhy)
	}
	if note, _ := s.takeStartup(); !strings.Contains(note, "Automatic refill saved ") {
		t.Fatalf("note %q", note)
	}
	if literjonAmount(t, s.Save.Path, 230) <= 0 || len(s.Save.Backups()) != 1 || len(logLines(t, dir)) != 1 {
		t.Fatal("the pass was not written once on the fresh file")
	}
}

// #1262 review: an edit that arrives between the check of the queue and the read (the read refuses over it) skips the pass with the note about edits waiting, and keeps the edit.
func TestAnEditThatArrivesBeforeTheCountdownPassReadsSkipsThePass(t *testing.T) {
	s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	s.beforeReload = func() { queuePassEdit(t, s) }
	runTheCountdown(t, s)
	note, warn := s.takeStartup()
	if !warn || !strings.Contains(note, "Automatic refill skipped: edits from before are still waiting to be written.") {
		t.Fatalf("note %q warn %v", note, warn)
	}
	if !s.Save.Dirty() || len(s.Save.Pending()) != 1 || len(logLines(t, dir)) != 0 {
		t.Fatal("the edit that came in was dropped or written")
	}
}

// #1262 review: the end-to-end case with the editor's watch already satisfied before the page opens (the autosave's ticks have watched the file for the whole wait): the countdown
// pass is let through at once, reads the file again and writes on the file as the game left it.
func TestTheCountdownPassWritesOnTheFreshFileWhenTheWatchWasSatisfiedBeforeThePageOpened(t *testing.T) {
	for _, noSessionLine := range []bool{false, true} {
		t.Run(fmt.Sprintf("noSessionLine %v", noSessionLine), func(t *testing.T) {
			s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
			advance, restore := save.GameAtMenuOnAClockForTests(noSessionLine)
			t.Cleanup(restore)       // the test clock is put back when the case ends, however it ends (#1275)
			for i := 0; i < 6; i++ { // 60 seconds of the autosave's ticks, no page
				s.Save.KeepObserving()
				advance(10 * time.Second)
			}
			s.Save.KeepObserving()
			theGameSavedWith(t, s, pickedUpWhileOpenSQL)
			runTheCountdown(t, s)
			note, warn := s.takeStartup()
			if warn || !strings.Contains(note, "Automatic refill saved ") || isWaiting(s) {
				t.Fatalf("noSessionLine %v: note %q warn %v", noSessionLine, note, warn)
			}
			if literjonAmount(t, s.Save.Path, 230) <= 0 || s.Save.Dirty() || len(s.Save.Backups()) != 1 || len(logLines(t, dir)) != 1 {
				t.Fatalf("noSessionLine %v: the pass was not written once on the fresh file", noSessionLine)
			}
		})
	}
}
