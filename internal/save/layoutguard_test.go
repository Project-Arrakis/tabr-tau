package save

import (
	"context"
	"os"
	"strings"
	"testing"
)

// The layout guard (#615, TAU-D02-107): an INSERT onto a table whose columns are not those of a layout the editor knows is refused, on a new edit and on the put-back of a queued one.

const migrateSequencer = `alter table items_id_sequencer add column added_by_the_game INTEGER NOT NULL DEFAULT 7;`

func sequencerRows(t *testing.T, s *Save) int64 {
	t.Helper()
	r, err := s.One(`select count(*) n from items_id_sequencer`)
	if err != nil {
		t.Fatal(err)
	}
	return r["n"].(int64)
}

func insertSequencer(s *Save) error {
	_, err := s.Mutate("give", func(m *Mut) error {
		_, err := m.Exec(`insert into items_id_sequencer(next_id) values (?)`, 5)
		return err
	})
	return err
}

func TestAKnownLayoutIsWrittenAsBefore(t *testing.T) {
	s, err := Open(makeSave(t, ``))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := insertSequencer(s); err != nil {
		t.Fatal(err)
	}
	if sequencerRows(t, s) != 1 {
		t.Fatal("the row should be there")
	}
}

func TestATableThatGainedAColumnIsNotWritten(t *testing.T) {
	s, err := Open(makeSave(t, migrateSequencer))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	err = insertSequencer(s)
	if err == nil {
		t.Fatal("an INSERT onto a table the editor does not know the columns of must be refused")
	}
	for _, want := range []string{"items_id_sequencer", "does not know", "Nothing was changed"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal should say %q: %v", want, err)
		}
	}
	if sequencerRows(t, s) != 0 || s.Dirty() {
		t.Fatal("nothing may be written")
	}
	// reading, and an UPDATE of a row that is there, are not what the guard is for
	if _, err := s.Exec(`update items_id_sequencer set next_id=next_id`); err != nil {
		t.Fatalf("an UPDATE is not refused: %v", err)
	}
}

// A queued edit is made on the old layout, the game updates and migrates the save, the editor is opened again: the put-back must not insert onto the new layout.
func TestAQueuedInsertIsNotPutBackOntoAMigratedLayout(t *testing.T) {
	p := makeSave(t, ``)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if err := insertSequencer(s1); err != nil {
		t.Fatal(err)
	}
	s1.Close()
	newer := makeSave(t, migrateSequencer)
	b, _ := os.ReadFile(newer)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := openJournaled(t, p, dir)
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 {
		t.Fatalf("the edit must be reported, not applied: %+v %v", r, err)
	}
	if !strings.Contains(r.Conflicts[0].Why, "items_id_sequencer") {
		t.Fatalf("the report should name the table: %q", r.Conflicts[0].Why)
	}
	if sequencerRows(t, s2) != 0 {
		t.Fatal("nothing may be applied")
	}
}

// A kept edit with no layout read (a journal of an earlier version) is guarded too: the read is made when its INSERT runs.
func TestAnOldJournalWithoutALayoutReadIsGuardedToo(t *testing.T) {
	p := makeSave(t, migrateSequencer)
	dir := t.TempDir()
	s := openJournaled(t, p, dir)
	rec := opRec{Desc: "give", Rows: 1, Stmts: []stmtRec{{Q: `insert into items_id_sequencer(next_id) values (?)`, A: []jarg{encodeOne(t, 5)}}}}
	if why := s.replayOp(rec); !strings.Contains(why, "items_id_sequencer") {
		t.Fatalf("should be refused naming the table: %q", why)
	}
	if sequencerRows(t, s) != 0 {
		t.Fatal("nothing may be applied")
	}
}

func encodeOne(t *testing.T, v any) jarg {
	t.Helper()
	j, ok := encodeArg(v)
	if !ok {
		t.Fatal("not kept")
	}
	return j
}

// A layout that is known but is not the one the edit was made on is a conflict, not an acceptance: the read must show what it showed.
func TestAQueuedInsertIsNotPutBackOntoAnotherKnownLayout(t *testing.T) {
	defer KnownLayoutForTests(`create table items_id_sequencer("next_id" INTEGER NOT NULL DEFAULT 1, "added_by_the_game" INTEGER NOT NULL DEFAULT 7) STRICT;`)()
	p := makeSave(t, ``)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if err := insertSequencer(s1); err != nil {
		t.Fatal(err)
	}
	s1.Close()
	b, _ := os.ReadFile(makeSave(t, migrateSequencer))
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := openJournaled(t, p, dir)
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 || !strings.Contains(r.Conflicts[0].Why, "layout") {
		t.Fatalf("the layout changed under the edit: %+v %v", r, err)
	}
}

// SQLite does not care about the case of a name or a "main." in front of it, and neither may the guard.
func TestTheGuardReadsTheTableNameTheWayTheDatabaseDoes(t *testing.T) {
	s, err := Open(makeSave(t, migrateSequencer))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, q := range []string{
		`INSERT INTO Items_Id_Sequencer(next_id) values (5)`,
		`insert into main.items_id_sequencer(next_id) values (5)`,
		`insert into "main"."Items_Id_Sequencer"(next_id) values (5)`,
		`insert into [items_id_sequencer](next_id) values (5)`,
		`REPLACE INTO items_id_sequencer(next_id) values (5)`,
		`insert or replace into items_id_sequencer(next_id) values (5)`,
		`select 1; insert into items_id_sequencer(next_id) values (5)`,
	} {
		_, err := s.Mutate("give", func(m *Mut) error { _, err := m.Exec(q); return err })
		if err == nil || !strings.Contains(err.Error(), "does not know") {
			t.Fatalf("%q should be refused by the guard: %v", q, err)
		}
	}
	if sequencerRows(t, s) != 0 {
		t.Fatal("nothing may be written")
	}
}

// The statement a person types in the database console (ExecContext) is not guarded when it is typed, and is when it is put back: the journal runs it again through Exec.
func TestAConsoleStatementIsGuardedWhenItIsPutBackButNotWhenItIsTyped(t *testing.T) {
	typed, err := Open(makeSave(t, migrateSequencer))
	if err != nil {
		t.Fatal(err)
	}
	defer typed.Close()
	if _, err := typed.Mutate("console", func(m *Mut) error {
		_, err := m.ExecContext(context.Background(), `insert into items_id_sequencer(next_id) values (5)`)
		return err
	}); err != nil {
		t.Fatalf("a typed statement is not guarded: %v", err)
	}
	p := makeSave(t, ``)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if _, err := s1.Mutate("console", func(m *Mut) error {
		_, err := m.ExecContext(context.Background(), `insert into items_id_sequencer(next_id) values (5)`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	s1.Close()
	b, _ := os.ReadFile(makeSave(t, migrateSequencer))
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := openJournaled(t, p, dir)
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 || !strings.Contains(r.Conflicts[0].Why, "items_id_sequencer") {
		t.Fatalf("a kept console statement must be refused on the migrated layout: %+v %v", r, err)
	}
	if sequencerRows(t, s2) != 0 {
		t.Fatal("nothing may be applied")
	}
}

// One queued edit that cannot be put back must not take the others with it just because they all carry the layout read of the same table.
func TestAFailedInsertDoesNotDropAnotherInsertIntoTheSameTable(t *testing.T) {
	p := makeSave(t, ``)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if _, err := s1.Mutate("first", func(m *Mut) error {
		if _, err := m.Query(`select count(*) n from items_id_sequencer`); err != nil {
			return err
		}
		_, err := m.Exec(`insert into items_id_sequencer(next_id) values (?)`, 5)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s1.Mutate("second", func(m *Mut) error {
		_, err := m.Exec(`insert into items_id_sequencer(next_id) values (?)`, 6)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	// the game saved another row meanwhile: what the first edit counted is not what it was
	b, _ := os.ReadFile(makeSave(t, `insert into items_id_sequencer(next_id) values (9);`))
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := s1.Rebase() // the path of a reload, which puts back what it can (the automatic write holds the whole queue instead)
	if err != nil || r == nil || r.Applied != 1 || len(r.Conflicts) != 1 || r.Conflicts[0].Desc != "first" {
		t.Fatalf("only the first edit conflicts: %+v %v", r, err)
	}
	if strings.Contains(r.Conflicts[0].Why, "same rows") {
		t.Fatalf("the reason is the changed count, not a dependence: %q", r.Conflicts[0].Why)
	}
	if got := s1.Pending(); len(got) != 1 || got[0] != "second" {
		t.Fatalf("the second edit is put back: %v", got)
	}
}
