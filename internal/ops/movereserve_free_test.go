package ops

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The words for the free volume of a box (#1251): never a negative number, and a box with no volume limit told apart by saying nothing about volume.
func TestVolumeFreePhrase(t *testing.T) {
	for _, c := range []struct {
		name        string
		limit, used float64
		want        string
	}{
		{"room left", 100, 30, "70.0 volume free"},
		{"empty box", 50000, 0, "50000.0 volume free"},
		{"full to the digit", 100, 100, "0.0 volume free"},
		{"a float step over the limit is full, not negative", 50000, math.Nextafter(50000, math.Inf(1)), "0.0 volume free"},
		{"a float hair over, inside the slack", 50000, 50000 + 1e-9, "0.0 volume free"},
		{"just inside the slack of the read back", 1000, 1000 * (1 + 0.99e-11), "0.0 volume free"},
		{"just past the slack", 1000, 1000 * (1 + 1.5e-11), "over its volume limit by 0.0"},
		{"over by a whole 30", 10, 40, "over its volume limit by 30.0"},
		{"no limit recorded", 0, 1e9, ""},
		{"a limit below 0 is no limit either", -1, 5, ""},
	} {
		got := volumeFreePhrase(c.limit, c.used)
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if strings.Contains(got, "-") {
			t.Errorf("%s: %q holds a minus sign", c.name, got)
		}
	}
}

var negativeFree = regexp.MustCompile(`-\d+(\.\d+)? volume|and -\d|-0\.0`)

// A box that already holds more than its volume limit: the refusal says so instead of a negative free volume ("-30.0 volume free").
func TestMoveReserveRefusalOfABoxOverItsLimitHasNoNegativeVolume(t *testing.T) {
	stone, ok := catalog.Volume("Stone")
	if !ok {
		t.Fatal("the catalog has no volume for Stone: this test needs it")
	}
	// Box A holds 40 Stone (item 9001) and has a limit of 1: over by 40*stone-1. Box B has a limit of 10 and nothing in it: no stack fits there either.
	o := &Ops{S: testsave.PlayerWithSQL(t, moveWorld(10, 10, 1, 10))}
	before := itemsSnapshot(t, o)
	_, err := o.PreviewMoveReserve(boxAB, MoveReserveOptions{})
	refusedWith(t, err, apierr.ErrNoRoom, "does not fit")
	for _, w := range []string{fmt.Sprintf(`"Box A" has 9 slots free and over its volume limit by %s`, fmtVol(40*stone-1)), `"Box B" has 10 slots free and 10.0 volume free`} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("the refusal lacks %q: %v", w, err)
		}
	}
	if negativeFree.MatchString(err.Error()) {
		t.Errorf("the refusal holds a negative free volume: %v", err)
	}
	if itemsSnapshot(t, o) != before || len(o.S.Ops()) != 0 {
		t.Fatal("a refusal changed the save")
	}
}

func freeSummary(t *testing.T, r map[string]any) string {
	t.Helper()
	s, ok := r["summary"].([]string)
	if !ok {
		t.Fatalf("no summary: %v", r["summary"])
	}
	return strings.Join(s, "\n")
}

// The summary of a preview and of a move says what each box has free by volume: 0 for a box an exact fill leaves full, "over its volume limit by N" for one that holds more than its
// limit and took nothing with a volume, and nothing about volume for a box with no volume limit (#1251).
func TestMoveReserveSummarySaysTheFreeVolumeOfEveryBox(t *testing.T) {
	ore, _ := catalog.Volume("ScrapMetal")
	stone, _ := catalog.Volume("Stone")
	knife, _ := catalog.Volume("CopperBar")
	reserve := 300*ore + knife + 500*stone + 250*stone + 7*2.5
	line := func(summary, box string) string {
		for _, l := range strings.Split(summary, "\n") {
			if strings.HasPrefix(l, fmt.Sprintf("Box %q ", box)) {
				return l
			}
		}
		t.Fatalf("no line for %s in %q", box, summary)
		return ""
	}
	t.Run("an exact fill leaves 0 free, not nothing", func(t *testing.T) {
		// only Box B is named: empty, with exactly the volume of the Reserve (the sum is made in another order than the plan's: it can come out a hair over)
		for _, limit := range []float64{reserve, math.Nextafter(reserve, 0), 300*ore + 500*stone + 250*stone + 7*2.5 + knife} {
			o := &Ops{S: testsave.PlayerWithSQL(t, moveWorld(10, 10, 1000, limit))}
			for _, step := range []string{"preview", "move"} {
				r := movePreview(t, o, []string{"Box B"}, MoveReserveOptions{})
				if step == "move" {
					r = moveApply(t, o, []string{"Box B"}, MoveReserveOptions{})
				}
				name := step
				l := line(freeSummary(t, r), "Box B")
				if !strings.Contains(l, "0.0 volume free") {
					t.Errorf("%s, limit %v: nothing about the volume: %s", name, limit, l)
				}
				if negativeFree.MatchString(l) {
					t.Errorf("%s, limit %v: a negative free volume: %s", name, limit, l)
				}
			}
		}
	})
	t.Run("a box over its limit that takes nothing says by how much", func(t *testing.T) {
		// Box A (40 Stone in it, limit 1) is over; the stacks with a volume all go to Box B
		o := &Ops{S: testsave.PlayerWithSQL(t, moveWorld(10, 10, 1, bigVol))}
		for _, step := range []string{"preview", "move"} {
			r := movePreview(t, o, boxAB, MoveReserveOptions{})
			if step == "move" {
				r = moveApply(t, o, boxAB, MoveReserveOptions{})
			}
			name := step
			l := line(freeSummary(t, r), "Box A")
			if !strings.Contains(l, fmt.Sprintf("slots free and the box is over its volume limit by %s.", fmtVol(40*stone-1))) {
				t.Errorf("%s: the summary of the box over its limit: %s", name, l)
			}
			if negativeFree.MatchString(l) {
				t.Errorf("%s: a negative free volume: %s", name, l)
			}
		}
	})
	t.Run("a box with no volume limit says nothing about volume", func(t *testing.T) {
		o := &Ops{S: testsave.PlayerWithSQL(t, moveWorld(10, 10, 0, bigVol))}
		for _, step := range []string{"preview", "move"} {
			r := movePreview(t, o, boxAB, MoveReserveOptions{})
			if step == "move" {
				r = moveApply(t, o, boxAB, MoveReserveOptions{})
			}
			name := step
			l := line(freeSummary(t, r), "Box A")
			if strings.Contains(l, "volume") || strings.Contains(l, "limit") {
				t.Errorf("%s: a box with no limit speaks of volume: %s", name, l)
			}
			if !strings.Contains(l, "slots free.") {
				t.Errorf("%s: the slots are missing: %s", name, l)
			}
		}
	})
}

// The plan's slack from above (#1253): a rule that is looser than planVolumeTolerance, up to three times as loose, must fail here. Each row is a single stack of 1,000 units that
// leaves the box over a limit of 1,000 by the given part of the limit (a relative excess); the rows before it fit, the ones after it do not. The read back's own rule is pinned too, and
// the plan is checked to be inside it.
func TestPlanSlackIsPinnedFromAbove(t *testing.T) {
	if !(planVolumeTolerance < volumeTolerance) {
		t.Fatalf("the plan's slack %g must be inside the read back's %g", planVolumeTolerance, volumeTolerance)
	}
	const limit, n = 1000.0, int64(1000)
	for _, c := range []struct {
		name   string
		excess float64 // over the limit, as a part of it
		plan   bool    // the plan takes the stack
		back   bool    // the read back accepts the box
	}{
		{"exact fit", 0, true, true},
		{"one float step over", 2.3e-16, true, true},
		{"5e-12 over", 5e-12, true, true},
		{"just inside the plan's slack", 8.9e-12, true, true},
		{"between the plan's slack and the read back's", 9.5e-12, false, true},
		{"the read back's slack, a hair inside", 9.99e-12, false, true},
		{"1.5e-11 over", 1.5e-11, false, false},
		{"3e-11 over (a rule three times as loose takes it)", 3e-11, false, false},
		{"one smallest unit (0.001) over", 1e-6, false, false},
	} {
		unit := limit * (1 + c.excess) / float64(n)
		if got := stackFitsByVolume(limit, 0, unit, n); got != c.plan {
			t.Errorf("%s: the plan says %v, want %v", c.name, got, c.plan)
		}
		if got := volumeWithinLimit(limit, unit*float64(n)); got != c.back {
			t.Errorf("%s: the read back says %v, want %v", c.name, got, c.back)
		}
		if c.plan && !c.back {
			t.Errorf("%s: the row expects the plan to take what the read back refuses", c.name)
		}
	}
	// the same at the other end of the limits seen and with what is already in the box
	for _, lim := range []float64{0.5, 100, 50000, 5e6} {
		used := lim / 2
		for _, c := range []struct {
			excess float64
			want   bool
		}{{0, true}, {8e-12, true}, {1.2e-11, false}, {3e-11, false}} {
			unit := (lim*(1+c.excess) - used) / 500
			if got := stackFitsByVolume(lim, used, unit, 500); got != c.want {
				t.Errorf("limit %g, excess %g: %v, want %v", lim, c.excess, got, c.want)
			}
		}
	}
	// zero and the cases that do not limit
	if !stackFitsByVolume(limit, 0, 1, 0) || !stackFitsByVolume(limit, 5000, 1, 0) {
		t.Error("a stack of no units fits any box")
	}
	if !stackFitsByVolume(0, 1e9, 125, 1000) || !stackFitsByVolume(limit, 5000, 0, 1000) {
		t.Error("no limit and no volume do not limit")
	}
	if stackFitsByVolume(limit, limit, 0.001, 1) {
		t.Error("a full box took a stack of one smallest unit")
	}
}

// The edge of the slack through the whole move (#1253): the sum the plan makes stack by stack comes out a hair inside its slack and the sum the read back makes (unit times total
// of the group) a hair past its own, so the plan used to take the box and the read back refused the whole edit as a conflict, although the second box was free. Now the plan refuses
// the box, so the stacks go to the second box, or the move is refused as no room, and nothing is ever written that the read back refuses. Made-up numbers: the item table cannot give
// an own volume tuned to this.
func TestMoveReserveEdgeOfTheSlackPlanAndReadBackAgree(t *testing.T) {
	const own = 0.58004640371809757
	sizes := []int64{245, 421, 455, 210, 195, 198}
	var rows []string
	var plan, total float64
	for i, n := range sizes {
		rows = append(rows, fmt.Sprintf("(%d,12,%d,%d,'Stone',0,1,'{}',0,%.17g)", 8400+i, n, i, own))
		plan += own * float64(n)
		total += float64(n)
	}
	// the numbers of the made-up save: the plan's sum is inside its old slack and the read back's is not
	if !volumeWithin(1000, plan, volumeTolerance) {
		t.Fatalf("the made-up save no longer shows the problem: the plan's sum %.17g is past even the read back's slack", plan)
	}
	if back := own * total; volumeWithinLimit(1000, back) {
		t.Fatalf("the made-up save no longer shows the problem: the read back's sum %.17g is inside its slack", back)
	}
	extra := `delete from items where id=9001 or inventory_id=12;
		insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level,volume_override) values ` + strings.Join(rows, ",") + ";"
	t.Run("only Box A: refused as no room, nothing changed", func(t *testing.T) {
		o := &Ops{S: testsave.PlayerWithSQL(t, moveWorld(10, 10, 1000, bigVol)+extra)}
		before := itemsSnapshot(t, o)
		_, err := o.PreviewMoveReserve([]string{"Box A"}, MoveReserveOptions{})
		refusedWith(t, err, apierr.ErrNoRoom, "does not fit")
		if !IsMoveNoRoom(err) || itemsSnapshot(t, o) != before || len(o.S.Ops()) != 0 {
			t.Fatalf("no room: refused, nothing changed: %v", err)
		}
	})
	t.Run("Box B named too: the last stack goes to Box B and the read back is content", func(t *testing.T) {
		o := &Ops{S: testsave.PlayerWithSQL(t, moveWorld(10, 10, 1000, bigVol)+extra)}
		moveApply(t, o, boxAB, MoveReserveOptions{})
		for i := range sizes {
			want := int64(7003) // the first five fit Box A by the plan and by the read back; the sixth would leave it past the edge of the slack
			if i == len(sizes)-1 {
				want = 7004
			}
			if inv, _ := where(t, o, int64(8400+i)); inv != want {
				t.Fatalf("stack %d is in inventory %d, want %d", i, inv, want)
			}
		}
	})
}
