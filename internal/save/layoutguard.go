package save

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
)

// The layout guard (#615, TAU-D02-107, #1505). An edit that inserts rows names the columns of the table it writes. A game update that adds a column (it takes its default) or a
// companion table the game fills along with the row gives such an edit a row the game did not write in that shape, and the header note (schemaNote) is the only sign. So every
// statement that goes through Mut.Exec and creates rows is first read, inside the edit, for the tables it writes (sqlclassify.go reads the statement as tokens: comments, quotes,
// a WITH clause and several statements in one text are all seen through), and the edit is refused unless
//
//   - the columns of each table it writes are the columns of one of the layouts the editor knows (KnownSchema, KnownSchemaMapNames, KnownSchema1600), and
//   - the save has the tables of one known layout, no more and no fewer (a table the game adds beside the ones the editor knows is a companion the editor would not fill), and
//     the tables written have the columns they have in that same layout (a save with the 1.5 shape of one table and the 1.6 shape of another is not one the editor knows).
//
// Both are reads of the edit like any other: hashed and kept with the edit, so a put-back of the edit onto a file whose tables changed in between (a queued edit, the game
// updated and migrated the save, the editor reopened) finds the hash changed or the layout unknown and does not apply it. A flag set when the save was loaded would not protect
// that put-back.
//
// A statement the guard cannot read (a verb it does not know, an unfinished quote, a table name it cannot find) is refused, not passed: it might write a table that is guarded. So is
// a statement whose table the save has no columns for: SQLite would fail on a table that is not there, so a name without columns is either that or a name the guard read differently.
// What is not guarded, on purpose: the statement a person types in the database console is not read when it is typed (that person names the columns themselves), though a kept
// statement is run again through Mut.Exec when the edit is put back and is read then. UPDATE and DELETE are not read for tables (they name the columns they need and fail on a
// missing one). A table the save has that none of the known layouts has is not refused (the editor writes only tables of the game's schema; a hand-made table of a test is not one), and the
// save-wide check is made only for a table that has the columns of a known layout. Rows made by triggers are not seen here; a save with other triggers is read-only (fingerprint).

// layoutQuery reads the columns of one table, in order, with their type, whether they are NOT NULL, their default and their place in the key. The rows are what is hashed and
// compared.
const layoutQuery = `select cid, name, type, "notnull", dflt_value, pk from pragma_table_info(?) order by cid`

// tableSetQuery reads the names of the save's tables. It is the save-wide read of the guard: what is hashed and compared, and what must be the tables of a known layout.
const tableSetQuery = `select name from sqlite_master where type='table' and name not like 'sqlite\_%' escape '\' order by name`

// isGuardRead says whether a kept statement is one of the guard's own reads, which are not what the edit works on.
func isGuardRead(q string) bool { return q == layoutQuery || q == tableSetQuery }

// knownLayout is one layout the editor knows: the tables of the save (as a key) and the hash of the columns of each.
type knownLayout struct {
	set  string
	cols map[string]string
}

// knownSet is what the guard knows of the game's saves.
type knownSet struct {
	union  map[string]map[string]bool // for each table, the hashes of the column lists it has in any layout
	each   []knownLayout              // the layouts one by one
	tables map[string]bool            // every table of any layout
}

var knownLayouts = sync.OnceValues(func() (*knownSet, error) {
	ks := &knownSet{union: map[string]map[string]bool{}, tables: map[string]bool{}}
	for _, ddl := range []string{KnownSchema, KnownSchemaMapNames, KnownSchema1600} {
		l, err := layoutOf(ddl)
		if err != nil {
			return nil, err
		}
		ks.each = append(ks.each, l)
		for t, h := range l.cols {
			if ks.union[t] == nil {
				ks.union[t] = map[string]bool{}
			}
			ks.union[t][h] = true
			ks.tables[t] = true
		}
	}
	return ks, nil
})

// extraLayouts holds the layouts a test has declared known (KnownLayoutForTests); it is empty outside tests.
var extraLayouts = struct {
	sync.Mutex
	m map[string]map[string]bool
	t map[string]int // the tables those layouts define, which the save-wide check lets a save have besides the game's
}{}

func extraKnown(table, h string) bool {
	extraLayouts.Lock()
	defer extraLayouts.Unlock()
	return extraLayouts.m[table][h]
}

func extraTable(table string) bool {
	extraLayouts.Lock()
	defer extraLayouts.Unlock()
	return extraLayouts.t[table] > 0
}

// tableSetKey is the set of tables as one string: the names in lower case, sorted.
func tableSetKey(names []string) string {
	l := make([]string, len(names))
	for i, n := range names {
		l[i] = lowerASCII(n)
	}
	sort.Strings(l)
	return strings.Join(l, "\x00")
}

// layoutOf reads the tables of a DDL: the key of the set and the hash of each table's columns.
func layoutOf(ddl string) (knownLayout, error) {
	out := knownLayout{cols: map[string]string{}}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return out, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(ddl); err != nil {
		return out, err
	}
	tx, err := db.Begin()
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	names, _, err := txQueryDigest(tx, `select name from sqlite_master where type='table'`)
	if err != nil {
		return out, err
	}
	for _, r := range names {
		name, _ := r["name"].(string)
		rows, digs, err := txQueryDigest(tx, layoutQuery, name)
		if err != nil {
			return out, err
		}
		out.cols[lowerASCII(name)] = hashRowsDigest(rows, digs)
	}
	set, _, err := txQueryDigest(tx, tableSetQuery)
	if err != nil {
		return out, err
	}
	out.set = tableSetKey(namesOf(set))
	return out, nil
}

func namesOf(rows []Row) []string {
	var out []string
	for _, r := range rows {
		if n, ok := r["name"].(string); ok {
			out = append(out, n)
		}
	}
	return out
}

// refuseMissing is the refusal for a table the save has no columns for: an INSERT that SQLite goes on to run names a table that exists, so a name without columns is a table the
// save does not have (the statement would fail) or a name the guard read differently from SQLite, and either way the edit does not go on.
func refuseMissing(table string) error {
	return apierr.Newf(apierr.ErrReadOnly, "This editor could not find the table %s in this save, so it did not write to it. Nothing was changed. Reading the save still works.", table)
}

func refuseLayout(table string) error {
	return apierr.Newf(apierr.ErrReadOnly, "This editor does not know this save's layout of the table %s yet (the game may have been updated since), so it does not write to it. Nothing was changed. Reading the save still works.", table)
}

// checkLayout reads, inside the edit, the columns of table and refuses the edit unless they are columns the editor knows, and, for a table of the game's schema, unless the
// save as a whole is a layout the editor knows (checkTableSet). It returns the hash of the columns it read. The read is kept with the edit, once for each table.
func (m *Mut) checkLayout(table string) (string, error) {
	table = lowerASCII(table) // SQLite names are not case-sensitive; the known layouts are kept in lower case
	if h, ok := m.layoutOK[table]; ok {
		return h, nil
	}
	rows, h, err := m.queryHashed(layoutQuery, table)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", refuseMissing(table)
	}
	known, err := knownLayouts()
	if err != nil {
		return "", err
	}
	if len(known.union[table]) > 0 && !known.union[table][h] && !extraKnown(table, h) {
		return "", refuseLayout(table)
	}
	if known.union[table][h] {
		if err := m.checkTableSet(known, table, h); err != nil {
			return "", err
		}
	}
	if m.layoutOK == nil {
		m.layoutOK = map[string]string{}
	}
	m.layoutOK[table] = h
	return h, nil
}

// tableSet reads the names of the save's tables once for the edit (the read is kept with it) and works out which known layouts have exactly those tables.
func (m *Mut) tableSet(known *knownSet) (hash string, err error) {
	if m.setRead {
		return m.setHash, m.setErr
	}
	rows, h, err := m.queryHashed(tableSetQuery)
	if err != nil {
		return "", err // not cached: the read itself failed
	}
	m.setRead, m.setHash = true, h
	var names, unknown []string
	for _, n := range namesOf(rows) {
		if ln := lowerASCII(n); extraTable(ln) && !known.tables[ln] {
			continue // a table a test has declared (KnownLayoutForTests)
		}
		names = append(names, n)
		if !known.tables[lowerASCII(n)] {
			unknown = append(unknown, n)
		}
	}
	key := tableSetKey(names)
	for i, l := range known.each {
		if l.set == key {
			m.setCands = append(m.setCands, i)
		}
	}
	if len(m.setCands) == 0 {
		why := "its set of tables is not one the editor knows"
		if len(unknown) > 0 {
			sort.Strings(unknown)
			more := ""
			if len(unknown) > 6 {
				more, unknown = fmt.Sprintf(" and %d more", len(unknown)-6), unknown[:6]
			}
			why = "it has tables the editor has not seen (" + strings.Join(unknown, ", ") + more + ")"
		}
		m.setErr = apierr.Newf(apierr.ErrReadOnly, "This editor does not know the tables of this save yet (the game may have been updated since): %s. A new table may be one the game fills along with the rows this change adds, so the editor does not add rows to this save. Nothing was changed. Reading the save still works.", why)
	}
	return m.setHash, m.setErr
}

// checkTableSet is the save-wide part of the guard, for a table of the game's schema that has the columns hash h of a known layout: the save must have the tables of a known
// layout, and the tables this edit writes must all have the columns they have in the same one.
func (m *Mut) checkTableSet(known *knownSet, table, h string) error {
	if _, err := m.tableSet(known); err != nil {
		return err
	}
	var keep []int
	for _, c := range m.setCands {
		if known.each[c].cols[table] == h {
			keep = append(keep, c)
		}
	}
	if len(keep) == 0 {
		return refuseLayout(table)
	}
	m.setCands = keep
	return nil
}

// guardInsert runs checkLayout for every table an INSERT or REPLACE in q writes, and refuses a statement it cannot read.
func (m *Mut) guardInsert(q string) error {
	tables, err := insertedTables(q)
	if err != nil {
		return apierr.Newf(apierr.ErrReadOnly, "This editor could not tell which tables this change writes to, so it did not run it. Nothing was changed. Reading the save still works.")
	}
	for _, t := range tables {
		if _, err := m.checkLayout(t); err != nil {
			return err
		}
	}
	return nil
}

// guardQuery is guardInsert for a statement run as a query (Query, One, QueryVolatile): an INSERT ... RETURNING returns rows and writes them, and goes through the same layout
// check as one run with Exec. The guard's own two reads are not read again.
func (m *Mut) guardQuery(q string) error {
	if isGuardRead(q) {
		return nil
	}
	return m.guardInsert(q)
}

// replayLayout is the put-back of a kept layout read: the layout is checked again, as for a new edit, and what it shows must be what it showed when the edit was made.
func (m *Mut) replayLayout(table, want string) error {
	h, err := m.checkLayout(table)
	if err != nil {
		return err
	}
	if h != want {
		return fmt.Errorf("the game changed the layout of the table %s: %w", table, errConflict)
	}
	return nil
}

// replayTableSet is the put-back of a kept read of the save's tables: the tables must be what they were when the edit was made. (Whether they are a known layout is checked
// when the edit's INSERT is put back, as for a new edit: the read of the layout of the table comes first and makes it.)
func (m *Mut) replayTableSet(want string) error {
	known, err := knownLayouts()
	if err != nil {
		return err
	}
	if !m.setRead {
		// read it, without refusing here: an edit that has no layout read of a known table before this one is not asked to have the tables of a known layout
		if _, err := m.tableSet(known); err != nil && !m.setRead {
			return err
		}
	}
	if m.setHash != want {
		return fmt.Errorf("the game changed the tables of the save, which the edit was worked out from: %w", errConflict)
	}
	return nil
}
