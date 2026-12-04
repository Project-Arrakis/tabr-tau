package save

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/basefile"
)

// The layout guard reads statements as tokens (sqlclassify.go, #1505): every form of a row-creating statement is seen, and one the guard cannot read is refused.

func TestTheGuardReadsTheTablesAStatementCreatesRowsIn(t *testing.T) {
	for _, c := range []struct {
		q    string
		want []string
	}{
		// the four forms the probe of 2026-12-04 applied onto a layout the editor does not know
		{`with v(n) as (select 5) insert into items_id_sequencer(next_id) select n from v`, []string{"items_id_sequencer"}},
		{`/* c */ insert into items_id_sequencer(next_id) values (5)`, []string{"items_id_sequencer"}},
		{"-- c\ninsert into items_id_sequencer(next_id) values (5)", []string{"items_id_sequencer"}},
		{`insert into"items_id_sequencer"(next_id) values (5)`, []string{"items_id_sequencer"}},
		// case, names in every quoting SQLite takes, a schema in front
		{`INSERT INTO Items_Id_Sequencer(next_id) VALUES (5)`, []string{"items_id_sequencer"}},
		{`InSeRt oR rEpLaCe iNtO ITEMS(id) values (1)`, []string{"items"}},
		{`insert into [items](id) values (1)`, []string{"items"}},
		{"insert into `items`(id) values (1)", []string{"items"}},
		{`insert into 'items'(id) values (1)`, []string{"items"}}, // SQLite takes a string literal for a name here
		{`insert into "main"."Items"(id) values (1)`, []string{"items"}},
		{`insert into main . items(id) values (1)`, []string{"items"}},
		{`insert into [main].[items](id) values (1)`, []string{"items"}},
		{`insert into "it""ems"(id) values (1)`, []string{`it"ems`}},
		{`replace into items(id) values (1)`, []string{"items"}},
		{`insert or ignore into items(id) values (1)`, []string{"items"}},
		{`insert or abort into items(id) values (1)`, []string{"items"}},
		{`insert into items as i(id) values (1) on conflict(id) do update set id=excluded.id`, []string{"items"}},
		{`insert into items default values`, []string{"items"}},
		{`insert into items select * from actors`, []string{"items"}},
		// comments anywhere, including in the middle of the verb's words
		{`insert /* x */ into /* y */ items /* z */ (id) values (1)`, []string{"items"}},
		{"insert -- x\n into items(id) values (1)", []string{"items"}},
		{`/* a */ /* b */ -- c` + "\n" + `with a as (select 1) /* d */ insert into items(id) select * from a`, []string{"items"}},
		{`insert into items(id) values (1) -- insert into actors`, []string{"items"}},
		{`insert into items(id) values (1) /* insert into actors`, []string{"items"}}, // a comment that is never closed runs to the end, as in SQLite
		// WITH in every shape
		{`with recursive c(x) as (select 1 union all select x+1 from c where x<3) insert into items(id) select x from c`, []string{"items"}},
		{`with a as (select 1), b(y) as not materialized (select 2 from (select 3)) replace into items(id) select * from a`, []string{"items"}},
		{`with "a b" as materialized (select ';' ) insert or replace into items(id) select 1`, []string{"items"}},
		// several statements: every one is read, once each table
		{`select 1; insert into items(id) values (1); insert into actors(id) values (2);insert into ITEMS(id) values (3)`, []string{"items", "actors"}},
		{`insert into items(id) values (';'); insert into actors(id) values (1)`, []string{"items", "actors"}},
		{`insert into items(id) values ('; insert into actors'); update items set id=2`, []string{"items"}},
		{`explain insert into items(id) values (1)`, []string{"items"}},
		{`explain query plan insert into items(id) values (1)`, []string{"items"}},
		// not row-creating, or not into the save
		{`update items set stack_size=1 where id=2`, nil},
		{`delete from items where id=2`, nil},
		{`select 1`, nil},
		{`select 'insert into items' as x, "insert" from actors`, nil},
		{`select replace(a, 'b', 'c') from items`, nil},
		{`update or replace items set id=3`, nil},
		{`with a as (select 1) update items set id=1 where id in a`, nil},
		{`with a as (select 1) delete from items where id in (select * from a)`, nil},
		{`insert into temp.scratch values (1)`, nil},
		{`create table t(a integer on conflict replace)`, nil},
		// a trigger is created, not run: the text is split at every semicolon, and a statement of its body is read as the statement it is
		{`create trigger boom before insert on items begin select raise(abort, 'no'); end;`, nil},
		{`create temp trigger tr after update on actors begin insert into items(id) values (1); end`, nil}, // it creates no rows when it is made; rows a trigger makes later are what the schema fingerprint is for
		{``, nil},
		{`  -- nothing but a comment`, nil},
		{`;;`, nil},
	} {
		got, err := insertedTables(c.q)
		if err != nil {
			t.Errorf("%q: %v", c.q, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: the tables are %v, want %v", c.q, got, c.want)
		}
	}
}

func TestTheGuardRefusesWhatItCannotRead(t *testing.T) {
	for _, q := range []string{
		`insert into`,
		`insert items(id) values (1)`,
		`insert or bogus into items(id) values (1)`,
		`insert into (select 1)`,
		`insert into main.`,
		`insert into other.items(id) values (1)`, // a schema other than main and temp
		`replace items(id) values (1)`,
		`with insert into items(id) values (1)`,
		`with a as (select 1 insert into items(id) values (1)`, // the parenthesis is never closed
		`with a (select 1) insert into items(id) values (1)`,   // no AS
		`with a as select 1 insert into items(id) values (1)`,
		`with a as (select 1)`,
		`with a as (select 1) create table t(x)`,
		`with a as (select 1) pragma user_version`,
		`attach database 'x' as y`,
		`detach y`,
		`frobnicate items`,
		`"insert" into items(id) values (1)`,
		`(insert into items(id) values (1))`,
		`explain`,
		`explain query insert into items(id) values (1)`,
		`insert into items(id) values ('x`, // an unfinished quote
		`insert into "items(id) values (1)`,
		`insert into [items(id) values (1)`,
		"select 1\x00; insert into items(id) values (1)", // a NUL ends the text for SQLite's C interface
		`select 1 where exists (insert into items(id) values (1))`,
	} {
		if got, err := insertedTables(q); !errors.Is(err, errUnclassified) {
			t.Errorf("%q should not be classified, got %v, %v", q, got, err)
		}
	}
}

// exec runs q in an edit on the save at p and returns the error of the statement.
func execOn(t *testing.T, s *Save, q string) error {
	t.Helper()
	_, err := s.Mutate("give", func(m *Mut) error { _, err := m.Exec(q); return err })
	return err
}

// The probe of 2026-12-04: statements of these forms were applied onto a table whose layout the editor does not know. Each is refused now, and nothing is written.
func TestEveryFormOfInsertIsRefusedOnALayoutTheEditorDoesNotKnow(t *testing.T) {
	s, err := Open(makeSave(t, migrateSequencer))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, q := range []string{
		`with v(n) as (select 5) insert into items_id_sequencer(next_id) select n from v`,
		`/* c */ insert into items_id_sequencer(next_id) values (5)`,
		"-- c\ninsert into items_id_sequencer(next_id) values (5)",
		`insert into"items_id_sequencer"(next_id) values (5)`,
		`WITH RECURSIVE v(n) AS (SELECT 5) INSERT OR REPLACE INTO "Items_Id_Sequencer"(next_id) SELECT n FROM v`,
		`insert /* c */ into /* d */ [items_id_sequencer](next_id) values (5)`,
		`insert into 'items_id_sequencer'(next_id) values (5)`,
		"insert into `items_id_sequencer`(next_id) values (5)",
		`insert into main . items_id_sequencer(next_id) values (5)`,
		`select 1; /* x */ -- y` + "\n" + `with a as (select 5) insert into items_id_sequencer(next_id) select * from a`,
		`insert into items_id_sequencer(next_id) values (5); select 1`,
	} {
		err := execOn(t, s, q)
		if err == nil || !strings.Contains(err.Error(), "does not know") || !strings.Contains(err.Error(), "items_id_sequencer") {
			t.Errorf("%q should be refused by the guard: %v", q, err)
		}
	}
	if sequencerRows(t, s) != 0 || s.Dirty() {
		t.Fatal("nothing may be written")
	}
}

// A statement of an unreadable form is refused with its own words and writes nothing, and a statement the guard reads and finds fine still runs.
func TestAnUnreadableStatementIsRefusedAndAReadableOneRuns(t *testing.T) {
	s, err := Open(makeSave(t, ``))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, q := range []string{`insert into items_id_sequencer(next_id) values ('x`, `frobnicate`, `with a as (select 1) pragma user_version`} {
		err := execOn(t, s, q)
		if err == nil || !strings.Contains(err.Error(), "could not tell which tables") || !strings.Contains(err.Error(), "Nothing was changed") {
			t.Errorf("%q: %v", q, err)
		}
	}
	// the allowed writes, in the forms the editor and the console use, pass the guard and are applied
	for _, q := range []string{
		`insert into items_id_sequencer(next_id) values (1)`,
		`with v(n) as (select 2) insert into items_id_sequencer(next_id) select n from v`,
		`/* c */ insert into items_id_sequencer(next_id) values (3)`,
		"-- c\ninsert into \"items_id_sequencer\"(next_id) values (4)",
		`insert into"items_id_sequencer"(next_id) values (5)`,
	} {
		if err := execOn(t, s, q); err != nil {
			t.Errorf("%q is a write onto a layout the editor knows: %v", q, err)
		}
	}
	if sequencerRows(t, s) != 5 {
		t.Fatalf("the five rows should be there, got %d", sequencerRows(t, s))
	}
	if _, err := s.Mutate("update", func(m *Mut) error {
		_, err := m.Exec(`update items_id_sequencer set next_id=next_id; delete from items_id_sequencer where next_id=1`)
		return err
	}); err != nil {
		t.Fatalf("UPDATE and DELETE are not row-creating: %v", err)
	}
}

// A statement run as a query is read too: INSERT ... RETURNING writes rows and returns them.
func TestAnInsertRunAsAQueryIsGuardedToo(t *testing.T) {
	const q = `with v(n) as (select 5) insert into items_id_sequencer(next_id) select n from v returning next_id`
	bad, err := Open(makeSave(t, migrateSequencer))
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Close()
	for name, run := range map[string]func(m *Mut) error{
		"Query":         func(m *Mut) error { _, err := m.Query(q); return err },
		"One":           func(m *Mut) error { _, err := m.One(q); return err },
		"QueryVolatile": func(m *Mut) error { _, err := m.QueryVolatile(q); return err },
	} {
		_, err := bad.Mutate("give", run)
		if err == nil || !strings.Contains(err.Error(), "does not know") {
			t.Errorf("%s: refused: %v", name, err)
		}
	}
	if sequencerRows(t, bad) != 0 {
		t.Fatal("nothing may be written")
	}
	good, err := Open(makeSave(t, ``))
	if err != nil {
		t.Fatal(err)
	}
	defer good.Close()
	if _, err := good.Mutate("give", func(m *Mut) error {
		r, err := m.One(q)
		if err != nil || r == nil || r["next_id"].(int64) != 5 {
			t.Fatalf("the statement is run as it was: %v %v", r, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if sequencerRows(t, good) != 1 {
		t.Fatal("the row should be there")
	}
}

// A statement of several, where a later one writes a table whose layout is unknown, is refused as a whole.
func TestASecondStatementOfAScriptIsGuardedToo(t *testing.T) {
	s, err := Open(makeSave(t, migrateSequencer))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	err = execOn(t, s, `update items_id_sequencer set next_id=1; -- nothing here
		with a as (select 9) insert into items_id_sequencer(next_id) select * from a`)
	if err == nil || !strings.Contains(err.Error(), "does not know") {
		t.Fatalf("refused: %v", err)
	}
	if sequencerRows(t, s) != 0 {
		t.Fatal("nothing may be written")
	}
}

// A console statement led by a CTE is kept and put back through Mut.Exec: the put-back onto a migrated layout is refused.
func TestAQueuedConsoleCTEInsertIsNotPutBackOntoAMigratedLayout(t *testing.T) {
	p := makeSave(t, ``)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if _, err := s1.Mutate("console", func(m *Mut) error {
		_, err := m.ExecContext(t.Context(), `with v(n) as (select 5) insert into items_id_sequencer(next_id) select n from v`)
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
		t.Fatalf("a kept console statement led by a WITH clause must be refused on the migrated layout: %+v %v", r, err)
	}
	if sequencerRows(t, s2) != 0 {
		t.Fatal("nothing may be applied")
	}
}

// ---- companion tables (#615): the save must have the tables of one known layout

const companionTable = `create table items_companion(item_id integer primary key, note text);`

func TestASaveWithATableTheEditorHasNotSeenGetsNoNewRows(t *testing.T) {
	s, err := Open(makeSaveFromDDL(t, KnownSchema1600+companionTable))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, q := range []string{
		`insert into items_id_sequencer(next_id) values (5)`,
		`with v(n) as (select 5) insert into items_id_sequencer(next_id) select n from v`,
		`insert into items(id, inventory_id, stack_size, position_index, template_id, is_new, acquisition_time, stats, quality_level) values (1, 1, 1, 0, 'x', 0, 0, '{}', 0)`,
		`insert into vehicles(id) values (1)`,
		`insert into player_faction_reputation(actor_id, faction_id, reputation_amount) values (1, 1, 1)`,
	} {
		err := execOn(t, s, q)
		if err == nil || !strings.Contains(err.Error(), "does not know the tables of this save") || !strings.Contains(err.Error(), "items_companion") || !strings.Contains(err.Error(), "Nothing was changed") {
			t.Errorf("%q should be refused for the table the editor has not seen: %v", q, err)
		}
	}
	if sequencerRows(t, s) != 0 || s.Dirty() {
		t.Fatal("nothing may be written")
	}
	// the other writes are not what the check is for
	if _, err := s.Exec(`update items_id_sequencer set next_id=next_id`); err != nil {
		t.Fatalf("an UPDATE is not refused: %v", err)
	}
	if _, err := s.Exec(`delete from items_id_sequencer`); err != nil {
		t.Fatalf("a DELETE is not refused: %v", err)
	}
}

func TestASaveThatLacksATableOfTheLayoutGetsNoNewRows(t *testing.T) {
	s, err := Open(makeSaveFromDDL(t, KnownSchema1600+`drop table persistent_loot_lifetimes;`))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	err = execOn(t, s, `insert into items_id_sequencer(next_id) values (5)`)
	if err == nil || !strings.Contains(err.Error(), "does not know the tables of this save") {
		t.Fatalf("refused: %v", err)
	}
}

func TestEveryKnownLayoutAsItIsIsWritten(t *testing.T) {
	for name, ddl := range map[string]string{"KnownSchema": KnownSchema, "KnownSchemaMapNames": KnownSchemaMapNames, "KnownSchema1600": KnownSchema1600} {
		t.Run(name, func(t *testing.T) {
			s, err := Open(makeSaveFromDDL(t, ddl))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := insertSequencer(s); err != nil {
				t.Fatal(err)
			}
			if err := execOn(t, s, `with v(n) as (select 6) insert into items_id_sequencer(next_id) select n from v`); err != nil {
				t.Fatal(err)
			}
			if sequencerRows(t, s) != 2 {
				t.Fatal("the rows should be there")
			}
		})
	}
}

// The hashed read of the tables is made once for an edit however many tables it writes, and is kept with the edit.
func TestTheTablesOfTheSaveAreReadOncePerEdit(t *testing.T) {
	s := openJournaled(t, makeSave(t, ``), t.TempDir())
	_, err := s.Mutate("give", func(m *Mut) error {
		for _, q := range []string{`insert into items_id_sequencer(next_id) values (5)`, `insert into vehicles(id) values (1)`, `insert into items_id_sequencer(next_id) values (6)`} {
			if _, err := m.Exec(q); err != nil {
				return err
			}
		}
		sets, layouts := 0, 0
		for _, st := range m.stmts {
			if st.Rd && st.Q == tableSetQuery {
				sets++
			}
			if st.Rd && st.Q == layoutQuery {
				layouts++
			}
		}
		if sets != 1 || layouts != 2 {
			t.Fatalf("want 1 read of the tables and 2 layout reads, got %d and %d", sets, layouts)
		}
		return errors.New("rolled back: the rows would be dangling, and what is looked at is the reads")
	})
	if err == nil || !strings.Contains(err.Error(), "rolled back") {
		t.Fatal(err)
	}
}

// A queued edit is made on the layout the editor knows, the game adds a table and the editor is opened again: the put-back must not insert.
func TestAQueuedInsertIsNotPutBackOntoASaveWithANewTable(t *testing.T) {
	p := makeSaveFromDDL(t, KnownSchema1600)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if err := insertSequencer(s1); err != nil {
		t.Fatal(err)
	}
	s1.Close()
	b, _ := os.ReadFile(makeSaveFromDDL(t, KnownSchema1600+companionTable))
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := openJournaled(t, p, dir)
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 {
		t.Fatalf("the edit must be reported, not applied: %+v %v", r, err)
	}
	if !strings.Contains(r.Conflicts[0].Why, "tables") {
		t.Fatalf("the report should say the tables are not known: %q", r.Conflicts[0].Why)
	}
	if sequencerRows(t, s2) != 0 {
		t.Fatal("nothing may be applied")
	}
}

// The same put-back when the kept edit has no read of the tables (a journal written before this check): the read is made when its INSERT runs.
func TestAnOldJournalWithoutAReadOfTheTablesIsGuardedToo(t *testing.T) {
	p := makeSaveFromDDL(t, KnownSchema1600+companionTable)
	s := openJournaled(t, p, t.TempDir())
	rec := opRec{Desc: "give", Rows: 1, Stmts: []stmtRec{{Q: `insert into items_id_sequencer(next_id) values (?)`, A: []jarg{encodeOne(t, 5)}}}}
	if why := s.replayOp(rec); !strings.Contains(why, "tables") {
		t.Fatalf("should be refused for the tables: %q", why)
	}
	if sequencerRows(t, s) != 0 {
		t.Fatal("nothing may be applied")
	}
}

// What the kept read of the tables showed must be what the file shows now, even when both are known layouts.
func TestAQueuedInsertIsNotPutBackWhenTheTablesChangedUnderIt(t *testing.T) {
	p := makeSaveFromDDL(t, KnownSchema1600)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if err := insertSequencer(s1); err != nil {
		t.Fatal(err)
	}
	s1.Close()
	b, _ := os.ReadFile(makeSaveFromDDL(t, KnownSchemaMapNames))
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := openJournaled(t, p, dir)
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 {
		t.Fatalf("the layout changed under the edit: %+v %v", r, err)
	}
	if sequencerRows(t, s2) != 0 {
		t.Fatal("nothing may be applied")
	}
}

// A save with the columns of one layout in one table and of another layout in another is not one the editor knows, even when each table is known: the written tables must
// have the columns they have in the same layout as the save's set of tables.
func TestTablesFromTwoLayoutsAreNotOneKnownLayout(t *testing.T) {
	s, err := Open(makeSaveFromDDL(t, KnownSchema1600))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.Mutate("mixed", func(m *Mut) error {
		rows, err := m.Query(tableSetQuery)
		if err != nil {
			return err
		}
		key := tableSetKey(namesOf(rows))
		// two layouts with the tables of this save: a is as 1 has it in the first and as 2 has it in the second, b the other way round
		known := &knownSet{
			each:   []knownLayout{{set: key, cols: map[string]string{"a": "a1", "b": "b1"}}, {set: key, cols: map[string]string{"a": "a2", "b": "b2"}}},
			tables: map[string]bool{"a": true, "b": true},
		}
		if err := m.checkTableSet(known, "a", "a1"); err != nil {
			t.Fatalf("a as the first layout has it: %v", err)
		}
		if err := m.checkTableSet(known, "b", "b1"); err != nil {
			t.Fatalf("b as the same layout has it: %v", err)
		}
		m.setCands = []int{0, 1}
		if err := m.checkTableSet(known, "a", "a1"); err != nil {
			t.Fatal(err)
		}
		if err := m.checkTableSet(known, "b", "b2"); err == nil || !strings.Contains(err.Error(), "does not know") {
			t.Fatalf("b as the other layout has it must be refused: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// ---- the statements of the editor itself (ARC-07)

// Every statement in the editor's own code that creates rows is read by the guard and names a table the guard is tested on in every layout (productionInsertTargets). A new
// INSERT of the editor into a table that is not in that list fails here, so the list does not have to be kept by hand.
// startsLikeAnInsert says whether the Go string v is the text of a row-creating statement, read as tokens (so a comment or a line break in front does not hide it). The front of
// a statement that is built from a name (the importer's, which is checked through its tables) ends in INTO and is left out.
func startsLikeAnInsert(v string) bool {
	stmts, ok := scanSQL(v)
	if !ok || len(stmts) == 0 {
		return false
	}
	t := stmts[0]
	if len(t) == 0 || t[len(t)-1].isWord("into") {
		return false
	}
	switch {
	case t[0].isWord("insert") && len(t) > 1 && (t[1].isWord("into") || t[1].isWord("or")):
		return true
	case t[0].isWord("replace") && len(t) > 1 && t[1].isWord("into"):
		return true
	case t[0].isWord("with"):
		for i := 1; i+1 < len(t); i++ {
			if (t[i].isWord("insert") || t[i].isWord("replace")) && (t[i+1].isWord("into") || t[i+1].isWord("or")) {
				return true
			}
		}
	}
	return false
}

func TestEveryInsertInTheEditorsCodeIsReadAndItsTableIsInTheList(t *testing.T) {
	listed := map[string]bool{}
	for _, tb := range productionInsertTargets {
		listed[tb] = true
	}
	found := map[string][]string{}
	check := func(where, q string) {
		tables, err := insertedTables(q)
		if err != nil {
			t.Errorf("%s: the guard cannot read the statement %.60q: %v (a message that is not SQL must not start the way an INSERT does)", where, q, err)
			return
		}
		for _, tb := range tables {
			found[tb] = append(found[tb], where)
		}
	}
	root := filepath.Join("..", "..")
	files := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".claude", "node_modules", "web-tests", "testsave":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		files++
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			v, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if !startsLikeAnInsert(v) {
				return true
			}
			rel, _ := filepath.Rel(root, path)
			check(rel, v)
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files < 20 {
		t.Fatalf("only %d files were read: the walk does not see the tree", files)
	}
	for _, tb := range basefile.Tables {
		check("basefile "+tb.Name, tb.InsertSQL())
	}
	var tables []string
	for tb := range found {
		tables = append(tables, tb)
	}
	sort.Strings(tables)
	if len(tables) < 20 {
		t.Fatalf("only %d tables were found: %v", len(tables), tables)
	}
	for _, tb := range tables {
		if !listed[tb] {
			t.Errorf("the editor inserts into %s (%s) but it is not in productionInsertTargets, so the guard is not tested on it in every layout", tb, strings.Join(found[tb], ", "))
		}
	}
}
