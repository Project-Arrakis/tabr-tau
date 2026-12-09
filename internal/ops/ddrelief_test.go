package ops

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
	"github.com/Project-Arrakis/tabr-tau/kit/ddgrid"
)

// The frame the game gave the Deep Desert's terrain pictures: the whole 24 x 24 tile square, read from the game (the map layer's bounds, checked against the game's own generated actors), and the
// frame the console's picture (replaced in #1551) was drawn on. Both are written out here, not taken from the code under test.
const (
	gameMin, gameMax         = -1270000.0, 1168400.0
	consoleMinX, consoleMaxX = -1268450.0, 1158400.0
	consoleMinY, consoleMaxY = -1261434.0, 1165416.0
)

func ddConfigOfTheSavedMap(t *testing.T) mapConfig {
	t.Helper()
	m, ok := mapByKey("DeepDesert")
	if !ok {
		t.Fatal("the Saved map has no Deep Desert")
	}
	return m
}

// A known marker lands on the same ground point as before the change (#1551): the Saved map draws a position at a fraction of the picture, (x - MinX) / (MaxX - MinX) across and likewise down, no
// flip. The fraction is the one of the new frame now; read back through the frame the picture was drawn in (the game's) it is the same ground point, to well under a centimetre, as it was through
// the console's frame on the console's picture. The three taxi service markers of the game's own level data are known ground points.
func TestAMarkerStaysOnTheSameGroundPointWhenTheDeepDesertPictureChanges(t *testing.T) {
	var d struct {
		Taxis map[string]struct {
			Cell   string                 `json:"cell"`
			Marker struct{ X, Y float64 } `json:"marker"`
		} `json:"taxis"`
	}
	if err := json.Unmarshal(rawDeepDesertTaxis, &d); err != nil || len(d.Taxis) < 3 {
		t.Fatalf("the taxi table: %v (%d taxis)", err, len(d.Taxis))
	}
	cfg := ddConfigOfTheSavedMap(t)
	if cfg.MinX != gameMin || cfg.MaxX != gameMax || cfg.MinY != gameMin || cfg.MaxY != gameMax {
		t.Fatalf("the Saved map's Deep Desert frame is x %v to %v, y %v to %v; the picture's frame, read from the game, is %v to %v on both axes", cfg.MinX, cfg.MaxX, cfg.MinY, cfg.MaxY, gameMin, gameMax)
	}
	for id, tx := range d.Taxis {
		x, y := tx.Marker.X, tx.Marker.Y
		// where the page draws it now, as a fraction of the picture
		fx, fy := (x-cfg.MinX)/(cfg.MaxX-cfg.MinX), (y-cfg.MinY)/(cfg.MaxY-cfg.MinY)
		if fx < 0 || fx > 1 || fy < 0 || fy > 1 {
			t.Errorf("taxi %s is outside the picture (%v, %v)", id, fx, fy)
		}
		// the ground the picture shows at that fraction: its pixel is fraction * size, and a pixel of the picture is a place of the frame it was drawn in
		const size = 3072.0
		gx, gy := gameMin+(fx*size)/size*(gameMax-gameMin), gameMin+(fy*size)/size*(gameMax-gameMin)
		if math.Abs(gx-x) > 0.01 || math.Abs(gy-y) > 0.01 {
			t.Errorf("taxi %s at (%v, %v) is drawn over the ground (%v, %v)", id, x, y, gx, gy)
		}
		// and where the console's picture drew it, over the same ground
		ox, oy := (x-consoleMinX)/(consoleMaxX-consoleMinX), (y-consoleMinY)/(consoleMaxY-consoleMinY)
		if hx, hy := consoleMinX+ox*(consoleMaxX-consoleMinX), consoleMinY+oy*(consoleMaxY-consoleMinY); math.Abs(hx-x) > 0.01 || math.Abs(hy-y) > 0.01 {
			t.Errorf("taxi %s: the console's frame does not round-trip (%v, %v)", id, hx, hy)
		}
		// the fraction moves with the frame, by at most about a tenth of a percent of the picture at these places (the frames differ by 0.6 percent of the width at most)
		if math.Abs(fx-ox) > 0.01 || math.Abs(fy-oy) > 0.01 {
			t.Errorf("taxi %s moved by (%v, %v) of the picture", id, fx-ox, fy-oy)
		}
		// the lettered grid is not the picture's frame and is untouched: the cell of the marker is the one the table says
		if c := ddgrid.Cell(x, y); c != tx.Cell {
			t.Errorf("taxi %s: the grid cell is %s, the table says %s", id, c, tx.Cell)
		}
	}
}

// The grid rectangle stays where it was (travel's range check and the lettered cells read it); only the Saved map's picture frame is the game's.
func TestTheGridRectangleOfTheDeepDesertIsNotChanged(t *testing.T) {
	var dd mapConfig
	for _, m := range liveMaps {
		if m.Key == "DeepDesert" {
			dd = m
		}
	}
	if dd.MinX != consoleMinX || dd.MaxX != consoleMaxX || dd.MinY != consoleMinY || dd.MaxY != consoleMaxY {
		t.Fatalf("liveMaps keeps the sector grid's rectangle for travel, got x %v to %v, y %v to %v", dd.MinX, dd.MaxX, dd.MinY, dd.MaxY)
	}
	if c, ok := travelMapOf("DeepDesert"); !ok || c.MinX != consoleMinX || c.MaxY != consoleMaxY {
		t.Fatalf("travel reads %+v", c)
	}
	// the other maps are as they were
	if h := findMap("HaggaBasin"); h.MinX != -456752.21 || h.MaxY != 353821.95 {
		t.Errorf("the Hagga Basin frame changed: %+v", h)
	}
}

// The Saved map names the picture of the layout the game is set to load, and none when the layout is not known: a plain grid with the note, in the same frame, never a picture of another week.
func TestTheSavedMapShowsTheReliefOfTheLayoutOrNone(t *testing.T) {
	for _, n := range []int{0, 5, 11} {
		o := &Ops{S: testsave.Player(t), Layout: func() (int, bool) { return n, true }}
		r, err := o.LiveMap("DeepDesert")
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]any)
		cfg := m["config"].(mapConfig)
		want, _ := ddReliefPath(n)
		if cfg.Image != want || !strings.HasPrefix(want, "/maps/relief/") || !strings.HasSuffix(want, ".webp") {
			t.Errorf("layout %d: the picture is %q, want %q", n, cfg.Image, want)
		}
		if _, there := m["pictureNote"]; there {
			t.Errorf("layout %d: a note about a missing picture with a picture", n)
		}
		if cfg.MinX != gameMin || cfg.MaxY != gameMax || cfg.Width != 4096 || cfg.Height != 4096 {
			t.Errorf("layout %d: frame or map space wrong: %+v", n, cfg)
		}
	}
	for name, lay := range map[string]func() (int, bool){"nil": nil, "unknown": func() (int, bool) { return 3, false }, "out of range": func() (int, bool) { return 12, true }} {
		o := &Ops{S: testsave.Player(t), Layout: lay}
		r, err := o.LiveMap("DeepDesert")
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]any)
		cfg := m["config"].(mapConfig)
		note, _ := m["pictureNote"].(string)
		if cfg.Image != "" || note != ddNoPicture || cfg.MinX != gameMin || cfg.MaxX != gameMax {
			t.Errorf("%s: the Deep Desert has picture %q, note %q, frame %v..%v", name, cfg.Image, note, cfg.MinX, cfg.MaxX)
		}
	}
	// another map never gets a picture note or a relief picture
	o := &Ops{S: testsave.Player(t), Layout: func() (int, bool) { return 0, true }}
	r, _ := o.LiveMap("HaggaBasin")
	if _, there := r.(map[string]any)["pictureNote"]; there || r.(map[string]any)["config"].(mapConfig).Image != "/maps/hagga-basin.png" {
		t.Error("the Hagga Basin changed")
	}
}

// Every picture of the manifest is embedded in the web package's folder with the bytes, the content-hash name and the picture size the manifest says, and the twelve together stay in the size budget
// of the encoder (about 12 to 24 MB).
func TestEveryDeepDesertReliefPictureIsThereAndSquare(t *testing.T) {
	const budget = 24 * 1000 * 1000
	total := 0
	if len(ddRelief.Pictures) != 12 {
		t.Fatalf("%d pictures, want one per layout 0 to 11", len(ddRelief.Pictures))
	}
	for _, p := range ddRelief.Pictures {
		b, err := os.ReadFile("../web/static" + ddRelief.Folder + p.File)
		if err != nil {
			t.Errorf("layout %d: %v", p.Layout, err)
			continue
		}
		sum := sha256.Sum256(b)
		h := hex.EncodeToString(sum[:])
		if h != p.SHA256 || len(b) != p.Bytes || p.File != h[:12]+".webp" {
			t.Errorf("layout %d: %s is %d bytes with hash %s; the manifest says %d bytes, hash %s", p.Layout, p.File, len(b), h[:12], p.Bytes, p.SHA256[:12])
		}
		w, hh, ok := webpSize(b)
		if !ok || w != ddRelief.Width || hh != ddRelief.Height || w != hh {
			t.Errorf("layout %d: the picture is %dx%d (read %v), the manifest says %dx%d, and it must be square like the map space", p.Layout, w, hh, ok, ddRelief.Width, ddRelief.Height)
		}
		total += len(b)
	}
	if total > budget {
		t.Errorf("the twelve pictures are %d bytes, over the budget of %d", total, budget)
	}
	entries, err := os.ReadDir("../web/static/maps/relief")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(ddRelief.Pictures) {
		t.Errorf("the folder holds %d files, the manifest lists %d: a file the manifest does not name would be served all the same", len(entries), len(ddRelief.Pictures))
	}
	if f := ddRelief.Frame; f.MinX != gameMin || f.MaxX != gameMax || f.MinY != gameMin || f.MaxY != gameMax {
		t.Errorf("the manifest's frame is %+v, the game's is %v to %v", f, gameMin, gameMax)
	}
}

// webpSize reads the picture size from the header of a WebP file (lossy VP8, lossless VP8L or extended VP8X).
func webpSize(b []byte) (w, h int, ok bool) {
	if len(b) < 30 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0, false
	}
	switch string(b[12:16]) {
	case "VP8 ":
		return int(binary.LittleEndian.Uint16(b[26:28]) & 0x3fff), int(binary.LittleEndian.Uint16(b[28:30]) & 0x3fff), true
	case "VP8L":
		v := binary.LittleEndian.Uint32(b[21:25])
		return int(v&0x3fff) + 1, int(v>>14&0x3fff) + 1, true
	case "VP8X":
		return int(uint32(b[24])|uint32(b[25])<<8|uint32(b[26])<<16) + 1, int(uint32(b[27])|uint32(b[28])<<8|uint32(b[29])<<16) + 1, true
	}
	return 0, 0, false
}

// The Landsraad quick peek is given the picture of the layout for a Deep Desert place, and the other maps' places carry none.
func TestTheBoardGivesTheQuickPeekTheDeepDesertPictureOfTheLayout(t *testing.T) {
	o := &Ops{S: testsave.Player(t), Layout: func() (int, bool) { return 7, true }}
	want, _ := ddReliefPath(7)
	if got := o.deepDesertPicture(); got != want || got == "" {
		t.Fatalf("the peek picture is %q, want %q", got, want)
	}
	if got := (&Ops{S: testsave.Player(t)}).deepDesertPicture(); got != "" {
		t.Fatalf("with no layout the picture is %q, want none", got)
	}
}

// ddGrid is the sector grid's rectangle of the Deep Desert (liveMaps), which the taxi table and the travel range check go by; the Saved map's picture has its own frame.
func ddGrid(t *testing.T) mapConfig {
	t.Helper()
	for _, m := range liveMaps {
		if m.Key == "DeepDesert" {
			return m
		}
	}
	t.Fatal("liveMaps has no Deep Desert")
	return mapConfig{}
}
