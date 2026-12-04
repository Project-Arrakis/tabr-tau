package save

import (
	"database/sql"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The guard reads a statement as SQLite does. These tests pin the places where the two readings differed or could differ: an invisible character in front of a name, a variable
// token with a parenthesis, a name without columns, and a generated run against SQLite itself.

const bom = "\xEF\xBB\xBF" // a UTF-8 byte order mark: white space to SQLite when it starts a token, and part of a word when it is inside one

func TestAByteOrderMarkInFrontOfATokenIsWhiteSpaceAsInSQLite(t *testing.T) {
	for _, c := range []struct {
		q    string
		want []string
	}{
		{"insert into " + bom + "items(id) values (1)", []string{"items"}},
		{"insert into main." + bom + "items(id) values (1)", []string{"items"}},
		{"with a as (select 1) insert into " + bom + "items(id) select * from a", []string{"items"}},
		{"replace into " + bom + "items(id) values (1)", []string{"items"}},
		{"insert into main " + bom + ". " + bom + "items(id) values (1)", []string{"items"}},
		{bom + "insert into items(id) values (1)", []string{"items"}},
		{bom + bom + "insert " + bom + "into " + bom + bom + "items(id) values (1)", []string{"items"}},
		{"insert into " + bom + `"items"(id) values (1)`, []string{"items"}},
		// inside a word the mark stays part of it, as in SQLite: this is a table of another name
		{"insert into it" + bom + "ems(id) values (1)", []string{"it" + bom + "ems"}},
		{"insert into items" + bom + "(id) values (1)", []string{"items" + bom}},
		{"update " + bom + "items set id=1", nil},
		// variables that are not followed by a parenthesis are read as before
		{"select ?, :a, @b, $c, #d, ?5 from items", nil},
		{"update items set id=:a where id=@b", nil},
		{"insert into items(id) values (:a)", []string{"items"}},
		{"select a::b from items", nil},
	} {
		got, err := insertedTables(c.q)
		if err != nil {
			t.Errorf("%q: %v", c.q, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: the tables are %q, want %q", c.q, got, c.want)
		}
	}
}

func TestAVariableWithAParenthesisIsNotReadByTheGuard(t *testing.T) {
	// SQLite reads these as one token up to the closing parenthesis, quotes and semicolons included; the guard refuses them
	for _, q := range []string{
		`select :a('); insert into items(id) values (5) --'`,
		`select @a('); insert into items(id) values (5) --'`,
		`select #a('); insert into items(id) values (5) --'`,
		`select $a('); insert into items(id) values (5) --'`,
		`select :a::b('); insert into items(id) values (5) --'`,
		`with v as (select 1) select :a('); insert into items(id) values (5) --'`,
		`with v as (select :a('); insert into items(id) values (5) --') select 1`,
		`select 1 where x = :a(`,
	} {
		if got, err := insertedTables(q); err == nil {
			t.Errorf("%q should not be classified, got %v", q, got)
		}
	}
}

func TestAByteOrderMarkBeforeATableNameIsRefusedOnALayoutTheEditorDoesNotKnow(t *testing.T) {
	for name, ddl := range map[string]string{
		"a table that gained a column":    KnownSchema + migrateSequencer,
		"a table the editor has not seen": KnownSchema1600 + companionTable,
	} {
		t.Run(name, func(t *testing.T) {
			s, err := Open(makeSaveFromDDL(t, ddl))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			for _, q := range []string{
				"insert into " + bom + "items_id_sequencer(next_id) values (5)",
				"insert into main." + bom + "items_id_sequencer(next_id) values (5)",
				"with v(n) as (select 5) insert into " + bom + "items_id_sequencer(next_id) select n from v",
				"replace into " + bom + "items_id_sequencer(next_id) values (5)",
				"insert into main " + bom + ". " + bom + "items_id_sequencer(next_id) values (5)",
				bom + "insert into items_id_sequencer(next_id) values (5)",
			} {
				err := execOn(t, s, q)
				if err == nil || !strings.Contains(err.Error(), "does not know") {
					t.Errorf("%q should be refused by the guard: %v", q, err)
				}
			}
			if sequencerRows(t, s) != 0 || s.Dirty() {
				t.Fatal("nothing may be written")
			}
		})
	}
}

// A console statement is kept and put back through Mut.Exec: with a byte order mark in front of the table name it must be refused on a migrated layout too.
func TestAQueuedConsoleInsertWithAByteOrderMarkIsNotPutBackOntoAMigratedLayout(t *testing.T) {
	p := makeSave(t, ``)
	dir := t.TempDir()
	s1 := openJournaled(t, p, dir)
	if _, err := s1.Mutate("console", func(m *Mut) error {
		_, err := m.ExecContext(t.Context(), "insert into "+bom+"items_id_sequencer(next_id) values (5)")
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
		t.Fatalf("the kept console statement must be refused on the migrated layout: %+v %v", r, err)
	}
	if sequencerRows(t, s2) != 0 {
		t.Fatal("nothing may be applied")
	}
}

// A name that has no columns in the save is refused with its own words, and the edits that name a table the save has still pass.
func TestATableTheSaveDoesNotHaveIsRefusedWithAClearMessage(t *testing.T) {
	s, err := Open(makeSave(t, ``))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, q := range []string{
		`insert into no_such_table(a) values (1)`,
		`with v(n) as (select 1) insert into no_such_table(a) select n from v`,
		"insert into " + bom + "no_such_table(a) values (1)",
	} {
		err := execOn(t, s, q)
		if err == nil || !strings.Contains(err.Error(), "could not find the table") || !strings.Contains(err.Error(), "Nothing was changed") {
			t.Errorf("%q: %v", q, err)
		}
	}
	for _, q := range []string{
		`insert into items_id_sequencer(next_id) values (1)`,
		`insert into main.items_id_sequencer(next_id) values (2)`,
		`insert into temp.not_the_save(a) values (1)`, // the temp schema is not the save (this one fails by itself: there is no such table there)
	} {
		err := execOn(t, s, q)
		if strings.Contains(q, "temp.") {
			if err == nil || strings.Contains(err.Error(), "could not find") || strings.Contains(err.Error(), "does not know") {
				t.Errorf("%q should reach SQLite: %v", q, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", q, err)
		}
	}
	if sequencerRows(t, s) != 2 {
		t.Fatal("the two rows should be there")
	}
}

// Nothing in the editor's own code calls the unguarded ExecContext but the edit handle and the database console, which runs what a person typed (it is guarded when it is put back).
func TestExecContextIsCalledOnlyByTheReviewedFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	allowed := map[string]bool{
		filepath.Join("internal", "save", "mutate.go"): true, // defines it, and Exec calls it after the guard
		filepath.Join("internal", "ops", "db.go"):      true, // the console: the statement a person typed, guarded when it is put back
	}
	checked := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".claude", "node_modules", "web-tests":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		checked++
		rel, _ := filepath.Rel(root, path)
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), ".ExecContext(") && !allowed[rel] {
			t.Errorf("%s calls ExecContext, which does not read the statement for the layout guard: use Exec, or review it and add the file to this list", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 20 {
		t.Fatalf("only %d production files were checked: the walk is not seeing the tree", checked)
	}
}

// ---- a generated run against SQLite itself

// The guard must name the table SQLite writes. Statements are made from the pieces below (comments, white space, a byte order mark, quoting of every kind, a schema, WITH, upsert,
// several statements) with a fixed seed, run in a transaction on a database that has the table g, and rolled back. Every statement that put a row into g must have g among the
// tables the guard names, or be refused by the guard as unreadable; the guard refusing a statement SQLite would run is allowed (it fails closed), the other way round is not.
func TestTheGuardNamesTheTableSQLiteWrites(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`create table g(a integer); create table h(a integer);`); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewSource(20261204))
	pick := func(l []string) string { return l[r.Intn(len(l))] }
	spaces := []string{" ", " ", " ", "  ", "\n", "\t", "\r\n", "/**/", "/* x ; insert into h */", "--c\n", "-- d;\n", " " + bom, bom + " ", bom + bom + " ", "\f"}
	maybe := []string{"", "", "", " ", "/**/", "\n", bom, "--c\n", " " + bom}
	prefixes := []string{"", "", "", "select 1;", "update h set a=1;", "insert into h(a) values (1);", "/* c */", "-- c\n", bom, "with v(n) as (select 5) ", "with recursive v(n) as (select 5) ",
		"with v(n) as (select 5), w(m) as (select 6) ", "with v(n) as materialized (select 5) ", "with " + bom + "v(n) as (select 5) ", "select 1;/* ; */-- ;\n"}
	verbs := []string{"insert into", "INSERT INTO", "Insert Or Replace Into", "insert or ignore into", "insert or abort into", "replace into", "REPLACE INTO", "insert or rollback into", "insert or fail into"}
	schemas := []string{"", "", "", "main.", `"main".`, "[main].", "`main`.", "main .", "main" + bom + ".", bom + "main.", "MAIN.", "temp.", "'main'."}
	names := []string{"g", "g", "G", `"g"`, "[g]", "`g`", "'g'", bom + "g", bom + `"g"`, bom + "[g]", `"G"`, "g" + bom, "h", bom + "h", `"g""x"`, "gg"}
	tails := []string{"(a) values (1)", "(a)values(1)", " default values", "(a) select 1", "(a) values (1) on conflict do nothing", "(a) values (1);", "(a) values (1); select 1", "(a) values (1) -- x",
		"(a) values ('1;2')", "(a) values (1) returning a", "(a) select n from v", "(a) select 1 where 1", "(a) values (1),(2)", "(a) values (1) /* unfinished"}
	var wrote, missed, refused, total int
	for i := 0; i < 60000; i++ {
		q := pick(prefixes) + pick(maybe) + pick(verbs) + pick(spaces) + pick(schemas) + pick(maybe) + pick(names) + pick(maybe) + pick(tails)
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		_, execErr := tx.Exec(q)
		didWrite := false
		if execErr == nil {
			var n int
			if err := tx.QueryRow(`select count(*) from g`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			didWrite = n > 0
		}
		tx.Rollback()
		total++
		tables, gerr := insertedTables(q)
		if gerr != nil {
			refused++
			continue
		}
		if !didWrite {
			continue
		}
		wrote++
		found := false
		for _, tb := range tables {
			if tb == "g" {
				found = true
			}
		}
		if !found {
			missed++
			if missed <= 10 {
				t.Errorf("SQLite wrote the table g and the guard named %q for %q", tables, q)
			}
		}
	}
	if missed > 0 {
		t.Fatalf("%d of %d statements that wrote g were not named", missed, wrote)
	}
	// the run must be about something: many statements write g, and many are read by the guard
	if wrote < 2000 || refused > total*9/10 {
		t.Fatalf("the generated run is not testing much: %d of %d statements wrote g, the guard refused %d", wrote, total, refused)
	}
	t.Logf("%d statements, %d wrote g and were named, %d refused as unreadable", total, wrote, refused)
}
