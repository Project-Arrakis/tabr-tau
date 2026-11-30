package save

import (
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// #860: what the review of the watch kept in #858 left open. A restore and the steps of Flush before its write keep the watch like the write itself, the shipped interval is pinned,
// and stopping the watch stops it for good.

// shippedWatchEvery is watchEvery as shipped: package variables are initialised before any test sets its own value.
var shippedWatchEvery = watchEvery

// The ticks of the watch have to come at least twice inside observeGap, so that one tick that comes late still leaves the watch unbroken (#860). A test that sets its own interval
// passes whatever the shipped one is, so this reads the value as shipped.
func TestTheWatchTicksAtLeastTwiceInsideTheGapAsShipped(t *testing.T) {
	if shippedWatchEvery <= 0 || shippedWatchEvery*2 > observeGap {
		t.Fatalf("watchEvery ships as %v: it must be above zero and at most half of observeGap (%v)", shippedWatchEvery, observeGap)
	}
}

// slowWrite is the setup of the tests of a step that takes longer than the watch's gap: a clock that moves only by the steps the test makes, ticks the test sends one at a time (an
// unbuffered channel, so a send is taken only when the watching goroutine is back at its select), and a game that is open at its menu and has been watched for 70 s.
type slowWrite struct {
	ticks   chan time.Time
	stepped atomic.Int64 // nanoseconds the clock has been moved by
	asked   atomic.Int64 // evaluations of the gate that got as far as the log's status
}

func newSlowWrite(t *testing.T, p string) *slowWrite {
	t.Helper()
	w := &slowWrite{ticks: make(chan time.Time)}
	gateStubs(t)
	oldObs, oldEvery, oldTicks, oldPrepared, oldBefore := observeQuietFor, watchEvery, watchTicks, prepared, beforeWrite
	observeQuietFor = menuQuietAfterWrite
	t.Cleanup(func() {
		observeQuietFor, watchEvery, watchTicks, prepared, beforeWrite = oldObs, oldEvery, oldTicks, oldPrepared, oldBefore
		forgetObserved(p)
		forgetOwnWrite(p)
	})
	forgetObserved(p)
	watchTicks = func(time.Duration) (<-chan time.Time, func()) { return w.ticks, func() {} }
	base := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return base.Add(time.Duration(w.stepped.Load())) }
	nowFunc = clock
	mod := base.Add(-48 * time.Hour) // one time for the whole test: a changing time would restart the watch itself
	fileTimeFor = func(string) (time.Time, bool, error) { return mod, false, nil }
	statusFor = func(string) (spStatus, error) {
		w.asked.Add(1)
		now := clock()
		return spStatus{EndedAt: now.Add(-time.Hour), LastSaveAt: now.Add(-time.Hour + 5*time.Second)}, nil
	}
	for i := 0; i < 8; i++ { // watched for 70 s without a gap
		w.stepped.Add(int64(10 * time.Second))
		processState(p, true)
	}
	if g := processState(p, true); g.Blocked {
		t.Fatalf("the warm-up should have passed the watch: %+v", g)
	}
	return w
}

// noWatchAlive requires that nothing is watching any more: a tick sent now is not taken. A watch that was not stopped (or not waited for) is still at its select, and takes it.
func (w *slowWrite) noWatchAlive(t *testing.T, what string) {
	t.Helper()
	select {
	case w.ticks <- time.Time{}:
		t.Fatalf("%s: the watch is still running after the call returned", what)
	case <-time.After(200 * time.Millisecond):
	}
}

// slow is a step that takes 120 s of the test's clock, four gaps: the clock moves by 10 s and one tick is sent, twelve times.
func (w *slowWrite) slow(t *testing.T) {
	for i := 0; i < 12; i++ {
		w.stepped.Add(int64(10 * time.Second))
		select {
		case w.ticks <- time.Time{}:
		case <-time.After(5 * time.Second):
			t.Error("nothing was watching the file while this step ran")
			return
		}
	}
}

// #860 item 1: a restore holds the save's lock across two decodes, two integrity checks and a backup. With the game open at its menu and those steps taking longer than the gap, the
// gate before the rename was the first evaluation after a gap, so the restore was refused every time, after a backup had been taken.
func TestARestoreWhosePreparationOutlastsTheWatchKeepsTheWatch(t *testing.T) {
	p := makeSave(t, `create table t(a integer); insert into t values (1);`)
	setAge(t, p, time.Hour)
	s, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	m, err := s.BackupNow()
	if err != nil {
		t.Fatal(err)
	}
	w := newSlowWrite(t, p)
	before := w.asked.Load()
	prepared = func() { w.slow(t) }
	if err := s.Restore(m.Name); err != nil {
		t.Fatalf("a slow restore broke the watch and was refused: %v", err)
	}
	if n := w.asked.Load() - before; n < 12 {
		t.Fatalf("the gate was evaluated %d times for 12 ticks", n)
	}
	w.noWatchAlive(t, "Restore")
	if now, _ := os.ReadFile(p); len(now) == 0 {
		t.Fatal("the file is empty after the restore")
	}
}

// #860 item 4: from Flush's gate to the write there are steps of their own (the hash of the file when it changed, and the whole read and replay of a rebase). They are watched too,
// not only the write: before, the first tick came when the write began, so a rebase that took over 20 s restarted the watch and the write was refused once.
func TestTheStepsOfFlushBeforeTheWriteKeepTheWatchToo(t *testing.T) {
	p := makeSave(t, `create table t(a integer); insert into t values (1);`)
	setAge(t, p, time.Hour)
	s, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	w := newSlowWrite(t, p)
	setA(t, s, 2)
	before := w.asked.Load()
	beforeWrite = func() { w.slow(t) }
	f := s.Flush()
	if !f.Saved {
		t.Fatalf("steps before the write that took longer than the gap broke the watch, and the write was refused: %+v", f)
	}
	if n := w.asked.Load() - before; n < 12 {
		t.Fatalf("the gate was evaluated %d times for 12 ticks", n)
	}
	if fileA(t, p) != 2 {
		t.Fatal("the edit is not in the file")
	}
	w.noWatchAlive(t, "Flush that wrote")
}

// The watch Flush starts for its own steps is stopped on every way out of Flush, not only on the way into the write: here the queue conflicts with the game's newer file, so Flush
// returns after the rebase and never reaches commit.
func TestTheWatchOfFlushStopsWhenTheQueueIsHeld(t *testing.T) {
	p := makeSave(t, journalDDL)
	s := openJournaled(t, p, t.TempDir())
	if _, err := s.Mutate("add row 3", func(m *Mut) error { _, err := m.Exec(`insert into jt values (3,'ours',0.5,x'00',1)`); return err }); err != nil {
		t.Fatal(err)
	}
	theGameSaves(t, p, journalDDL+`insert into jt values (3,'the game''s',9.5,x'09',9);`)
	w := newSlowWrite(t, p)
	beforeWrite = func() { t.Error("a held queue must not reach the write") }
	f := s.Flush()
	if f.Saved || s.Held() == nil {
		t.Fatalf("the queue should be held and nothing written: %+v", f)
	}
	w.noWatchAlive(t, "Flush that held the queue")
}

// #860 item 3: stopping the watch waits for an evaluation that is running and no evaluation is made after it returns. A watch that was never stopped, or one that was stopped without
// being waited for, passes the other tests without the race detector.
func TestStoppingTheWatchWaitsForTheEvaluationAndNoneFollows(t *testing.T) {
	p := makeSave(t, `create table t(a integer);`)
	setAge(t, p, time.Hour)
	s, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	w := newSlowWrite(t, p)
	inEval, release := make(chan struct{}, 1), make(chan struct{})
	var hold atomic.Bool
	inner := statusFor
	statusFor = func(path string) (spStatus, error) {
		if hold.Load() {
			inEval <- struct{}{}
			<-release
		}
		return inner(path)
	}
	stop := s.keepWatching()
	hold.Store(true)
	select {
	case w.ticks <- time.Time{}:
	case <-time.After(5 * time.Second):
		t.Fatal("the watch took no tick")
	}
	select {
	case <-inEval:
	case <-time.After(5 * time.Second):
		t.Fatal("the tick did not start an evaluation")
	}
	stopped := make(chan struct{})
	go func() { stop(); close(stopped) }()
	select {
	case <-stopped:
		t.Fatal("stop returned while an evaluation was still running")
	case <-time.After(200 * time.Millisecond):
	}
	hold.Store(false)
	close(release)
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("stop did not return once the evaluation had finished")
	}
	n := w.asked.Load()
	select {
	case w.ticks <- time.Time{}:
		t.Fatal("a tick was taken after stop returned")
	case <-time.After(100 * time.Millisecond):
	}
	if w.asked.Load() != n {
		t.Fatal("the gate was evaluated after stop returned")
	}
}
