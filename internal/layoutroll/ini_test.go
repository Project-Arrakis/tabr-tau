package layoutroll

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const sec = "[" + Section + "]"

// lineWith is a short stand-in for the layout line (the real one is 15 KB).
func lineWith(n string) string {
	list := `(Content="/Game/L00")`
	for i := 1; i < testLayouts; i++ {
		list += fmt.Sprintf(`,(Content="/Game/L%02d")`, i)
	}
	return Key + `=(("/Game/Maps/DD",(WorldLayoutsSettingsList=(` + list + `),WorldLayoutIndexInSingleplayer=` + n + `)))`
}

// testLayouts is how many layouts the stand-in line lists (the game's own list, and the built-in line, hold 18).
const testLayouts = 18

func TestTheBuiltInLineIsUsableForCounting(t *testing.T) {
	// the built-in line is never written (#1166); it is only counted when Game.ini has no line (knownLayouts)
	if !strings.HasPrefix(lineTemplate, Key+"=") || strings.ContainsAny(strings.TrimSpace(lineTemplate), "\r\n") {
		t.Fatal("the built-in line is not one line")
	}
	// the default in the template is DefaultIndex, and the layouts 0 to 11 are all in it
	if i, _, err := CurrentIndex(sec + "\n" + strings.TrimSpace(lineTemplate) + "\n"); err != nil || i != DefaultIndex {
		t.Fatalf("template reads as %d, %v", i, err)
	}
	for i := MinIndex; i <= MaxIndex; i++ {
		name := "DA_DeepDesert_1_Layout_" + fmt.Sprintf("%02d", i) + "."
		if !strings.Contains(lineTemplate, name) {
			t.Errorf("the built-in line has no data for layout %d", i)
		}
	}
}

func TestSetIndexWhenTheLineIsThere(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		in := "[Other]" + eol + "A=1" + eol + eol + sec + eol + "; a comment" + eol + lineWith("11") + eol + "Z=2" + eol + "[Tail]" + eol + "B=3" + eol
		got, err := SetIndex(in, 4)
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Replace(in, "WorldLayoutIndexInSingleplayer=11", "WorldLayoutIndexInSingleplayer=4", 1)
		if got != want {
			t.Fatalf("eol %q: got\n%q\nwant\n%q", eol, got, want)
		}
		if i, present, err := CurrentIndex(got); err != nil || !present || i != 4 {
			t.Fatalf("read back %d %v %v", i, present, err)
		}
	}
}

func TestSetIndexKeepsOddSpacingAndNoFinalLineEnd(t *testing.T) {
	in := "  " + sec + "  \r\n   " + Key + "  =  (X=1, WorldLayoutIndexInSingleplayer =   7 ,Y=2)  "
	got, err := SetIndex(in, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := "  " + sec + "  \r\n   " + Key + "  =  (X=1, WorldLayoutIndexInSingleplayer =   10 ,Y=2)  "
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if i, _, err := CurrentIndex(in); err != nil || i != 7 {
		t.Fatalf("current %d %v", i, err)
	}
}

func TestSetIndexRefusesWhenTheLineIsMissingAndWritesNothing(t *testing.T) {
	for name, in := range map[string]string{
		"empty file":                      "",
		"no section":                      "[A]\r\nx=1",
		"no section, LF":                  "[A]\nx=1\n",
		"the section without the line":    "[A]\nx=1\n" + sec + "\nother=2\n[B]\ny=3\n",
		"a header with no line end":       "[A]\nx=1\n" + sec,
		"the section twice, no line":      sec + "\nA=1\n[Mid]\nB=2\n" + sec + "\nC=3\n",
		"the line only under another one": "[/Script/Other.Thing]\n" + lineWith("2") + "\n",
	} {
		got, err := SetIndex(in, 3)
		if !errors.Is(err, errNoLine) || got != "" {
			t.Errorf("%s: want the refusal and no text, got %q, %v", name, got[:min(len(got), 60)], err)
		}
	}
	// what the refusal says: what is missing, that it is not added, and where to read how
	for _, want := range []string{Key, "does not add it", "docs/help/deep-desert-layout-roll.md", "The line in Game.ini"} {
		if !strings.Contains(errNoLine.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, errNoLine)
		}
	}
}

func TestTheSameKeyUnderAnotherSectionIsNotThisSetting(t *testing.T) {
	other := "[/Script/Other.Thing]\n" + lineWith("2") + "\n"
	in := other + sec + "\n" + lineWith("9") + "\n"
	got, err := SetIndex(in, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := other + sec + "\n" + lineWith("1") + "\n"
	if got != want {
		t.Fatal("the line under the other section changed or the wrong line was edited")
	}
	// only under another section: the layout line is not there, so nothing is written and the other line stays as it is
	if got, err := SetIndex(other, 1); !errors.Is(err, errNoLine) || got != "" {
		t.Fatalf("a line under another section was taken for this setting: %q, %v", got, err)
	}
	if i, present, _ := CurrentIndex(other); present || i != DefaultIndex {
		t.Fatalf("a line under another section counted: %d %v", i, present)
	}
}

func TestTheSectionWrittenTwiceHasTheLineEditedInTheOneThatHasIt(t *testing.T) {
	in := sec + "\nA=1\n[Mid]\nB=2\n" + sec + "\n" + lineWith("3") + "\n"
	got, err := SetIndex(in, 8)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(in, "=3)))", "=8)))", 1); got != want {
		t.Fatal("wrong edit")
	}
}

func TestSectionAndKeyAreMatchedWithoutRegardToCase(t *testing.T) {
	in := "[" + strings.ToLower(Section) + "]\n" + strings.ToUpper(Key[:2]) + Key[2:] + "=(WorldLayoutIndexInSingleplayer=4)\n"
	got, err := SetIndex(in, 5)
	if err != nil || !strings.Contains(got, "Singleplayer=5)") || strings.Count(got, "[") != 1 {
		t.Fatalf("%q %v", got, err)
	}
}

func TestFormsThatAreNotEditedAreRefused(t *testing.T) {
	for name, in := range map[string]string{
		"the key twice":               sec + "\n" + lineWith("1") + "\n" + lineWith("2") + "\n",
		"the key twice, two sections": sec + "\n" + lineWith("1") + "\n[X]\n" + sec + "\n" + lineWith("2") + "\n",
		"an ini operator":             sec + "\n+" + lineWith("1") + "\n",
		"no number":                   sec + "\n" + Key + "=(A=1)\n",
		"the number twice":            sec + "\n" + Key + "=(WorldLayoutIndexInSingleplayer=1,WorldLayoutIndexInSingleplayer=2)\n",
	} {
		if got, err := SetIndex(in, 3); err == nil || got != "" {
			t.Errorf("%s: no refusal (%q, %v)", name, got, err)
		}
		if _, _, err := CurrentIndex(in); err == nil {
			t.Errorf("%s: CurrentIndex gave no error", name)
		}
	}
	if _, err := SetIndex(sec+"\n", MaxIndex+1); err == nil {
		t.Error("12 was accepted")
	}
	if _, err := SetIndex(sec+"\n", -1); err == nil {
		t.Error("-1 was accepted")
	}
}

func TestCurrentIndexReadsLayoutsOutsideTheRollRange(t *testing.T) {
	if i, present, err := CurrentIndex(sec + "\n" + lineWith("16") + "\n"); err != nil || !present || i != 16 {
		t.Fatalf("%d %v %v", i, present, err)
	}
	if i, present, err := CurrentIndex(""); err != nil || present || i != DefaultIndex {
		t.Fatalf("%d %v %v", i, present, err)
	}
}

func TestPickIsVettedInRangeAndNeverTheCurrentLayout(t *testing.T) {
	all := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	for cur := -1; cur <= 17; cur++ {
		seen := map[int]bool{}
		for r := 0; r < 40; r++ {
			r := r
			got, err := Pick(cur, all, func(n int) int { return r % n })
			if err != nil || got < MinIndex || got > MaxIndex || got == cur {
				t.Fatalf("current %d: picked %d %v", cur, got, err)
			}
			seen[got] = true
		}
		want := MaxIndex - MinIndex + 1
		if cur >= MinIndex && cur <= MaxIndex {
			want--
		}
		if len(seen) != want {
			t.Fatalf("current %d: %d different picks, want %d", cur, len(seen), want)
		}
	}
	// a source that misbehaves still gives a vetted number
	for _, bad := range []int{-5, 99} {
		bad := bad
		if got, err := Pick(3, []int{9, 11}, func(int) int { return bad }); err != nil || (got != 9 && got != 11) {
			t.Fatalf("bad source %d gave %d %v", bad, got, err)
		}
	}
	// the real source
	for i := 0; i < 200; i++ {
		if got, err := Pick(5, []int{5, 9, 11}, Rand()); err != nil || (got != 9 && got != 11) {
			t.Fatalf("real source gave %d %v", got, err)
		}
	}
}

func TestPickNeverChoosesAnUnvettedLayoutAndNeverTheCurrentOne(t *testing.T) {
	vetted := []int{9, 11}
	for _, cur := range []int{0, 5, 8, 9, 11} {
		seen := map[int]bool{}
		for i := 0; i < 2000; i++ {
			got, err := Pick(cur, vetted, Rand())
			if err != nil {
				t.Fatal(err)
			}
			if got != 9 && got != 11 {
				t.Fatalf("current %d: picked %d, which is not vetted", cur, got)
			}
			if got == cur {
				t.Fatalf("picked the current layout %d", cur)
			}
			seen[got] = true
		}
		want := 2
		if cur == 9 || cur == 11 {
			want = 1
		}
		if len(seen) != want {
			t.Fatalf("current %d: %d different picks, want %d", cur, len(seen), want)
		}
	}
}

func TestPickWithNothingLeftIsAnErrorAndNeverCallsTheSource(t *testing.T) {
	for name, tc := range map[string]struct {
		cur int
		l   []int
	}{
		"empty list":                         {3, nil},
		"only the current layout":            {9, []int{9}},
		"the current layout repeated":        {9, []int{9, 9}},
		"only numbers the roll cannot write": {3, []int{12, 17, 99}},
	} {
		called := false
		if got, err := Pick(tc.cur, tc.l, func(int) int { called = true; return 0 }); err == nil || called {
			t.Errorf("%s: got %d, err %v, source called %v", name, got, err, called)
		}
	}
}
