package ops

import (
	"math"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The Saved map's map chooser (#1489): one drop-down of the maps the page can show, in a fixed order, that opens on the map the character is on (the controller's, #699) when the chooser
// lists it. The map of the far north has its own picture and the game's frame; a map with no picture is drawn on a plain grid whose frame comes from what the save holds on the map.

const onPolarSQL = `update actors set map='PolarCap_1', location_x=120000.0, location_y=-140000.0, location_z=10.0 where id in (1,2,3);
insert into markers(marker_hash_id,dimension_index,map_name,marker_type,x,y,z) values
  (51,0,'PolarCap_1','AzuritePickup',100000,-100000,0),
  (52,0,'PolarCap_1','EnemyCamp',-150000,80000,0);
insert into player_markers(player_id,marker_hash_id,dimension_index,map_name,discovery_level,discovery_method) values (1,51,0,'PolarCap_1',3,1);`

func chooserKeys(t *testing.T, m map[string]any) string {
	t.Helper()
	var got []string
	for _, mp := range m["maps"].([]map[string]any) {
		got = append(got, mp["key"].(string)+"="+mp["label"].(string))
	}
	return strings.Join(got, ",")
}

func TestChooserListsExactlyTheMapsThatWorkInTheOrderOfTheIssue(t *testing.T) {
	eachLayout(t, func(t *testing.T, l testsave.Layout) {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, mineWorld)}
		for _, key := range []string{"HaggaBasin", "PolarCap_1", "nonsense", ""} {
			r, err := o.LiveMap(key)
			if err != nil {
				t.Fatal(err)
			}
			// the Overmap is not in it: the save keeps nothing for it that the page can draw (see chooserOrder)
			if got := chooserKeys(t, r.(map[string]any)); got != "HarkoVillage=Harko Village,Arrakeen=Arrakeen,DeepDesert=The Deep Desert,HaggaBasin=Hagga Basin,PolarCap_1=Polar Cap" {
				t.Fatalf("%q: the chooser is %v", key, got)
			}
		}
	})
}

func TestACharacterOnPolarCapOpensOnItWithItsOwnPictureAndTheGamesFrame(t *testing.T) {
	eachLayout(t, func(t *testing.T, l testsave.Layout) {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, mineWorld+onPolarSQL)}
		r, err := o.LiveMapFollowing("HaggaBasin", true)
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]any)
		cfg := m["config"].(mapConfig)
		// the frame is the game's own and fixed (not worked out from the markers), the picture is the one of the far north
		want := mapConfig{Key: "PolarCap_1", Label: "Polar Cap", Image: "/maps/sink-basin.png", Width: 4096, Height: 4096, MinX: -203200, MaxX: 203200, MinY: -203200, MaxY: 203200}
		if cfg != want {
			t.Fatalf("config: %+v, want %+v", cfg, want)
		}
		for _, p := range [][2]float64{{120000, -140000}, {100000, -100000}, {-150000, 80000}} {
			if p[0] <= cfg.MinX || p[0] >= cfg.MaxX || p[1] <= cfg.MinY || p[1] >= cfg.MaxY {
				t.Errorf("%v is outside the frame %+v", p, cfg)
			}
		}
		ch, ok := m["character"].(map[string]any)
		if !ok || ch["x"].(float64) != 120000 {
			t.Fatalf("the character is on Polar Cap: %v", m["character"])
		}
		if mk := m["markers"].([]map[string]any); len(mk) != 2 {
			t.Errorf("the two markers of the map: %v", mk)
		}
		here := m["here"].(map[string]any)
		if here["map"] != "PolarCap_1" || here["listed"] != true || here["label"] != "Polar Cap" {
			t.Errorf("here: %v", here)
		}
		// a person who chose a map keeps it: without "follow" the key is the map shown
		r, _ = o.LiveMapFollowing("HaggaBasin", false)
		if k := r.(map[string]any)["config"].(mapConfig).Key; k != "HaggaBasin" {
			t.Errorf("without follow the chosen map is shown, got %s", k)
		}
		if r.(map[string]any)["character"] != nil {
			t.Errorf("the character is not on the Hagga Basin")
		}
		// the map can be asked for by its key too, and the frame is the same
		r, _ = o.LiveMap("PolarCap_1")
		if got := r.(map[string]any)["config"].(mapConfig); got != cfg {
			t.Errorf("same frame by key: %+v vs %+v", got, cfg)
		}
		// display only: travel (teleport.go) still reads liveMaps, which has two maps
		if len(liveMaps) != 2 {
			t.Errorf("liveMaps is the travel list: %v", liveMaps)
		}
	})
}

// A map added later with no picture keeps the plain grid of #1489: no fixed frame, so the frame is the square around what the save holds on it, snapped outward to whole kilometres.
func TestAMapWithNoPictureStillGetsAFrameFromWhatTheSaveHolds(t *testing.T) {
	old := unpicturedMaps
	unpicturedMaps = []mapConfig{{Key: "NoPicture_1", Label: "No Picture", Width: 4096, Height: 4096}}
	defer func() { unpicturedMaps = old }()
	eachLayout(t, func(t *testing.T, l testsave.Layout) {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, mineWorld+`insert into markers(marker_hash_id,dimension_index,map_name,marker_type,x,y,z) values
  (61,0,'NoPicture_1','AzuritePickup',100000,-300000,0), (62,0,'NoPicture_1','EnemyCamp',-250000,80000,0);`)}
		r, err := o.LiveMap("NoPicture_1")
		if err != nil {
			t.Fatal(err)
		}
		cfg := r.(map[string]any)["config"].(mapConfig)
		if cfg.Image != "" || cfg.Width != cfg.Height || cfg.MaxX-cfg.MinX != cfg.MaxY-cfg.MinY || cfg.MaxX <= cfg.MinX {
			t.Fatalf("a square frame and no picture: %+v", cfg)
		}
		for _, p := range [][2]float64{{100000, -300000}, {-250000, 80000}} {
			if p[0] <= cfg.MinX || p[0] >= cfg.MaxX || p[1] <= cfg.MinY || p[1] >= cfg.MaxY {
				t.Errorf("%v is outside the frame %+v", p, cfg)
			}
		}
	})
}

func TestACharacterOnAMapTheChooserHasNoneForKeepsTheLastChoiceAndIsToldSo(t *testing.T) {
	eachLayout(t, func(t *testing.T, l testsave.Layout) {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, mineWorld+`update actors set map='Overland' where id in (1,2,3);`)}
		for key, want := range map[string]string{"": "HaggaBasin", "DeepDesert": "DeepDesert", "nonsense": "HaggaBasin"} {
			r, err := o.LiveMapFollowing(key, true)
			if err != nil {
				t.Fatal(err)
			}
			m := r.(map[string]any)
			if k := m["config"].(mapConfig).Key; k != want {
				t.Errorf("last choice %q: shows %s, want %s", key, k, want)
			}
			here := m["here"].(map[string]any)
			if here["map"] != "Overland" || here["listed"] != false || here["label"] != "the overmap" {
				t.Errorf("here: %v", here)
			}
		}
	})
}

func TestACharacterOnAChooserMapOpensOnItWhateverTheLastChoiceWas(t *testing.T) {
	eachLayout(t, func(t *testing.T, l testsave.Layout) {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, mineWorld)} // the character stands on the Hagga Basin
		r, _ := o.LiveMapFollowing("Arrakeen", true)
		if k := r.(map[string]any)["config"].(mapConfig).Key; k != "HaggaBasin" {
			t.Errorf("follows the character: %s", k)
		}
		if h := r.(map[string]any)["here"].(map[string]any); h["listed"] != true || h["map"] != "HaggaBasin" {
			t.Errorf("here: %v", h)
		}
	})
}

// Every key of the chooser is a map of the Saved map, with its configuration's own label: a key with no configuration would open the Hagga Basin (findMap's fallback) under another map's name.
func TestEveryChooserKeyIsAMapOfTheSavedMapAndTakesItsLabel(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range chooserOrder {
		m, ok := mapByKey(k)
		if !ok || m.Key != k || findMap(k).Key != k {
			t.Errorf("chooser key %q has no map configuration of its own", k)
		}
		if l, listed := chooserLabel(k); !listed || l != m.Label || l == "" {
			t.Errorf("chooser key %q: label %q, configuration label %q", k, l, m.Label)
		}
		if seen[k] {
			t.Errorf("chooser key %q is listed twice", k)
		}
		seen[k] = true
	}
	if _, listed := chooserLabel("Overland"); listed {
		t.Error("the Overmap is not in the chooser")
	}
}

// A key the Saved map does not know opens the Hagga Basin (a request is never refused, and the page's last choice may be stale); it is the one place this fallback is meant, the chooser's own keys never use it.
func TestAnUnknownMapKeyOpensTheHaggaBasinAndOnlyThere(t *testing.T) {
	for _, k := range []string{"", "nonsense", "polarcap_1", "PolarCap_1 "} {
		if _, ok := mapByKey(k); ok {
			t.Errorf("%q is not a map of the Saved map", k)
		}
		if findMap(k).Key != "HaggaBasin" {
			t.Errorf("%q: findMap gives %s", k, findMap(k).Key)
		}
	}
	for _, k := range chooserOrder {
		if _, ok := mapByKey(k); !ok {
			t.Errorf("%q is a chooser key and must be found", k)
		}
	}
}

// The frame built for a map with no picture holds every point it was built from, however the snap of the centre falls (a centre moved by up to 250 m must not push a point out).
func TestFrameOfPointsHoldsEveryPointItWasBuiltFrom(t *testing.T) {
	cases := map[string][][2]float64{
		"no point":                      nil,
		"one point":                     {{123456, -654321}},
		"the reproduced case":           {{-15900, 0}, {165900, 0}},
		"the same on the other axis":    {{0, -15900}, {0, 165900}},
		"both axes":                     {{-15900, -15900}, {165900, 165900}},
		"a snap that falls the other":   {{-65900, 0}, {115900, 0}},
		"far apart":                     {{-1900000, 40000}, {2100000, -90000}},
		"just under the 1 km minimum":   {{-49900, 0}, {49900, 0}},
		"a centre on a snap boundary":   {{0, 0}, {150000, 150000}},
		"on a half kilometre":           {{-50000, -50000}, {50000, 50000}},
		"negative everywhere":           {{-300001, -300001}, {-12345, -999999}},
		"a span that is exactly a size": {{0, 0}, {181818.18, 0}},
	}
	for name, pts := range cases {
		cfg := frameOfPoints(mapConfig{Key: "X", Width: 4096, Height: 4096}, pts)
		if !(cfg.MaxX > cfg.MinX) || cfg.MaxX-cfg.MinX != cfg.MaxY-cfg.MinY {
			t.Errorf("%s: the frame is not a square: %+v", name, cfg)
		}
		for _, p := range pts {
			if p[0] < cfg.MinX || p[0] > cfg.MaxX || p[1] < cfg.MinY || p[1] > cfg.MaxY {
				t.Errorf("%s: %v is outside the frame x %v..%v, y %v..%v", name, p, cfg.MinX, cfg.MaxX, cfg.MinY, cfg.MaxY)
			}
		}
		for _, v := range []float64{cfg.MinX, cfg.MaxX, cfg.MinY, cfg.MaxY} {
			if math.Mod(v, 50000) != 0 {
				t.Errorf("%s: %v is not on a half kilometre", name, v)
			}
		}
	}
}

// A number that is not a position (not finite) is no point: it cannot size a frame, and the frame of the others stays a frame (a NaN or infinite one could not be written as JSON at all).
func TestAPointThatIsNotFiniteIsSkipped(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, ok := pointOf(map[string]any{"x": bad, "y": 1.0}); ok {
			t.Errorf("x=%v is not a point", bad)
		}
		if _, ok := pointOf(map[string]any{"x": 1.0, "y": bad}); ok {
			t.Errorf("y=%v is not a point", bad)
		}
	}
	if q, ok := pointOf(map[string]any{"x": int64(5), "y": 2.5}); !ok || q != [2]float64{5, 2.5} {
		t.Errorf("a finite pair is a point: %v %v", q, ok)
	}
}

// The map name the save gives is shown by the page as text; here it comes through as the label of the line, whole and unchanged (the page escapes it: web-tests/livemap-chooser-1489.test.mjs).
func TestAHostileMapNameFromTheSaveIsOnlyTheLabelOfTheHereLine(t *testing.T) {
	const hostile = `<img src=x onerror=alert(1)>'"&`
	eachLayout(t, func(t *testing.T, l testsave.Layout) {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, mineWorld+`update actors set map='<img src=x onerror=alert(1)>''"&' where id in (1,2,3);`)}
		r, err := o.LiveMapFollowing("DeepDesert", true)
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]any)
		here := m["here"].(map[string]any)
		if here["label"] != hostile || here["listed"] != false || here["map"] != hostile {
			t.Errorf("here: %v", here)
		}
		if k := m["config"].(mapConfig).Key; k != "DeepDesert" {
			t.Errorf("the last choice is kept: %s", k)
		}
		if o.S.Dirty() {
			t.Error("a read left the save changed")
		}
	})
}
