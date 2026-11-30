package web

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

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

// A read that works, or a wait that is blocked by something else, starts the count again: the failures must be in a row.
func TestFailedReadsAreCountedInARow(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	s.startupMu.Lock()
	s.autoWaiting, s.autoReadFail = true, passReadTries-1
	s.startupMu.Unlock()
	s.setWaitWhy("the game saved 5 seconds ago")
	s.passReadFailed(errors.New("read failed"), false, true, 0, "")
	if !isWaiting(s) {
		t.Fatal("a failure after a blocked check ended the wait: the count was not started again")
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

// A Cancel wins over a read that failed in a retry that was already under way: the wait does not come back.
func TestACancelDuringAFailingRetryKeepsTheWaitOff(t *testing.T) {
	s, _ := autoServer(t, autoPassSQL, settings.Settings{AutoRefillOnOpen: true})
	s.startupMu.Lock()
	s.autoWaiting = true
	gen := s.cancelGen
	s.startupMu.Unlock()
	s.cancelWaitingPass()
	s.passReadFailed(errors.New("read failed"), false, true, gen, "")
	if isWaiting(s) {
		t.Fatal("a retry that began before Cancel armed the wait again")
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
