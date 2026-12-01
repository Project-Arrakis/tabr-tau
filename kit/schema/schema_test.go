package schema

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// ddlHash is the SHA-256 of DDL() with line endings as LF. It changes when the schema file is refreshed from a newer game build, on
// purpose, in the same pull request as the table count below and the CHANGELOG entry.
const ddlHash = "e43bc6d49cd666c816c4c2d38845f54958a4812ffaf88ac6abf38978b71ee18b"

// ddlMapNamesHash is the same for DDLMapNames(), the layout the game wrote after its update of early November 2026.
const ddlMapNamesHash = "4668ba0f0e16bbd1b2f429b90b023216865ea42741efe33f4f817e92aeeb030e"

// ddl1600Hash is the same for DDL1600(), the layout of game 1.6.0.0 (2026-12-01).
const ddl1600Hash = "3a8f24332588a5353b2ead09460a2bbfbe6da7fbbc6fa5220f25f4542c135b22"

var (
	createTable = regexp.MustCompile(`(?m)^CREATE TABLE (\w+) ?\(\n((?:.*\n)*?)\s*\)`)
	columnLine  = regexp.MustCompile(`(?m)^\s*"(\w+)"\s`)
	oneLine     = regexp.MustCompile(`(?m)^CREATE TABLE (\w+)\((\w+) `)
)

// tables parses the DDL into table name -> column names. It reads the shape the game's DDL has: each column on its own line, quoted,
// before the constraints. The one table written on a single line (applied_patches) is listed with its first column only.
func tables(t *testing.T) map[string][]string { return tablesOf(t, DDL()) }

func tablesOf(t *testing.T, ddl string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, m := range oneLine.FindAllStringSubmatch(ddl, -1) {
		out[m[1]] = []string{m[2]}
	}
	for _, m := range createTable.FindAllStringSubmatch(ddl, -1) {
		var cols []string
		for _, c := range columnLine.FindAllStringSubmatch(m[2], -1) {
			cols = append(cols, c[1])
		}
		if len(cols) == 0 {
			t.Fatalf("table %s: no column found", m[1])
		}
		out[m[1]] = cols
	}
	return out
}

func TestTheDDLIsTheAuditedSchema(t *testing.T) {
	d := DDL()
	sum := sha256.Sum256([]byte(strings.ReplaceAll(d, "\r\n", "\n")))
	if got := hex.EncodeToString(sum[:]); got != ddlHash {
		t.Errorf("schema.sql hash %s, want %s (a refreshed schema changes the hash, the table count and the CHANGELOG together)", got, ddlHash)
	}
	if n := strings.Count(d, "CREATE TABLE "); n != 94 {
		t.Errorf("%d CREATE TABLE statements, want 94", n)
	}
	if n := len(tables(t)); n != 94 {
		t.Errorf("parsed %d tables, want 94", n)
	}
	if n := strings.Count(d, "CREATE TRIGGER "); n != 1 {
		t.Errorf("%d triggers, want the game's one", n)
	}
}

func TestTheMapNamesDDLIsTheAuditedSchema(t *testing.T) {
	d := DDLMapNames()
	sum := sha256.Sum256([]byte(strings.ReplaceAll(d, "\r\n", "\n")))
	if got := hex.EncodeToString(sum[:]); got != ddlMapNamesHash {
		t.Errorf("schema_map_names.sql hash %s, want %s (a refreshed schema changes the hash, the table count and the CHANGELOG together)", got, ddlMapNamesHash)
	}
	if n := strings.Count(d, "CREATE TABLE "); n != 97 {
		t.Errorf("%d CREATE TABLE statements, want 97", n)
	}
	if n := len(tablesOf(t, d)); n != 97 {
		t.Errorf("parsed %d tables, want 97", n)
	}
	if n := strings.Count(d, "CREATE TRIGGER "); n != 1 {
		t.Errorf("%d triggers, want the game's one", n)
	}
	if strings.Contains(d, "CREATE TABLE sqlite_") {
		t.Error("an sqlite_ internal table is in the schema: the engine makes those itself")
	}
}

var (
	stmtTable   = regexp.MustCompile(`^CREATE TABLE "?(\w+)"? ?\(`)
	stmtColumn  = regexp.MustCompile(`(?m)(?:^\s*|,\s*)"(\w+)"\s+(?:INTEGER|TEXT|REAL|BLOB)\b`)
	stmtOneLine = regexp.MustCompile(`^CREATE TABLE (\w+)\((\w+) `)
)

// tablesByStatement is tablesOf for the layout of 1.6.0.0: the game added columns with ALTER TABLE, which stores them after the closing line of the table's own
// columns (" , "quality_level" INTEGER ...) STRICT;"), so the tables are read statement by statement. The one table written on a single line (applied_patches) is listed
// with its first column only.
func tablesByStatement(t *testing.T, ddl string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, stmt := range strings.Split(strings.ReplaceAll(ddl, "\r\n", "\n"), ";\n") {
		stmt = strings.TrimSpace(stmt)
		for strings.HasPrefix(stmt, "--") { // the comment lines at the top
			if i := strings.Index(stmt, "\n"); i >= 0 {
				stmt = strings.TrimSpace(stmt[i+1:])
			} else {
				stmt = ""
			}
		}
		if m := stmtOneLine.FindStringSubmatch(stmt); m != nil {
			out[m[1]] = []string{m[2]}
			continue
		}
		m := stmtTable.FindStringSubmatch(stmt)
		if m == nil {
			continue
		}
		var cols []string
		for _, c := range stmtColumn.FindAllStringSubmatch(stmt, -1) {
			cols = append(cols, c[1])
		}
		if len(cols) == 0 {
			t.Fatalf("table %s: no column found", m[1])
		}
		out[m[1]] = cols
	}
	return out
}

func TestTheStatementReaderAgreesWithTheOtherOneOnTheEarlierLayouts(t *testing.T) {
	for name, d := range map[string]string{"schema.sql": DDL(), "schema_map_names.sql": DDLMapNames()} {
		a, b := tablesOf(t, d), tablesByStatement(t, d)
		if len(a) != len(b) {
			t.Errorf("%s: %d tables by the first reader, %d by the second", name, len(a), len(b))
		}
		for tab, cols := range a {
			if strings.Join(cols, ",") != strings.Join(b[tab], ",") {
				t.Errorf("%s: table %s: %v and %v", name, tab, cols, b[tab])
			}
		}
	}
}

func TestTheDDL1600IsTheAuditedSchema(t *testing.T) {
	d := DDL1600()
	sum := sha256.Sum256([]byte(strings.ReplaceAll(d, "\r\n", "\n")))
	if got := hex.EncodeToString(sum[:]); got != ddl1600Hash {
		t.Errorf("schema_1_6_0_0.sql hash %s, want %s (a refreshed schema changes the hash, the table count and the CHANGELOG together)", got, ddl1600Hash)
	}
	if n := strings.Count(d, "CREATE TABLE "); n != 100 {
		t.Errorf("%d CREATE TABLE statements, want 100", n)
	}
	if n := len(tablesByStatement(t, d)); n != 100 {
		t.Errorf("parsed %d tables, want 100", n)
	}
	if n := strings.Count(d, "CREATE TRIGGER "); n != 1 {
		t.Errorf("%d triggers, want the game's one", n)
	}
	if strings.Contains(d, "CREATE TABLE sqlite_") {
		t.Error("an sqlite_ internal table is in the schema: the engine makes those itself")
	}
}

// The layout of 1.6.0.0 differs from the one before it in exactly what the CHANGELOG says. Every other table has the same columns, so a program needs no second code path for it.
func TestTheLayoutOf1600DiffersOnlyInWhatTheChangelogSays(t *testing.T) {
	before, after := tablesByStatement(t, DDLMapNames()), tablesByStatement(t, DDL1600())
	changed := map[string]string{
		"vehicle_modules":    "id,vehicle_id,template_id,stats,quality_level",
		"vendor_stock_state": "vendor_id,player_id,template_id,quality_level,amount_bought",
	}
	// recovered_vehicles and travel_return_info gain a column at the end
	extra := map[string]string{"recovered_vehicles": "recovery_durability_cost", "travel_return_info": "dimension"}
	for name, cols := range before {
		got, ok := after[name]
		if !ok {
			t.Errorf("table %s is in the earlier layout and not in the 1.6.0.0 one", name)
			continue
		}
		want := strings.Join(cols, ",")
		if w, ok := changed[name]; ok {
			want = w
		}
		if e, ok := extra[name]; ok {
			want += "," + e
		}
		if strings.Join(got, ",") != want {
			t.Errorf("%s: columns %v, want %s", name, got, want)
		}
	}
	for _, added := range []string{"persistent_loot_lifetimes", "vendor_quality_roll_cycle", "vendor_quality_roll_state"} {
		if _, ok := after[added]; !ok {
			t.Errorf("table %s is not in the 1.6.0.0 layout", added)
		}
		if _, ok := before[added]; ok {
			t.Errorf("table %s is in the earlier layout", added)
		}
	}
	if len(after) != len(before)+3 {
		t.Errorf("%d tables against %d: want three more", len(after), len(before))
	}
	d := DDL1600()
	for _, want := range []string{
		`"quality_level" INTEGER NOT NULL DEFAULT 0) STRICT;`, // vehicle_modules
		`PRIMARY KEY ("vendor_id", "player_id", "template_id", "quality_level")`,
		`"recovery_durability_cost" REAL NOT NULL DEFAULT 0.15`,
		`CREATE INDEX inventory_vehicle_module_id_idx ON inventories ("vehicle_module_id");`,
		`"actor_id" INTEGER REFERENCES actors("id") ON DELETE CASCADE ,` + "\n" + `	"faction_id" INTEGER REFERENCES factions("id") ON DELETE CASCADE ,`,
	} {
		if !strings.Contains(d, want) {
			t.Errorf("the 1.6.0.0 DDL lacks %q", want)
		}
	}
	if strings.Contains(DDLMapNames(), "inventory_vehicle_module_id_idx") {
		t.Error("the index is in the earlier layout")
	}
}

// The ten patches of the layout of 1.6.0.0: ten different names in the game's own form, among them the ones that made the changes the DDL shows.
func TestThePatchesOf1600(t *testing.T) {
	if len(Patches1600) != 10 {
		t.Fatalf("%d patches, want 10", len(Patches1600))
	}
	seen := map[string]bool{}
	for _, p := range Patches1600 {
		if !regexp.MustCompile(`^DA_\d+_[A-Za-z0-9]+$`).MatchString(p) || seen[p] {
			t.Errorf("patch %q is malformed or twice in the list", p)
		}
		seen[p] = true
	}
	// The order: the game's order cannot be derived from the DDL (it holds no rows) or from the numbers in the names (they are not increasing), so the list is pinned as it was
	// read from the save's applied_patches. A change of the order has to be made on purpose, here too.
	wantOrder := []string{"DA_20679_UpdateVehicleModules", "DA_18658_SpawnerNullActorMarkerReapply", "DA_20682_AddRecoveryDurabilityCost", "DA_22560_AddVendorRolledQuality",
		"DA_26934_AddTravelReturnInfoDimension", "DA_23405_AddPersistentLootLifetimes", "DA_21693_EraseDeepDesertSurveys", "DA_27237_AddMissingMapNames",
		"DA_25868_AddInventoryVehicleModuleIdIndex", "DA_25996_AddPlayerFactionReputationForeignKeys"}
	for i, p := range wantOrder {
		if Patches1600[i] != p {
			t.Errorf("patch %d is %s, want %s", i, Patches1600[i], p)
		}
	}
	for _, p := range []string{"DA_22560_AddVendorRolledQuality", "DA_20682_AddRecoveryDurabilityCost", "DA_26934_AddTravelReturnInfoDimension", "DA_23405_AddPersistentLootLifetimes",
		"DA_25868_AddInventoryVehicleModuleIdIndex", "DA_25996_AddPlayerFactionReputationForeignKeys", "DA_20679_UpdateVehicleModules"} {
		if !seen[p] {
			t.Errorf("patch %s is not listed", p)
		}
	}
}

// The module holds the schema only: no statement that puts a row into a table.
func TestTheDDLHoldsNoRows(t *testing.T) {
	for name, d := range map[string]string{"schema.sql": DDL(), "schema_map_names.sql": DDLMapNames(), "schema_1_6_0_0.sql": DDL1600()} {
		for _, bad := range []string{"INSERT ", "insert ", "REPLACE INTO", "VALUES"} {
			if strings.Contains(d, bad) {
				t.Errorf("%s contains %q: the module carries the schema only, never a row", name, bad)
			}
		}
	}
}

// The two layouts differ in exactly what the CHANGELOG says: three new tables, and markers and player_markers with map_name_id in place of
// map_name. Every other table is defined the same way, so a program that reads a table other than those two needs no second code path.
func TestTheTwoLayoutsDifferOnlyInTheMapNames(t *testing.T) {
	oldT, newT := tables(t), tablesOf(t, DDLMapNames())
	for name, cols := range oldT {
		got, ok := newT[name]
		if !ok {
			t.Errorf("table %s is in the first layout and not in the second", name)
			continue
		}
		switch name {
		case "markers", "player_markers":
			want := strings.Join(cols, ",")
			want = strings.Replace(want, "map_name", "map_name_id", 1)
			if strings.Join(got, ",") != want {
				t.Errorf("%s: columns %v in the second layout, want %s", name, got, want)
			}
		default:
			if strings.Join(got, ",") != strings.Join(cols, ",") {
				t.Errorf("%s: columns %v in the second layout, %v in the first", name, got, cols)
			}
		}
	}
	for _, added := range []string{"map_names", "landsraad_one_time_house_rewards", "landsraad_player_one_time_house_rewards"} {
		if _, ok := newT[added]; !ok {
			t.Errorf("table %s is not in the second layout", added)
		}
		if _, ok := oldT[added]; ok {
			t.Errorf("table %s is in the first layout", added)
		}
	}
	if len(newT) != len(oldT)+3 {
		t.Errorf("%d tables against %d: want three more", len(newT), len(oldT))
	}
}

// Every name in the package is a table or a column of the DDL.
func TestEveryNameIsInTheSchema(t *testing.T) {
	have := tables(t)
	for _, v := range []any{Actors, ActorFglEntities, BackupVehicles, FglEntities, Inventories, Items, PermissionActor, PermissionActorRank,
		PlayerState, RecoveredVehicles, VehicleModules, Vehicles} {
		rv := reflect.ValueOf(v)
		table := rv.FieldByName("Table").String()
		cols, ok := have[table]
		if !ok {
			t.Errorf("%s: no such table in the schema", table)
			continue
		}
		for i := 0; i < rv.NumField(); i++ {
			name, col := rv.Type().Field(i).Name, rv.Field(i).String()
			if name == "Table" {
				continue
			}
			found := false
			for _, c := range cols {
				found = found || c == col
			}
			if !found {
				t.Errorf("%s.%s = %q: not a column of %s (columns: %v)", table, name, col, table, cols)
			}
		}
	}
}

// MapNames is a table and its columns of the second layout, and it is not in the first.
func TestMapNamesIsInTheSecondLayoutOnly(t *testing.T) {
	cols, ok := tablesOf(t, DDLMapNames())[MapNames.Table]
	if !ok {
		t.Fatalf("%s: no such table in DDLMapNames", MapNames.Table)
	}
	if strings.Join(cols, ",") != MapNames.MapNameID+","+MapNames.MapName {
		t.Errorf("%s columns %v", MapNames.Table, cols)
	}
	if _, ok := tables(t)[MapNames.Table]; ok {
		t.Errorf("%s is in DDL: the first layout has no such table", MapNames.Table)
	}
}

func TestTheJSONPathsAreTheOnesTheGameWrites(t *testing.T) {
	for got, want := range map[string]string{
		VehicleModuleDurabilityKey:        "$.FVehicleModuleDurabilityStats",
		VehicleModuleDurability:           "$.FVehicleModuleDurabilityStats[1].",
		VehicleModuleCurrentDurability:    "$.FVehicleModuleDurabilityStats[1].CurrentDurability",
		VehicleModuleDecayedMaxDurability: "$.FVehicleModuleDurabilityStats[1].DecayedMaxDurability",
		ItemDurabilityKey:                 "$.FItemStackAndDurabilityStats",
		ItemDurability:                    "$.FItemStackAndDurabilityStats[1].",
		ItemCurrentDurability:             "$.FItemStackAndDurabilityStats[1].CurrentDurability",
		ItemDecayedMaxDurability:          "$.FItemStackAndDurabilityStats[1].DecayedMaxDurability",
		FillableKey:                       "$.FFillableItemStats",
		Fillable:                          "$.FFillableItemStats[1].",
		FillableCurrentAmount:             "$.FFillableItemStats[1].CurrentAmount",
		FillableLiquid:                    "$.FFillableItemStats[1].FillableType",
	} {
		if got != want {
			t.Errorf("path %q, want %q", got, want)
		}
	}
}

func TestTheStoredStatesAreTwoAndFour(t *testing.T) {
	if StateVehicleBackup != 2 || StateVehicleRecovery != 4 {
		t.Errorf("states %d and %d, want 2 (backup) and 4 (recovery)", StateVehicleBackup, StateVehicleRecovery)
	}
	if StoredStates != "2, 4" || GearInventoryTypes != "0,1,15" {
		t.Errorf("lists %q and %q", StoredStates, GearInventoryTypes)
	}
}
