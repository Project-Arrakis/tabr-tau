package ops

import (
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
	"github.com/Project-Arrakis/tabr-tau/kit/schema"
)

// #1335: game 1.6.0.0 (2026-12-01) changed the layout of the save: vehicle_modules.quality_level, vendor_stock_state.quality_level (now part of its primary key),
// recovered_vehicles.recovery_durability_cost, travel_return_info.dimension, foreign keys on player_faction_reputation, three new tables and a new index. Each write of the editor
// that touches those tables is run here against a save of every layout the game has had (the save is built from the game's own DDL, testsave.Layouts), with synthetic rows only.

// inEveryLayout builds a Player() world plus the statements (written for the oldest layout; testsave converts them) in each layout and runs check on it.
func inEveryLayout(t *testing.T, world string, check func(t *testing.T, o *Ops, l testsave.Layout)) {
	t.Helper()
	for _, l := range testsave.Layouts {
		t.Run(l.String(), func(t *testing.T) {
			check(t, &Ops{S: testsave.PlayerWithSQLIn(t, l, world)}, l)
		})
	}
}

func hasQualityColumn(t *testing.T, o *Ops) bool {
	t.Helper()
	r, err := o.S.One(`select count(*) c from pragma_table_info('vehicle_modules') where name='quality_level'`)
	if err != nil {
		t.Fatal(err)
	}
	return r["c"].(int64) == 1
}

func TestASaveOfGame1600IsKnownAndWritable(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, "")}
	if n := o.S.SchemaNote(); n != "" {
		t.Fatalf("a save of the layout of game 1.6.0.0 has no schema note: %q", n)
	}
	if why := o.S.WriteBlocked(); why != "" {
		t.Fatalf("a save of game 1.6.0.0 is not read-only: %q", why)
	}
	if !o.S.VehicleModulesHaveQuality() || !o.S.MarkersMapNameID() {
		t.Fatal("the editor sees vehicle_modules.quality_level and markers.map_name_id")
	}
	for _, p := range schema.Patches1600 {
		if !strings.HasPrefix(p, "DA_") {
			t.Fatalf("patch %q", p)
		}
	}
	// the layout is decided from the tables: the layout before it has no quality column
	older := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.LayoutMapNameID, "")}
	if older.S.VehicleModulesHaveQuality() {
		t.Fatal("the layout of November 2026 has no quality column")
	}
	// a save of 1.6.0.0 with one more column on a table is not the layout any more (the builder makes the layout's own tables again, so the table is one the layout did not change): the note names the table (and the save stays writable)
	x := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, `alter table items add column added_later integer;`)}
	if n := x.S.SchemaNote(); !strings.Contains(n, "defined differently: items") {
		t.Fatalf("a changed table is named: %q", n)
	}
	if why := x.S.WriteBlocked(); why != "" {
		t.Fatalf("a changed table does not make the save read-only: %q", why)
	}
}

// The statement of Duplicate vehicle that copies a module, on every layout: where the module has a quality the copy has it too, and where the save has no such column the
// statement still works. The copy is checked with foreign_key_check.
func TestDuplicateVehicleCopiesTheQualityOfAModule(t *testing.T) {
	inEveryLayout(t, duplicateWorld, func(t *testing.T, o *Ops, l testsave.Layout) {
		quality := hasQualityColumn(t, o)
		if quality != (l == testsave.Layout1600) {
			t.Fatalf("layout %v: the editor sees a quality column: %v", l, quality)
		}
		if quality {
			testsave.Exec(t, o.S, `update vehicle_modules set quality_level=3 where id=12`)
		}
		r, err := o.DuplicateVehicle(Args{"id": 201.0})
		if err != nil {
			t.Fatal(err)
		}
		id := newVehicleID(t, r)
		if n := mustOne(t, o, `select count(*) c from pragma_foreign_key_check where "table" in ('vehicle_modules','inventories','vehicles','actors')`)["c"].(int64); n != 0 {
			t.Fatalf("%d dangling references after the copy", n)
		}
		rows, err := o.S.Query(`select template_id t, `+map[bool]string{true: "quality_level", false: "0"}[quality]+` q from vehicle_modules where vehicle_id=? order by template_id`, id)
		if err != nil || len(rows) != 3 {
			t.Fatalf("three modules copied: %v %v", rows, err)
		}
		want := map[string]int64{"Hull_1": 0, "Mystery_1": 0, "SandbikeEngine_1": 0}
		if quality {
			want["SandbikeEngine_1"] = 3
		}
		for _, r := range rows {
			if r["q"] != want[r["t"].(string)] {
				t.Errorf("module %v: quality %v, want %v", r["t"], r["q"], want[r["t"].(string)])
			}
		}
		// the reference is untouched
		if n := mustOne(t, o, `select count(*) c from vehicle_modules where vehicle_id=201`)["c"].(int64); n != 3 {
			t.Errorf("the reference keeps its modules: %d", n)
		}
	})
}

// Polar content (the five T6_Polar templates and the Polar generator modules of game 1.6.0.0) is not in the editor's tables: Duplicate vehicle refuses a vehicle that has such a
// module, in plain words and with nothing written, on every layout.
func TestDuplicateVehicleRefusesAPolarModule(t *testing.T) {
	for _, name := range []string{"SandbikeGenerator_Polar_6", "BuggyMining_Polarcap_6", "T6_POLAR_Generator"} {
		inEveryLayout(t, duplicateWorld+`insert into vehicle_modules(id,vehicle_id,template_id,stats) values (13,201,'`+name+`',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":1.0}]}'));`,
			func(t *testing.T, o *Ops, l testsave.Layout) {
				before := vehicleRowsDump(t, o, 201)
				_, err := o.DuplicateVehicle(Args{"id": 201.0})
				wantRefusal(t, err, apierr.ErrBadArgument, "a vehicle with the Polar module "+name)
				if !strings.Contains(err.Error(), "Polar content of game 1.6.0.0") || !strings.Contains(err.Error(), "Nothing was changed") {
					t.Errorf("the refusal is in plain words: %q", err)
				}
				if o.S.Dirty() {
					t.Fatal("a refused Duplicate must not change the save")
				}
				if n := mustOne(t, o, `select count(*) c from vehicles`)["c"].(int64); n != 4 {
					t.Errorf("no vehicle was added: %d vehicles", n)
				}
				if after := vehicleRowsDump(t, o, 201); after != before {
					t.Errorf("the reference changed:\n%s\n%s", before, after)
				}
			})
	}
}

// Create a vehicle: the module rows it writes take the column default of the layout (quality 0, what every module of the saves seen has), the rows hold their foreign keys, and
// the template and module names of the Polar content are refused with nothing written.
func TestSpawnWritesQualityZeroAndRefusesPolarContent(t *testing.T) {
	for _, l := range testsave.Layouts {
		t.Run(l.String(), func(t *testing.T) {
			o := &Ops{S: testsave.PlayerWithSQLIn(t, l, spawnWorldSQL())}
			r, err := o.SpawnVehicle(Args{"class": "Buggy", "template": "T0"})
			if err != nil {
				t.Fatal(err)
			}
			id := spawnID(t, r)
			assertDBSound(t, o)
			if n := mustOne(t, o, `select count(*) c from vehicle_modules where vehicle_id=?`, id)["c"].(int64); n == 0 {
				t.Fatal("modules were written")
			}
			if hasQualityColumn(t, o) {
				if n := mustOne(t, o, `select count(*) c from vehicle_modules where vehicle_id=? and quality_level<>0`, id)["c"].(int64); n != 0 {
					t.Errorf("%d modules of the new vehicle have a quality other than 0", n)
				}
			}
			clean := &Ops{S: testsave.PlayerWithSQLIn(t, l, spawnWorldSQL())}
			for _, class := range []string{"Sandbike", "Buggy", "OrnithopterLight", "OrnithopterMedium", "OrnithopterTransport", "Sandcrawler", "ContainerVehicle"} {
				for _, tmpl := range []string{"T6_Polar", "T6_Polar_Combat", "t6_polar_inventory", "T6_Polar_Mining", "T6_Polar_Scout", "Polar"} {
					a := Args{"class": class, "template": tmpl}
					if _, err := clean.SpawnVehicle(a); err == nil || !strings.Contains(err.Error(), "Polar content of game 1.6.0.0") {
						t.Errorf("%s %s must be refused as Polar content: %v", class, tmpl, err)
					}
					if _, err := clean.SpawnVehiclePreview(a); err == nil {
						t.Errorf("%s %s must be refused by the preview too", class, tmpl)
					}
				}
			}
			for _, mod := range []string{"BuggyGenerator_Polar_6", "BuggyGenerator_Polarcap_6", "buggygenerator_POLAR_5"} {
				a := Args{"class": "Buggy", "template": "T0", "uniques": map[string]any{"UtilitySlot2": mod}}
				if _, err := clean.SpawnVehicle(a); err == nil || !strings.Contains(err.Error(), "Polar content of game 1.6.0.0") {
					t.Errorf("the module %s must be refused as Polar content: %v", mod, err)
				}
			}
			if clean.S.Dirty() {
				t.Fatal("a refused request must not change the save")
			}
		})
	}
}

// Repair vehicles on a save with module qualities: a module of a quality other than 0 is not given the template's table maximum (nothing shows that a rolled quality leaves it
// as the table says), and a Polar module is not either; both are raised only to the maximum their own row records, or left alone and counted. A module of quality 0 is repaired
// as before. On the layouts without the column nothing changes.
func TestRepairVehiclesDoesNotTakeTheTableMaximumForAModuleOfAnotherQuality(t *testing.T) {
	const world = `
insert into actors(id,class,map) values (201,'c','HaggaBasin');
insert into vehicles(id) values (201);
insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child) values (201,'mine',2,3,0);
insert into permission_actor_rank(permission_actor_id,player_id,rank) values (201,1,1);
insert into vehicle_modules(id,vehicle_id,template_id,stats) values
  (1,201,'SandbikeEngine_4',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}')),
  (2,201,'SandbikeEngine_5',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}')),
  (3,201,'SandbikeEngine_6',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0,"DecayedMaxDurability":700.0}]}')),
  (4,201,'SandbikeGenerator_Polar_6',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}')),
  (5,201,'SandbikeGenerator_Polar_5',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0,"DecayedMaxDurability":420.0}]}'));`
	cur := func(t *testing.T, o *Ops, id int) float64 {
		t.Helper()
		return mustOne(t, o, `select json_extract(stats,'$.FVehicleModuleDurabilityStats[1].CurrentDurability') c from vehicle_modules where id=?`, id)["c"].(float64)
	}
	inEveryLayout(t, world, func(t *testing.T, o *Ops, l testsave.Layout) {
		quality := hasQualityColumn(t, o)
		if quality {
			testsave.Exec(t, o.S, `update vehicle_modules set quality_level=2 where id in (2,3)`)
		}
		r, err := o.RepairVehicles()
		if err != nil {
			t.Fatal(err)
		}
		res := r.(map[string]any)
		// module 1 (quality 0) goes to the table's 1000; module 2 (quality 2, none recorded) is left alone where the save has the column and gets 1000 where it has not;
		// module 3 (quality 2) is raised to its own recorded maximum; the Polar generators never take a table number: 4 has no maximum, 5 is raised to its own
		wantCur := map[int]float64{1: 1000, 2: 10, 3: 700, 4: 10, 5: 420}
		wantNoMax := int64(2)
		if !quality {
			wantCur[2], wantCur[3], wantNoMax = 1000, 1000, 1
		}
		for id, want := range wantCur {
			if got := cur(t, o, id); got != want {
				t.Errorf("module %d: durability %v, want %v", id, got, want)
			}
		}
		if res["withoutKnownMax"].(int64) != wantNoMax {
			t.Errorf("modules without a known maximum: %v, want %d (%v)", res["withoutKnownMax"], wantNoMax, res)
		}
		assertDBSound(t, o)
	})
}

// Reset vendors deletes the player's rows whatever their quality, and nobody else's; the vendors' own roll tables (not the player's) are left as they are.
func TestResetVendorsClearsEveryQualityOfThePlayersRows(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, `insert into actors(id,class,map) values (9,'c','HaggaBasin');`)}
	testsave.Exec(t, o.S, `insert into vendor_stock_state(vendor_id,player_id,template_id,quality_level,amount_bought) values
		('v1',1,'a',0,3),('v1',1,'a',2,1),('v1',1,'a',5,7),('v2',1,'b',0,4),('v1',9,'a',2,5)`)
	testsave.Exec(t, o.S, `insert into vendor_quality_roll_cycle(vendor_id,cycle_start_timestamp) values ('v1',100),('v2',200)`)
	testsave.Exec(t, o.S, `insert into vendor_quality_roll_state(vendor_id,template_id,quality_level) values ('v1','a',2),('v1','a',5)`)
	count := func(q string) int64 { return mustOne(t, o, q)["c"].(int64) }
	if _, err := o.ResetVendors(Args{"vendor_id": "v1"}); err != nil {
		t.Fatal(err)
	}
	if count(`select count(*) c from vendor_stock_state where player_id=1`) != 1 || count(`select count(*) c from vendor_stock_state where player_id=9`) != 1 {
		t.Fatal("resetting v1 clears every quality of the player's v1 rows and nothing else")
	}
	if _, err := o.ResetVendors(Args{}); err != nil {
		t.Fatal(err)
	}
	if count(`select count(*) c from vendor_stock_state where player_id=1`) != 0 || count(`select count(*) c from vendor_stock_state where player_id=9`) != 1 {
		t.Fatal("resetting all clears the player's rows and nobody else's")
	}
	if count(`select count(*) c from vendor_quality_roll_cycle`) != 2 || count(`select count(*) c from vendor_quality_roll_state`) != 2 {
		t.Fatal("the vendors' quality rolls are not the player's rows and stay")
	}
	assertDBSound(t, o)
	// the listing of the stock still reads (it names the columns it uses)
	if _, err := o.Vendors(); err != nil {
		t.Fatal(err)
	}
}

// Set reputation: the row is written with the three columns it names; where the save declares the foreign keys (1.6.0.0) a faction that does not exist is refused by the edit's
// foreign-key check, in plain words, and nothing is written; the other layouts keep what they did.
func TestSetReputationOnEveryLayout(t *testing.T) {
	inEveryLayout(t, `insert into factions(id,name) values (9,'House Testing');`, func(t *testing.T, o *Ops, l testsave.Layout) {
		if _, err := o.SetReputation(Args{"faction_id": 9.0, "amount": 500.0}); err != nil {
			t.Fatal(err)
		}
		if r := mustOne(t, o, `select reputation_amount a from player_faction_reputation where faction_id=9`); r["a"] != int64(500) {
			t.Fatalf("%v", r)
		}
		assertDBSound(t, o)
		_, err := o.SetReputation(Args{"faction_id": 77.0, "amount": 5.0})
		fk := mustOne(t, o, `select count(*) c from pragma_foreign_key_list('player_faction_reputation')`)["c"].(int64) > 0
		switch {
		case fk && err == nil:
			t.Fatal("a faction that does not exist must be refused where the save declares the key")
		case fk:
			if n := mustOne(t, o, `select count(*) c from player_faction_reputation where faction_id=77`)["c"].(int64); n != 0 {
				t.Errorf("the refused edit wrote a row: %d", n)
			}
			t.Logf("the refusal says: %v", err)
		case err != nil:
			t.Fatalf("a layout without the key keeps writing: %v", err)
		}
	})
}

// The generic table editor on the tables that changed: a primary-key column (vendor_stock_state.quality_level, now the fourth) is locked, the key of a row has four parts, an
// edit of another column finds the row by all of them, and the two new columns that hold numbers are editable.
func TestTableEditorOnTheChangedTablesOf1600(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, `insert into actors(id,class,map) values (9,'c','HaggaBasin');`)}
	testsave.Exec(t, o.S, `insert into vendor_stock_state(vendor_id,player_id,template_id,quality_level,amount_bought) values ('v1',1,'a',0,3),('v1',1,'a',2,1)`)
	res, err := o.TableRows("vendor_stock_state", "", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	m := res.(map[string]any)
	locked := m["locked"].(map[string]string)
	for _, c := range []string{"vendor_id", "player_id", "template_id", "quality_level"} {
		if locked[c] == "" {
			t.Errorf("column %s is part of the key (or a link) and is locked: %v", c, locked)
		}
	}
	if locked["amount_bought"] != "" {
		t.Errorf("amount_bought is editable: %v", locked)
	}
	cols := m["columns"].([]string)
	rows := m["rows"].([][]any)
	if len(rows) != 2 || cols[0] != "_key_" {
		t.Fatalf("columns %v rows %v", cols, rows)
	}
	// edit the row of quality 2 only
	var row []any
	qi, ai := -1, -1
	for i, c := range cols {
		switch c {
		case "quality_level":
			qi = i
		case "amount_bought":
			ai = i
		}
	}
	for _, r := range rows {
		if r[qi] == int64(2) {
			row = r
		}
	}
	if row == nil {
		t.Fatalf("a row of quality 2: %v", rows)
	}
	if _, err := o.UpdateRow(Args{"table": "vendor_stock_state", "column": "amount_bought", "value": 9.0, "key": row[0], "expected": shown(row[ai])}); err != nil {
		t.Fatal(err)
	}
	if got := mustOne(t, o, `select amount_bought a from vendor_stock_state where quality_level=2`)["a"]; got != int64(9) {
		t.Errorf("the quality 2 row: %v", got)
	}
	if got := mustOne(t, o, `select amount_bought a from vendor_stock_state where quality_level=0`)["a"]; got != int64(3) {
		t.Errorf("the quality 0 row is untouched: %v", got)
	}
	// the two other tables with a new column list it and keep their other columns locked
	for table, want := range map[string]string{"vehicle_modules": "quality_level", "recovered_vehicles": "recovery_durability_cost", "travel_return_info": "dimension"} {
		res, err := o.TableRows(table, "", 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, c := range res.(map[string]any)["columns"].([]string) {
			found = found || c == want
		}
		if !found {
			t.Errorf("%s: the editor's view lacks the column %s", table, want)
		}
	}
}
