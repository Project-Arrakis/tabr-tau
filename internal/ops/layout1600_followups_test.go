package ops

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
	"github.com/Project-Arrakis/tabr-tau/kit/gamedata/vehicles"
)

// Follow-ups of the review of #1337 (#1339), the part that is not in layout1600_test.go.

// Item 1: Duplicate vehicle refuses a vehicle by its class as well as by its modules' names. The modules of this vehicle carry no "polar" in their names.
func TestDuplicateVehicleRefusesAPolarClassWhoseModulesAreNotNamedPolar(t *testing.T) {
	for _, class := range []string{"BP_Sandbike_T6_Polar_C", "BP_buggy_POLAR_C"} {
		inEveryLayout(t, duplicateWorld+`update actors set class='`+class+`' where id=201;`, func(t *testing.T, o *Ops, l testsave.Layout) {
			before := vehicleRowsDump(t, o, 201)
			_, err := o.DuplicateVehicle(Args{"id": 201.0})
			wantRefusal(t, err, apierr.ErrBadArgument, "a vehicle of the class "+class)
			if !strings.Contains(err.Error(), polarRefusal) || !strings.HasSuffix(err.Error(), "Nothing was changed.") || !strings.Contains(err.Error(), class) {
				t.Errorf("the refusal says what it cannot do and names the class: %q", err)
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
	// the same vehicle with a class that is not Polar content is copied: the refusal is the class, not the world
	inEveryLayout(t, duplicateWorld, func(t *testing.T, o *Ops, l testsave.Layout) {
		if _, err := o.DuplicateVehicle(Args{"id": 201.0}); err != nil {
			t.Fatal(err)
		}
	})
}

// Item 2: the refusal is one capitalised sentence that says what the editor cannot do, with no game version in it, whatever the save's layout.
func TestThePolarRefusalIsOnePlainSentenceOnEverySave(t *testing.T) {
	err := refusePolar(`the module "X_Polar_6"`)
	if err == nil || !strings.Contains(err.Error(), "This editor cannot copy or build Polar Cap vehicles yet") || !strings.HasSuffix(err.Error(), "Nothing was changed.") {
		t.Fatalf("%v", err)
	}
	if strings.Contains(err.Error(), "1.6") || !errors.Is(err, apierr.ErrBadArgument) {
		t.Fatalf("the refusal names no game version and is a bad argument: %v", err)
	}
	if r := []rune(err.Error()); r[0] < 'A' || r[0] > 'Z' {
		t.Fatalf("the refusal starts with a capital letter: %q", err)
	}
}

// Item 3: a catalog template that holds a Polar module among its default modules is refused, whatever the template is called (the catalog has no such entry today; the check is for
// the day it is made again from a newer build).
func TestASpawnTemplateWithAPolarDefaultModuleIsRefused(t *testing.T) {
	good := vehicles.Template{Name: "T6_Plain", Tier: 6, Modules: map[string]string{"Chassis": "BuggyChassis_6", "Engine": "BuggyEngine_6"}}
	if err := refusePolarTemplate(good); err != nil {
		t.Fatalf("a template with no Polar module is not refused: %v", err)
	}
	bad := vehicles.Template{Name: "T6_Plain", Tier: 6, Modules: map[string]string{"Chassis": "BuggyChassis_6", "UtilitySlot2": "BuggyGenerator_Polar_6", "Engine": "BuggyEngine_6"}}
	err := refusePolarTemplate(bad)
	wantRefusal(t, err, apierr.ErrBadArgument, "a template with a Polar default module")
	if !strings.Contains(err.Error(), polarRefusal) || !strings.Contains(err.Error(), "BuggyGenerator_Polar_6") || !strings.Contains(err.Error(), "T6_Plain") {
		t.Errorf("the refusal names the module and the template: %q", err)
	}
	// the catalog the editor ships has no such template yet: every default module of every class passes
	for _, key := range []string{"Sandbike", "Buggy", "OrnithopterLight", "OrnithopterMedium", "OrnithopterTransport", "Sandcrawler", "ContainerVehicle"} {
		cls, ok := vehicles.ClassFor(key)
		if !ok {
			t.Fatalf("class %s", key)
		}
		for _, tm := range cls.Templates {
			if err := refusePolarTemplate(tm); err != nil {
				t.Errorf("%s %s: %v", key, tm.Name, err)
			}
		}
	}
}

// Item 5: a NULL quality counts as quality 0 (the column is NOT NULL, so this only guards a layout nobody has seen): the template's table maximum applies, as it does to quality 0,
// and a quality other than 0 has no maximum even when the row records one.
// A characterization test (#1341): the NULL case passes without the coalesce of moduleMaxSQL as well (the case-when falls to its else branch for a NULL); it pins the behaviour, and
// fails only when a later change makes a NULL quality count as graded. The quality 3 case is the one the change of #1335 is needed for.
func TestAModuleWithNoQualityValueIsTreatedAsQualityZero(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, "")}
	const stats = `json('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0,"DecayedMaxDurability":700.0}]}')`
	for _, c := range []struct {
		quality string
		want    any
	}{{"NULL", 1000.0}, {"0", 1000.0}, {"3", nil}} {
		r := mustOne(t, o, `select `+moduleMaxSQL(true)+` m from (select 'SandbikeEngine_5' template_id, `+c.quality+` quality_level, `+stats+` stats)`)
		if r["m"] != c.want {
			t.Errorf("quality %s: maximum %v, want %v", c.quality, r["m"], c.want)
		}
	}
}

// Item 6: the counts of a repair and its write use one answer about the quality column. The edit asks again inside itself and stops, with nothing written, when the answer is not the
// one the counts used; with the same answer it writes.
func TestARepairWhoseCountsAndWriteDisagreeAboutTheLayoutWritesNothing(t *testing.T) {
	const world = `
insert into actors(id,class,map) values (201,'c','HaggaBasin');
insert into vehicles(id) values (201);
insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child) values (201,'mine',2,3,0);
insert into permission_actor_rank(permission_actor_id,player_id,rank) values (201,1,1);
insert into vehicle_modules(id,vehicle_id,template_id,stats) values
  (1,201,'SandbikeEngine_5',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}'));`
	inEveryLayout(t, world, func(t *testing.T, o *Ops, l testsave.Layout) {
		has := hasQualityColumn(t, o)
		p, err := o.player()
		if err != nil {
			t.Fatal(err)
		}
		wrong := !has
		if _, err := o.S.Mutate("repair on a wrong answer", func(m *save.Mut) error {
			_, err := repairVehiclesWith(m, p.Controller, 100, 0, &wrong)
			return err
		}); err == nil || !strings.Contains(err.Error(), "Nothing was changed") {
			t.Fatalf("a repair counted under the other layout's rule must stop: %v", err)
		}
		if o.S.Dirty() {
			t.Fatal("a stopped repair must not change the save")
		}
		if cur := mustOne(t, o, `select json_extract(stats,'$.FVehicleModuleDurabilityStats[1].CurrentDurability') c from vehicle_modules where id=1`)["c"].(float64); cur != 10 {
			t.Fatalf("nothing was written: %v", cur)
		}
		var n int64
		if _, err := o.S.Mutate("repair on the right answer", func(m *save.Mut) error {
			var err error
			n, err = repairVehiclesWith(m, p.Controller, 100, 0, &has)
			return err
		}); err != nil || n != 1 {
			t.Fatalf("the same answer writes: %d %v", n, err)
		}
		if cur := mustOne(t, o, `select json_extract(stats,'$.FVehicleModuleDurabilityStats[1].CurrentDurability') c from vehicle_modules where id=1`)["c"].(float64); cur != 1000 {
			t.Fatalf("repaired to the table's number: %v", cur)
		}
	})
}

// Item 8: the put-back claim. An edit that chose its statement by the layout (Duplicate vehicle's module copy, Repair vehicles' maximum) is queued on a file of one layout, and the
// game then writes a file of the other: the edit is held, not applied (it asked the file about its columns and the answer is not the same). The same edit put back onto a file of its
// own layout applies, so the hold is the layout and not something else.
// A characterization test (#1341): the hold comes from the pragma read that #1337 records in the edit (moduleQualityColumn), and the test passes with the counted check of
// repairVehiclesWith removed. It pins the hold on every pair of layouts; the counted check has its own test above.
func TestAnEditQueuedOnOneLayoutIsHeldWhenTheGameWritesTheOther(t *testing.T) {
	const repairWorld = `
insert into actors(id,class,map) values (201,'c','HaggaBasin');
insert into vehicles(id) values (201);
insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child) values (201,'mine',2,3,0);
insert into permission_actor_rank(permission_actor_id,player_id,rank) values (201,1,1);
insert into vehicle_modules(id,vehicle_id,template_id,stats) values
  (1,201,'SandbikeEngine_5',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}'));`
	edits := []struct {
		name  string
		world string
		run   func(o *Ops) error
		done  func(t *testing.T, o *Ops) bool // true when the edit's effect is in the save
	}{
		{"duplicate vehicle", duplicateWorld, func(o *Ops) error { _, err := o.DuplicateVehicle(Args{"id": 201.0}); return err },
			func(t *testing.T, o *Ops) bool {
				return mustOne(t, o, `select count(*) c from vehicles`)["c"].(int64) == 5
			}},
		{"repair vehicles", repairWorld, func(o *Ops) error { _, err := o.RepairVehicles(); return err },
			func(t *testing.T, o *Ops) bool {
				return mustOne(t, o, `select json_extract(stats,'$.FVehicleModuleDurabilityStats[1].CurrentDurability') c from vehicle_modules where id=1`)["c"].(float64) == 1000
			}},
	}
	pairs := [][2]testsave.Layout{{testsave.LayoutMapNameID, testsave.Layout1600}, {testsave.Layout1600, testsave.LayoutMapNameID}, {testsave.Layout1600, testsave.Layout1600}}
	for _, e := range edits {
		for _, pr := range pairs {
			from, to := pr[0], pr[1]
			t.Run(e.name+" "+from.String()+" to "+to.String(), func(t *testing.T) {
				o := &Ops{S: testsave.PlayerWithSQLIn(t, from, e.world)}
				o.S.EnableJournal(filepath.Join(t.TempDir(), "pending.json"))
				if err := e.run(o); err != nil {
					t.Fatal(err)
				}
				if !o.S.Dirty() || !e.done(t, o) {
					t.Fatal("the edit is queued and done in the editor")
				}
				// the game saves its file, in the other layout (the same rows apart from what the layout changed)
				other := testsave.PlayerWithSQLIn(t, to, e.world)
				data, err := os.ReadFile(other.Path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(o.S.Path, data, 0o600); err != nil {
					t.Fatal(err)
				}
				r, err := o.S.Rebase()
				if err != nil || r == nil {
					t.Fatalf("%v %v", r, err)
				}
				if from == to {
					if r.Applied != 1 || len(r.Conflicts) != 0 || !e.done(t, o) {
						t.Fatalf("on a file of its own layout the edit is put back: %+v", r)
					}
					return
				}
				if r.Applied != 0 || len(r.Conflicts) != 1 {
					t.Fatalf("the edit must be held on the other layout: %+v", r)
				}
				if !strings.Contains(r.Conflicts[0].Why, "worked out") {
					t.Errorf("the hold says the edit was worked out from what the file no longer shows: %q", r.Conflicts[0].Why)
				}
				if e.done(t, o) {
					t.Fatal("the held edit must not be in the save")
				}
				// and nothing is written over the game's file
				before := sha256.Sum256(data)
				o.S.Flush()
				after, err := os.ReadFile(o.S.Path)
				if err != nil {
					t.Fatal(err)
				}
				if sha256.Sum256(after) != before {
					t.Fatal("the game's file must be left as the game wrote it")
				}
			})
		}
	}
}
