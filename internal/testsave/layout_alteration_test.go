package testsave

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

// recorder is a testing.TB whose Fatal and Fatalf stop the goroutine and keep the message, so a test can check that a builder fails and what it says.
type recorder struct {
	testing.TB
	msg string
}

func (r *recorder) Fatalf(f string, a ...any) { r.msg = fmt.Sprintf(f, a...); runtime.Goexit() }
func (r *recorder) Fatal(a ...any)            { r.msg = fmt.Sprint(a...); runtime.Goexit() }

// TempDir is a folder that is removed on a best-effort basis: a builder that fails leaves its database open, and Windows will not delete a file that is open (the testing package would
// report that as a failure of the test).
func (r *recorder) TempDir() string {
	d, err := os.MkdirTemp("", "testsave-alteration-")
	if err != nil {
		r.TB.Fatal(err)
	}
	r.TB.Cleanup(func() { _ = os.RemoveAll(d) })
	return d
}

// builds runs build on a recorder and returns what it said when it failed ("" when it did not).
func failureOf(t *testing.T, build func(tb testing.TB)) string {
	t.Helper()
	r := &recorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		build(r)
	}()
	<-done
	return r.msg
}

// #1339: the conversion to the layout of 1.6.0.0 makes some tables again from the game's own DDL. A test that altered one of them (or added an index or trigger on it) would silently
// lose the change; the conversion fails the test instead, and says what to do.
func TestAChangeToATableThatLayout1600RebuildsFailsLoudly(t *testing.T) {
	for _, c := range []struct{ sql, want string }{
		{`alter table vehicle_modules add column added_by_a_test integer;`, "changed the definition of vehicle_modules"},
		{`alter table recovered_vehicles add column added_by_a_test integer;`, "changed the definition of recovered_vehicles"},
		{`create index added_by_a_test on vehicle_modules(template_id);`, "added the index added_by_a_test on vehicle_modules"},
		{`create trigger added_by_a_test after insert on player_faction_reputation begin select 1; end;`, "added the trigger added_by_a_test on player_faction_reputation"},
	} {
		if got := failureOf(t, func(tb testing.TB) { WithSQLIn(tb, Layout1600, c.sql) }); !strings.Contains(got, c.want) || !strings.Contains(got, "testsave.Exec") {
			t.Errorf("%s: the build says %q, want it to say %q and what to do", c.sql, got, c.want)
		}
		// the older layouts keep the change (they do not rebuild the table)
		if got := failureOf(t, func(tb testing.TB) { WithSQLIn(tb, LayoutMapNameID, c.sql) }); got != "" {
			t.Errorf("%s: the layout before 1.6.0.0 builds: %q", c.sql, got)
		}
	}
	// a change to a table the layout does not touch, and plain rows, build as before
	if got := failureOf(t, func(tb testing.TB) {
		WithSQLIn(tb, Layout1600, `alter table items add column added_by_a_test integer; insert into vehicle_modules(id,vehicle_id,template_id,stats) values (1,1,'x',jsonb('{}'));`)
	}); got != "" {
		t.Errorf("a table the layout leaves alone: %q", got)
	}
}
