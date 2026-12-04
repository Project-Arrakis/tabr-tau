package save

import (
	"sync"
	"time"
)

// NoGameRunningForTests makes the process check report that no game is running, whatever the machine is doing, so a test does not
// pass or fail depending on whether the developer has Dune open (issue #102). Test binaries call it (internal/testsave does, in
// init); production code never does. It returns a function that puts the real check back. A test that needs a running game
// replaces listImages itself, as the tests in this package do.
func NoGameRunningForTests() (restore func()) {
	oldOS, oldRun, oldLoc, oldOwn := goos, listImages, locationFor, ownSaveFor
	goos = "windows"
	ownSaveFor = func(string) bool { return true }  // a test save lives in a temp folder; it counts as the game's own, as it did before #498, unless the test says otherwise
	locationFor = func(string) string { return "" } // a test save lives in a temp folder
	listImages = func() ([]string, error) { return []string{"explorer.exe"}, nil }
	resetGameCache()
	return func() {
		goos, listImages, locationFor, ownSaveFor = oldOS, oldRun, oldLoc, oldOwn
		resetGameCache()
	}
}

// RealOwnSaveCheckForTests puts the real "is this the game's own save" rule back (NoGameRunningForTests makes every test save the game's own, so the many tests of the guard
// keep testing the guard), so a test can show that a save outside the game's folder is written at once and one inside it still waits. Test code calls it; production code
// never does (the guard test fails if it does). It returns a function that puts the previous rule back.
func RealOwnSaveCheckForTests() (restore func()) {
	old := ownSaveFor
	ownSaveFor = gamesOwnSave
	return func() { ownSaveFor = old }
}

// KnownLayoutForTests makes the layout guard (layoutguard.go) accept the tables that ddl defines, as well as the layouts the editor knows, so a test can write into a table it
// has made differently on purpose (a column without a declared type, say). The tables it defines are also let through by the guard's check of the save's set of tables. Test code
// calls it; production code never does (the guard test fails if it does). It returns a function that takes the tables out again.
func KnownLayoutForTests(ddl string) (restore func()) {
	l, err := layoutOf(ddl)
	if err != nil {
		panic("KnownLayoutForTests: " + err.Error())
	}
	extraLayouts.Lock()
	defer extraLayouts.Unlock()
	if extraLayouts.m == nil {
		extraLayouts.m = map[string]map[string]bool{}
	}
	if extraLayouts.t == nil {
		extraLayouts.t = map[string]int{}
	}
	var added [][2]string
	var tables []string
	for t, h := range l.cols {
		tables = append(tables, t)
		extraLayouts.t[t]++
		if extraLayouts.m[t] == nil {
			extraLayouts.m[t] = map[string]bool{}
		}
		if !extraLayouts.m[t][h] {
			extraLayouts.m[t][h] = true
			added = append(added, [2]string{t, h})
		}
	}
	return func() {
		extraLayouts.Lock()
		defer extraLayouts.Unlock()
		for _, a := range added {
			delete(extraLayouts.m[a[0]], a[1])
		}
		for _, t := range tables {
			extraLayouts.t[t]--
		}
	}
}

func resetGameCache() {
	gameCache.Lock()
	gameCache.at, gameCache.names, gameCache.err = time.Time{}, nil, ""
	gameCache.goodAt, gameCache.goodNames = time.Time{}, nil
	gameCache.Unlock()
}

// CommitForTests writes the pending edits to the file the way Flush does, but takes a backup of its own every time and does not wait for the quick-backup interval. The game-running
// and unchanged-file checks still apply. A test uses it to put an edit into the file as if it were the game's own save; shipped code writes through Flush, and the guard test
// fails if it calls this.
func (s *Save) CommitForTests() (map[string]any, error) { return s.commit(false) }

// UntrustedLocationForTests makes the editor believe the save is on a network share, so a test in another package can check the confirm-location
// route and the banner. Test code calls it; production code never does (the guard test fails if it does). It returns a function that puts
// the real check back.
func UntrustedLocationForTests() (restore func()) {
	old := locationFor
	locationFor = func(string) string { return "the save is on a network share" }
	return func() { locationFor = old }
}

// ActiveSessionForTests makes the editor believe a Dune process is running with a single-player session active, so a test in another
// package can check that a write path refuses. Test code calls it; production code never does (TestTestHooksAreNotCalledByProductionCode
// fails if it does). It returns a function that puts the real check back.
func ActiveSessionForTests() (restore func()) {
	oldL, oldS := listProcs, statusFor
	listProcs = func(bool) ([]string, string) { return []string{"DuneSandbox-Win64-Shipping.exe"}, "" }
	statusFor = func(string) (spStatus, error) { return spStatus{Active: true}, nil }
	return func() { listProcs, statusFor = oldL, oldS }
}

// GameAtMenuForTests makes the editor believe a Dune process is running while the game sits at its menu: the log shows a session that ended an hour ago and the game's last write
// of the database just after it, and no program has the save file open. Every write goes through then, an edit made by hand and the automatic pass alike (#449, #499). The save file
// counts as last written an hour ago. Test code calls it; production code never does (the guard test fails if it does). It returns a function that puts the real check back.
func GameAtMenuForTests() (restore func()) {
	oldL, oldS, oldH, oldT, oldO := listProcs, statusFor, fileHeld, fileTimeFor, observeQuietFor
	listProcs = func(bool) ([]string, string) { return []string{"DuneSandbox-Win64-Shipping.exe"}, "" }
	statusFor = func(string) (spStatus, error) {
		return spStatus{EndedAt: time.Now().Add(-time.Hour), LastSaveAt: time.Now().Add(-time.Hour + 5*time.Second)}, nil
	}
	fileHeld = func(string) (bool, error) { return false, nil }
	fileTimeFor = func(string) (time.Time, bool, error) { return time.Now().Add(-time.Hour), false, nil } // the save file was last written an hour ago
	observeQuietFor = 0                                                                                   // the game has been watched for a long time
	return func() { listProcs, statusFor, fileHeld, fileTimeFor, observeQuietFor = oldL, oldS, oldH, oldT, oldO }
}

// GameJustLeftWorldForTests makes the editor believe a Dune process is running and the player left the world 23 seconds ago, the game's last write of the database 20 seconds
// ago (the #419 case: the game is open at the character-selection screen). Edits stay queued. Test code calls it; production code never does (the guard test fails if it does).
// It returns a function that puts the real check back.
func GameJustLeftWorldForTests() (restore func()) {
	oldL, oldS, oldH, oldT, oldO := listProcs, statusFor, fileHeld, fileTimeFor, observeQuietFor
	listProcs = func(bool) ([]string, string) { return []string{"DuneSandbox-Win64-Shipping.exe"}, "" }
	statusFor = func(string) (spStatus, error) {
		return spStatus{EndedAt: time.Now().Add(-23 * time.Second), LastSaveAt: time.Now().Add(-20 * time.Second)}, nil
	}
	fileHeld = func(string) (bool, error) { return false, nil }
	fileTimeFor = func(string) (time.Time, bool, error) { return time.Now().Add(-20 * time.Second), false, nil }
	observeQuietFor = 0
	return func() { listProcs, statusFor, fileHeld, fileTimeFor, observeQuietFor = oldL, oldS, oldH, oldT, oldO }
}

// FailedGameCheckForTests makes the process check fail with this reason, so a test in another package can check what the page is told when the game check cannot be made
// (and that the next check that works clears it). Test code calls it; production code never does (the guard test fails if it does). It returns a function that puts the
// real check back.
func FailedGameCheckForTests(reason string) (restore func()) {
	old := listProcs
	listProcs = func(bool) ([]string, string) { return nil, reason }
	return func() { listProcs = old }
}

// DeadlinesForTests sets the time every bounded read may take (the read-only console, Table, Query and One, and the soundness check of a decoded save) to d, so a test can show the
// deadline is applied without waiting for the real one: a negative d is a deadline that has already passed. Test code calls it; production code never does (the guard test fails if
// it does). It returns a function that puts the real values back.
func DeadlinesForTests(d time.Duration) (restore func()) {
	oldR, oldI := ReadTimeout, inspectTimeout
	ReadTimeout, inspectTimeout = d, d
	return func() { ReadTimeout, inspectTimeout = oldR, oldI }
}

// LogDescForTests is the description as the write log keeps it (the cleaning and the length limit), so a test in another package can check what survives of a description.
func LogDescForTests(d string) string { return logDesc(d) }

// GameAtMenuOnAClockForTests is GameAtMenuForTests with the editor's own watch of the save file left as it is (the quiet must be observed for observeQuietFor, #612) and a clock the
// test moves: the game process is there, the log shows a session that ended an hour ago (or, with noSessionLine, nothing at all), the save file was last written an hour ago, and
// no program holds it. advance moves the clock; the first evaluation of the gate holds the write, and one made at least observeQuietFor later, with an evaluation at least every
// observeGap in between, lets it through, as at a real launch. Test code calls it; production code never does (the guard test fails if it does). restore puts the real checks back.
func GameAtMenuOnAClockForTests(noSessionLine bool) (advance func(time.Duration), restore func()) {
	oldL, oldS, oldH, oldT, oldN := listProcs, statusFor, fileHeld, fileTimeFor, nowFunc
	var mu sync.Mutex
	clock := time.Now()
	nowFunc = func() time.Time { mu.Lock(); defer mu.Unlock(); return clock }
	start := clock
	listProcs = func(bool) ([]string, string) { return []string{"DuneSandbox-Win64-Shipping.exe"}, "" }
	statusFor = func(string) (spStatus, error) {
		if noSessionLine {
			return spStatus{}, nil
		}
		return spStatus{EndedAt: start.Add(-time.Hour), LastSaveAt: start.Add(-time.Hour + 5*time.Second)}, nil
	}
	fileHeld = func(string) (bool, error) { return false, nil }
	fileTimeFor = func(string) (time.Time, bool, error) { return start.Add(-time.Hour), false, nil }
	return func(d time.Duration) { mu.Lock(); clock = clock.Add(d); mu.Unlock() },
		func() { listProcs, statusFor, fileHeld, fileTimeFor, nowFunc = oldL, oldS, oldH, oldT, oldN }
}
