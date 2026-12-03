package save

import (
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
