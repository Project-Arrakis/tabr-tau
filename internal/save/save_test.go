package save

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/kit/savefile"
)

// makeSave writes a container holding the real game schema plus ddl (a toy table "t") and returns its path.
// The real schema is needed because a save with a different set of triggers is deliberately read-only.
//
// The container is built once per distinct ddl in this test run (a template) and each call writes a copy of it into the test's own
// folder: creating the 94-table schema is what used to cost most of a test, since every statement waited for the disk (#437). The
// template is built on a scratch file that does not wait for the disk either; it is thrown away once it is read back.
func makeSave(t *testing.T, ddl string) string {
	t.Helper()
	blob, toys, err := saveTemplate(ddl)
	if err != nil {
		t.Fatal(err)
	}
	tolerateToyTables(t, toys)
	p := filepath.Join(t.TempDir(), "game.db")
	if err := os.WriteFile(p, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

var templates = struct {
	sync.Mutex
	blobs map[string][]byte
	toys  map[string][]string // the tables of a template that no layout the editor knows has
}{blobs: map[string][]byte{}, toys: map[string][]string{}}

// saveTemplate returns the encoded container for the real schema plus ddl, building it the first time it is asked for. The returned
// bytes are shared: callers write them out and never change them.
func saveTemplate(ddl string) ([]byte, []string, error) {
	templates.Lock()
	defer templates.Unlock()
	if b, ok := templates.blobs[ddl]; ok {
		return b, templates.toys[ddl], nil
	}
	dir, err := os.MkdirTemp("", "tabr-tau-template-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	plain := filepath.Join(dir, "plain.sqlite")
	db, err := sql.Open("sqlite", plain)
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(1) // the pragmas below belong to one connection
	// A scratch file that is read back at once does not need to survive a crash; without these two pragmas each of the schema's
	// statements waits for the disk, which is slow enough on a hosted Windows runner to run the job out of time (#89, #437).
	if _, err := db.Exec(`pragma synchronous=off; pragma journal_mode=off`); err != nil {
		db.Close()
		return nil, nil, err
	}
	if _, err := db.Exec(KnownSchema + ddl); err != nil {
		db.Close()
		return nil, nil, err
	}
	// the toy tables of ddl are tables of the test, not of the game: the guard's check of the save's tables lets a save have them (layoutguard.go), for the test that made the save
	toys, err := toyTables(db)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	if err := db.Close(); err != nil {
		return nil, nil, err
	}
	raw, err := os.ReadFile(plain)
	if err != nil {
		return nil, nil, err
	}
	blob, err := savefile.Encode(raw)
	if err != nil {
		return nil, nil, err
	}
	templates.blobs[ddl] = blob
	templates.toys[ddl] = toys
	return blob, toys, nil
}

func TestCodecRoundTripAndHeader(t *testing.T) {
	p := makeSave(t, `create table t(a integer); insert into t values (1),(2);`)
	blob, _ := os.ReadFile(p)
	if blob[0] != 1 || blob[1] != 0 || blob[2] != 0 || blob[3] != 0 {
		t.Fatalf("flag bytes wrong: % x", blob[:4])
	}
	raw, err := savefile.Decode(blob)
	if err != nil {
		t.Fatal(err)
	}
	size := uint32(blob[4]) | uint32(blob[5])<<8 | uint32(blob[6])<<16 | uint32(blob[7])<<24
	if int(size) != len(raw) {
		t.Fatalf("size header %d != payload %d", size, len(raw))
	}
	again, _ := savefile.Encode(raw)
	if back, _ := savefile.Decode(again); !bytes.Equal(back, raw) {
		t.Fatal("round trip mismatch")
	}
}

func TestDecodeRejectsGarbage(t *testing.T) {
	for _, b := range [][]byte{nil, []byte("short"), append([]byte{9, 0, 0, 0, 1, 0, 0, 0}, 0x78, 0x9c, 0, 0)} {
		if _, err := savefile.Decode(b); err == nil {
			t.Fatalf("expected error for %v", b)
		}
	}
	if _, err := savefile.Encode([]byte("not sqlite")); err == nil {
		t.Fatal("Encode must refuse non-SQLite payloads")
	}
}

func TestExecScriptIsAtomic(t *testing.T) {
	s, err := Open(makeSave(t, `create table t(a integer primary key); insert into t values (1);`))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.ExecScript(`insert into t values (2); insert into t values (1);`); err == nil {
		t.Fatal("expected constraint failure")
	}
	r, _ := s.One(`select count(*) c from t`)
	if r["c"].(int64) != 1 || s.Dirty() {
		t.Fatalf("failed script must roll back completely, got %v dirty=%v", r, s.Dirty())
	}
	n, err := s.ExecScript(`insert into t values (5); insert into t values (6);`)
	if err != nil || n != 2 || !s.Dirty() {
		t.Fatalf("n=%d err=%v dirty=%v", n, err, s.Dirty())
	}
}

func TestReadOnlyBlocksWrites(t *testing.T) {
	s, _ := Open(makeSave(t, `create table t(a integer); insert into t values (1);`))
	defer s.Close()
	if _, _, err := s.ReadOnlyTable(`delete from t`, 10); err == nil {
		t.Fatal("write must fail in read-only mode")
	}
	if _, err := s.ExecScript(`insert into t values (2)`); err != nil {
		t.Fatalf("writes must work again afterwards: %v", err)
	}
}

func TestCommitBacksUpAndPersists(t *testing.T) {
	p := makeSave(t, `create table t(a integer); insert into t values (1);`)
	orig, _ := os.ReadFile(p)
	s, _ := Open(p)
	defer s.Close()
	if r, _ := s.CommitForTests(); r["saved"] != false {
		t.Fatal("commit with no changes must be a no-op")
	}
	s.ExecScript(`insert into t values (2)`)
	res, err := s.CommitForTests()
	if err != nil {
		t.Fatal(err)
	}
	bak, _ := os.ReadFile(res["backup"].(string))
	if !bytes.Equal(bak, orig) {
		t.Fatal("backup must equal the original file")
	}
	s2, _ := Open(p)
	defer s2.Close()
	r, _ := s2.One(`select count(*) c from t`)
	if r["c"].(int64) != 2 || s.Dirty() {
		t.Fatalf("saved file should hold 2 rows, got %v", r)
	}
	if len(s.Backups()) != 1 {
		t.Fatal("expected one listed backup")
	}
}

func TestCommitDetectsExternalChange(t *testing.T) {
	p := makeSave(t, `create table t(a integer);`)
	s, _ := Open(p)
	defer s.Close()
	s.ExecScript(`insert into t values (1)`)
	other := makeSave(t, `create table t(a integer); insert into t values (9);`)
	b, _ := os.ReadFile(other)
	os.WriteFile(p, b, 0o644) // the game autosaved in the meantime
	if _, err := s.CommitForTests(); err == nil {
		t.Fatal("commit must refuse when the file changed on disk")
	}
}

// toyTables returns the tables of db that no layout the editor knows has.
func toyTables(db *sql.DB) ([]string, error) {
	known, err := knownLayouts()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`select name from sqlite_master where type='table' and name not like 'sqlite\_%' escape '\'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		if n := lowerASCII(name); !known.tables[n] {
			out = append(out, n)
		}
	}
	return out, rows.Err()
}

// tolerateToyTables lets the layout guard's check of the save's tables accept the toy tables for the rest of the test t, and takes the tolerance out again when it ends, so a test of
// the refusal of a table the editor has not seen is not let through by a table an earlier test made.
func tolerateToyTables(t *testing.T, toys []string) {
	t.Helper()
	extraLayouts.Lock()
	if extraLayouts.t == nil {
		extraLayouts.t = map[string]int{}
	}
	for _, n := range toys {
		extraLayouts.t[n]++
	}
	extraLayouts.Unlock()
	t.Cleanup(func() {
		extraLayouts.Lock()
		defer extraLayouts.Unlock()
		for _, n := range toys {
			extraLayouts.t[n]--
		}
	})
}
