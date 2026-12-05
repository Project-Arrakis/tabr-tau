package ops

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
)

// The Deep Desert picture of the Saved map (#1551) is the terrain relief of the weekly layout the game is set to load: one picture per layout, 0 to 11. The pictures are this project's own renders
// of the game's landscape data (docs/art-notice.md says so); their file names are in dd-relief.json, which tools/ddreliefgen writes and the tests of internal/web check against the folder
// internal/web/static/maps/relief/. The page is never told a name it chose: the server hands it the one path of the layout it read.
//
// The picture's frame is the square read from the game (the whole 24 x 24 tile square of the map, x and y -1,270,000 to 1,168,400 centimetres, row 0 at the lowest y, not turned, no flip: the same
// formula as every other map). It is not the rectangle of the console's sector grid, which stays in liveMaps (the travel range check reads it) and in kit/ddgrid (the lettered cells): the
// grid and the picture are separate things and neither changes the other.
//
//go:embed dd-relief.json
var ddReliefJSON []byte

type ddReliefManifest struct {
	Version int `json:"version"`
	Frame   struct {
		MinX float64 `json:"minX"`
		MaxX float64 `json:"maxX"`
		MinY float64 `json:"minY"`
		MaxY float64 `json:"maxY"`
	} `json:"frame"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Folder   string `json:"folder"`
	Pictures []struct {
		Layout int    `json:"layout"`
		File   string `json:"file"`
		Bytes  int    `json:"bytes"`
		SHA256 string `json:"sha256"`
	} `json:"pictures"`
}

// ddRelief is the manifest, read once. A manifest that does not parse or does not hold exactly the layouts 0 to 11 is a build error, caught by every test that loads the package.
var ddRelief = func() ddReliefManifest {
	var m ddReliefManifest
	if err := json.Unmarshal(ddReliefJSON, &m); err != nil {
		panic("dd-relief.json: " + err.Error())
	}
	seen := map[int]bool{}
	for _, p := range m.Pictures {
		if p.Layout < 0 || p.Layout > 11 || seen[p.Layout] || p.File == "" {
			panic(fmt.Sprintf("dd-relief.json: layout %d is out of range, repeated or has no file", p.Layout))
		}
		seen[p.Layout] = true
	}
	f := m.Frame
	if len(seen) != 12 || !(f.MaxX > f.MinX) || !(f.MaxY > f.MinY) || math.IsNaN(f.MinX+f.MaxX+f.MinY+f.MaxY) || m.Folder == "" {
		panic("dd-relief.json: it must hold the pictures of layouts 0 to 11 and a frame")
	}
	return m
}()

// ddReliefPath is the path of the Deep Desert picture of one layout, and whether there is one (the layouts are 0 to 11).
func ddReliefPath(layout int) (string, bool) {
	for _, p := range ddRelief.Pictures {
		if p.Layout == layout {
			return ddRelief.Folder + p.File, true
		}
	}
	return "", false
}

// ddReliefFrame gives the Deep Desert's configuration the frame of its picture. Only the frame changes (the Image is set per read, see withDeepDesertPicture); Width and Height stay the map space
// the page scales the picture to, so a marker is drawn from the same fraction of the picture as before.
func ddReliefFrame(cfg mapConfig) mapConfig {
	cfg.MinX, cfg.MaxX, cfg.MinY, cfg.MaxY = ddRelief.Frame.MinX, ddRelief.Frame.MaxX, ddRelief.Frame.MinY, ddRelief.Frame.MaxY
	return cfg
}

// deepDesertPicture is the path of the picture of the layout the game is set to load, or "" when the layout is not known (Layout is nil, or says it cannot tell).
func (o *Ops) deepDesertPicture() string {
	if o == nil || o.Layout == nil {
		return ""
	}
	n, ok := o.Layout()
	if !ok {
		return ""
	}
	p, _ := ddReliefPath(n)
	return p
}

// ddNoPicture is what the Saved map says in place of a Deep Desert picture it cannot choose.
const ddNoPicture = "The Deep Desert picture shows the terrain of one weekly layout, and the editor cannot tell which layout the game is set to load (the layout line of the game's Game.ini is missing or unreadable), so the markers are drawn on a plain grid rather than on the terrain of another week"

// withDeepDesertPicture sets the picture of the Deep Desert for the layout the game is set to load, on a configuration that is the Deep Desert's, and says in note why there is none when
// the layout is not known. Any other map is returned as it was.
func (o *Ops) withDeepDesertPicture(cfg mapConfig) (mapConfig, string) {
	if cfg.Key != "DeepDesert" {
		return cfg, ""
	}
	cfg.Image = o.deepDesertPicture()
	if cfg.Image == "" {
		return cfg, ddNoPicture
	}
	return cfg, ""
}
