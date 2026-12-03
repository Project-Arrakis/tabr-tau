package save

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
)

// A save whose table columns cannot be read at load is read-only, with the reason, and every write path refuses: the editor must not take "the read failed" for "the column is
// not there" and write the save under the older layout's rule (#1339, #1437).
func TestAnUnreadableColumnListMakesTheSaveReadOnly(t *testing.T) {
	p := makeSave(t, `create table t(a integer); insert into t values (1);`)
	old := tableHasColumnFor
	t.Cleanup(func() { tableHasColumnFor = old })
	tableHasColumnFor = func(interface {
		Query(q string, args ...any) (*sql.Rows, error)
	}, string, string) (bool, error) {
		return false, errors.New("disk I/O error in the test")
	}
	s, err := Open(p)
	tableHasColumnFor = old // the second Open below reads the columns for real
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	why := s.WriteBlocked()
	if !strings.Contains(why, "the save's table columns could not be read") || !strings.Contains(why, "disk I/O error in the test") {
		t.Fatalf("WriteBlocked = %q, want the columns reason with the error", why)
	}
	if _, err := s.Exec(`update t set a=2`); err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Errorf("Exec must refuse with a read-only message, got %v", err)
	}
	ran := false
	if _, err := s.Mutate("x", func(m *Mut) error { ran = true; return nil }); err == nil || ran {
		t.Errorf("Mutate must refuse without running its function (err=%v ran=%v)", err, ran)
	}
	if rows, err := s.Query(`select a from t`); err != nil || len(rows) != 1 {
		t.Errorf("reads keep working: %v %v", rows, err)
	}
	// a save whose columns read fine is writable, so the test above shows the guard and not a blocked fixture
	ok, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer ok.Close()
	if r := ok.WriteBlocked(); r != "" {
		t.Errorf("the same file with a readable column list must be writable, got %q", r)
	}
}

// tableHasColumn answers yes, no, or the error of a query that fails: never "no" for a failure (#1339, #1437).
func TestTableHasColumnReturnsTheErrorOfAFailedQuery(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`create table vehicle_modules(id integer, quality_level integer)`); err != nil {
		t.Fatal(err)
	}
	if has, err := tableHasColumn(db, "vehicle_modules", "quality_level"); err != nil || !has {
		t.Errorf("a column that is there: %v %v", has, err)
	}
	if has, err := tableHasColumn(db, "vehicle_modules", "nope"); err != nil || has {
		t.Errorf("a column that is not there: %v %v", has, err)
	}
	if has, err := tableHasColumn(db, "no_such_table", "quality_level"); err != nil || has {
		t.Errorf("a table that does not exist has no column: %v %v", has, err)
	}
	db.Close()
	if has, err := tableHasColumn(db, "vehicle_modules", "quality_level"); err == nil || has {
		t.Errorf("a failed query must be an error, not \"no\": %v %v", has, err)
	}
}
