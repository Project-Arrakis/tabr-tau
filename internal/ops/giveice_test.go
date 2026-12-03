package ops

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// Ice (#1392): the Give currency drop-down gives Ice as the item ProcessedIce through the existing Give item request ({template_id, quantity}, no inventory, no grade), and there is no
// Ice write of its own. These tests send that request and check what the give path does with it: the stack split at 5,000, the slot and volume limits, the refusal when nothing fits,
// and the put-back of a queued give. The fixture's backpack (inventory 1) has 5 slots, the Solari in slot 0 and a Knife in slot 1, so 3 are free.

const ice = "ProcessedIce"

func iceStacks(t *testing.T, o *Ops) string {
	t.Helper()
	rows, err := o.S.Query(`select stack_size from items where template_id=? order by position_index`, ice)
	if err != nil {
		t.Fatal(err)
	}
	var sizes []int64
	for _, r := range rows {
		sizes = append(sizes, r["stack_size"].(int64))
	}
	return fmt.Sprint(sizes)
}

// giveIce is the request the page sends for the Ice entry of the drop-down.
func giveIce(o *Ops, qty float64) (map[string]any, error) {
	r, err := o.GiveItem(Args{"template_id": ice, "quantity": qty})
	if err != nil {
		return nil, err
	}
	return r.(map[string]any), nil
}

func iceRowSQL(id, slot, size int64) string {
	return fmt.Sprintf(`insert into items(id, inventory_id, stack_size, position_index, template_id, stats) values (%d, 1, %d, %d, '%s', '{}');`, id, size, slot, ice)
}

func TestIceIsGivenAsProcessedIceStacksSplitAtFiveThousand(t *testing.T) {
	o := &Ops{S: testsave.Player(t)}
	before := rowsExcept(t, o, ice)
	r, err := giveIce(o, 12000)
	if err != nil {
		t.Fatal(err)
	}
	if r["requested"] != int64(12000) || r["given"] != int64(12000) || r["reason"] != "" || r["limit"] != "" || r["stacks"] != 3 {
		t.Fatalf("the answer: %v", r)
	}
	if got := iceStacks(t, o); got != "[5000 5000 2000]" {
		t.Fatalf("stacks %s", got)
	}
	p, perr := o.player()
	if perr != nil {
		t.Fatal(perr)
	}
	if got := o.processedIce(p); got != 12000 {
		t.Fatalf("the summary counts %d", got)
	}
	// the Solari in the wallet and in the backpack are untouched: nothing but the new item rows changed
	if rowsExcept(t, o, ice) != before {
		t.Fatal("something else changed")
	}
	if n := countWhere(t, o, `select count(*) n from player_virtual_currency_balances`); n != 0 {
		t.Fatalf("Ice wrote %d wallet rows", n)
	}
	assertDBSound(t, o)
}

func TestIceFillsTheStackThatIsThereBeforeMakingANewOne(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, iceRowSQL(20, 2, 4000))}
	r, err := giveIce(o, 3000)
	if err != nil {
		t.Fatal(err)
	}
	if r["given"] != int64(3000) || r["stacks"] != 1 {
		t.Fatalf("the answer: %v", r)
	}
	if got := iceStacks(t, o); got != "[5000 2000]" {
		t.Fatalf("stacks %s", got)
	}
	assertDBSound(t, o)
}

func TestIceThatFitsOnlyInPartIsGivenAsFarAsItGoesAndSaysWhy(t *testing.T) {
	o := &Ops{S: testsave.Player(t)} // three free slots take 15,000
	r, err := giveIce(o, 20000)
	if err != nil {
		t.Fatal(err)
	}
	if r["requested"] != int64(20000) || r["given"] != int64(15000) || r["limit"] != "slots" || r["reason"] != "the backpack is full" {
		t.Fatalf("the answer: %v", r)
	}
	if got := iceStacks(t, o); got != "[5000 5000 5000]" {
		t.Fatalf("stacks %s", got)
	}
}

func TestIceIsRefusedWhenNothingFitsAndWritesNothing(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, `update inventories set max_item_count=2 where id=1;`)}
	before := rowsExcept(t, o, ice)
	_, err := giveIce(o, 100)
	if !isNoRoom(err) || !strings.Contains(err.Error(), "Nothing was given") || !strings.Contains(err.Error(), "full") {
		t.Fatalf("the person is told why: %v", err)
	}
	if o.S.Dirty() || rowsExcept(t, o, ice) != before || iceStacks(t, o) != "[]" {
		t.Fatal("a refused give leaves nothing behind")
	}
	// a full stack that is there does not help either
	o2 := &Ops{S: testsave.PlayerWithSQL(t, `update inventories set max_item_count=3 where id=1;`+iceRowSQL(20, 2, 5000))}
	if _, err := giveIce(o2, 1); !isNoRoom(err) || o2.S.Dirty() {
		t.Fatalf("%v dirty=%v", err, o2.S.Dirty())
	}
}

// ProcessedIce has a unit volume of 0.001 in the game's tables: a backpack with room for 5 volume takes 5,000 units and no more.
func TestIceStopsAtTheVolumeLimitAndSaysWhy(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, `update inventories set max_item_count=0, max_item_volume=5.0 where id=1; delete from items where inventory_id=1;`)}
	r, err := giveIce(o, 12000)
	if err != nil {
		t.Fatal(err)
	}
	if r["given"] != int64(5000) || r["requested"] != int64(12000) || r["limit"] != "volume" || r["volumeChecked"] != true {
		t.Fatalf("the answer: %v", r)
	}
}

func TestIceAmountsAreChecked(t *testing.T) {
	o := &Ops{S: testsave.Player(t)}
	for _, q := range []float64{0, -1, 1_000_001, 1.5} {
		if _, err := giveIce(o, q); err == nil {
			t.Fatalf("amount %v was accepted", q)
		}
	}
	if o.S.Dirty() || iceStacks(t, o) != "[]" {
		t.Fatal("a refused amount wrote something")
	}
}

// One edit, one line in the write log, and a queued give is held when the game used a slot and put back whole when the editor starts again (the held-queue rules of every give).
func TestAnIceGiveIsOneEditAndItsQueuedCopyIsHeldOrPutBackLikeAnyGive(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := &Ops{S: testsave.Player(t)}
	o.S.EnableJournal(filepath.Join(t.TempDir(), "pending.json"))
	if _, err := giveIce(o, 20000); err != nil {
		t.Fatal(err)
	}
	want := "Give 15,000 of 20,000 x Processed Ice (grade 0)"
	if p := o.S.Pending(); len(p) != 1 || p[0] != want {
		t.Fatalf("pending: %v", p)
	}
	gameChanges(t, o.S.Path, `insert into items(id, inventory_id, stack_size, position_index, template_id, stats) values (30, 1, 1, 2, 'Rifle', '{}')`)
	mustBeHeld(t, o.S)

	// put back whole when the editor starts again with the queue still waiting
	s1 := testsave.Player(t)
	jp := filepath.Join(t.TempDir(), "pending2.json")
	s1.EnableJournal(jp)
	if _, err := giveIce(&Ops{S: s1}, 12000); err != nil {
		t.Fatal(err)
	}
	pending := s1.Pending()
	s1.Close()
	s2, err := save.Open(s1.Path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s2.Close)
	s2.EnableJournal(jp)
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 1 || len(r.Conflicts) != 0 {
		t.Fatalf("put back whole: %+v %v", r, err)
	}
	o2 := &Ops{S: s2}
	if got := iceStacks(t, o2); got != "[5000 5000 2000]" {
		t.Fatalf("%s", got)
	}
	if got := s2.Pending(); len(got) != 1 || got[0] != pending[0] {
		t.Fatalf("the same edit is pending again: %v", got)
	}
	assertDBSound(t, o2)
}
