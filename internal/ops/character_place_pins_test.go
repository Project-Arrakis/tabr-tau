package ops

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// Pins for the rule of #721 (a body that is not standing in the world is never moved or used as the place), from the code review of that change (#728). Tests only.

func actorStates(t *testing.T, o *Ops) string {
	t.Helper()
	rows, err := o.S.Query(`select id, state st from actors where id in (1,2,3) order by id`)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rows {
		out = append(out, fmt.Sprintf("%v=%v", r["id"], r["st"]))
	}
	return strings.Join(out, " ")
}

// 1. The sentence of a refusal names the body's state and both maps, in the right order, or the state alone when the body is on the player's map.
func TestTheRefusalOfANonStandingBodyNamesTheStateAndTheMaps(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, parkedBodySQL)} // the body is on Overland with state 1, the player on the Deep Desert
	_, err := o.Teleport(Args{"x": -300500.0, "y": -590500.0, "z": 1500.0, "map": "DeepDesert"})
	if err == nil || !errors.Is(err, apierr.ErrBadArgument) {
		t.Fatalf("want a refusal of kind bad argument: %v", err)
	}
	for _, want := range []string{"its state is 1", "the body is on Overland, the player on DeepDesert", "Nothing was changed"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the sentence lacks %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "the body is on DeepDesert") || strings.Contains(err.Error(), "the player on Overland") {
		t.Errorf("the two maps are the wrong way round: %v", err)
	}
	// on the player's own map the sentence gives the state and no map pair
	o = &Ops{S: testsave.PlayerWithSQL(t, `update actors set state=4 where id=2;`)}
	_, err = o.Teleport(Args{"x": 10.0, "y": 20.0, "z": 30.0})
	if err == nil || !strings.Contains(err.Error(), "its state is 4") || strings.Contains(err.Error(), "the body is on") || !strings.Contains(err.Error(), "Nothing was changed") {
		t.Errorf("a body on the player's map: the state and no map pair: %v", err)
	}
}

// 2. A body that stands and is on another map: the allowed move writes no state. Every actor's state is as it was, and the body's is 0.
func TestTheMoveOfAStandingBodyBetweenMapsWritesNoState(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, parkedStandingBodySQL)}
	before := actorStates(t, o)
	if _, err := o.Teleport(Args{"x": -300500.0, "y": -590500.0, "z": 1500.0, "map": "DeepDesert"}); err != nil {
		t.Fatal(err)
	}
	after := actorStates(t, o)
	if after != before {
		t.Errorf("the move changed a state:\n before %s\n after  %s", before, after)
	}
	if !strings.Contains(after, "2=0") {
		t.Errorf("the body's state after the move is 0: %s", after)
	}
}

// 3. A move into a hub with a body that is not standing takes the same path as any other and is refused, with nothing changed.
func TestAMoveIntoAHubWithANonStandingBodyIsRefused(t *testing.T) {
	arrival, ok := hubArrival("Arrakeen")
	if !ok {
		t.Fatal("the editor has an arrival point for Arrakeen")
	}
	for name, sql := range map[string]string{"on the player's map": bodyNotStandingSQL, "on another map": parkedBodySQL} {
		o := &Ops{S: testsave.PlayerWithSQL(t, sql)}
		beforeActors, beforeStates := characterActors(t, o), actorStates(t, o)
		_, err := o.Teleport(Args{"x": arrival.X, "y": arrival.Y, "z": arrival.Z, "map": "Arrakeen"})
		if err == nil || !errors.Is(err, apierr.ErrBadArgument) || !strings.Contains(err.Error(), "not standing in the world") || !strings.Contains(err.Error(), "Nothing was changed") {
			t.Errorf("%s: the hub move is refused with the sentence of the rule: %v", name, err)
		}
		if got := characterActors(t, o); got != beforeActors || actorStates(t, o) != beforeStates {
			t.Errorf("%s: a refusal changes nothing:\n before %s\n after  %s", name, beforeActors, got)
		}
		if o.S.Dirty() {
			t.Errorf("%s: a refusal leaves no pending edit", name)
		}
	}
}

// 4. A move between maps that waits for the game's file is held when the body's state is no longer 0 in the newer file (the state is one of the columns read inside the edit).
func TestAQueuedMoveBetweenMapsIsHeldWhenTheBodyIsNoLongerStanding(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := &Ops{S: testsave.PlayerWithSQL(t, parkedStandingBodySQL)}
	o.S.EnableJournal(filepath.Join(t.TempDir(), "pending.json"))
	if _, err := o.Teleport(Args{"x": -300500.0, "y": -590500.0, "z": 1500.0, "map": "DeepDesert"}); err != nil {
		t.Fatal(err)
	}
	gameChanges(t, o.S.Path, `update actors set state=1 where id=2`)
	mustBeHeld(t, o.S)
}

// 5. The table of the place reader: a negative state is not standing, and a body that is both on another map and not standing is the refusal without the "maps differ" way out,
// whichever map the player state is on.
func TestCharacterPlaceTreatsANegativeStateAndTheCombinedCasesAsNotStanding(t *testing.T) {
	cases := []struct {
		name, sql string
		parkedMap bool
		mapWant   string
	}{
		{"a negative state", `update actors set state=-1 where id=2;`, false, "HaggaBasin"},
		{"body on another map, not standing, player state on a third map", parkedBodySQL + `update actors set map='HaggaBasin' where id=3;`, false, "DeepDesert"},
		{"body on another map, not standing, player state with it", parkedBodySQL + `update actors set map='Overland' where id=3;`, false, "DeepDesert"},
	}
	for _, c := range cases {
		o := &Ops{S: testsave.PlayerWithSQL(t, c.sql)}
		p, err := o.player()
		if err != nil {
			t.Fatal(err)
		}
		cp, err := readCharacterPlace(o.S.One, p, true)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if cp.Parked == nil || cp.ParkedMap != c.parkedMap || cp.Map != c.mapWant || !strings.Contains(cp.Parked.Error(), "not standing in the world") {
			t.Errorf("%s: parked=%v parkedMap=%v map=%q, want a not-standing refusal, parkedMap=%v, map %q", c.name, cp.Parked, cp.ParkedMap, cp.Map, c.parkedMap, c.mapWant)
		}
	}
}
