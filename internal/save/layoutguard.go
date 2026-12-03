package save

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
)

// The layout guard (#615, TAU-D02-107). An edit that inserts rows names the columns of the table it writes. A game update that adds a column (it takes its default) or a companion
// table the game fills along with the row gives such an edit a row the game did not write in that shape, and the header note (schemaNote) is the only sign. So every INSERT that
// goes through Mut.Exec first reads the columns of the table it writes, inside the edit, and refuses the edit unless they are the columns of one of the layouts the editor knows
// (KnownSchema, KnownSchemaMapNames, KnownSchema1600). It is a read of the edit like any other: it is hashed and kept with the edit, so a put-back of the edit onto a file whose
// table changed in between (a queued edit, the game updated and migrated the save, the editor reopened) finds the hash changed or the layout unknown and does not apply it. A
// flag set when the save was loaded would not protect that put-back.
//
// The guard sits in Mut.Exec because every write of the editor goes through it. Mut.ExecContext, used for the statement a person types in the database console, is not guarded when it is typed: that person names the columns themselves. A kept statement is
// run again through Mut.Exec when the edit is put back, so a console INSERT that is put back is guarded. A table the save does not have is not refused here (the INSERT fails by itself and the edit is rolled back), and neither is a table that none of the known layouts has (the editor writes only tables of the game's schema; a hand-made table of a test is not one). Only INSERT and REPLACE
// are guarded (they create rows); an UPDATE or DELETE names the columns it needs and fails on a missing one.

// layoutQuery reads the columns of one table, in order, with their type, whether they are NOT NULL, their default and their place in the key. The rows are what is hashed and
// compared.
const layoutQuery = `select cid, name, type, "notnull", dflt_value, pk from pragma_table_info(?) order by cid`

// insertTables finds the table of an INSERT, INSERT OR ..., or REPLACE statement, at the start of the text or after a semicolon (a script of several statements).
var insertTables = regexp.MustCompile(`(?is)(?:^|;)\s*(?:insert(?:\s+or\s+\w+)?|replace)\s+into\s+(?:(?:"main"|\x60main\x60|\[main\]|main)\s*\.\s*)?(?:"([^"]+)"|\x60([^\x60]+)\x60|\[([^\]]+)\]|(\w+))`)

// knownLayouts holds, for every table of the layouts the editor knows, the hashes of the column lists it has in them (a table has more than one when the layouts differ in it).
var knownLayouts = sync.OnceValues(func() (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	for _, ddl := range []string{KnownSchema, KnownSchemaMapNames, KnownSchema1600} {
		if err := addKnownLayout(out, ddl); err != nil {
			return nil, err
		}
	}
	return out, nil
})

// extraLayouts holds the layouts a test has declared known (KnownLayoutForTests); it is empty outside tests.
var extraLayouts = struct {
	sync.Mutex
	m map[string]map[string]bool
}{}

func extraKnown(table, h string) bool {
	extraLayouts.Lock()
	defer extraLayouts.Unlock()
	return extraLayouts.m[table][h]
}

func addKnownLayout(out map[string]map[string]bool, ddl string) error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(ddl); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	names, _, err := txQueryDigest(tx, `select name from sqlite_master where type='table'`)
	if err != nil {
		return err
	}
	for _, r := range names {
		name, _ := r["name"].(string)
		rows, digs, err := txQueryDigest(tx, layoutQuery, name)
		if err != nil {
			return err
		}
		name = strings.ToLower(name)
		if out[name] == nil {
			out[name] = map[string]bool{}
		}
		out[name][hashRowsDigest(rows, digs)] = true
	}
	return nil
}

// checkLayout reads, inside the edit, the columns of table and refuses the edit unless they are columns the editor knows. It returns the hash of what it read. The read is kept
// with the edit, once for each table.
func (m *Mut) checkLayout(table string) (string, error) {
	table = strings.ToLower(table) // SQLite names are not case-sensitive; the known layouts are kept in lower case
	if h, ok := m.layoutOK[table]; ok {
		return h, nil
	}
	rows, h, err := m.queryHashed(layoutQuery, table)
	if err != nil {
		return "", err
	}
	if len(rows) > 0 {
		known, err := knownLayouts()
		if err != nil {
			return "", err
		}
		if len(known[table]) > 0 && !known[table][h] && !extraKnown(table, h) {
			return "", apierr.Newf(apierr.ErrReadOnly, "This editor does not know this save's layout of the table %s yet (the game may have been updated since), so it does not write to it. Nothing was changed. Reading the save still works.", table)
		}
	}
	if m.layoutOK == nil {
		m.layoutOK = map[string]string{}
	}
	m.layoutOK[table] = h
	return h, nil
}

// guardInsert runs checkLayout for every table an INSERT or REPLACE in q writes.
func (m *Mut) guardInsert(q string) error {
	for _, g := range insertTables.FindAllStringSubmatch(q, -1) {
		for _, t := range g[1:] {
			if t == "" {
				continue
			}
			if _, err := m.checkLayout(t); err != nil {
				return err
			}
			break
		}
	}
	return nil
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
