package ops

import (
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

// Review nits of #1340 (#1341). Each test says which item it proves and whether it fails without the change.

// realClassFolder is the folder the game's vehicle blueprints are in; it is 54 bytes long (the issue said 55), which is why clip (60 bytes) cut the blueprint name off a message made from the whole path.
const realClassFolder = "/Game/Dune/Systems/Vehicles/Blueprints/GroundVehicles/"

// Item 3: the refusal of a Polar vehicle by its class names the blueprint, whole, for a class path of the real length. It fails without the change (the message was made from the
// whole path, clip cut it after 60 bytes, and the name was cut off).
func TestDuplicateVehicleRefusalNamesTheBlueprintOfARealLengthClassPath(t *testing.T) {
	const bp = "BP_Sandbike_T6_Polar_C"
	class := realClassFolder + "BP_Sandbike_T6_Polar." + bp
	if strings.Contains(clip(class), bp) {
		t.Fatalf("the premise: clip cuts the blueprint name off the whole path: %q", clip(class))
	}
	inEveryLayout(t, duplicateWorld+`update actors set class='`+class+`' where id=201;`, func(t *testing.T, o *Ops, l testsave.Layout) {
		before := vehicleRowsDump(t, o, 201)
		_, err := o.DuplicateVehicle(Args{"id": 201.0})
		wantRefusal(t, err, apierr.ErrBadArgument, "a vehicle with a real class path")
		if !strings.Contains(err.Error(), polarRefusal) || !strings.HasSuffix(err.Error(), "Nothing was changed.") {
			t.Errorf("the refusal says what it cannot do: %q", err)
		}
		if !strings.Contains(err.Error(), "("+"the vehicle's class "+bp+")") {
			t.Errorf("the refusal names the blueprint, whole: %q", err)
		}
		if strings.Contains(err.Error(), "/Game/") {
			t.Errorf("the refusal names the blueprint, not the folder: %q", err)
		}
		if o.S.Dirty() || vehicleRowsDump(t, o, 201) != before {
			t.Fatal("a refused Duplicate must not change the save")
		}
	})
}

// Item 4: the match is on the blueprint name, not on the folder. A vehicle of an ordinary blueprint that sits in a folder with "polar" in its name is copied; a blueprint with "polar" in
// its name is refused whatever the case and whatever the folder. It fails without the change (the whole path was matched, so the first vehicle was refused).
func TestDuplicateVehicleMatchesThePolarNameOfTheBlueprintNotTheFolder(t *testing.T) {
	skin := "/Game/Dune/Systems/Vehicles/Blueprints/PolarSkins/BP_Sandbike_CHOAM.BP_Sandbike_CHOAM_C"
	inEveryLayout(t, duplicateWorld+`update actors set class='`+skin+`' where id=201;`, func(t *testing.T, o *Ops, l testsave.Layout) {
		if _, err := o.DuplicateVehicle(Args{"id": 201.0}); err != nil {
			t.Fatalf("a blueprint that is not Polar content, in a folder named polar, is copied: %v", err)
		}
	})
	for _, name := range []string{"BP_Sandbike_T6_Polar_C", "BP_Sandbike_T6_POLAR_C", "BP_polar_Sandbike_C"} {
		class := "/Game/Dune/Systems/Vehicles/Blueprints/GroundVehicles/" + name[:len(name)-2] + "." + name
		inEveryLayout(t, duplicateWorld+`update actors set class='`+class+`' where id=201;`, func(t *testing.T, o *Ops, l testsave.Layout) {
			_, err := o.DuplicateVehicle(Args{"id": 201.0})
			wantRefusal(t, err, apierr.ErrBadArgument, "a blueprint named "+name)
		})
	}
}

// Item 5: Create refuses a catalog class whose own blueprint is Polar content, whatever its template and module names are called. The catalog the editor ships has none, so the test
// puts the name in the class for the length of the test (the tests of this package that share the catalog do not run at the same time). It fails without the change (nothing looked at
// the class, and the request was built).
func TestCreateRefusesACatalogClassThatIsPolarContent(t *testing.T) {
	cls, ok := vehicles.ClassFor("Buggy")
	if !ok {
		t.Fatal("class Buggy")
	}
	actor, props := cls.ActorClass, cls.PropsKey
	defer func() { cls.ActorClass, cls.PropsKey = actor, props }()

	good := Args{"class": "Buggy", "template": cls.Templates[0].Name}
	for _, c := range []struct {
		name, actor, props string
		refused            bool
	}{
		{"as shipped", actor, props, false},
		{"a Polar actor class", realClassFolder + "BP_Buggy_T6_Polar.BP_Buggy_T6_Polar_C", props, true},
		{"a Polar properties key", actor, "BP_Buggy_Polar_C", true},
		{"a folder named polar only", "/Game/Polar/" + "BP_Buggy_CHOAM.BP_Buggy_CHOAM_C", props, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			cls.ActorClass, cls.PropsKey = c.actor, c.props
			o := spawnOps(t)
			before := mustOne(t, o, `select count(*) c from actors`)["c"].(int64)
			_, err := o.SpawnVehicle(good)
			if c.refused {
				wantRefusal(t, err, apierr.ErrBadArgument, c.name)
				if !strings.Contains(err.Error(), polarRefusal) || !strings.HasSuffix(err.Error(), "Nothing was changed.") || !strings.Contains(err.Error(), "the vehicle class BP_Buggy_") {
					t.Errorf("the refusal says what it cannot do and names the class: %q", err)
				}
				if o.S.Dirty() || mustOne(t, o, `select count(*) c from actors`)["c"].(int64) != before {
					t.Fatal("a refused Create must not change the save")
				}
				return
			}
			if err != nil {
				t.Fatalf("a class that is not Polar content is built: %v", err)
			}
		})
	}
	// every class of the shipped catalog passes the check
	cls.ActorClass, cls.PropsKey = actor, props
	for _, key := range vehicles.ClassKeys() {
		c, _ := vehicles.ClassFor(key)
		if err := refusePolarClass(c); err != nil {
			t.Errorf("%s: %v", key, err)
		}
	}
}

// Item 7: a vehicle with a graded module has no vehicle-level condition. The graded module has no known maximum (moduleMaxSQL), so it drops out of the weakest-part figure, which could
// then read 100 % (here 1 % would be the truth) while that module is nearly broken. It fails without the change (the condition was the Hull's 40 %). On the layouts without the
// column nothing changes: the nearly broken engine is the weakest part at 1 %.
func TestAVehicleWithAGradedModuleHasNoConditionFigure(t *testing.T) {
	const world = vehicleDetailsWorld + `
update vehicle_modules set stats=jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0,"DecayedMaxDurability":1000.0}]}') where id=12;`
	inEveryLayout(t, world, func(t *testing.T, o *Ops, l testsave.Layout) {
		condition := func() any {
			r, err := o.Vehicles()
			if err != nil {
				t.Fatal(err)
			}
			live := r.(map[string]any)["vehicles"].([]map[string]any)
			if len(live) != 1 {
				t.Fatalf("one owned vehicle: %v", live)
			}
			return live[0]["condition"]
		}
		if c := condition(); c != 1.0 {
			t.Fatalf("quality 0: the nearly broken engine (10 of 1000) is the weakest part: %v", c)
		}
		if !hasQualityColumn(t, o) {
			return
		}
		testsave.Exec(t, o.S, `update vehicle_modules set quality_level=2 where id=12`)
		if c := condition(); c != nil {
			t.Errorf("a graded module with a durability record: the vehicle-level figure is not known, not the Hull's 40 %% or any other: %v", c)
		}
		// a graded module that has no durability record cannot be worn: it does not take the figure away
		testsave.Exec(t, o.S, `update vehicle_modules set stats=jsonb('{}') where id=12`)
		if c := condition(); c != 40.0 {
			t.Errorf("a graded module with no durability record leaves the figure as it was: %v", c)
		}
	})
}

// Item 8: the automatic repair reports the parts it leaves alone, as the manual repair does (withoutKnownMax), under "Not done:". It fails without the change (the pass said only
// "N vehicle parts repaired", and said nothing when the only part it could not repair was a graded one).
func TestTheAutomaticRepairPassSaysWhichPartsItLeftAlone(t *testing.T) {
	const world = `
insert into actors(id,class,map) values (201,'c','HaggaBasin');
insert into vehicles(id) values (201);
insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child) values (201,'mine',2,3,0);
insert into permission_actor_rank(permission_actor_id,player_id,rank) values (201,1,1);
insert into vehicle_modules(id,vehicle_id,template_id,stats) values
  (1,201,'SandbikeEngine_4',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}')),
  (2,201,'SandbikeEngine_5',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}'));`
	onlyRepair := func(j AutoJob) bool { return j.ID == "repair-vehicles" }
	inEveryLayout(t, world, func(t *testing.T, o *Ops, l testsave.Layout) {
		quality := hasQualityColumn(t, o)
		if quality {
			testsave.Exec(t, o.S, `update vehicle_modules set quality_level=2 where id=2`)
		}
		p, err := o.RunAutoPass(onlyRepair)
		if err != nil {
			t.Fatal(err)
		}
		if !quality {
			if len(p.Notes) != 0 || p.Summary() != "2 vehicle parts repaired" {
				t.Fatalf("a save with no quality column repairs both and has nothing to add: %q %v", p.Summary(), p.Notes)
			}
			return
		}
		if p.Summary() != "1 vehicle part repaired" {
			t.Errorf("only the module of quality 0 is repaired: %q", p.Summary())
		}
		if len(p.Notes) != 1 || p.Notes[0] != "1 vehicle part has no known maximum and was left alone (SandbikeEngine_5)" {
			t.Errorf("the pass says what it left alone, as the manual repair does: %v", p.Notes)
		}
		// the manual repair counts the same module
		r, err := o.RepairVehicles()
		if err != nil {
			t.Fatal(err)
		}
		if r.(map[string]any)["withoutKnownMax"].(int64) != 1 {
			t.Errorf("the manual repair counts the same one part: %v", r)
		}
		// a pass that finds nothing to repair still says it: the only part left is the graded one
		p, err = o.RunAutoPass(onlyRepair)
		if err != nil {
			t.Fatal(err)
		}
		if p.Changed || p.Summary() != "" || len(p.Notes) != 1 || !strings.Contains(p.Notes[0], "SandbikeEngine_5") {
			t.Errorf("nothing to repair, and the graded part is still said: %+v", p)
		}
	})
}

// Item 6: the refusal of a repair worked out under another layout is the plain-sentence form: capitalised, final full stop, "Nothing was changed.", and a conflict, not a bare error.
func TestTheLayoutMismatchRefusalIsOnePlainSentence(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, "")}
	p, err := o.player()
	if err != nil {
		t.Fatal(err)
	}
	wrong := false // the save has the column: the counts claim it has not
	_, err = o.S.Mutate("repair on a wrong answer", func(m *save.Mut) error {
		_, err := repairVehiclesWith(m, p.Controller, 100, 0, &wrong)
		return err
	})
	if err == nil || !errors.Is(err, apierr.ErrConflict) {
		t.Fatalf("a conflict: %v", err)
	}
	if r := []rune(err.Error()); r[0] < 'A' || r[0] > 'Z' || !strings.HasSuffix(err.Error(), ". Nothing was changed.") {
		t.Errorf("a capital letter, and the end \". Nothing was changed.\": %q", err)
	}
}

// Item 5 of the review of #1343: the wording of the left-alone note is pinned for one part and for two, as a whole sentence (a wrong "has"/"have" or "was"/"were" fails it).
func TestTheLeftAloneNoteHasTheRightWordsForOnePartAndForTwo(t *testing.T) {
	const world = `
insert into actors(id,class,map) values (201,'c','HaggaBasin');
insert into vehicles(id) values (201);
insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child) values (201,'mine',2,3,0);
insert into permission_actor_rank(permission_actor_id,player_id,rank) values (201,1,1);
insert into vehicle_modules(id,vehicle_id,template_id,stats) values
  (1,201,'SandbikeEngine_4',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}')),
  (2,201,'SandbikeEngine_5',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}')),
  (3,201,'SandbikeEngine_6',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}'));`
	o := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, world)}
	testsave.Exec(t, o.S, `update vehicle_modules set quality_level=id where id in (2,3)`)
	onlyRepair := func(j AutoJob) bool { return j.ID == "repair-vehicles" }
	p, err := o.RunAutoPass(onlyRepair)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Notes) != 1 || p.Notes[0] != "2 vehicle parts have no known maximum and were left alone (SandbikeEngine_5, SandbikeEngine_6)" {
		t.Fatalf("two parts: %v", p.Notes)
	}
	testsave.Exec(t, o.S, `update vehicle_modules set quality_level=0 where id=3`)
	p, err = o.RunAutoPass(onlyRepair)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Notes) != 1 || p.Notes[0] != "1 vehicle part has no known maximum and was left alone (SandbikeEngine_5)" {
		t.Fatalf("one part: %v", p.Notes)
	}
}

// Review of #1343: the left-alone note is read outside the automatic pass's edit, so what it reads is not in the edit's record. A pass queued while one part was left alone is still
// put back onto a file in which another part is left alone too (the set it names changed); read inside the edit, the changed set held the whole pass (water, power, gear and
// repair) with "the game changed what it was worked out from". The note is the one of the file the pass was put back onto.
func TestTheAutomaticPassIsStillPutBackWhenTheLeftAloneSetChanged(t *testing.T) {
	const base = `
insert into actors(id,class,map) values (201,'c','HaggaBasin');
insert into vehicles(id) values (201);
insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child) values (201,'mine',2,3,0);
insert into permission_actor_rank(permission_actor_id,player_id,rank) values (201,1,1);
insert into vehicle_modules(id,vehicle_id,template_id,stats) values
  (1,201,'SandbikeEngine_4',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}')),
  (2,201,'SandbikeEngine_5',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}'))`
	o := &Ops{S: testsave.PlayerWithSQLIn(t, testsave.Layout1600, base+";")}
	testsave.Exec(t, o.S, `update vehicle_modules set quality_level=2 where id=2`)
	o.S.Flush() // the file the pass starts from has the graded part
	o.S.EnableJournal(filepath.Join(t.TempDir(), "pending.json"))
	p, err := o.RunAutoPass(func(j AutoJob) bool { return j.ID == "repair-vehicles" })
	if err != nil || !o.S.Dirty() || len(p.Notes) != 1 || !strings.HasPrefix(p.Notes[0], "1 vehicle part has") {
		t.Fatalf("queued with one part left alone: %v %v %v", p.Notes, o.S.Dirty(), err)
	}
	// the game writes its file with a second part that is left alone
	other := testsave.PlayerWithSQLIn(t, testsave.Layout1600, base+`,
  (3,201,'SandbikeEngine_6',jsonb('{"FVehicleModuleDurabilityStats":[[],{"CurrentDurability":10.0}]}'));`)
	testsave.Exec(t, other, `update vehicle_modules set quality_level=id where id in (2,3)`)
	other.Flush()
	data, err := os.ReadFile(other.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(o.S.Path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := o.S.Rebase()
	if err != nil || r == nil || r.Applied != 1 || len(r.Conflicts) != 0 {
		t.Fatalf("the pass is put back although the set left alone changed: %+v %v", r, err)
	}
	if got := mustOne(t, o, `select json_extract(stats,'$.FVehicleModuleDurabilityStats[1].CurrentDurability') c from vehicle_modules where id=1`)["c"].(float64); got != 1000 {
		t.Fatalf("the repair is in the put-back file: %v", got)
	}
}

// Review of #1343: Duplicate vehicle refuses a class that ends in "." (no blueprint name to match), so the check fails closed; a class with a name is as before.
func TestDuplicateVehicleRefusesAClassWithNoBlueprintName(t *testing.T) {
	class := realClassFolder + "BP_Sandbike_CHOAM."
	inEveryLayout(t, duplicateWorld+`update actors set class='`+class+`' where id=201;`, func(t *testing.T, o *Ops, l testsave.Layout) {
		before := vehicleRowsDump(t, o, 201)
		_, err := o.DuplicateVehicle(Args{"id": 201.0})
		wantRefusal(t, err, apierr.ErrBadArgument, "a class with no blueprint name")
		if !strings.Contains(err.Error(), "no blueprint name") || !strings.HasSuffix(err.Error(), "Nothing was changed.") {
			t.Errorf("the refusal says why: %q", err)
		}
		if o.S.Dirty() || vehicleRowsDump(t, o, 201) != before {
			t.Fatal("a refused Duplicate must not change the save")
		}
	})
}
