package ops

import (
	"encoding/json"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The game's arrival points and the Deep Desert taxi standing points that were computed from level data and never seen in use are marked in the list of places, so the page can say
// "not yet confirmed in the game" (#617, D7-2). A point seen in use, a base, a vehicle and a respawn point carry no mark.
func TestPlacesNeverSeenInUseAreMarkedUnconfirmed(t *testing.T) {
	_, d := namedPlacesOf(t, placesOps(t), "", "")
	want := map[string]bool{
		"Pinnacle Station Tradepost": false, // observed in a log
		"Griffin's Reach Tradepost":  true,  // computed from level data, never seen
		"Arrakeen Taxi Service":      false,
		"Harko Village Taxi Service": false,
		"Red Runner #802":            false,
		"Spice Camp #602":            false,
	}
	seen := 0
	for _, x := range d {
		if w, ok := want[x.Label]; ok {
			seen++
			if x.Unconfirmed != w {
				t.Errorf("%s: unconfirmed = %v, want %v", x.Label, x.Unconfirmed, w)
			}
		}
	}
	if seen != len(want) {
		t.Fatalf("found %d of the %d places the test names: %v", seen, len(want), labelsOf(d))
	}
}

func TestDeepDesertTaxiPointsFromLevelDataAreMarkedUnconfirmed(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, teleportWorld+teleportDeepDesert)}
	d := destinationsOn(t, o, "DeepDesert")["destinations"].([]Destination)
	n := 0
	for _, x := range d {
		switch x.Group {
		case groupTaxi:
			if x.Map != "" {
				if x.Unconfirmed {
					t.Errorf("a hub's arrival point was seen in use: %s", x.Label)
				}
				continue
			}
			n++
			if !x.Unconfirmed {
				t.Errorf("a Deep Desert taxi point computed from level data is not marked: %s", x.Label)
			}
		default:
			if x.Unconfirmed {
				t.Errorf("only arrival and standing points are marked: %s", x.Label)
			}
		}
	}
	if n != 3 {
		t.Errorf("three Deep Desert taxi points, got %d", n)
	}
}

// The mark is in the JSON the page reads, and only when set.
func TestUnconfirmedIsInTheAnswerOnlyWhenSet(t *testing.T) {
	b, err := json.Marshal(Destination{Label: "a"})
	if err != nil || string(b) == "" {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if _, has := m["unconfirmed"]; has {
		t.Errorf("a confirmed place has no unconfirmed key: %s", b)
	}
	b, _ = json.Marshal(Destination{Label: "a", Unconfirmed: true})
	_ = json.Unmarshal(b, &m)
	if m["unconfirmed"] != true {
		t.Errorf("an unconfirmed place says so: %s", b)
	}
}
