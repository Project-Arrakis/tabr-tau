package web

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/settings"
)

// #1269: "Run the automatic pass now" reads the save again before it builds its edit, like the pass of the countdown, so the pass does not build on rows the game has replaced.
// #1275: a save that stays unreadable ends the wait as a failure, the reason shown follows the latest state, and the note has no doubled punctuation.

// The game saved a Literjon the editor does not hold; with the automatic refresh off nothing else would have read the file. The pass asked for by hand fills it and writes once.
func TestThePassAskedForByHandReadsTheFileAgainBeforeItEdits(t *testing.T) {
	s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: false})
	theGameSavedWith(t, s, pickedUpWhileOpenSQL)
	s.RunPassNow()
	note, warn := s.takeStartup()
	if warn || !strings.Contains(note, "Automatic refill saved ") {
		t.Fatalf("note %q warn %v", note, warn)
	}
	if literjonAmount(t, s.Save.Path, 230) <= 0 || s.Save.Dirty() || len(s.Save.Backups()) != 1 || len(logLines(t, dir)) != 1 {
		t.Fatal("the pass did not write once on the file as the game left it")
	}
}

// With edits waiting the pass asked for by hand is skipped and the file is not read over them: no unverified or queued edit is dropped.
func TestThePassAskedForByHandDoesNotReadOverQueuedEdits(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	queuePassEdit(t, s)
	s.afterReload = func() { t.Fatal("the file was read again over a queue") }
	s.RunPassNow()
	if note, warn := s.takeStartup(); !warn || !strings.Contains(note, "still waiting to be written") {
		t.Fatalf("note %q warn %v", note, warn)
	}
	if !s.Save.Dirty() || len(s.Save.Pending()) != 1 {
		t.Fatal("the queue was dropped")
	}
}

// An edit that arrives between the check of the queue and the read keeps the edit and skips the pass, for a pass asked for by hand too.
func TestAnEditThatArrivesBeforeTheByHandPassReadsSkipsThePass(t *testing.T) {
	s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	s.beforeReload = func() { queuePassEdit(t, s) }
	s.RunPassNow()
	if note, warn := s.takeStartup(); !warn || !strings.Contains(note, "Automatic refill skipped: edits from before are still waiting to be written.") {
		t.Fatalf("note %q warn %v", note, warn)
	}
	if !s.Save.Dirty() || len(s.Save.Pending()) != 1 || len(logLines(t, dir)) != 0 {
		t.Fatal("the edit that came in was dropped or written")
	}
}

// An unreadable file at the pass asked for by hand: it waits as asked by hand (so it runs with the master switch off), writes nothing, then runs on the fresh file.
func TestAnUnreadableFileAtTheByHandPassMakesItWaitThenRun(t *testing.T) {
	s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: false})
	theGameSavedWith(t, s, pickedUpWhileOpenSQL)
	moved := s.Save.Path + ".away"
	s.beforeReload = func() {
		if err := os.Rename(s.Save.Path, moved); err != nil {
			t.Fatal(err)
		}
	}
	s.RunPassNow()
	s.beforeReload = nil
	note, warn := s.takeStartup()
	if warn || !strings.HasPrefix(note, "Automatic refill queued: the editor could not read the save again") || !isWaiting(s) || !s.waitingByHand() {
		t.Fatalf("note %q warn %v waiting %v byHand %v", note, warn, isWaiting(s), s.waitingByHand())
	}
	if s.Save.Dirty() || len(s.Save.Backups()) != 0 || len(logLines(t, dir)) != 0 {
		t.Fatal("something was written or queued")
	}
	if err := os.Rename(moved, s.Save.Path); err != nil {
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

// A save that stays unreadable: the first tries wait quietly, the one at passReadTries ends the wait as a failure (a warning, the card's problem line, no "queued"), nothing is
// written, no further read is made, and "Run the automatic pass now" asks again.
func TestAPermanentlyUnreadableSaveEndsTheWaitAsAFailure(t *testing.T) {
	s, dir := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	moved := s.Save.Path + ".away"
	s.beforeReload = func() {
		if err := os.Rename(s.Save.Path, moved); err != nil {
			t.Fatal(err)
		}
	}
	s.runPass(false)
	s.beforeReload = nil
	if note, warn := s.takeStartup(); warn || !strings.HasPrefix(note, "Automatic refill queued: ") || !isWaiting(s) {
		t.Fatalf("the first failure must queue: %q warn %v", note, warn)
	}
	for i := 2; i < passReadTries; i++ { // tries 2 .. passReadTries-1 keep waiting, without a note
		s.retryWaitingPass()
		if !isWaiting(s) {
			t.Fatalf("try %d ended the wait too early", i)
		}
		if note, warn := s.takeStartup(); note != "" || warn {
			t.Fatalf("try %d made a note: %q", i, note)
		}
	}
	s.retryWaitingPass() // the passReadTries-th failure
	note, warn := s.takeStartup()
	if !warn || !strings.HasPrefix(note, "Automatic refill could not run: the editor could not read the save again") || strings.Contains(note, "queued") || !strings.Contains(note, fmt.Sprintf("%d tries in a row", passReadTries)) {
		t.Fatalf("note %q warn %v", note, warn)
	}
	if isWaiting(s) || !strings.Contains(postEditGet(t, s, "/api/settings"), "could not run") {
		t.Fatalf("the wait is still on, or the card does not carry the failure: waiting %v", isWaiting(s))
	}
	if s.Save.Dirty() || len(s.Save.Backups()) != 0 || len(logLines(t, dir)) != 0 {
		t.Fatal("something was written or queued")
	}
	reads := 0
	s.beforeReload = func() { reads++ }
	s.retryWaitingPass() // nothing waits any more: the file is not looked at
	if reads != 0 || isWaiting(s) {
		t.Fatal("the editor kept trying after the failure")
	}
	if err := os.Rename(moved, s.Save.Path); err != nil {
		t.Fatal(err)
	}
	s.RunPassNow() // asking again works once the file can be read
	if note, warn := s.takeStartup(); warn || !strings.Contains(note, "Automatic refill saved ") {
		t.Fatalf("note %q warn %v", note, warn)
	}
}

// unreadableAtNine makes the save unreadable, runs the pass (the first failure) and ticks the retry until the wait has failed passReadTries-1 reads in a row: one more failure
// would end it. It returns the moved file's name; the save is not at its path until the caller puts it back.
func unreadableAtNine(t *testing.T, s *Server) string {
	t.Helper()
	moved := s.Save.Path + ".away"
	s.beforeReload = func() {
		if err := os.Rename(s.Save.Path, moved); err != nil {
			t.Fatal(err)
		}
	}
	s.runPass(false)
	s.beforeReload = nil
	for i := 2; i < passReadTries; i++ {
		s.retryWaitingPass()
	}
	s.startupMu.Lock()
	n, waiting := s.autoReadFail, s.autoWaiting
	s.startupMu.Unlock()
	if n != passReadTries-1 || !waiting {
		t.Fatalf("setup: %d failures, waiting %v", n, waiting)
	}
	s.takeStartup()
	return moved
}

// The failures must be in a row: a read that works starts the count again (seen at the moment the pass is about to run, where the hook looks), and a check that blocks the wait does too.
func TestFailedReadsAreCountedInARow(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	moved := unreadableAtNine(t, s)
	if err := os.Rename(moved, s.Save.Path); err != nil {
		t.Fatal(err)
	}
	seen := -1
	s.afterReload = func() { // after a read that worked, before the pass
		s.startupMu.Lock()
		seen = s.autoReadFail
		s.startupMu.Unlock()
	}
	s.retryWaitingPass()
	if seen != 0 {
		t.Fatalf("a read that worked left the count at %d", seen)
	}
	s2, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	unreadableAtNine(t, s2)
	s2.setWaitWhy("the game saved 5 seconds ago") // the check blocked the wait at a tick in between
	s2.passReadFailed(errors.New("read failed"), false, true, 0, "")
	if !isWaiting(s2) {
		t.Fatal("a failure after a blocked check ended the wait: the count was not started again")
	}
}

// Cancel, and the switches turned off, end the wait and its count: a pass that waits again later (here armed by the gate) fails one read and is still only on its first try.
func TestAFailureCountDoesNotSurviveCancelOrSwitchingOff(t *testing.T) {
	for _, tc := range []struct {
		name  string
		end   func(*Server)
		rearm func(*Server)
	}{
		{"cancel, re-armed at launch", func(s *Server) { s.cancelWaitingPass() }, func(s *Server) { s.RunStartupTasks() }},
		{"cancel, re-armed by hand", func(s *Server) { s.cancelWaitingPass() }, func(s *Server) { s.RunPassNow() }},
		{"switched off", func(s *Server) {
			if err := settings.Save(s.SettingsPath, settings.Settings{}); err != nil {
				t.Fatal(err)
			}
			s.retryWaitingPass() // sees the switches and stops waiting
			if err := settings.Save(s.SettingsPath, settings.Settings{AutoRefillOnOpen: true}); err != nil {
				t.Fatal(err)
			}
		}, func(s *Server) { s.RunStartupTasks() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
			unreadableAtNine(t, s)
			tc.end(s)
			if isWaiting(s) {
				t.Fatal("the wait did not end")
			}
			restore := save.GameJustLeftWorldForTests() // the gate arms the wait again
			tc.rearm(s)
			restore()
			s.takeStartup()
			if !isWaiting(s) {
				t.Fatal("the gate did not arm the wait")
			}
			s.retryWaitingPass() // the file is not there: one failed read
			note, warn := s.takeStartup()
			if !isWaiting(s) || warn || strings.Contains(note, "tries in a row") {
				t.Fatalf("the old count ended the new wait: waiting %v, note %q", isWaiting(s), note)
			}
		})
	}
}

// The reason on the card follows the latest state: a second, different read error replaces the first, and edits that come in make it say so.
func TestTheWaitReasonFollowsTheLatestState(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	moved := s.Save.Path + ".away"
	s.beforeReload = func() {
		if err := os.Rename(s.Save.Path, moved); err != nil {
			t.Fatal(err)
		}
	}
	s.runPass(false)
	s.beforeReload = nil
	first := s.autoWaitWhy
	if !strings.HasPrefix(first, "the editor could not read the save again (") {
		t.Fatalf("why %q", first)
	}
	if err := os.WriteFile(s.Save.Path, []byte("short"), 0o600); err != nil { // there is a file now, but it is not a save
		t.Fatal(err)
	}
	s.retryWaitingPass()
	if second := s.autoWaitWhy; second == first || !strings.HasPrefix(second, "the editor could not read the save again (") || !isWaiting(s) {
		t.Fatalf("the reason did not follow the new error: %q then %q", first, second)
	}
	queuePassEdit(t, s) // an edit comes in while the pass waits
	s.retryWaitingPass()
	if s.autoWaitWhy != passWaitsForQueue || !isWaiting(s) {
		t.Fatalf("the reason says %q while edits are queued", s.autoWaitWhy)
	}
	if st := postEditGet(t, s, "/api/settings"); !strings.Contains(st, "edits from before are still waiting to be written") {
		t.Fatalf("the card does not carry it: %s", st)
	}
}

// A Cancel wins over a read that failed in a retry that was already under way, and a retry never arms a wait that is not there: each half of the check is pinned.
func TestAFailedReadOfAnOldRetryChangesNothing(t *testing.T) {
	arm := func(s *Server, waiting bool, why string) {
		s.startupMu.Lock()
		s.autoWaiting, s.autoWaitWhy, s.autoReadFail = waiting, why, 3
		s.startupMu.Unlock()
	}
	state := func(s *Server) (bool, string, int) {
		s.startupMu.Lock()
		defer s.startupMu.Unlock()
		return s.autoWaiting, s.autoWaitWhy, s.autoReadFail
	}
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	// the wait is gone (Cancel), the generation is the same: it is not armed again, nothing is counted
	arm(s, false, "")
	s.passReadFailed(errors.New("read failed"), false, true, s.cancelGen, "")
	if w, why, n := state(s); w || why != "" || n != 3 {
		t.Fatalf("a retry armed or counted a wait that is not there: %v %q %d", w, why, n)
	}
	// a wait is there again (armed after Cancel) but the retry began before the Cancel
	arm(s, true, "the game saved 5 seconds ago")
	old := s.cancelGen
	s.cancelWaitingPass()
	arm(s, true, "the game saved 5 seconds ago")
	s.passReadFailed(errors.New("read failed"), false, true, old, "")
	if w, why, n := state(s); !w || why != "the game saved 5 seconds ago" || n != 3 {
		t.Fatalf("a retry from before the Cancel changed the new wait: %v %q %d", w, why, n)
	}
	// and with the current generation it does count
	s.passReadFailed(errors.New("read failed"), false, true, s.cancelGen, "")
	if _, why, n := state(s); n != 4 || !strings.HasPrefix(why, "the editor could not read the save again") {
		t.Fatalf("a current retry did not count: %q %d", why, n)
	}
}

// An edit that comes in between the retry's check of the queue and its read keeps the edit and makes the card say edits are waiting, not the earlier read error.
func TestAnEditThatArrivesBeforeTheRetryReadsShowsTheQueueAsTheReason(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	unreadableAtNine(t, s)
	s.beforeRead = func() { queuePassEdit(t, s) }
	s.retryWaitingPass()
	s.beforeRead = nil
	s.startupMu.Lock()
	why, n := s.autoWaitWhy, s.autoReadFail
	s.startupMu.Unlock()
	if why != passWaitsForQueue || n != 0 || !isWaiting(s) || !s.Save.Dirty() {
		t.Fatalf("why %q, count %d, waiting %v, queue kept %v", why, n, isWaiting(s), s.Save.Dirty())
	}
}

// The note puts its own full stop: an error that ends in one does not give ".)." (the text the system gives for a missing file ends in a full stop on Windows).
func TestTheUnreadableNoteHasNoDoubledPunctuation(t *testing.T) {
	for _, msg := range []string{"open save.sav: The system cannot find the file specified.", "open save.sav: no such file or directory", "short.. "} {
		got := unreadableWhy(errors.New(msg))
		if strings.Contains(got, ".)") || strings.Contains(got, " )") || !strings.HasSuffix(got, ")") {
			t.Fatalf("%q gives %q", msg, got)
		}
	}
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	moved := s.Save.Path + ".away"
	s.beforeReload = func() {
		if err := os.Rename(s.Save.Path, moved); err != nil {
			t.Fatal(err)
		}
	}
	s.runPass(false)
	if note, _ := s.takeStartup(); strings.Contains(note, ".).") || !strings.Contains(note, "). Nothing was changed.") {
		t.Fatalf("note %q", note)
	}
}

// Every place that ends or starts a wait puts the count of failed reads back to 0, each on its own (the cases above would pass through a later reset of another place).
func TestEveryEndAndStartOfAWaitResetsTheFailureCount(t *testing.T) {
	count := func(s *Server) int {
		s.startupMu.Lock()
		defer s.startupMu.Unlock()
		return s.autoReadFail
	}
	leftover := func(s *Server) {
		s.startupMu.Lock()
		s.autoReadFail = 7
		s.startupMu.Unlock()
	}
	for _, tc := range []struct {
		name string
		do   func(s *Server, restore *func())
	}{
		{"Cancel", func(s *Server, _ *func()) { s.cancelWaitingPass() }},
		{"the switches turned off", func(s *Server, _ *func()) {
			if err := settings.Save(s.SettingsPath, settings.Settings{}); err != nil {
				t.Fatal(err)
			}
			s.stopWaitingPass()
		}},
		{"armed by the gate at launch", func(s *Server, restore *func()) { *restore = save.GameJustLeftWorldForTests(); s.RunStartupTasks() }},
		{"armed by the gate, by hand", func(s *Server, restore *func()) { *restore = save.GameJustLeftWorldForTests(); s.RunPassNow() }},
		{"cleared when the pass is let through", func(s *Server, _ *func()) {
			s.startupMu.Lock()
			s.autoWaiting = true
			s.startupMu.Unlock()
			s.runPass(false)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
			leftover(s)
			restore := func() {}
			tc.do(s, &restore)
			restore()
			if n := count(s); n != 0 {
				t.Fatalf("the count was left at %d", n)
			}
		})
	}
}
