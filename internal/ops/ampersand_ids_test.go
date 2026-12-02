package ops

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/kits"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #1346: three Building Sets are spelled by the game with a literal "&" in their template id. The id pattern of the write path accepts such an id only when it has the shape of
// ampTemplateRe and the item catalog lists it; nothing typed widens what is written. These tests hold both halves: the three ids work on every path that takes an id, under every
// save layout, and everything else with an "&" is refused with nothing written.

// ampIDs are the three, with the names the game shows.
var ampIDs = map[string]string{
	"MTX_Leto_Chair_&_Desk_pack_Patent":        "Duke Leto's Desk & Chair",
	"MTX_Reception_Light_&_Carpet_pack_Patent": "Reception Hall Light & Carpet Pack",
	"MTX_Wall_Reliefs_&_Artwork_pack_Patent":   "Wall Reliefs & Artwork Pack",
}

// hostileAmpIDs are ids that hold an "&" and must never be written: the catalog's own ids with something added or taken away, ids with an "&" that the catalog does not list, and an
// "&" next to every character the pattern keeps out.
func hostileAmpIDs() []string {
	const leto = "MTX_Leto_Chair_&_Desk_pack_Patent"
	out := []string{
		"&", "&&", "&&&", "A&", "&A", "A&B", "A&&B", "A&B&C", "&" + leto, leto + "&", "&" + leto + "&",
		strings.Replace(leto, "_&_", "_&&_", 1),    // two in a row
		strings.Replace(leto, "_&_", "_&amp;_", 1), // an entity
		strings.Replace(leto, "_&_", "_&#38;_", 1),
		strings.Replace(leto, "_&_", "_%26_", 1),    // percent-encoded
		strings.Replace(leto, "_&_", "_\uff06_", 1), // a full-width ampersand
		strings.Replace(leto, "_&_", "_&;_", 1),
		strings.Replace(leto, "_&_", "_&_&_", 1),
		strings.ToLower(leto),                     // the case of the id matters
		strings.TrimSuffix(leto, "_Patent"),       // the catalog lists the id with its ending
		strings.Replace(leto, "Chair", "Chai", 1), // a typo
		" " + leto, leto + " ", leto + "\n", leto + "\r\n", leto + "\t", leto + "\x00", "\x00" + leto, leto[:10] + "\x00" + leto[10:],
		strings.Replace(leto, "_&_", " & ", 1),
		strings.Replace(leto, "_&_", "_&_ ", 1),
		leto + "'", leto + `"`, leto + "'; drop table items;--", leto + `";--`, "x'&'y", `x"&"y`, "x`&`y",
		leto + "/", leto + `\`, "../" + leto, strings.Replace(leto, "_&_", "_&/_", 1), strings.Replace(leto, "_&_", `_&\_`, 1),
		leto + "<", "<" + leto + ">", strings.Replace(leto, "_&_", "_&<script>alert(1)</script>_", 1), leto + "<img src=x onerror=alert(1)>",
		leto + ";", strings.Replace(leto, "_&_", "_&;_", 1), "A&B;drop table items",
		leto + "{", leto + "}", leto + "(", leto + "$", leto + "|", leto + "=", leto + "?", leto + "#", leto + "%", leto + "+", leto + ",", leto + ":", leto + "@", leto + "*", leto + "!",
		leto + "\u00a0", leto + "\u200b", leto + "\u2028", "\u00e9&x",
		"Knife&Knife", "SolarisCoin&", "MelangeSpice&MelangeSpice", "BasicLighting_Patent&_",
		strings.Repeat("a", 64) + "&" + strings.Repeat("b", 64),  // within 128 characters, not in the catalog
		strings.Repeat("a", 127) + "&" + strings.Repeat("b", 10), // too long
		leto + strings.Repeat("a", 100),
	}
	return out
}

func TestTheCatalogHoldsExactlyThreeIdsWithAnAmpersandAndTheWritePathAcceptsThem(t *testing.T) {
	var amp []string
	for _, e := range catalog.All() {
		if strings.Contains(e.ID, "&") {
			amp = append(amp, e.ID)
			if _, ok := ampIDs[e.ID]; !ok {
				t.Errorf("%s has an ampersand and is not one of the three the editor was checked for (#1346): read the write paths again before this id is given", e.ID)
			}
			if e.Name != ampIDs[e.ID] {
				t.Errorf("%s is named %q, want %q", e.ID, e.Name, ampIDs[e.ID])
			}
		}
		if !validTemplateID(e.ID) {
			t.Errorf("catalog id %q is refused by the write path's id check: the editor would list an item it will not give", e.ID)
		}
	}
	if len(amp) != len(ampIDs) {
		t.Errorf("%d catalog ids hold an ampersand, want %d: %v", len(amp), len(ampIDs), amp)
	}
	for id := range ampIDs {
		if !validTemplateID(id) {
			t.Errorf("%s must be accepted", id)
		}
	}
}

func TestAnIdWithAnAmpersandIsRefusedUnlessItIsOneOfTheCatalogsThree(t *testing.T) {
	for _, id := range hostileAmpIDs() {
		if validTemplateID(id) {
			t.Errorf("%q must be refused", id)
		}
	}
	// the plain pattern is unchanged
	for _, id := range []string{"Knife", "MTX_G-suit_Ornithopter_Swatch", "MTX_Leto_Flag_w._Flagpole_Patent", "a", strings.Repeat("a", 128)} {
		if !validTemplateID(id) {
			t.Errorf("%q must still be accepted", id)
		}
	}
	for _, id := range []string{"", "a b", "a\nb", "a'b", `a"b`, "a;b", "a/b", `a\b`, "a<b", "a>b", "a\x00b", strings.Repeat("a", 129)} {
		if validTemplateID(id) {
			t.Errorf("%q must still be refused", id)
		}
	}
}

// Every way of giving an item takes the same refusal, says so in a sentence, and writes nothing.
func TestEveryGivePathRefusesAnAmpersandIdThatIsNotTheCatalogs(t *testing.T) {
	for _, l := range testsave.Layouts {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, scopeWorld+`
			insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values (9201,7001,1,9,'Evil&Id_In_The_Save',0,1790000000,'{}',0);`)}
		before := mustOne(t, o, `select count(*) n from items`)["n"].(int64)
		bad := append(hostileAmpIDs(), "Evil&Id_In_The_Save") // an id that is on an item of the save is not enough for an id with an ampersand
		for _, id := range bad {
			if _, err := o.GiveItem(Args{"template_id": id, "quantity": 1.0}); err == nil {
				t.Errorf("layout %d: Give item took %q", l, id)
			}
			if _, err := o.GiveItems(Args{"items": []any{map[string]any{"template_id": id, "quantity": 1.0}}}); err == nil {
				t.Errorf("layout %d: Give items took %q", l, id)
			}
			if _, err := o.GiveToInventory(Args{"inventory_id": 7001.0, "template_id": id, "quantity": 1.0}); err == nil {
				t.Errorf("layout %d: Give to a storage took %q", l, id)
			}
			if _, err := o.AugmentOptions(Args{"template_id": id}); err == nil {
				t.Errorf("layout %d: Augment options took %q", l, id)
			}
			// the sink (giveRowsInTx, through giveUpToInTx), reached without the checks of the callers (an ASCII ampersand only: a look-alike is no ampersand id and keeps the pattern's old treatment)
			if strings.Contains(id, "&") {
				if _, err := o.S.Mutate("probe", func(m *save.Mut) error { _, e := giveUpToInTx(m, 1, id, 1, 0); return e }); err == nil {
					t.Errorf("layout %d: the give itself took %q", l, id)
				}
			}
		}
		if o.S.Dirty() {
			t.Errorf("layout %d: a refused give must not change the save", l)
		}
		if n := mustOne(t, o, `select count(*) n from items`)["n"].(int64); n != before {
			t.Errorf("layout %d: %d items before, %d after the refusals", l, before, n)
		}
		// a care package line the catalog does not list is refused by the kit's own check, an id that only has the shape is not enough
		for _, id := range []string{"A&B", "MTX_Leto_Chair_&&_Desk_pack_Patent", "MTX_Leto_Chair_&_Desk_pack_Patent;x"} {
			_, err := o.ApplyKit(kits.Kit{Name: "Hostile", Items: []kits.Line{{Item: id, Quantity: 1}}}, false)
			if err == nil {
				t.Errorf("layout %d: a kit took %q", l, id)
			}
		}
		if o.S.Dirty() {
			t.Errorf("layout %d: a refused kit must not change the save", l)
		}
	}
}

// The refusal for a typed id says what to do and does not repeat anything that would act as markup (the page shows it as text, and the answer is JSON).
func TestTheRefusalOfAnAmpersandIdIsAnAdvisingSentence(t *testing.T) {
	o := &Ops{S: testsave.Player(t)}
	for _, id := range []string{"A&B", "MTX_Leto_Chair_&&_Desk_pack_Patent", "MTX_Leto_Chair_&amp;_Desk_pack_Patent", "<b>&</b>"} {
		_, err := o.GiveItem(Args{"template_id": id, "quantity": 1.0})
		if err == nil || !strings.Contains(err.Error(), "pick an item from the list") {
			t.Errorf("%q: %v", id, err)
		}
	}
}

func inventoryRow(t *testing.T, o *Ops, id string) map[string]any {
	t.Helper()
	return mustOne(t, o, `select count(*) n, coalesce(sum(stack_size),0) stack, min(inventory_id) inv from items where template_id=?`, id)
}

// Give item writes the item of each of the three, one row of one in the backpack, under every layout, with the name the game shows in the answer and the log line.
func TestGiveItemWritesEachAmpersandSetUnderEveryLayout(t *testing.T) {
	for _, l := range testsave.Layouts {
		for id, name := range ampIDs {
			o := &Ops{S: testsave.PlayerWithSQLIn(t, l, ``)}
			r, err := o.GiveItem(Args{"template_id": id, "quantity": 1.0})
			if err != nil {
				t.Fatalf("layout %d: %s: %v", l, id, err)
			}
			if m := r.(map[string]any); m["given"] != int64(1) || m["requested"] != int64(1) {
				t.Errorf("layout %d: %s: %v", l, id, m)
			}
			row := mustOne(t, o, `select template_id t, stack_size s, inventory_id i, quality_level q from items where id=500`)
			if row["t"] != id || row["s"] != int64(1) || row["i"] != int64(1) || row["q"] != int64(0) {
				t.Errorf("layout %d: %s: the row is %v", l, id, row)
			}
			if got := mustOne(t, o, `select count(*) n from items where template_id like '%&%'`)["n"]; got != int64(1) {
				t.Errorf("layout %d: %s: %v rows hold an ampersand, want 1", l, id, got)
			}
			if p := o.S.Pending(); len(p) != 1 || !strings.Contains(p[0], name) || !strings.HasPrefix(p[0], "Give 1 x ") {
				t.Errorf("layout %d: %s: the pending edit reads %v, want it to name %q", l, id, p, name)
			}
		}
	}
}

// All three in one queue, one edit, in the three slots the backpack has free; they land exactly as asked and the sequencer moves by three.
func TestAQueueOfTheThreeAmpersandSetsIsOneEditUnderEveryLayout(t *testing.T) {
	for _, l := range testsave.Layouts {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, ``)}
		var items []any
		for id := range ampIDs {
			items = append(items, map[string]any{"template_id": id, "quantity": 1.0, "quality": 0.0})
		}
		if _, err := o.GiveItems(Args{"items": items}); err != nil {
			t.Fatalf("layout %d: %v", l, err)
		}
		for id := range ampIDs {
			if r := inventoryRow(t, o, id); r["n"] != int64(1) || r["stack"] != int64(1) || r["inv"] != int64(1) {
				t.Errorf("layout %d: %s: %v", l, id, r)
			}
		}
		if seq := mustOne(t, o, `select next_id n from items_id_sequencer`)["n"]; seq != int64(503) {
			t.Errorf("layout %d: the sequencer is at %v", l, seq)
		}
		if p := o.S.Pending(); len(p) != 1 {
			t.Errorf("layout %d: the queue is one edit, got %v", l, p)
		}
	}
}

// Give to a storage and a care package take the ids the same way.
func TestAStorageAndACarePackageTakeTheAmpersandSets(t *testing.T) {
	for _, l := range testsave.Layouts {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, scopeWorld)}
		for id := range ampIDs {
			if _, err := o.GiveToInventory(Args{"inventory_id": 7001.0, "template_id": id, "quantity": 1.0}); err != nil {
				t.Fatalf("layout %d: %s: %v", l, id, err)
			}
			if r := inventoryRow(t, o, id); r["n"] != int64(1) || r["inv"] != int64(7001) {
				t.Errorf("layout %d: %s: %v", l, id, r)
			}
		}
		k := kits.Kit{Name: "Sets"}
		for id := range ampIDs {
			k.Items = append(k.Items, kits.Line{Item: id, Quantity: 1})
		}
		o2 := &Ops{S: testsave.PlayerWithSQLIn(t, l, ``)}
		r, err := o2.ApplyKit(k, false)
		if err != nil {
			t.Fatalf("layout %d: %v", l, err)
		}
		if m := r.(map[string]any); m["given"] != int64(3) || m["complete"] != true {
			t.Errorf("layout %d: %v", l, m)
		}
		for id := range ampIDs {
			if r := inventoryRow(t, o2, id); r["n"] != int64(1) || r["inv"] != int64(1) {
				t.Errorf("layout %d: kit %s: %v", l, id, r)
			}
		}
	}
}

// The Building Sets tab lists the three with their names and groups, shows each as in the inventory after a give, and Unlock all building sets teaches each one by its exact id
// (the learned-set row holds the id as the game spells it, the parameter is bound, never spliced into the statement); a second run adds nothing.
func TestTheBuildingSetsTabAndUnlockAllCarryTheAmpersandSetsUnderEveryLayout(t *testing.T) {
	for _, l := range testsave.Layouts {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, ``)}
		for id := range ampIDs {
			if _, err := o.GiveItem(Args{"template_id": id, "quantity": 1.0}); err != nil {
				t.Fatalf("layout %d: %v", l, err)
			}
		}
		rows := func() map[string]CatalogRow {
			r, err := o.BuildingSets()
			if err != nil {
				t.Fatal(err)
			}
			by := map[string]CatalogRow{}
			for _, x := range r.(map[string]any)["rows"].([]CatalogRow) {
				by[x.ID] = x
			}
			return by
		}
		by := rows()
		for id, name := range ampIDs {
			x, ok := by[id]
			if !ok || x.Name != name || !x.InCatalog || !x.InInventory || x.Learned || x.Experimental || x.Group != "Special & Promotional" {
				t.Errorf("layout %d: %s is listed as %+v", l, id, x)
			}
		}
		if _, err := o.UnlockAllBuildingSets(); err != nil {
			t.Fatalf("layout %d: %v", l, err)
		}
		for id := range ampIDs {
			if n := mustOne(t, o, `select count(*) n from building_progression_learned_building_sets where character_id=1 and learned_building_set=?`, id)["n"]; n != int64(1) {
				t.Errorf("layout %d: %s: %v learned rows, want 1", l, id, n)
			}
			if !rows()[id].Learned {
				t.Errorf("layout %d: %s must show as learned", l, id)
			}
		}
		// nothing was learned under a changed spelling, and a second run adds nothing
		if n := mustOne(t, o, `select count(*) n from building_progression_learned_building_sets where learned_building_set like '%&%'`)["n"]; n != int64(3) {
			t.Errorf("layout %d: %v learned rows hold an ampersand, want exactly the three", l, n)
		}
		r, err := o.UnlockAllBuildingSets()
		if err != nil || r.(map[string]any)["added"].(int) != 0 {
			t.Errorf("layout %d: a second run adds nothing: %v %v", l, r, err)
		}
	}
}

// The edit is kept in the journal as text and put back when the editor starts again: the id survives the journal byte for byte, and the replay writes the same row.
func TestAnAmpersandGiveSurvivesTheJournalAndItsReplay(t *testing.T) {
	for _, l := range testsave.Layouts {
		s1 := testsave.PlayerWithSQLIn(t, l, ``)
		jp := filepath.Join(t.TempDir(), "pending.json")
		s1.EnableJournal(jp)
		o1 := &Ops{S: s1}
		for id := range ampIDs {
			if _, err := o1.GiveItem(Args{"template_id": id, "quantity": 1.0}); err != nil {
				t.Fatalf("layout %d: %v", l, err)
			}
		}
		if len(s1.Pending()) != 3 {
			t.Fatalf("layout %d: three pending edits: %v", l, s1.Pending())
		}
		s1.Close()
		s2, err := save.Open(s1.Path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s2.Close)
		s2.EnableJournal(jp)
		o := &Ops{S: s2}
		if n := mustOne(t, o, `select count(*) n from items where template_id like '%&%'`)["n"]; n != int64(0) {
			t.Fatalf("layout %d: the file holds none of them before the replay: %v", l, n)
		}
		res, err := s2.RestoreJournal()
		if err != nil || res == nil || res.Applied != 3 || len(res.Conflicts) != 0 {
			t.Fatalf("layout %d: put back whole: %+v %v", l, res, err)
		}
		for id := range ampIDs {
			if r := inventoryRow(t, o, id); r["n"] != int64(1) {
				t.Errorf("layout %d: %s after the replay: %v", l, id, r)
			}
		}
		f := s2.Flush()
		if !f.Saved || f.Warning != "" || f.Stuck {
			t.Errorf("layout %d: writing the replayed edits: %+v", l, f)
		}
	}
}

// The Database view and its exports carry the ids as they are: CSV and JSON hold the "&" itself (no entity, no escape of the format beyond its own), the search finds the row by it.
func TestTheDatabaseViewAndItsExportsKeepTheAmpersand(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, ``)}
	const id = "MTX_Wall_Reliefs_&_Artwork_pack_Patent"
	if _, err := o.GiveItem(Args{"template_id": id, "quantity": 1.0}); err != nil {
		t.Fatal(err)
	}
	r, err := o.TableRows("items", "Reliefs_&_Artwork", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(map[string]any); m["total"] != int64(1) {
		t.Fatalf("the search finds the row by the id with its ampersand: %v", m["total"])
	}
	for _, format := range []string{"csv", "json"} {
		b, _, err := o.Export("items", format)
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		text := string(b)
		if format == "json" {
			text = strings.ReplaceAll(text, "\\u0026", "&") // encoding/json writes the character this way; it reads back as "&"
		}
		if !strings.Contains(text, id) || strings.Contains(text, "&amp;") {
			t.Errorf("%s export: the id must be there as it is: %.300s", format, text)
		}
	}
}

// The shape pattern by itself, before the catalog is asked: one or more single "&" between runs of the id characters.
func TestAmpTemplateReShapeByItself(t *testing.T) {
	for _, id := range []string{"A&B", "a_b&c.d-e", "A&B&C", "MTX_Leto_Chair_&_Desk_pack_Patent"} {
		if !ampTemplateRe.MatchString(id) {
			t.Errorf("%q has the shape", id)
		}
	}
	for _, id := range []string{"", "&", "&&", "A&&B", "&A", "A&", "&A&", "A& B", "A&;B", "A&amp;B", "A&B\n", "A\x00&B", "A/&B", "A&B/", "A B", "A&é", "A", "AB"} {
		if ampTemplateRe.MatchString(id) {
			t.Errorf("%q must not have the shape", id)
		}
	}
	// the length limit is validTemplateID's, not the pattern's: 128 bytes pass the shape and the length check, 129 do not (a catalog id would be needed in any case)
	long128 := strings.Repeat("a", 63) + "&" + strings.Repeat("b", 64)
	long129 := strings.Repeat("a", 64) + "&" + strings.Repeat("b", 64)
	if len(long128) != 128 || len(long129) != 129 {
		t.Fatalf("test ids: %d %d", len(long128), len(long129))
	}
	if !ampTemplateRe.MatchString(long129) {
		t.Error("the pattern does not limit the length by itself")
	}
	if validTemplateID(long128) || validTemplateID(long129) {
		t.Error("neither is in the catalog")
	}
}

// A base file keeps to letters, digits and underscore for an item id: a storage that holds one of the three is refused when the base is exported, in both formats, with the item
// named and nothing exported (the editor's own format used to export it and the importer then refused the file).
func TestABaseHoldingAnAmpersandSetIsNotExportedAndSaysWhichItem(t *testing.T) {
	const id = "MTX_Leto_Chair_&_Desk_pack_Patent"
	o := exportOps(t, `insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values (9301,7001,1,5,'`+id+`',0,1790000000,'{}',0);`)
	check := func(what string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: a base holding %s must not be exported", what, id)
			return
		}
		for _, want := range []string{"Duke Leto's Desk & Chair", id, "Take that item out", "not exported"} {
			if !strings.Contains(err.Error(), want) && !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(want)) {
				t.Errorf("%s: the refusal does not say %q: %v", what, want, err)
			}
		}
		if strings.Contains(err.Error(), "not one of the game's names") {
			t.Errorf("%s: %s is a name of the game: %v", what, id, err)
		}
	}
	_, err := o.ExportBaseBackup(1, exportAt, "test")
	check("editor format", err)
	_, err = o.ExportBaseBackupConsole(1, exportAt, "test")
	check("console format", err)
	if o.S.Dirty() {
		t.Error("an export writes nothing")
	}
}

// An id with an "&" that is no item of the game is still "not one of the game's names" in a file, and a catalog id with an "&" says it is an item of the game.
func TestTheBaseFileRefusalNamesTheItemOfTheGameAndNotTheOthers(t *testing.T) {
	o := exportOps(t)
	good, err := o.ExportBaseBackup(1, exportAt, "test")
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"MTX_Leto_Chair_&_Desk_pack_Patent": "Duke Leto's Desk & Chair (MTX_Leto_Chair_&_Desk_pack_Patent) is an item of the game",
		"A&B":                               "template_id is not one of the game's names",
	} {
		data := editFile(t, good.Data, func(tb map[string][]map[string]any) { rowWhere(tb, "items", "id", 9001)["template_id"] = id })
		_, err := o.ImportBaseBackup(data)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", id, err, want)
		}
	}
}

// A vehicle made with a cargo of the three Building Sets: the sets are put in the hold; a hostile "&" id in the cargo refuses the whole request, in the preview too, and nothing is
// written. (The sink, giveRowsInTx, refuses it as well when a caller skips the id check.)
func TestSpawnVehicleCargoTakesTheAmpersandSetsAndRefusesTheOthers(t *testing.T) {
	for _, l := range testsave.Layouts {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, spawnWorldSQL())}
		a := func(id string) Args {
			return Args{"class": "Buggy", "template": "T5_Mining", "items": []any{map[string]any{"template_id": id, "quantity": 1.0}}}
		}
		for _, id := range []string{"A&B", "MTX_Leto_Chair_&&_Desk_pack_Patent", "MTX_Leto_Chair_&_Desk_pack_Patent;x", "&MTX_Leto_Chair_&_Desk_pack_Patent", "MTX_Leto_Chair_&amp;_Desk_pack_Patent"} {
			if _, err := o.SpawnVehicle(a(id)); err == nil {
				t.Errorf("layout %d: a cargo of %q must be refused", l, id)
			}
			if _, err := o.SpawnVehiclePreview(a(id)); err == nil {
				t.Errorf("layout %d: the preview of a cargo of %q must be refused", l, id)
			}
		}
		if o.S.Dirty() {
			t.Fatalf("layout %d: a refused request must not change the save", l)
		}
		for id := range ampIDs {
			if _, err := o.SpawnVehiclePreview(a(id)); err != nil {
				t.Errorf("layout %d: the preview of a cargo of %s: %v", l, id, err)
			}
			veh, res := spawn(t, o, a(id))
			v := viewOf(t, o, veh)
			rows, _ := o.S.Query(`select template_id t, stack_size n from items where inventory_id=?`, v.cargo["id"])
			if len(rows) != 1 || rows[0]["t"] != id || rows[0]["n"] != int64(1) || res["complete"] != true {
				t.Errorf("layout %d: %s: the hold holds %v (%v)", l, id, rows, res["complete"])
			}
		}
		// the sink refuses by itself when the callers' check is skipped
		_, err := o.S.Mutate("probe", func(m *save.Mut) error { _, e := giveRowsInTx(m, 1, "A&B", []int64{1}, 0); return e })
		if err == nil {
			t.Errorf("layout %d: the sink took an unlisted id with an ampersand", l)
		}
	}
}
