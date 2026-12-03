package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"math"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The row pictures of the Research and Crafting lists (#1393): per research key one game texture (the node's rendered picture, the one the Dune Docker console's row picture is), one PNG per picture in static/row-pictures/ (named by the first 12 hex digits of its SHA-256, #1438; textures that scale to the same bytes share a file),
// a map from key to its file (map.json) and a manifest with the provenance of every file and the picture, or the reason for none, of every key (docs/art/row-pictures-manifest.json). These tests need no game: they
// re-hash every embedded picture (file bytes and decoded pixels) and compare it with the manifest, require that every texture a key names is a listed, existing, embedded file, that a key with no picture has a reason, that the map
// is exactly what the manifest says, and that the notices and the page agree. The private refresh step re-reads the game's textures and checks game_pixel_sha256; it is not a test.

const rowPicturesManifestPath = "../../docs/art/row-pictures-manifest.json"

type rowPictureFile struct {
	File            string `json:"file"`
	GameAsset       string `json:"game_asset"`
	Source          string `json:"source"`
	Plate           string `json:"plate"`
	PixelSHA256     string `json:"pixel_sha256"`
	FileSHA256      string `json:"file_sha256"`
	GamePixelSHA256 string `json:"game_pixel_sha256"`
	Size            []int  `json:"size"`
	ResizedFrom     []int  `json:"resized_from"`
	Bytes           int    `json:"bytes"`
}

type rowPictureKey struct {
	Texture *string `json:"texture"`
	Reason  string  `json:"reason"`
	Node    string  `json:"node"`
	Kind    string  `json:"kind"`
}

type rowPictureManifest struct {
	Note          string `json:"note"`
	HashDef       string `json:"hash_definition"`
	RuntimeRoot   string `json:"runtimeRoot"`
	MapFile       string `json:"mapFile"`
	SourceLicence string `json:"sourceLicence"`
	Summary       struct {
		Keys        int `json:"keys"`
		WithPicture int `json:"with_picture"`
		DarkPlate   int `json:"dark_plate"`
		WithNone    int `json:"with_none"`
		Textures    int `json:"textures"`
		Files       int `json:"files"`
		Bytes       int `json:"bytes"`
		MaxSide     int `json:"max_side"`
	} `json:"summary"`
	Textures map[string]rowPictureFile `json:"textures"`
	Keys     map[string]rowPictureKey  `json:"keys"`
}

func readRowPictureManifest(t *testing.T) rowPictureManifest {
	t.Helper()
	b, err := os.ReadFile(rowPicturesManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m rowPictureManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("row-pictures-manifest.json: %v", err)
	}
	return m
}

// The pixel hash of the manifest: sha256 over the width and the height as 4 bytes big-endian each, then the raw 8-bit RGBA pixels (not premultiplied), so a re-encoded file keeps its hash.
func rowPixelHash(t *testing.T, b []byte) (string, int, int) {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("not a decodable PNG: %v", err)
	}
	r := img.Bounds()
	w, h := r.Dx(), r.Dy()
	var raw []byte
	if n, ok := img.(*image.NRGBA); ok && n.Stride == 4*w && r.Min.X == 0 && r.Min.Y == 0 {
		raw = n.Pix
	} else { // any other PNG kind: the straight colour of each pixel
		raw = make([]byte, 0, 4*w*h)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
				raw = append(raw, c.R, c.G, c.B, c.A)
			}
		}
	}
	hd := make([]byte, 8)
	binary.BigEndian.PutUint32(hd[0:4], uint32(w))
	binary.BigEndian.PutUint32(hd[4:8], uint32(h))
	sum := sha256.New()
	sum.Write(hd)
	sum.Write(raw)
	return hex.EncodeToString(sum.Sum(nil)), w, h
}

// The plate behind a picture (docs/art/row-pictures-manifest.json, plate): the alpha-weighted mean relative luminance of the shipped pixels decides, dark plate above rowPlateL. A pale plate (about 0.67) and a dark one
// (about 0.03) give equal contrast at 0.19, so a white glyph gets the dark plate and a dark render the light one.
const rowPlateL = 0.19

func rowMeanLuminance(t *testing.T, b []byte) float64 {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	lin := func(c uint8) float64 {
		v := float64(c) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	var num, den float64
	r := img.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A != 0 {
				num += float64(c.A) * (0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B))
				den += float64(c.A)
			}
		}
	}
	if den == 0 {
		return 0
	}
	return num / den
}

var (
	rowSha256Hex  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	rowTextureRe  = regexp.MustCompile(`^T_[A-Za-z0-9_]+$`) // a game texture name, as the manifest (not shipped) records it
	rowGameAssets = regexp.MustCompile(`^(Dune|DLC)/[A-Za-z0-9_/]+/T_[A-Za-z0-9_]+$`)
)

const (
	rowPicMaxSide  = 36
	rowPicMaxFile  = 16 << 10
	rowPicMaxTotal = 2 << 20
)

// Every texture is a listed, embedded, unchanged file with its hashes, a game source and a small size; no embedded file is unlisted.
func TestRowPicturesMatchTheManifest(t *testing.T) {
	m := readRowPictureManifest(t)
	if m.RuntimeRoot != "internal/web/static/row-pictures/" || m.MapFile != "internal/web/static/row-pictures/map.json" {
		t.Fatalf("runtimeRoot %q, mapFile %q", m.RuntimeRoot, m.MapFile)
	}
	if !strings.Contains(m.HashDef, "pixel_sha256") || !strings.Contains(m.SourceLicence, "Funcom") {
		t.Errorf("the manifest must define its hash and name the owner of the art: %q / %q", m.HashDef, m.SourceLicence)
	}
	for _, bad := range []string{"gaming.tools", "companion", "trainer"} {
		blob, _ := json.Marshal(m.Textures)
		if strings.Contains(strings.ToLower(string(blob)), bad) {
			t.Errorf("a texture entry mentions %q: only game textures may be shipped", bad)
		}
	}
	listed := map[string]bool{}
	total, dark := 0, 0
	for name, f := range m.Textures {
		if !rowTextureRe.MatchString(name) || f.File != neutralPictureFile(f.FileSHA256) {
			t.Errorf("%s: needs a T_ texture name in the manifest and the file named by its hash (%s), not %q", name, neutralPictureFile(f.FileSHA256), f.File)
			continue
		}
		again := listed[f.File] // two textures can scale to the same picture and share a file: it is checked for each, counted once
		listed[f.File] = true
		if !rowGameAssets.MatchString(f.GameAsset) || !strings.HasSuffix(f.GameAsset, "/"+name) || f.Source == "" || !strings.Contains(f.Source, "game") {
			t.Errorf("%s: game_asset %q / source %q: needs the texture's path in the game's content (Dune/... or DLC/...) and a game source", name, f.GameAsset, f.Source)
		}
		for _, h := range []string{f.PixelSHA256, f.FileSHA256, f.GamePixelSHA256} {
			if !rowSha256Hex.MatchString(h) {
				t.Errorf("%s: %q is not a SHA-256", name, h)
			}
		}
		b, err := static.ReadFile("static/row-pictures/" + f.File)
		if err != nil {
			t.Errorf("%s is in the manifest but not embedded: %v", f.File, err)
			continue
		}
		sum := sha256.Sum256(b)
		if len(b) != f.Bytes || hex.EncodeToString(sum[:]) != f.FileSHA256 {
			t.Errorf("%s: %d bytes / file hash %s, manifest says %d / %s", f.File, len(b), hex.EncodeToString(sum[:]), f.Bytes, f.FileSHA256)
		}
		ph, w, h := rowPixelHash(t, b)
		if ph != f.PixelSHA256 {
			t.Errorf("%s: pixel hash %s, manifest says %s", f.File, ph, f.PixelSHA256)
		}
		if len(f.Size) != 2 || f.Size[0] != w || f.Size[1] != h {
			t.Errorf("%s is %dx%d, manifest says %v", f.File, w, h, f.Size)
		}
		if w > rowPicMaxSide || h > rowPicMaxSide || (w != rowPicMaxSide && h != rowPicMaxSide) {
			t.Errorf("%s is %dx%d: the longest side is %d px", f.File, w, h, rowPicMaxSide)
		}
		if f.ResizedFrom != nil && (len(f.ResizedFrom) != 2 || f.ResizedFrom[0] < w || f.ResizedFrom[1] < h) {
			t.Errorf("%s: resized_from %v is smaller than the file", f.File, f.ResizedFrom)
		}
		if f.ResizedFrom == nil && f.PixelSHA256 != f.GamePixelSHA256 {
			t.Errorf("%s: not resized, so its pixels must be the game texture's pixels", f.File)
		}
		if f.Plate != "dark" && f.Plate != "light" {
			t.Errorf("%s: plate %q, want dark or light", f.File, f.Plate)
		} else if l := rowMeanLuminance(t, b); math.Abs(l-rowPlateL) > 0.005 && (l > rowPlateL) != (f.Plate == "dark") {
			t.Errorf("%s: mean luminance %.3f but plate %q (dark plate above %.2f)", f.File, l, f.Plate, rowPlateL)
		}
		if f.Plate == "dark" {
			dark++
		}
		if len(b) > rowPicMaxFile {
			t.Errorf("%s is %d bytes: keep the pictures small", f.File, len(b))
		}
		if !again {
			total += len(b)
		}
	}
	if total > rowPicMaxTotal {
		t.Errorf("the pictures are %d bytes together; keep them under %d", total, rowPicMaxTotal)
	}
	if m.Summary.DarkPlate != dark || dark < 150 {
		t.Errorf("summary says %d on the dark plate, counted %d (the white augment glyphs are about 250)", m.Summary.DarkPlate, dark)
	}
	if g := m.Textures["T_UI_IconAugmentModDmg_D"]; g.Plate != "dark" {
		t.Errorf("a white augment glyph must sit on the dark plate: %+v", g.Plate)
	}
	if g := m.Textures["T_UI_IconWpn2HHarkRifle01_T4R_D"]; g.Plate != "light" {
		t.Errorf("a dark render must sit on the light plate: %+v", g.Plate)
	}
	if m.Summary.Textures != len(m.Textures) || m.Summary.Files != len(listed) || m.Summary.Bytes != total || m.Summary.MaxSide != rowPicMaxSide {
		t.Errorf("summary %+v does not match %d textures / %d files / %d bytes", m.Summary, len(m.Textures), len(listed), total)
	}
	entries, err := fs.ReadDir(static, "static/row-pictures")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "map.json" && (!listed[e.Name()] || e.IsDir()) {
			t.Errorf("static/row-pictures/%s is embedded but not listed in the manifest", e.Name())
		}
	}
	if len(entries) != len(listed)+1 {
		t.Errorf("%d embedded files, %d files and the map in the manifest", len(entries), len(listed))
	}
}

// Every key names at most one texture and it is a listed file, a key with no picture has a reason, no texture is unused, and the shared water cistern texture is never a picture.
func TestRowPictureKeysReferenceExistingTextures(t *testing.T) {
	m := readRowPictureManifest(t)
	used := map[string]bool{}
	with, none := 0, 0
	for key, e := range m.Keys {
		if key == "" || e.Node == "" || e.Kind == "" {
			t.Errorf("key %q: needs its game node and kind: %+v", key, e)
		}
		if e.Texture == nil {
			none++
			if e.Reason == "" {
				t.Errorf("key %s has no picture and no reason", key)
			}
			continue
		}
		with++
		if _, ok := m.Textures[*e.Texture]; !ok {
			t.Errorf("%s: the texture %s is not a listed file", key, *e.Texture)
		}
		used[*e.Texture] = true
		if *e.Texture == "T_UI_IconPlacChoamWatercisternSmall01I_D" {
			t.Errorf("%s: the shared water cistern texture is never a picture", key)
		}
	}
	for name := range m.Textures {
		if !used[name] {
			t.Errorf("%s is listed but no key uses it", name)
		}
	}
	if m.Summary.Keys != len(m.Keys) || m.Summary.WithPicture != with || m.Summary.WithNone != none {
		t.Errorf("summary %+v, counted %d keys: %d with a picture, %d with none", m.Summary, len(m.Keys), with, none)
	}
	if with < 1100 {
		t.Errorf("only %d keys have a picture: the table has been emptied", with)
	}
	// a few keys the page relies on (a recipe, a building patent and a group)
	for _, k := range []string{"RCP_HarkAr5_Recipe", "BLD_AmmoContainer_Patent", "DA_GRP_ChromiumBuggy"} {
		if e, ok := m.Keys[k]; !ok || e.Texture == nil {
			t.Errorf("%s must have a picture: %+v", k, e)
		}
	}
	if e := m.Keys["RCP_HarkAr5_Recipe"]; e.Texture == nil || *e.Texture != "T_UI_IconWpn2HHarkRifle01_T4R_D" {
		t.Errorf("RCP_HarkAr5_Recipe: the console's picture for it is the rendered texture T4R, got %+v", e.Texture)
	}
}

type rowPictureMap struct {
	Textures []string       `json:"textures"`
	Dark     []int          `json:"dark"`
	Keys     map[string]int `json:"keys"`
}

// map.json is exactly what the manifest says: the textures in order, and for each key with a picture the index of its texture; a key with no picture is not in it.
func TestRowPictureMapIsWhatTheManifestSays(t *testing.T) {
	m := readRowPictureManifest(t)
	b, err := static.ReadFile("static/row-pictures/map.json")
	if err != nil {
		t.Fatal(err)
	}
	var mp rowPictureMap
	if err := json.Unmarshal(b, &mp); err != nil {
		t.Fatalf("map.json: %v", err)
	}
	// the pictures of the map are the files, by their names without .png, in order
	plateOf := map[string]string{}
	for _, f := range m.Textures {
		plateOf[strings.TrimSuffix(f.File, ".png")] = f.Plate
	}
	want := make([]string, 0, len(plateOf))
	for n := range plateOf {
		want = append(want, n)
	}
	sort.Strings(want)
	if strings.Join(mp.Textures, ",") != strings.Join(want, ",") {
		t.Fatalf("map.json lists %d pictures, the manifest %d (or in another order)", len(mp.Textures), len(want))
	}
	for _, n := range mp.Textures {
		if !neutralPictureStem.MatchString(n) {
			t.Errorf("picture name %q is not one the page will accept", n)
		}
	}
	var wantDark []int
	for i, n := range mp.Textures {
		if plateOf[n] == "dark" {
			wantDark = append(wantDark, i)
		}
	}
	if fmt.Sprint(mp.Dark) != fmt.Sprint(wantDark) {
		t.Errorf("map.json dark list %v differs from the manifest's dark plates %v", mp.Dark, wantDark)
	}
	withPicture := 0
	for key, e := range m.Keys {
		i, ok := mp.Keys[key]
		if e.Texture == nil {
			if ok {
				t.Errorf("%s has no picture in the manifest but is in the map", key)
			}
			continue
		}
		withPicture++
		if !ok || i < 0 || i >= len(mp.Textures) || mp.Textures[i]+".png" != m.Textures[*e.Texture].File {
			t.Errorf("%s: the map and the manifest name different pictures (index %d, ok %v)", key, i, ok)
		}
	}
	if len(mp.Keys) != withPicture {
		t.Errorf("the map has %d keys, the manifest %d with a picture", len(mp.Keys), withPicture)
	}
}

// The notices name the folder, the manifest, the owner of the art and the removal on request; the page builds a file name in one place only, from a 12 hex digit picture name of the table.
func TestRowPicturesAreInTheNoticesAndThePageUsesTheTable(t *testing.T) {
	notice, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	third, err := os.ReadFile("../notices/THIRD-PARTY-NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"internal/web/static/row-pictures/", "row-pictures-manifest.json", "belongs to Funcom", "not covered by this repository's MIT licence", "removed on request"} {
		if !strings.Contains(string(notice), must) {
			t.Errorf("docs/art-notice.md does not say %q about the row pictures", must)
		}
	}
	for _, must := range []string{"internal/web/static/row-pictures/", "row-pictures-manifest.json", "Funcom", "removed on request"} {
		if !strings.Contains(string(third), must) {
			t.Errorf("THIRD-PARTY-NOTICES.md does not say %q about the row pictures", must)
		}
	}
	// the generator is not in the repository, and the notice and the manifest say so instead of pointing at a private run (#1443)
	if !strings.Contains(string(notice), "neither is the tool that exported and scaled the row textures") {
		t.Error("docs/art-notice.md does not say that the tool that made the row pictures is not in this repository")
	}
	if m, err := os.ReadFile("../../docs/art/row-pictures-manifest.json"); err != nil {
		t.Fatal(err)
	} else if strings.Contains(string(m), "verify-game") || !strings.Contains(string(m), "is not in this repository") {
		t.Error("row-pictures-manifest.json must say the tool is not in this repository and not point at a private run")
	}
	// the README licence paragraph is the front-door statement: it must list this folder among the game art too (#1440)
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"internal/web/static/row-pictures/", "742", "game's own textures"} {
		if !strings.Contains(string(readme), must) {
			t.Errorf("README.md does not say %q about the row pictures", must)
		}
	}
	b, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	if n := strings.Count(page, "'/row-pictures/' + t"); n != 1 || !strings.Contains(page, "/^[0-9a-f]{12}$/.test(t)") {
		t.Errorf("app.js builds a /row-pictures/ file name %d times; the one use must come from a name of the table and pass the 12 hex digit check", n)
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"#rsout td,#crout td{vertical-align:middle}", ".rowpic.rowpic-dark{", ".rowcell{", ".rowpic.rowpic-none{", ".rowpic.rowpic-wait{visibility:hidden}"} {
		if !strings.Contains(string(css), must) {
			t.Errorf("app.css has no %s rule for the row pictures", must)
		}
	}
	if strings.Contains(page, "/row-pictures/${") {
		t.Error("app.js builds a /row-pictures/ file name from a template: only the table's picture name may make one")
	}
}

// The pictures and the map are served from the fixed list of embedded files with their types; an unknown name, a path out of the folder and another extension are never pictures.
func TestRowPicturesAreServedFromAFixedList(t *testing.T) {
	s := newTestServer(t)
	get := func(path string) (int, string, []byte) {
		w := do(t, s, "GET", "http://127.0.0.1"+path, loop, nil, nil)
		return w.Code, w.Header().Get("Content-Type"), w.Body.Bytes()
	}
	m := readRowPictureManifest(t)
	n := 0
	for name, f := range m.Textures {
		if n++; n > 40 { // a sample: the whole folder is walked by the asset test
			break
		}
		want, err := static.ReadFile("static/row-pictures/" + f.File)
		if err != nil {
			t.Fatal(err)
		}
		code, ct, body := get("/row-pictures/" + f.File)
		if code != http.StatusOK || ct != "image/png" || !bytes.Equal(body, want) {
			t.Errorf("%s: %d %q %d bytes (manifest %d)", name, code, ct, len(body), f.Bytes)
		}
	}
	want, _ := static.ReadFile("static/row-pictures/map.json")
	if code, ct, body := get("/row-pictures/map.json"); code != http.StatusOK || ct != "application/json" || !bytes.Equal(body, want) {
		t.Errorf("map.json: %d %q %d bytes", code, ct, len(body))
	}
	for _, bad := range []string{"/row-pictures/nope.png", "/row-pictures/../app.js", "/row-pictures/%2e%2e/app.js", "/row-pictures/", "/row-pictures", "/row-pictures/map.png", "/row-pictures/000000000000.webp", "/row-pictures/T_UI_IconWpn2HHarkRifle01_T4R_D.png"} {
		if code, ct, _ := get(bad); code == http.StatusOK && strings.HasPrefix(ct, "image/") {
			t.Errorf("%s must not be served as a picture: %d %q", bad, code, ct)
		}
	}
}

// The Building rows of the Research list find their picture (#1483). A research key in a save is BLD_<m_BuildableSet>, the name of the building set (BLD_BloodWaterExtraction_Patent, BLD_Deathstill_Patent, or without the suffix:
// BLD_ChoamShelterSet), which is not always the name of the building node the picture came from (the table was first keyed by the node: BLD_Choam_PentashieldSurfaceHorizontal_Patent, BLD_DeathStill_Patent, BLD_BasicFabricator_Patent_Patent,
// BLD_AugmentStation-Placeable_Patent, ...), so 22 of the rows had none. realBuildingResearchKeys is every BLD_ research key of a real single-player save of game 1.6.0.0 (autosave of 2026-12-01: 54 keys); the page looks a key up by its exact name.
var realBuildingResearchKeys = []string{
	"BLD_AdvancedSurvivalFabricator_Patent", "BLD_AdvancedVehiclesFabricator_Patent", "BLD_AdvancedWeaponsFabricator_Patent",
	"BLD_AdvancedWearablesFabricator_Patent", "BLD_AmmoContainer_Patent", "BLD_AugmentStation_Patent", "BLD_BasicContainer_Patent",
	"BLD_BasicFabricator_Patent", "BLD_BasicLighting_Patent", "BLD_BloodWaterExtractionAdvanced_Patent", "BLD_BloodWaterExtraction_Patent",
	"BLD_ChoamLevel2Set", "BLD_ChoamPentashieldSurfaceHorizontal_Patent", "BLD_ChoamPentashieldSurfaceVertical_Patent", "BLD_ChoamShelterSet",
	"BLD_ComponentsContainer_Patent", "BLD_Deathstill_Patent", "BLD_FastRefinery_Patent", "BLD_Fremen_Deathstill_Patent", "BLD_IsotopeGenerator_Patent",
	"BLD_LargeOreRefinery_Patent", "BLD_LargeSpiceRefinery_Patent", "BLD_LargeWaterCistern_Patent", "BLD_LargeWindTrap_Patent",
	"BLD_MedicalContainer_Patent", "BLD_MediumChemicalRefinery_Patent", "BLD_MediumOreRefinery_Patent", "BLD_MediumSpiceRefinery_Patent",
	"BLD_MediumStorageContainer_Patent", "BLD_MediumWaterCistern_Patent", "BLD_OreContainer_Patent", "BLD_PolarFabricator_Patent",
	"BLD_PowerGenerator_Patent", "BLD_Recycler_Patent", "BLD_RepairStation_Patent", "BLD_SandContainer_Patent", "BLD_SchematicContainer_Patent",
	"BLD_SmallChemicalRefinery", "BLD_SmallOreRefinery_Patent", "BLD_SmallSpiceRefinery", "BLD_SpiceGenerator_Patent", "BLD_SpiceSilo_Patent",
	"BLD_StorageContainer_Patent", "BLD_SuperCooler_Patent", "BLD_SurvivalFabricator_Patent", "BLD_Totem_Patent", "BLD_Totem_Small_Patent",
	"BLD_VehicleFabricator_Patent", "BLD_WaterCistern_Patent", "BLD_WeaponsFabricator_Patent", "BLD_WearablesFabricator_Patent",
	"BLD_WindTurbineOmni_Patent", "BLD_Windtrap_Patent", "BLD_WindturbineDirectional_Patent",
}

// The keys of the list above with no row picture yet: the node has no texture of its own that the table may use (the shared water cistern texture is never a picture, and two nodes name no building set, see the manifest), so the rows show the
// picture of their building set item (the page's fallback, #1483; web-tests/row-picture-fallback-1483.test.mjs). Each must still have no picture: a key that gains one is taken out of this list.
var buildingResearchKeysWithNoPicture = map[string]bool{
	"BLD_BloodWaterExtractionAdvanced_Patent": true,
	"BLD_BloodWaterExtraction_Patent":         true,
	"BLD_LargeWaterCistern_Patent":            true,
	"BLD_MediumWaterCistern_Patent":           true,
	"BLD_WaterCistern_Patent":                 true,
	"BLD_Windtrap_Patent":                     true,
}

// Every Building research key of a real save has a row picture, except the listed ones; and a key whose building set (its "patent") has an item picture and no row picture is on the list, so none is dropped by a mis-spelt key.
func TestBuildingResearchKeysFindTheirRowPicture(t *testing.T) {
	var rows rowPictureMap
	b, err := static.ReadFile("static/row-pictures/map.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	var items struct {
		IDs map[string]int `json:"ids"`
	}
	b, err = static.ReadFile("static/item-pictures/map.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &items); err != nil {
		t.Fatal(err)
	}
	if len(realBuildingResearchKeys) != 54 {
		t.Fatalf("the list has %d keys, the save had 54", len(realBuildingResearchKeys))
	}
	seen := map[string]bool{}
	with := 0
	for _, k := range realBuildingResearchKeys {
		if seen[k] || !strings.HasPrefix(k, "BLD_") {
			t.Errorf("%s: listed twice or not a building key", k)
		}
		seen[k] = true
		_, has := rows.Keys[k]
		set := strings.TrimPrefix(k, "BLD_")
		_, patent := items.IDs[set]
		if _, ok := items.IDs[set+"_Patent"]; ok {
			patent = true
		}
		switch {
		case has && buildingResearchKeysWithNoPicture[k]:
			t.Errorf("%s now has a row picture: take it out of buildingResearchKeysWithNoPicture", k)
		case !has && !buildingResearchKeysWithNoPicture[k] && patent:
			t.Errorf("%s has no row picture, though its building set has an item picture: re-key the row (the node is named differently from the set)", k)
		case !has && !buildingResearchKeysWithNoPicture[k]:
			t.Errorf("%s has no row picture and is not listed as having none", k)
		}
		if has {
			with++
		}
	}
	if with != 48 {
		t.Errorf("%d of 54 Building research keys have a picture, want 48 (6 listed as having none)", with)
	}
	for k := range buildingResearchKeysWithNoPicture {
		if !seen[k] {
			t.Errorf("%s is in buildingResearchKeysWithNoPicture but not in the save's list", k)
		}
	}
	// a key spelled with a doubled suffix (BLD_X_Patent_Patent) or the node's chapter wording is a node name, not a save key: none may come back
	for k := range rows.Keys {
		if strings.HasPrefix(k, "BLD_") && (strings.HasSuffix(k, "_Patent_Patent") || strings.Contains(k, "-Placeable")) {
			t.Errorf("%s is a node name, not the key a save has", k)
		}
	}
}
