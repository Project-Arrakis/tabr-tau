package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Project-Arrakis/tabr-tau/internal/ops"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

const moveReserveUsage = `usage: move-reserve [--boxes "DD-1,DD-2,DD-3"] [--dry-run]`

// moveReserveEnv is what a run asks of the machine. A test replaces it; a real run uses realMoveReserveEnv.
type moveReserveEnv struct {
	Gate     func(path string) save.GameState // the write gate of every write (save.GameStateFor, asked afresh); a test stands in for the machine
	Pause    func(time.Duration)              // how the wait for the gate sleeps; a test moves its clock instead
	Patience time.Duration                    // the longest the run watches the save for the gate; zero means moveReservePatience
	// Ticks gives keepTheWatch the ticks that tell it to look at the save, and the function that stops them: as shipped a time.Ticker; a test sends the ticks itself, one at a time, and moves its clock
	// between them (as watchTicks in internal/save does). Nil means a ticker.
	Ticks    func(every time.Duration) (<-chan time.Time, func())
	Discover func() []string
	Flush    func(*save.Save) save.Flush // writes the edit; a test makes it fail
}

// moveReserveEvery is how often the wait asks the gate again: a third of the 30 seconds the gate allows between two looks at the file (a longer gap breaks the editor's watch of the save).
// moveReservePatience is the longest the run watches the save before it gives up: the longest wait the gate names (ten minutes of quiet when the log says nothing about a session) and a margin.
const (
	moveReserveEvery    = 10 * time.Second
	moveReservePatience = 12 * time.Minute
)

func realMoveReserveEnv() moveReserveEnv {
	return moveReserveEnv{
		Gate:     func(path string) save.GameState { return save.GameStateFor(path, true) },
		Pause:    time.Sleep,
		Ticks:    tickerTicks,
		Discover: save.Discover,
		Flush:    func(s *save.Save) save.Flush { return s.Flush() },
	}
}

// runMoveReserve is `tabr-tau move-reserve [--boxes "Name A,Name B"] [--dry-run]` (#1191): every stack of the character's Reserve goes into the Developer storage boxes, whole and
// unchanged, in one all-or-nothing edit. Without --boxes the boxes are DD-1, DD-2 ... DD-6 as far as they run in a row from DD-1 (#1214); --boxes names up to six boxes of its own. There is no window. The preview (the same edit, rolled back) is always made and printed first; a dry run stops there and writes nothing. A real
// run follows the write gate of every write (save.GameStateFor; #499, #1286): a game process alone is not a reason to refuse. When a world is loaded, the log cannot be read or another program
// has the save open, it refuses with the gate's own reason and changes nothing. When the gate only waits (the editor has not yet watched the file quiet for a minute, the game saved a moment
// ago) it watches the save, says so, and goes on when the gate clears (waitForTheGate). It then takes a verified backup copy of the save, writes through the editor's own write path (which
// takes its own backup too and asks the gate once more), and opens the written file afresh to see that the Reserve is empty. There is no editor here to hold a queued edit: an edit the gate
// refuses is thrown away.
func runMoveReserve(args []string, savePath string, out io.Writer, env moveReserveEnv) error {
	fs := flag.NewFlagSet("move-reserve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	boxes := fs.String("boxes", "", "the names of the storage boxes, separated by a comma (at most 6; matched exactly, capitals included). Without it the boxes DD-1, DD-2 ... DD-6 found in a row from DD-1 are used")
	dry := fs.Bool("dry-run", false, "say what would be done and write nothing")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%s: %v", moveReserveUsage, err)
	}
	if fs.NArg() > 0 {
		return errors.New(moveReserveUsage)
	}
	var names []string
	for _, n := range strings.Split(*boxes, ",") {
		if n = strings.TrimSpace(n); n != "" {
			names = append(names, n)
		}
	}
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == "boxes" })
	if len(names) > ops.MaxReserveBoxes || (len(names) == 0 && given) {
		return fmt.Errorf("%s (one to %d names, or none to use DD-1, DD-2 ... as far as they run in a row; a name cannot contain a comma)", moveReserveUsage, ops.MaxReserveBoxes)
	}
	path, problem := resolveLayoutSave(savePath, env.Discover)
	if problem != "" {
		return fmt.Errorf("not changed: %s (name the save with --save before the command)", problem)
	}
	say := func(format string, a ...any) { fmt.Fprintf(out, format+"\n", a...) }
	lines := func(v any) (nothing bool) {
		m, _ := v.(map[string]any)
		for _, l := range m["summary"].([]string) {
			say("  %s", l)
		}
		for _, w := range m["warnings"].([]string) {
			say("  Note: %s", w)
		}
		n, _ := m["nothingToDo"].(bool)
		return n
	}

	path = save.ResolveSavePath(path) // --save may name the folder: the lock, the gate and the watch are keyed by the file Open reads and Flush gates, game.db in it (#1286)
	if !*dry {
		release, err := save.LockSave(path)
		if err != nil {
			return fmt.Errorf("not changed: the save is open in another TABR TAU window or program (%v). Close that and run this again", err)
		}
		defer release()
		// The gate is asked before the save is read, so that the edit is worked out on the file as the game left it, not on a copy read minutes earlier.
		if err := waitForTheGate(path, out, env); err != nil {
			return err
		}
		// From the gate's last look to the write the steps (reading the save, the backup, the edit) can take long on a large save, and a gap of more than the gate allows between two looks
		// starts the editor's watch of the file again, so the gate Flush asks right before the write would refuse after the work was done. The watch is kept from here, before the save is read.
		defer keepTheWatch(path, env)()
	}
	s, err := save.Open(path)
	if err != nil {
		return fmt.Errorf("not changed: the save could not be opened: %v", err)
	}
	defer s.Close()
	o := &ops.Ops{S: s}
	opt := ops.MoveReserveOptions{}

	pv, err := o.PreviewMoveReserve(names, opt)
	if err != nil {
		return fmt.Errorf("not changed: %v", err)
	}
	if *dry {
		say("Dry run: nothing is written. A real run would do this:")
		lines(pv)
		return nil
	}
	say("The question (the edit, undone again):")
	if lines(pv) {
		return nil // the Reserve is empty: nothing to write
	}
	cp, err := s.BackupNow()
	if err != nil {
		return fmt.Errorf("not changed: the backup copy of the save could not be taken: %v", err)
	}
	say("Backup copy of the save: %s (%d bytes, SHA-256 %s), verified. It is in the save's backup folder (the newest 8 manual backups are kept, older ones over 7 days old are removed).", cp.Name, cp.Size, cp.SHA256)
	if len(cp.Pruned) > 0 {
		say("Removed %d older manual backup(s) beyond the newest 8: %s", len(cp.Pruned), strings.Join(cp.Pruned, ", "))
	}
	r, err := o.MoveReserve(names, pv.(map[string]any)["fingerprint"].(string), opt)
	if err != nil {
		return fmt.Errorf("not changed: %v", err)
	}
	flush := env.Flush
	if flush == nil {
		flush = realMoveReserveEnv().Flush
	}
	f := flush(s)
	if !f.Saved {
		s.Discard() // the edit stays out of the file: throw it away so nothing is left queued
		return fmt.Errorf("not changed: the edit was worked out but could not be written (%s)", f.Why)
	}
	// from here the save file HAS been changed
	changed := func(why string) error {
		return fmt.Errorf("the save WAS changed but %s. The backup copy %s holds the save as it was before; Database > Save backups restores it. Look at it before the game starts", why, cp.Name)
	}
	if f.Warning != "" {
		return changed("the write reported: " + f.Warning)
	}
	fresh, err := save.Open(s.Path)
	if err != nil {
		return changed("the written file could not be opened again (" + err.Error() + ")")
	}
	defer fresh.Close()
	again, err := (&ops.Ops{S: fresh}).PreviewMoveReserve(names, opt)
	if m, _ := again.(map[string]any); err != nil || m["nothingToDo"] != true {
		return changed("the Reserve of the written file is not empty")
	}
	say("Written, and read back from the written file: the Reserve is empty.")
	lines(r)
	return nil
}

// waitForTheGate asks the write gate (the one every write asks, save.GameStateFor) and goes on only when it lets a write through (#1286). A game process alone does not stop a run. A reason
// that is a time to wait (the editor has only just started watching the file, the game saved a moment ago) is waited out with the save watched: the gate is asked again every
// moveReserveEvery, which is also what keeps the editor's watch of the file unbroken, and each new reason is said once. Any other reason (a single-player session is active, the log or the
// process list cannot be read, another program has the file open, the save is in a place that must be confirmed) is a refusal at once, in the gate's own words. Nothing is written before
// it returns nil, and the run gives up after env.Patience (moveReservePatience) of watching.
func waitForTheGate(path string, out io.Writer, env moveReserveEnv) error {
	gate, pause, patience := env.Gate, env.Pause, env.Patience
	if gate == nil {
		gate = realMoveReserveEnv().Gate
	}
	if pause == nil {
		pause = time.Sleep
	}
	if patience <= 0 {
		patience = moveReservePatience
	}
	var waited time.Duration
	last := ""
	for {
		g := gate(path)
		if !g.Blocked {
			return nil
		}
		fact := save.WaitFact(g.Reason)
		if !strings.Contains(g.Reason, save.WrittenInMarker) {
			if g.NeedsConfirm { // a confirmation is kept by the editor process that was given it: this command cannot be told, so "run this again" would be a dead end
				return fmt.Errorf("not changed: %s (the command line cannot confirm this: make the move in the editor (Player > Bases) after confirming there)", fact)
			}
			return fmt.Errorf("not changed: %s. Run this again when that has cleared", fact)
		}
		if waited >= patience {
			return fmt.Errorf("not changed: %s, and that did not clear in %s of watching the save. Run this again in a few minutes", fact, patience)
		}
		if fact != last {
			left, _, _ := strings.Cut(strings.SplitN(g.Reason, save.WrittenInMarker, 2)[1], ", or when the game closes")
			fmt.Fprintf(out, "The game is open: watching the save before anything is written (%s; about %s to go). Nothing is written until the checks pass.\n", fact, left)
			last = fact
		}
		pause(moveReserveEvery)
		waited += moveReserveEvery
	}
}

// tickerTicks is the ticks of a time.Ticker (the default of moveReserveEnv.Ticks).
func tickerTicks(every time.Duration) (<-chan time.Time, func()) {
	t := time.NewTicker(every)
	return t.C, t.Stop
}

// keepTheWatch keeps the editor's watch of the save file at path unbroken (save.KeepObservingPath, the look the editor's own autosave loop makes) until the returned function is called, so
// that the gate Flush asks right before the write is not the first look after a long step. It looks once at once, then at every tick (every moveReserveEvery). It changes and writes
// nothing, and takes none of the save's locks.
func keepTheWatch(path string, env moveReserveEnv) (stop func()) {
	ticks := env.Ticks
	if ticks == nil {
		ticks = tickerTicks
	}
	save.KeepObservingPath(path)
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		c, stopTicks := ticks(moveReserveEvery)
		defer stopTicks()
		for {
			select {
			case <-quit:
				return
			case <-c:
				save.KeepObservingPath(path)
			}
		}
	}()
	return func() {
		close(quit)
		<-done
	}
}
