package save

import "database/sql"

// Game 1.6.0.0 (2026-12-01) added vehicle_modules.quality_level (a module has a rolled quality; the column is NOT NULL with default 0, and every module of the real saves seen has 0).
// A write that copies a module row, or that decides what a module's numbers are, has to know whether the save has the column: the editor decides from the columns of the table
// when the save is loaded, never from a game version (as it does for the markers, markers.go).

// tableHasColumn reports whether table of db has a column of that name. A table that does not exist has none. A query that fails is an error, never "no": a caller that read a
// failure as "the column is not there" would take the rule of the older layout for a save that has graded modules (#1339).
func tableHasColumn(db interface {
	Query(q string, args ...any) (*sql.Rows, error)
}, table, column string) (bool, error) {
	rs, err := db.Query(`select 1 from pragma_table_info(?) where name=?`, table, column)
	if err != nil {
		return false, err
	}
	defer rs.Close()
	found := rs.Next()
	return found, rs.Err()
}

// tableHasColumnFor is tableHasColumn; it is a variable so a test can make the read at load fail and show that the save is then read-only (#1437).
var tableHasColumnFor = tableHasColumn

// VehicleModulesHaveQuality reports whether vehicle_modules of this save has the column quality_level (game 1.6.0.0 and later). It is the answer read when the save was loaded; a
// save whose columns could not be read at load is read-only (WriteBlocked), so no write runs on a guess.
func (s *Save) VehicleModulesHaveQuality() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.moduleQuality
}
