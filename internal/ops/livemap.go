package ops

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// mapConfig is how a map's world coordinates become pixels on its picture. The numbers are the Dune Docker console's
// LIVE_MAP_CONFIGS (MIT): px = (x - MinX) / (MaxX - MinX) * Width, py = (y - MinY) / (MaxY - MinY) * Height, no flip.
// Width and Height are the map space the bounds refer to; the picture is scaled to it.
type mapConfig struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Image  string  `json:"image"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	MinX   float64 `json:"minX"`
	MaxX   float64 `json:"maxX"`
	MinY   float64 `json:"minY"`
	MaxY   float64 `json:"maxY"`
}

var liveMaps = []mapConfig{
	{Key: "HaggaBasin", Label: "Hagga Basin", Image: "/maps/hagga-basin.png", Width: 4096, Height: 4096,
		MinX: -456752.21, MaxX: 354547.46, MinY: -450630.14, MaxY: 353821.95},
	// The Deep Desert rectangle is the in-game sector grid, squared up (console liveMapSector.js). Travel reads it for its range check; the game's lettered grid itself, whose rows are not the equal parts of
	// this rectangle, is kit/ddgrid. It has no picture of its own: the Saved map draws the terrain relief of the weekly layout in the frame read from the game (savedMaps, ddrelief.go, #1551).
	{Key: "DeepDesert", Label: "The Deep Desert", Image: "", Width: 4096, Height: 4096,
		MinX: -1268450, MaxX: 1158400, MinY: -1261434, MaxY: 1165416},
}

// hubMaps are the social hubs the Saved map can open besides the two maps of liveMaps (#758): they are for looking at the save (the markers of the hub, the house representatives that stand there), never a
// place the editor moves the character to, so travel (teleport.go) keeps reading liveMaps and its two maps only.
//
// The frames are those of the two hub pictures (Arrakeen: x -27190 to 17043.26, y -12790 to 12501.58, a picture of 4096 x 2342 map units at 10.8 centimetres to the pixel in both directions,
// not turned; Harko Village: x -24900 to 34800, y -22360 to 37340, a square of 4096 pixels, not turned; the same formula as the other maps, no flip). The pictures are this project's own renders of the
// game's hub geometry (the 3D map meshes that the game uses for its in-game hub maps, read from the installed game's files and drawn from above in exactly these frames, so a position is right to a pixel of the picture;
// docs/art-notice.md says so, and the art manifest lists each with its source, size and hash; the tests of internal/web keep the three in step). Each file is scaled down from the render, and the page
// scales it to the map space of Width x Height.
var hubMaps = []mapConfig{
	{Key: "Arrakeen", Label: "Arrakeen", Image: "/maps/arrakeen.png", Width: 4096, Height: 2342,
		MinX: -27190, MaxX: 17043.26, MinY: -12790, MaxY: 12501.58},
	{Key: "HarkoVillage", Label: "Harko Village", Image: "/maps/harko-village.png", Width: 4096, Height: 4096,
		MinX: -24900, MaxX: 34800, MinY: -22360, MaxY: 37340},
}

// displayMaps are the maps with a picture that the Saved map can show and the editor never moves the character to, so travel (teleport.go) keeps reading liveMaps and its two maps only (#1489). The
// map of the far north (PolarCap_1) has the game's own frame, -203200 to 203200 centimetres on both axes, row 0 at the lowest y, not turned, no flip: the same formula as the other maps. Its picture
// is this project's own render of the game's landscape, heightmaps and structure meshes (docs/art-notice.md says so; the art manifest lists it with its size and hash), 1792 x 1792 pixels, scaled by
// the page to the map space of Width x Height. The file name carries no name of the map.
var displayMaps = []mapConfig{
	{Key: "PolarCap_1", Label: "Polar Cap", Image: "/maps/sink-basin.png", Width: 4096, Height: 4096,
		MinX: -203200, MaxX: 203200, MinY: -203200, MaxY: 203200},
}

// unpicturedMaps are the maps the Saved map shows with no picture (#1489): the save's markers are drawn on a plain grid, as the trainer does. Such a map has no fixed frame either, so the frame is
// worked out from what the save holds on it (frameOfPoints) each time. None is listed now: every map of the chooser has a picture. A map added without one goes here, with the label the chooser shows, and in the
// manifest's withoutPicture list.
var unpicturedMaps = []mapConfig{}

// savedMaps are the maps the Saved map can show: the two of liveMaps, the hubs, the other maps with a picture, then the maps with no picture.
func savedMaps() []mapConfig {
	all := make([]mapConfig, 0, len(liveMaps)+len(hubMaps)+len(displayMaps)+len(unpicturedMaps))
	for _, m := range liveMaps {
		if m.Key == "DeepDesert" {
			m = ddReliefFrame(m) // the Saved map draws the relief picture in its own frame, read from the game; liveMaps keeps the sector grid's rectangle (travel and the lettered cells read that, #1551)
		}
		all = append(all, m)
	}
	all = append(all, hubMaps...)
	all = append(all, displayMaps...)
	return append(all, unpicturedMaps...)
}

// chooserOrder is the order of the Saved map's drop-down (#1489), as map keys: each entry's label is the label of its map configuration, so the drop-down, the page's headings and the canvas
// say the same name (a test ties every key to a configuration). The Overmap is not in it: the save keeps no markers or places for it that the page could draw, so the chooser lists only what works.
var chooserOrder = []string{"HarkoVillage", "Arrakeen", "DeepDesert", "HaggaBasin", "PolarCap_1"}

// chooserLabel is the label of a map in the chooser (its configuration's), and whether the chooser lists it.
func chooserLabel(key string) (string, bool) {
	for _, k := range chooserOrder {
		if k == key {
			if m, ok := mapByKey(key); ok {
				return m.Label, true
			}
		}
	}
	return "", false
}

// hereLabel names the map the character is on for the line that says the Saved map cannot show it: the chooser's label, the overmap by its plain name, else the save's own name for the map.
func hereLabel(key string) string {
	if l, ok := chooserLabel(key); ok {
		return l
	}
	if key == "Overland" {
		return "the overmap"
	}
	return key
}

// frameOfPoints gives a map with no fixed frame its frame from what the save holds on it: a square around the points (x, y pairs), a margin wide, snapped outward to whole kilometres (a
// centimetre is the unit) so the frame does not shift with every marker. With no point it is a 2 km square around the origin.
func frameOfPoints(cfg mapConfig, pts [][2]float64) mapConfig {
	const km = 100000.0
	lox, hix, loy, hiy := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, q := range pts {
		lox, hix = math.Min(lox, q[0]), math.Max(hix, q[0])
		loy, hiy = math.Min(loy, q[1]), math.Max(hiy, q[1])
	}
	cx, cy, half := 0.0, 0.0, km
	if len(pts) > 0 {
		// the centre is snapped first and the reach is measured from the snapped centre, so the snap (up to 250 m) cannot push a point out of the frame
		cx, cy = math.Round((lox+hix)/2/(km/2))*(km/2), math.Round((loy+hiy)/2/(km/2))*(km/2)
		reach := math.Max(math.Max(hix-cx, cx-lox), math.Max(hiy-cy, cy-loy))
		half = math.Ceil(math.Max(km, reach*1.1)/km) * km
	}
	cfg.MinX, cfg.MaxX, cfg.MinY, cfg.MaxY = cx-half, cx+half, cy-half, cy+half
	return cfg
}

// pointOf reads an x, y pair from a row of the save (the numbers come back as int64 or float64).
func pointOf(m map[string]any) ([2]float64, bool) {
	x, ok1 := numberOf(m["x"])
	y, ok2 := numberOf(m["y"])
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) { // a number that is not a position cannot size a frame (and cannot be written as JSON)
		return [2]float64{}, false
	}
	return [2]float64{x, y}, ok1 && ok2
}

func numberOf(v any) (float64, bool) {
	switch n := v.(type) {
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case int:
		return float64(n), true
	}
	return 0, false
}

// isHubMap says whether key names one of hubMaps.
func isHubMap(key string) bool {
	for _, m := range hubMaps {
		if m.Key == key {
			return true
		}
	}
	return false
}

// withFixedRepresentatives adds to the markers of a hub the house representatives that stand there by the editor's table of fixed places (landsraad_fixed_places.go) and that the save holds no marker
// for on this map: a representative the character has not found has no marker in the save, but it stands at its place all the same. They are given as undiscovered (d 0), so the page draws them faded
// like any marker the character has not found. A marker in the save always wins, as on the Landsraad board; only a hub gets these (the other maps show the save's markers as before).
func withFixedRepresentatives(markers []map[string]any, cfg mapConfig) []map[string]any {
	if !isHubMap(cfg.Key) {
		return markers
	}
	have := map[string]bool{}
	for _, m := range markers {
		if t, _ := m["t"].(string); strings.HasPrefix(t, houseMarkerPrefix) {
			have[canonicalHouse(strings.TrimPrefix(t, houseMarkerPrefix))] = true
		}
	}
	names := make([]string, 0, len(fixedHousePlaces))
	for name, f := range fixedHousePlaces {
		if f.Map == cfg.Key && !have[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		f := fixedHousePlaces[name]
		markers = append(markers, map[string]any{"t": houseMarkerPrefix + name, "x": f.X, "y": f.Y, "d": int64(0)})
	}
	return markers
}

// storageTypes is the "Storage" group of containers: the plain storage containers the map shows as storage markers.
var storageTypes = containerGroupTypes("storage")

// containerGroupTypes is the building types of one container group, found by the group's id, not by its place in the list.
func containerGroupTypes(id string) map[string]string {
	for _, g := range containerGroups {
		if g.ID == id {
			return g.Types
		}
	}
	panic("no container group " + id) // a programming error, caught by every test that loads the package
}

// findMap is the map of the Saved map named key (a hub too); an unknown key gives the Hagga Basin.
func findMap(key string) mapConfig {
	if m, ok := mapByKey(key); ok {
		return m
	}
	return liveMaps[0]
}

// mapByKey is the map of the Saved map with exactly this key, and whether there is one (findMap's fallback is for a request, not for the chooser's own list).
func mapByKey(key string) (mapConfig, bool) {
	for _, m := range savedMaps() {
		if m.Key == key {
			return m, true
		}
	}
	return mapConfig{}, false
}

// LiveMap is the save's view of one map: the character, the player's own vehicles, bases, storage containers and the game's
// map markers (resources and points of interest, with whether the player has discovered them). It is the save as of its last
// write, not the running game.
func (o *Ops) LiveMap(key string) (any, error) { return o.LiveMapFollowing(key, false) }

// LiveMapFollowing is LiveMap that, when follow is set, opens on the map the character is on (the controller's, as every place action reads it, #699) if the chooser lists it, and else on
// key (the last choice; the Hagga Basin when that is none). "here" says where the character is, so the page can say so when the Saved map has no map for it (#1489).
func (o *Ops) LiveMapFollowing(key string, follow bool) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	// the character is drawn on the map the player is on (the controller's), at the body's position when the three actors agree and the controller's when they do not (#699)
	here, herr := readCharacterPlace(o.S.One, p, true)
	var hereAns map[string]any
	hereOK := false
	if herr == nil {
		hereAns, hereOK = here.answer()
	}
	cfg := findMap(key)
	if _, listed := chooserLabel(here.Map); follow && hereOK && listed {
		cfg = findMap(here.Map)
	}
	maps := make([]map[string]any, 0, len(chooserOrder))
	for _, k := range chooserOrder {
		l, _ := chooserLabel(k)
		maps = append(maps, map[string]any{"key": k, "label": l})
	}
	cfg, noPicture := o.withDeepDesertPicture(cfg) // the Deep Desert's picture is the one of the layout the game is set to load; none when that is not known (#1551)
	out := map[string]any{"config": cfg, "maps": maps}
	if noPicture != "" {
		out["pictureNote"] = noPicture
	}
	if hereOK {
		_, listed := chooserLabel(here.Map)
		out["here"] = map[string]any{"map": here.Map, "label": hereLabel(here.Map), "listed": listed}
	}

	out["character"] = nil // the character is only on the map it is on
	placed := false
	if hereOK {
		placed = true
		if here.Parked != nil {
			out["parked"] = hereAns["parked"]
		}
		if here.Map == cfg.Key {
			out["character"] = map[string]any{"name": p.Name, "x": hereAns["x"], "y": hereAns["y"], "z": hereAns["z"]}
		}
	}
	// when the save does not say where the character is (the read failed, there is no controller row, or the controller has no map), the body's own row on the map shown is what there is, as in the summary
	if !placed {
		if ch, _ := o.S.One(`select ? name, location_x x, location_y y, location_z z from actors where id=? and map=?`, p.Name, p.Pawn, cfg.Key); len(ch) > 0 {
			out["character"] = ch
		}
	}

	out["vehicles"], _ = o.S.Query(`select a.id, a.class, a.location_x x, a.location_y y from vehicles v join actors a on a.id=v.id
		where a.map=? and v.id in (`+ownedVehicleSQL+`) and v.id not in (`+storedVehicleSQL+`) order by a.id`, cfg.Key, p.Controller)
	vehicles, _ := out["vehicles"].([]map[string]any)
	for _, v := range vehicles {
		v["name"] = vehicleKindName(v["class"]) // the readable name the rest of the editor uses, never the blueprint name (#1305)
		v["kind"] = vehicleKindKey(v["class"])  // which picture the page draws (#1318); the class itself is still not sent
		delete(v, "class")
	}

	// Stored vehicles (in the vehicle backup or waiting for recovery) keep their last place in the world: they are counted, not plotted.
	stored, _ := o.S.One(`select count(*) n from vehicles v join actors a on a.id=v.id where a.map=? and v.id in (`+ownedVehicleSQL+`) and v.id in (`+storedVehicleSQL+`)`, cfg.Key, p.Controller)
	out["storedVehicles"] = stored["n"]

	out["bases"], _ = o.S.Query(`select t.id, a.location_x x, a.location_y y from totems t join actors a on a.id=t.id where a.map=? order by t.id`, cfg.Key)

	// Where things are, by region name (the Hagga Basin only), and the regions the character has discovered.
	rf := o.regionFinder()
	if ch, ok := out["character"].(map[string]any); ok {
		rf.label(ch, cfg.Key, "x", "y")
	}
	for _, v := range vehicles {
		rf.label(v, cfg.Key, "x", "y")
	}
	if bases, ok := out["bases"].([]map[string]any); ok {
		for _, b := range bases {
			rf.label(b, cfg.Key, "x", "y")
		}
	}
	out["areas"] = o.discoveredAreas(p.Controller, cfg.Key)

	types := make([]any, 0, len(storageTypes))
	marks := make([]string, 0, len(storageTypes))
	for t := range storageTypes {
		types = append(types, t)
		marks = append(marks, "?")
	}
	storage, err := o.S.Query(`select p.id, p.building_type, coalesce(pa.actor_name,'') custom_name, a.location_x x, a.location_y y
		from placeables p
		join actors a on a.id=p.id
		join actor_fgl_entities afe on afe.entity_id=p.owner_entity_id
		join totems t on t.id=afe.actor_id
		left join permission_actor pa on pa.actor_id=p.id
		where a.map=? and p.is_hologram=0 and lower(p.building_type) in (`+strings.Join(marks, ",")+`) order by p.id`, append([]any{cfg.Key}, types...)...)
	if err != nil {
		return nil, fmt.Errorf("storage on the map: %w", err)
	}
	for _, s := range storage {
		bt, _ := s["building_type"].(string)
		name, _ := s["custom_name"].(string)
		if name == "" || name == "None" || strings.HasPrefix(name, "##") {
			name = storageTypes[strings.ToLower(bt)]
		}
		s["name"] = name
		delete(s, "custom_name")
		delete(s, "building_type")
	}
	out["storage"] = storage

	// The game's own map markers; d is the discovery level for this character (0 when never discovered).
	// the markers of the map, from either layout of the save (#588): the discovery rows are matched on the marker's own map name, which both layouts give as map_name
	markers, _ := o.S.Query(`select m.marker_type t, m.x, m.y, coalesce(pm.discovery_level,0) d from `+o.S.MarkersTable()+` m
		left join `+o.S.PlayerMarkersTable()+` pm on pm.marker_hash_id=m.marker_hash_id and pm.dimension_index=m.dimension_index and pm.map_name=m.map_name and pm.player_id=?
		where m.map_name=? and m.x is not null and m.y is not null order by m.marker_type, m.marker_hash_id`, p.Controller, cfg.Key)
	out["markers"] = withFixedRepresentatives(markers, cfg) // a hub also shows the representatives its table of fixed places puts there (#758)
	if cfg.MaxX <= cfg.MinX {                               // a map with no fixed frame (no picture): the frame is the square around what the save holds on it
		var pts [][2]float64
		if ch, ok := out["character"].(map[string]any); ok {
			if q, ok := pointOf(ch); ok {
				pts = append(pts, q)
			}
		}
		bases, _ := out["bases"].([]map[string]any)
		for _, list := range [][]map[string]any{vehicles, bases, storage, markers} {
			for _, r := range list {
				if q, ok := pointOf(r); ok {
					pts = append(pts, q)
				}
			}
		}
		cfg = frameOfPoints(cfg, pts)
		out["config"] = cfg
	}
	out["resourceFields"] = o.resourceFields(cfg)
	return out, nil
}

// decodeFieldPosition unpacks a resource field id into the position the game packed in it: three 21-bit two's-complement numbers,
// low to high, x (bits 0-20), y (21-41) and z (42-62). The console checked this against 350 known positions (84% exactly right, the
// rest are coordinates beyond +-1,048,575 that wrap, which only the outer edge of the Deep Desert reaches).
func decodeFieldPosition(id int64) (x, y, z int64) {
	axis := func(shift uint) int64 {
		v := (id >> shift) & (1<<21 - 1)
		if v >= 1<<20 {
			v -= 1 << 21
		}
		return v
	}
	return axis(0), axis(21), axis(42)
}

// resourceFields are the spice and flour-sand fields that are up in the save, placed by decoding their ids (the save has no
// coordinates for them). A field with 60,000 left is flour sand (the console's rule); anything else is spice, whose size is by what
// is left: over 150,000 Large, over 5,000 Medium, else Small. A position outside the map's own bounds is dropped, not shown wrong.
func (o *Ops) resourceFields(cfg mapConfig) []map[string]any {
	rows, _ := o.S.Query(`select field_id, value_remaining from resourcefield_state where map=? order by field_id`, cfg.Key)
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		id, ok1 := fieldInt(r["field_id"])
		left, ok2 := fieldInt(r["value_remaining"])
		if !ok1 || !ok2 {
			continue
		}
		x, y, _ := decodeFieldPosition(id)
		if float64(x) < cfg.MinX || float64(x) > cfg.MaxX || float64(y) < cfg.MinY || float64(y) > cfg.MaxY {
			continue
		}
		kind, size := "spice", "Small"
		switch {
		case left == 60000:
			kind, size = "flour", ""
		case left > 150000:
			size = "Large"
		case left > 5000:
			size = "Medium"
		}
		out = append(out, map[string]any{"kind": kind, "size": size, "x": x, "y": y, "left": left})
	}
	return out
}

func fieldInt(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case float64:
		return int64(n), true
	}
	return 0, false
}
