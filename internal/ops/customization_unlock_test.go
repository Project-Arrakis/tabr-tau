package ops

import (
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The character actor (2) as a real save has it: a customization library with one unlocked cosmetic, next to other state that must not change.
const libraryProps = `{"Other":{"keep":[1,2,3]},"CustomizationLibraryActorComponent":{"m_UnlockedCustomizationSerializableList":{"m_UnlockedCustomizationIds":[` +
	`{"m_CustomizationId":"MTX_Frameblade_Knife"}]}}}`

func libraryOps(t *testing.T) *Ops {
	t.Helper()
	return &Ops{S: testsave.PlayerWithSQL(t, `update actors set properties=jsonb('`+libraryProps+`') where id=2;`)}
}

func libraryIDs(t *testing.T, o *Ops) map[string]bool {
	t.Helper()
	p, err := o.player()
	if err != nil {
		t.Fatal(err)
	}
	lib, ok := o.customizationLibrary(p.Pawn)
	if !ok {
		t.Fatal("the library list is gone")
	}
	return lib
}

func TestTheCustomizationLibraryIsReadAndMarksWhatIsUnlocked(t *testing.T) {
	o := libraryOps(t)
	r, err := o.Customizations()
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]any)
	if m["libraryAvailable"] != true || m["libraryCount"] != 1 {
		t.Fatalf("%v %v", m["libraryAvailable"], m["libraryCount"])
	}
	by := map[string]CatalogRow{}
	for _, row := range m["rows"].([]CatalogRow) {
		by[row.ID] = row
	}
	if k := by["MTX_Frameblade_Knife_Variant"]; !k.Unlockable || !k.Unlocked {
		t.Fatalf("the token whose id is in the library: %+v", k)
	}
	if s := by["B1C3_Atre_Sword"]; !s.Unlockable || s.Unlocked {
		t.Fatalf("a cosmetic that is not unlocked yet: %+v", s)
	}
}

func TestUnlockingASetAddsItsIdsWithoutTouchingTheBackpackOrTheRestOfTheActor(t *testing.T) {
	o := libraryOps(t)
	items := func() int64 { return mustOne(t, o, `select count(*) n from items`)["n"].(int64) }
	before := items()
	want := map[string]bool{}
	var skipped int
	for _, row := range o.customizationRows(map[string]bool{}, nil) {
		if row.GroupID != "atreides" {
			continue
		}
		if row.Entitlement {
			skipped++
			continue
		}
		for _, id := range catalog.Unlocks(row.ID) {
			want[id] = true
		}
	}
	if len(want) < 10 {
		t.Fatalf("the Atreides set should unlock many ids, got %d", len(want))
	}
	r, err := o.UnlockCustomizations(Args{"group": "atreides"})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.(map[string]any)["added"]; got != len(want) {
		t.Fatalf("added %v, want %d", got, len(want))
	}
	if got, _ := r.(map[string]any)["skippedEntitlement"].(int); got != skipped {
		t.Fatalf("skippedEntitlement %v, want %d", r.(map[string]any)["skippedEntitlement"], skipped)
	}
	lib := libraryIDs(t, o)
	for id := range want {
		if !lib[id] {
			t.Fatalf("%s was not added", id)
		}
	}
	if !lib["MTX_Frameblade_Knife"] || len(lib) != len(want)+1 {
		t.Fatalf("the old entry stays and nothing else is added: %d", len(lib))
	}
	if items() != before {
		t.Fatal("nothing goes into a backpack")
	}
	if k := mustOne(t, o, `select json_extract(properties,'$.Other.keep[2]') n from actors where id=2`)["n"]; k != int64(3) {
		t.Fatalf("the rest of the actor's properties: %v", k)
	}
	// a second time adds nothing, and says so
	r2, err := o.UnlockCustomizations(Args{"group": "atreides"})
	if err != nil || r2.(map[string]any)["added"] != 0 {
		t.Fatalf("%v %v", r2, err)
	}
	if len(libraryIDs(t, o)) != len(lib) {
		t.Fatal("the same ids were added twice")
	}
}

func TestUnlockingOneCosmeticByItsItemId(t *testing.T) {
	o := libraryOps(t)
	r, err := o.UnlockCustomizations(Args{"id": "B1C3_Atre_Sword"})
	if err != nil || r.(map[string]any)["added"] != 1 {
		t.Fatalf("%v %v", r, err)
	}
	if !libraryIDs(t, o)["Atre_Sword"] {
		t.Fatal("Atre_Sword is the id the game's table gives for that item")
	}
}

// In game, a plain dye pack stayed after loading and a store (MTX_) cosmetic was removed, so a set or all skips the entitlement-controlled ones and says so,
// while one chosen by id is still allowed, with a warning.
func TestUnlockingASetSkipsEntitlementCosmeticsButOneByIdIsAllowedWithAWarning(t *testing.T) {
	o := libraryOps(t)
	var ent, plain string
	for _, row := range o.customizationRows(map[string]bool{}, nil) {
		if row.Unlockable && row.Entitlement && ent == "" && row.GroupID == "filmic-archive" {
			ent = row.ID
		}
		if row.Unlockable && !row.Entitlement && plain == "" {
			plain = row.ID
		}
	}
	if ent == "" || plain == "" {
		t.Fatalf("need one of each: %q %q", ent, plain)
	}
	r, err := o.UnlockCustomizations(Args{"group": "filmic-archive"})
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]any)
	if m["added"] != 0 || m["skippedEntitlement"] == nil || m["skippedEntitlement"].(int) < 1 {
		t.Fatalf("a set of store cosmetics adds nothing and says why: %v", m)
	}
	if len(libraryIDs(t, o)) != 1 || o.S.Dirty() {
		t.Fatal("nothing should have been written")
	}
	r, err = o.UnlockCustomizations(Args{"id": ent})
	if err != nil {
		t.Fatal(err)
	}
	m = r.(map[string]any)
	if n, _ := m["added"].(int); n < 1 || m["warning"] == nil {
		t.Fatalf("one entitlement cosmetic by id is added, with a warning: %v", m)
	}
	r, err = o.UnlockCustomizations(Args{"id": plain})
	if err != nil || r.(map[string]any)["warning"] != nil {
		t.Fatalf("an ordinary cosmetic has no warning: %v %v", r, err)
	}
}

func TestUnlockingRefusesWhatItCannotDo(t *testing.T) {
	o := libraryOps(t)
	for name, a := range map[string]Args{"nothing chosen": {}, "an unknown set": {"group": "nope"}, "an unknown cosmetic": {"id": "NotAThing"}} {
		if _, err := o.UnlockCustomizations(a); err == nil {
			t.Errorf("%s: should be refused", name)
		}
	}
	// a character with no library list: refused, nothing written
	bare := &Ops{S: testsave.Player(t)}
	if _, err := bare.UnlockCustomizations(Args{"group": "atreides"}); err == nil || !strings.Contains(err.Error(), "no customization library") {
		t.Fatalf("%v", err)
	}
	if bare.S.Dirty() {
		t.Fatal("nothing should be pending")
	}
}

func TestUnlockingIsOneEditInTheReviewAndCanBeDiscarded(t *testing.T) {
	o := libraryOps(t)
	if _, err := o.UnlockCustomizations(Args{"group": "smuggler"}); err != nil {
		t.Fatal(err)
	}
	ops := o.S.Ops()
	if len(ops) != 1 || !strings.HasPrefix(ops[0].Desc, "unlock ") || !strings.Contains(ops[0].Desc, "(smuggler)") {
		t.Fatalf("%+v", ops)
	}
	if err := o.S.Discard(); err != nil {
		t.Fatal(err)
	}
	if len(libraryIDs(t, o)) != 1 {
		t.Fatal("discard puts the library back")
	}
}

// The four Halloween 2026 cosmetics are not store (MTX_) ids and need no DLC: they are ordinary cosmetics that sit under "Other cosmetics",
// are not entitlement controlled, and can be unlocked one at a time by id (a set or all skips the "other" group).
func TestTheHalloween2026CosmeticsAreOrdinaryAndUnlockByTheirId(t *testing.T) {
	ids := map[string]string{
		"Halloween2026_Radsuit_Variant":         "Derelict Recovery Suit",
		"Halloween2026_PlagueDoctorMask_Hood":   "Contagion Cowl",
		"Halloween2026_PlagueDoctorMask_NoHood": "Contagion Visor",
		"Swatch_Halloween2026":                  "Hot Zone",
	}
	o := libraryOps(t)
	by := map[string]CatalogRow{}
	for _, row := range o.customizationRows(map[string]bool{}, nil) {
		by[row.ID] = row
	}
	for id, name := range ids {
		row, ok := by[id]
		if !ok {
			t.Errorf("%s is not listed among the customizations", id)
			continue
		}
		if row.Name != name || !row.Unlockable || row.Entitlement || row.RequiredDLC != "" {
			t.Errorf("%s: %+v", id, row)
		}
	}
	for id := range ids {
		r, err := o.UnlockCustomizations(Args{"id": id})
		m, _ := r.(map[string]any)
		if err != nil || m["added"] != 1 || m["warning"] != nil || m["skippedEntitlement"] != nil {
			t.Fatalf("%s: %v %v", id, r, err)
		}
		if !libraryIDs(t, o)[id] {
			t.Fatalf("%s is not in the character's library", id)
		}
		// a second time reports that it is already there and adds nothing
		r, err = o.UnlockCustomizations(Args{"id": id})
		m, _ = r.(map[string]any)
		if err != nil || m["added"] != 0 || m["skipped"] == nil {
			t.Fatalf("%s a second time: %v %v", id, r, err)
		}
	}
	if n := len(libraryIDs(t, o)); n != len(ids)+1 {
		t.Fatalf("the library holds %d ids, want the old one and the four new ones", n)
	}
}

// "Unlock all listed" on the Not owned view (#1303): args ids unlocks the listed cosmetics in the one edit, entitlement ones included, through the same Mutate as a set or one id.
func unlockableIDs(t *testing.T, o *Ops) (plain []string, ent []string) {
	t.Helper()
	for _, row := range o.customizationRows(map[string]bool{}, nil) {
		if !row.Unlockable {
			continue
		}
		if row.Entitlement {
			ent = append(ent, row.ID)
		} else {
			plain = append(plain, row.ID)
		}
	}
	if len(plain) < 3 || len(ent) < 3 {
		t.Fatalf("need ordinary and entitlement cosmetics: %d %d", len(plain), len(ent))
	}
	return plain, ent
}

func TestUnlockingAListAddsEveryListedCosmeticEntitlementOnesIncludedInOneEdit(t *testing.T) {
	o := libraryOps(t)
	plain, ent := unlockableIDs(t, o)
	pick := append(append([]string{}, plain[:3]...), ent[len(ent)-2:]...)
	var listed []any
	want := map[string]bool{"MTX_Frameblade_Knife": true} // the id the library holds already is not added again
	cosmetics, entitlement := 0, 0
	for _, id := range pick {
		listed = append(listed, id)
		fresh := false
		for _, c := range catalog.Unlocks(id) {
			if !want[c] {
				want[c], fresh = true, true
			}
		}
		if fresh {
			cosmetics++
			if o.isEntitlement(id) {
				entitlement++
			}
		}
	}
	if entitlement == 0 {
		t.Fatalf("the list should hold an entitlement cosmetic that adds something: %v", pick)
	}
	items := func() int64 { return mustOne(t, o, `select count(*) n from items`)["n"].(int64) }
	before := items()
	r, err := o.UnlockCustomizations(Args{"ids": listed})
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]any)
	if m["added"] != len(want)-1 || m["cosmetics"] != cosmetics || m["entitlement"] != entitlement {
		t.Fatalf("answer %v, want added %d, %d cosmetics, %d entitlement", m, len(want)-1, cosmetics, entitlement)
	}
	if m["warning"] != nil || m["skippedEntitlement"] != nil {
		t.Fatalf("a list is not skipped and carries no single-cosmetic warning: %v", m)
	}
	lib := libraryIDs(t, o)
	for id := range want {
		if !lib[id] {
			t.Fatalf("%s was not added", id)
		}
	}
	if len(lib) != len(want) {
		t.Fatalf("the old entry stays and nothing else is added: %d, want %d", len(lib), len(want))
	}
	if items() != before {
		t.Fatal("nothing goes into a backpack")
	}
	ops := o.S.Ops()
	if len(ops) != 1 || !strings.HasPrefix(ops[0].Desc, "unlock ") || !strings.Contains(ops[0].Desc, "(5 listed)") {
		t.Fatalf("one edit in the review: %+v", ops)
	}
	if err := o.S.Discard(); err != nil {
		t.Fatal(err)
	}
	if len(libraryIDs(t, o)) != 1 {
		t.Fatal("discard puts the library back")
	}
}

func (o *Ops) isEntitlement(id string) bool {
	for _, row := range o.customizationRows(map[string]bool{}, nil) {
		if row.ID == id {
			return row.Entitlement
		}
	}
	return false
}

func TestUnlockingAListCountsOnlyWhatWasAddedAndWritesNothingTheSecondTime(t *testing.T) {
	o := libraryOps(t)
	plain, _ := unlockableIDs(t, o)
	if _, err := o.UnlockCustomizations(Args{"id": plain[0]}); err != nil {
		t.Fatal(err)
	}
	r, err := o.UnlockCustomizations(Args{"ids": []any{plain[0], plain[1]}})
	m, _ := r.(map[string]any)
	if err != nil || m["cosmetics"] != 1 || m["entitlement"] != 0 {
		t.Fatalf("only the one that was not there is counted: %v %v", r, err)
	}
	if n := len(o.S.Ops()); n != 2 {
		t.Fatalf("two edits so far (one id, one list): %d", n)
	}
	r, err = o.UnlockCustomizations(Args{"ids": []any{plain[0], plain[1]}})
	m, _ = r.(map[string]any)
	if err != nil || m["added"] != 0 || m["cosmetics"] != 0 || m["skipped"] == nil {
		t.Fatalf("%v %v", r, err)
	}
	if n := len(o.S.Ops()); n != 2 {
		t.Fatalf("the repeat wrote nothing: %d", n)
	}
}

func TestUnlockingAListRefusesABadRequestAndWritesNothing(t *testing.T) {
	o := libraryOps(t)
	plain, _ := unlockableIDs(t, o)
	tooMany := make([]any, maxUnlockIDs+1)
	for i := range tooMany {
		tooMany[i] = plain[0]
	}
	for name, a := range map[string]Args{
		"an unknown id among good ones": {"ids": []any{plain[0], "NotAThing"}},
		"an empty list":                 {"ids": []any{}},
		"not a list":                    {"ids": plain[0]},
		"a number in the list":          {"ids": []any{plain[0], 5.0}},
		"an id of the wrong shape":      {"ids": []any{plain[0], "a b; drop table"}},
		"too long a list":               {"ids": tooMany},
		"a list with one id":            {"ids": []any{plain[0]}, "id": plain[1]},
		"a list with a set":             {"ids": []any{plain[0]}, "group": "atreides"},
	} {
		if _, err := o.UnlockCustomizations(a); err == nil {
			t.Errorf("%s: should be refused", name)
		}
	}
	if len(libraryIDs(t, o)) != 1 || o.S.Dirty() {
		t.Fatal("a refused request writes nothing")
	}
	bare := &Ops{S: testsave.Player(t)}
	if _, err := bare.UnlockCustomizations(Args{"ids": []any{plain[0]}}); err == nil || !strings.Contains(err.Error(), "no customization library") {
		t.Fatalf("%v", err)
	}
	if bare.S.Dirty() {
		t.Fatal("nothing should be pending")
	}
}

// Every cosmetic of the catalog can be listed: the check of the shape of an id never refuses what the page sends, and the catalog fits in one list.
func TestEveryCustomizationIdPassesTheShapeCheckOfAList(t *testing.T) {
	o := libraryOps(t)
	all := []any{}
	for _, row := range o.customizationRows(map[string]bool{}, nil) {
		all = append(all, row.ID)
	}
	if len(all) > maxUnlockIDs {
		t.Fatalf("the catalog holds %d cosmetics, more than a list may carry (%d)", len(all), maxUnlockIDs)
	}
	if _, err := unlockIDList(Args{"ids": all}); err != nil {
		t.Fatal(err)
	}
}

// Listed cosmetics that share an unlock id are each counted: a later one whose ids an earlier one already queued is still unlocked by the edit (the count is by the library
// before the edit, not by what was newly queued).
func checkSharedUnlockIDList(t *testing.T, ids []string) {
	t.Helper()
	o := libraryOps(t)
	var list []any
	shared := false
	seen := map[string]bool{}
	for _, id := range ids {
		if len(catalog.Unlocks(id)) == 0 || !o.isEntitlement(id) {
			t.Fatalf("%s is not an unlockable entitlement cosmetic of the catalog", id)
		}
		list = append(list, id)
		for _, c := range catalog.Unlocks(id) {
			shared = shared || seen[c]
			seen[c] = true
		}
	}
	if !shared {
		t.Fatal("the listed cosmetics no longer share an unlock id; the test needs another pair")
	}
	r, err := o.UnlockCustomizations(Args{"ids": list})
	m, _ := r.(map[string]any)
	if err != nil || m["cosmetics"] != len(ids) || m["entitlement"] != len(ids) {
		t.Fatalf("%v %v, want %d cosmetics and %d entitlement", r, err, len(ids), len(ids))
	}
	for c := range seen {
		if !libraryIDs(t, o)[c] {
			t.Fatalf("%s was not added", c)
		}
	}
}

// The pair was the Heavy Racer Buggy and the Kirab Buggy cosmetics until the game's tables of 2026-12-01 (1.6.0.0, #1334) gave the Kirab one its own customization id; now
// Caladan coat's set variant and its top share one (no other pair of store cosmetics in the tables still does).
func TestUnlockingAListCountsTwoStoreCosmeticsThatUnlockTheSameId(t *testing.T) {
	checkSharedUnlockIDList(t, []string{"MTX_Atre_CaladanTrenchcoat_SetVariant", "MTX_Atre_CaladanTrenchcoat_SetVariant_Top"})
}

func TestUnlockingAListCountsTheCaladanCoatAndItsTwoParts(t *testing.T) {
	checkSharedUnlockIDList(t, []string{"MTX_Atre_CaladanTrenchcoat_SetVariant", "MTX_Atre_CaladanTrenchcoat_SetVariant_Top", "MTX_Atre_CaladanTrenchcoat_SetVariant_Gloves"})
}
