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
	"strconv"
	"strings"
	"testing"
)

// The item pictures (#1389): one PNG per picture in static/item-pictures/ (named by the first 12 hex digits of its SHA-256, #1438; textures that scale to the same bytes share a file), a map from item id to file (map.json) and a manifest with one entry per catalog item
// (docs/art/item-pictures-manifest.json). These tests need no game: they re-hash every embedded picture and compare it with the manifest, require that every catalog
// item has a picture entry or a listed reason for having none, that no generic or placeholder texture stands in for a picture, and that none of the console's palette
// tiles (CC BY-NC-SA 4.0, generated images, not game textures) is shipped. The private refresh step re-reads the game's textures and checks game_pixel_sha256; it is not a test.

const itemPicturesManifestPath = "../../docs/art/item-pictures-manifest.json"

type itemPictureEntry struct {
	ID              string `json:"id"`
	Texture         string `json:"texture"`
	Source          string `json:"source"`
	File            string `json:"file"`
	PixelSHA256     string `json:"pixel_sha256"`
	FileSHA256      string `json:"file_sha256"`
	GamePixelSHA256 string `json:"game_pixel_sha256"`
	Size            []int  `json:"size"`
	ResizedFrom     []int  `json:"resized_from"`
	Verdict         string `json:"verdict"`
	ExportSet       string `json:"export_set"`
	RowTexture      string `json:"row_texture"`
	Reason          string `json:"reason"`
}

type itemPictureManifest struct {
	RuntimeRoot              string   `json:"runtimeRoot"`
	MapFile                  string   `json:"mapFile"`
	ExcludedNcSa             []string `json:"excludedNcSa"`
	ExcludedNcSaUnattributed []string `json:"excludedNcSaUnattributed"`
	Summary                  struct {
		Items    int            `json:"items"`
		BySource map[string]int `json:"by_source"`
		Textures int            `json:"textures"`
		Files    int            `json:"files"`
		Bytes    int            `json:"bytes"`
	} `json:"summary"`
	Items map[string]itemPictureEntry `json:"items"`
}

func readItemPictureManifest(t *testing.T) itemPictureManifest {
	t.Helper()
	b, err := os.ReadFile(itemPicturesManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m itemPictureManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("item-pictures-manifest.json: %v", err)
	}
	return m
}

func catalogItemIDs(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("../catalog/items.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	return ids
}

// The pixel hash of the manifest: sha256 over the width and the height as 4 bytes big-endian each, then the raw 8-bit RGBA pixels (not premultiplied), so a re-encoded file keeps its hash.
func pixelHash(t *testing.T, b []byte) (string, int, int) {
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
	} else { // any other PNG kind: the straight colour of each pixel (a picture that needs this has lost the colour of its transparent pixels, so its hash will differ and the test says so)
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

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// the shared generic game textures an item may show when its row names one (generic-fallback, with a reason), and the textures that are never a picture
var (
	genericItemTextures = map[string]bool{"T_UI_IconTmogItemVariant_D": true, "T_UI_IconTmogItemSwatches_D": true, "T_UI_IconContractWrappedPackage_D": true, "T_UI_IconContractGenericNotebook_D": true, "T_UI_IconWpn2HHammer01_D": true}
	neverAPicture       = map[string]bool{"T_UI_IconPlacChoamWatercisternSmall01I_D": true, "T_UI_WIPBadge_D": true, "T_UI_PlaceholderIcon_D": true}
)

const itemPictureMaxSide = 64

func TestItemPicturesEveryCatalogItemHasAPictureOrAReason(t *testing.T) {
	m := readItemPictureManifest(t)
	if m.RuntimeRoot != "internal/web/static/item-pictures/" || m.MapFile != "internal/web/static/item-pictures/map.json" {
		t.Fatalf("runtimeRoot %q, mapFile %q", m.RuntimeRoot, m.MapFile)
	}
	ids := catalogItemIDs(t)
	if len(ids) < 2000 {
		t.Fatalf("only %d catalog items read", len(ids))
	}
	inCatalog := map[string]bool{}
	for _, id := range ids {
		inCatalog[id] = true
		e, ok := m.Items[id]
		if !ok {
			t.Errorf("%s: no entry in the item pictures manifest (a picture, a generic-fallback or a no-picture with a reason)", id)
			continue
		}
		if e.ID != id {
			t.Errorf("%s: the entry's id field is %q", id, e.ID)
		}
		switch e.Source {
		case "extracted":
			if !strings.HasPrefix(e.Texture, "T_") || e.File != neutralPictureFile(e.FileSHA256) || genericItemTextures[e.Texture] || neverAPicture[e.Texture] {
				t.Errorf("%s: an extracted picture must be the item's own game texture, in the file named by its hash, not a generic or placeholder texture: texture %q file %q", id, e.Texture, e.File)
			}
			if e.RowTexture != "" && e.RowTexture != e.Texture && strings.TrimSpace(e.Reason) == "" {
				t.Errorf("%s: the picture is %s but the item row names %s, and no reason says why", id, e.Texture, e.RowTexture)
			}
		case "generic-fallback":
			if !genericItemTextures[e.Texture] || e.File != neutralPictureFile(e.FileSHA256) || strings.TrimSpace(e.Reason) == "" {
				t.Errorf("%s: a generic-fallback must name one of the shared generic game textures and say why: texture %q reason %q", id, e.Texture, e.Reason)
			}
		case "no-picture":
			if strings.TrimSpace(e.Reason) == "" || e.File != "" || e.Texture != "" || e.PixelSHA256 != "" || e.FileSHA256 != "" {
				t.Errorf("%s: no-picture needs a reason and no file, texture or hash: %+v", id, e)
			}
		default:
			t.Errorf("%s: source %q is none of extracted, generic-fallback, no-picture", id, e.Source)
		}
		if e.Source != "no-picture" {
			if !sha256Hex.MatchString(e.PixelSHA256) || !sha256Hex.MatchString(e.FileSHA256) || !sha256Hex.MatchString(e.GamePixelSHA256) {
				t.Errorf("%s: pixel_sha256, file_sha256 and game_pixel_sha256 must be SHA-256 hashes", id)
			}
			if e.Verdict != "identical" && e.Verdict != "resized" {
				t.Errorf("%s: verdict %q is neither identical nor resized", id, e.Verdict)
			}
			if e.ExportSet == "" {
				t.Errorf("%s: no export_set (where the game texture was read)", id)
			}
		}
	}
	for id := range m.Items {
		if !inCatalog[id] {
			t.Errorf("%s: an entry of the manifest that is not a catalog item", id)
		}
	}
	// the summary is the list
	by := map[string]int{}
	files := map[string]bool{}
	textures := map[string]bool{}
	for _, e := range m.Items {
		by[e.Source]++
		if e.File != "" {
			files[e.File] = true
			textures[e.Texture] = true
		}
	}
	if m.Summary.Items != len(m.Items) || m.Summary.Textures != len(textures) || m.Summary.Files != len(files) || len(m.Summary.BySource) != len(by) {
		t.Errorf("summary says %d items / %d textures / %d files / %v, the entries say %d / %d / %d / %v", m.Summary.Items, m.Summary.Textures, m.Summary.Files, m.Summary.BySource, len(m.Items), len(textures), len(files), by)
	}
	for k, n := range by {
		if m.Summary.BySource[k] != n {
			t.Errorf("summary by_source %s = %d, the entries say %d", k, m.Summary.BySource[k], n)
		}
	}
}

// None of the console's generated swatch tiles (CC BY-NC-SA 4.0) is shipped: each of those items, and the four palette tiles of unknown origin, shows the shared swatches game texture; no embedded file is named like one of them.
func TestItemPicturesShipNoNcSaTile(t *testing.T) {
	m := readItemPictureManifest(t)
	if len(m.ExcludedNcSa) != 112 || len(m.ExcludedNcSaUnattributed) != 4 {
		t.Fatalf("the manifest lists %d excluded swatch tiles and %d unattributed ones, want 112 and 4", len(m.ExcludedNcSa), len(m.ExcludedNcSaUnattributed))
	}
	for _, id := range append(append([]string{}, m.ExcludedNcSa...), m.ExcludedNcSaUnattributed...) {
		e, ok := m.Items[id]
		if !ok {
			t.Errorf("%s: listed as excluded but has no entry", id)
			continue
		}
		if e.Source != "generic-fallback" || e.Texture != "T_UI_IconTmogItemSwatches_D" || !strings.HasPrefix(e.Reason, "excluded: NC-SA source") {
			t.Errorf("%s: an excluded NC-SA tile must show the shared swatches texture with reason 'excluded: NC-SA source': %+v", id, e)
		}
		if _, err := static.ReadFile("static/item-pictures/" + id + ".png"); err == nil {
			t.Errorf("%s.png is embedded: the console's palette tile must not ship", id)
		}
	}
	entries, err := fs.ReadDir(static, "static/item-pictures")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "map.json" && !neutralPictureName.MatchString(e.Name()) {
			t.Errorf("static/item-pictures/%s: only picture files named by their content hash (12 hex digits, .png) and map.json belong in this folder", e.Name())
		}
	}
}

func TestItemPicturesAreTheRecordedFiles(t *testing.T) {
	m := readItemPictureManifest(t)
	seen := map[string]itemPictureEntry{}
	total := 0
	ids := make([]string, 0, len(m.Items))
	for id := range m.Items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		e := m.Items[id]
		if e.File == "" {
			continue
		}
		if first, ok := seen[e.File]; ok { // the items that share a texture record the same file facts
			if first.PixelSHA256 != e.PixelSHA256 || first.FileSHA256 != e.FileSHA256 || first.Verdict != e.Verdict { // two textures can scale to the same picture, so the game pixel hash and the texture may differ
				t.Errorf("%s: records other facts for %s than %s does", id, e.File, first.ID)
			}
			continue
		}
		seen[e.File] = e
		b, err := static.ReadFile("static/item-pictures/" + e.File)
		if err != nil {
			t.Errorf("%s: %s is in the manifest but not embedded: %v", id, e.File, err)
			continue
		}
		total += len(b)
		sum := sha256.Sum256(b)
		if e.File != neutralPictureFile(hex.EncodeToString(sum[:])) {
			t.Errorf("%s: %s is not named by its content: want %s", id, e.File, neutralPictureFile(hex.EncodeToString(sum[:])))
		}
		if hex.EncodeToString(sum[:]) != e.FileSHA256 {
			t.Errorf("%s: the bytes of %s hash to %s, the manifest says %s", id, e.File, hex.EncodeToString(sum[:]), e.FileSHA256)
		}
		ph, w, h := pixelHash(t, b)
		if ph != e.PixelSHA256 {
			t.Errorf("%s: the pixels of %s hash to %s, the manifest says %s", id, e.File, ph, e.PixelSHA256)
		}
		if len(e.Size) != 2 || e.Size[0] != w || e.Size[1] != h {
			t.Errorf("%s: %s is %dx%d, the manifest says %v", id, e.File, w, h, e.Size)
		}
		if w > itemPictureMaxSide || h > itemPictureMaxSide || (w != itemPictureMaxSide && h != itemPictureMaxSide) && e.Verdict == "resized" {
			t.Errorf("%s: %s is %dx%d, the pictures are scaled so the longest side is %d px", id, e.File, w, h, itemPictureMaxSide)
		}
		switch e.Verdict {
		case "identical":
			if e.GamePixelSHA256 != e.PixelSHA256 || e.ResizedFrom != nil {
				t.Errorf("%s: verdict identical needs the game's pixel hash and no resized_from: %+v", id, e)
			}
		case "resized":
			if len(e.ResizedFrom) != 2 || e.ResizedFrom[0] < w || e.ResizedFrom[1] < h || (e.ResizedFrom[0] == w && e.ResizedFrom[1] == h) || e.GamePixelSHA256 == e.PixelSHA256 {
				t.Errorf("%s: verdict resized needs the larger size of the game texture (resized_from) and its own hash: %+v", id, e)
			}
		}
		if !bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
			t.Errorf("%s: %s is not a PNG", id, e.File)
		}
	}
	if total != m.Summary.Bytes {
		t.Errorf("the embedded pictures are %d bytes, the summary says %d", total, m.Summary.Bytes)
	}
	if total > 8<<20 {
		t.Errorf("the item pictures are %d bytes together; keep them under 8 MiB", total)
	}
	// no stray file: every embedded picture is a listed one
	entries, err := fs.ReadDir(static, "static/item-pictures")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range entries {
		if f.Name() == "map.json" {
			continue
		}
		n++
		if _, ok := seen[f.Name()]; !ok {
			t.Errorf("static/item-pictures/%s is embedded but no item of the manifest uses it", f.Name())
		}
	}
	if n != len(seen) {
		t.Errorf("%d embedded pictures, %d listed files", n, len(seen))
	}
}

// map.json is the table the page uses: item id to the index of its texture, and the texture names with their indexes; an item with no picture is not in it.
func TestItemPictureMapMatchesTheManifest(t *testing.T) {
	m := readItemPictureManifest(t)
	b, err := static.ReadFile("static/item-pictures/map.json")
	if err != nil {
		t.Fatal(err)
	}
	// the table: ids -> index and textures -> index (numbers only, so the file is small); the page inverts the second table once
	var tab struct {
		IDs      map[string]int `json:"ids"`
		Textures map[string]int `json:"textures"`
	}
	if err := json.Unmarshal(b, &tab); err != nil {
		t.Fatal(err)
	}
	byIndex := map[int]string{}
	for name, n := range tab.Textures {
		if prev, dup := byIndex[n]; dup {
			t.Errorf("map.json gives index %d to %s and %s", n, prev, name)
		}
		byIndex[n] = name
	}
	want := 0
	for id, e := range m.Items {
		n, in := tab.IDs[id]
		if e.Source == "no-picture" {
			if in {
				t.Errorf("%s has no picture but is in map.json", id)
			}
			continue
		}
		want++
		if !in || byIndex[n]+".png" != e.File {
			t.Errorf("%s: map.json says %q, the manifest file is %s", id, byIndex[n], e.File)
		}
	}
	if len(tab.IDs) != want {
		t.Errorf("map.json has %d ids, the manifest has %d with a picture", len(tab.IDs), want)
	}
	files := map[string]bool{}
	for _, e := range m.Items {
		if e.File != "" {
			files[strings.TrimSuffix(e.File, ".png")] = true
		}
	}
	if len(tab.Textures) != len(files) {
		t.Errorf("map.json lists %d textures, the manifest uses %d", len(tab.Textures), len(files))
	}
	for name := range tab.Textures {
		if !files[name] {
			t.Errorf("map.json lists %s, which no item uses", name)
		}
	}
	if len(b) > 400<<10 {
		t.Errorf("map.json is %d bytes: it is read by every page load, keep it small", len(b))
	}
}

// One plate behind every picture (#1533, replacing the dark or light plate of #1470 and #1492): the style sheet names one colour, --pic-plate, a muted warm mid-dark tone, and every picture slot (the row slots of the lists and the cards and queue of the Give item
// picker) takes its background from it. The tone is chosen so that a white glyph and a black glyph both keep at least 3.5:1 against it (WCAG asks 3:1 for graphics). The picture files, the manifests and map.json carry no per-picture plate any more
// (no manifest `plate`, no `dark` list, no luminance rule), and no light plate or dark plate class is left in the page.
func TestEveryPictureSitsOnTheSamePlate(t *testing.T) {
	cssB, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssB)
	decl := regexp.MustCompile(`--pic-plate:\s*#([0-9a-fA-F]{6})\s*;`).FindAllStringSubmatch(css, -1)
	if len(decl) != 1 {
		t.Fatalf("app.css declares --pic-plate %d times, want once", len(decl))
	}
	lum := func(h string) float64 {
		var rgb [3]float64
		for i := range rgb {
			n, err := strconv.ParseUint(h[2*i:2*i+2], 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			v := float64(n) / 255
			if v <= 0.04045 {
				rgb[i] = v / 12.92
			} else {
				rgb[i] = math.Pow((v+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2]
	}
	contrast := func(a, b float64) float64 {
		if a < b {
			a, b = b, a
		}
		return (a + 0.05) / (b + 0.05)
	}
	pl := lum(decl[0][1])
	if w, k := contrast(1, pl), contrast(0, pl); w < 3.5 || k < 3.5 {
		t.Errorf("the plate #%s gives a white glyph %.2f:1 and a black glyph %.2f:1, want at least 3.5:1 for both", decl[0][1], w, k)
	}
	if pl < 0.05 || pl > 0.25 {
		t.Errorf("the plate #%s has luminance %.3f: it must be a mid-dark tone, not near black and not light", decl[0][1], pl)
	}
	for _, sel := range []string{".rowpic{", ".ib-pic{"} {
		i := strings.Index(css, "\n"+sel)
		if i < 0 {
			t.Fatalf("app.css has no %s rule", sel)
		}
		rule := css[i : i+strings.Index(css[i:], "}")]
		if !strings.Contains(rule, "background:var(--pic-plate)") {
			t.Errorf("the %s rule does not take its background from the one plate: %s", sel, rule)
		}
	}
	appJS, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"rowpic-dark", "radial-gradient(circle at 50% 38%,#f6f2e6"} {
		if strings.Contains(css, gone) || strings.Contains(string(appJS), gone) {
			t.Errorf("%q is left in the style sheet or the page: there is one plate", gone)
		}
	}
	for _, p := range []string{"static/item-pictures/map.json", "static/row-pictures/map.json"} {
		b, err := static.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var tab map[string]json.RawMessage
		if err := json.Unmarshal(b, &tab); err != nil {
			t.Fatal(err)
		}
		if _, ok := tab["dark"]; ok {
			t.Errorf("%s still has a dark list", p)
		}
	}
	for _, p := range []string{itemPicturesManifestPath, rowPicturesManifestPath} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{`"plate"`, `"plate_definition"`, `"dark_plate"`} {
			if bytes.Contains(b, []byte(bad)) {
				t.Errorf("%s still has a %s field: the plate is the same for every picture", p, bad)
			}
		}
	}
}

// The generic list of map.json (#1492): the indexes of the files whose manifest entries ALL say source generic-fallback, ascending (the shared Variant and Swatches pictures and a few shared contract and NPC
// pictures). The Customizations list draws no picture slot for them. A file that any item shows as its own picture (extracted) is never in the list, and the list is not the empty list.
func TestItemPictureGenericListMatchesTheManifest(t *testing.T) {
	m := readItemPictureManifest(t)
	own, generic := map[string]bool{}, map[string]bool{}
	for _, e := range m.Items {
		if e.File == "" {
			continue
		}
		if e.Source == "generic-fallback" {
			generic[e.File] = true
		} else {
			own[e.File] = true
		}
	}
	b, err := static.ReadFile("static/item-pictures/map.json")
	if err != nil {
		t.Fatal(err)
	}
	var tab struct {
		Textures map[string]int `json:"textures"`
		Generic  []int          `json:"generic"`
	}
	if err := json.Unmarshal(b, &tab); err != nil {
		t.Fatal(err)
	}
	var want []int
	for name, n := range tab.Textures {
		if generic[name+".png"] && !own[name+".png"] {
			want = append(want, n)
		}
	}
	sort.Ints(want)
	if len(want) < 2 || fmt.Sprint(tab.Generic) != fmt.Sprint(want) {
		t.Errorf("map.json generic list is %d indexes, the manifest has %d files that only generic-fallback entries show (or the list is not ascending)", len(tab.Generic), len(want))
	}
	for _, mustBe := range []string{"T_UI_IconTmogItemVariant_D", "T_UI_IconTmogItemSwatches_D"} {
		found := false
		for _, e := range m.Items {
			if e.Texture != mustBe {
				continue
			}
			found = true
			n, ok := tab.Textures[strings.TrimSuffix(e.File, ".png")]
			if !ok || sort.SearchInts(tab.Generic, n) == len(tab.Generic) || tab.Generic[sort.SearchInts(tab.Generic, n)] != n {
				t.Errorf("%s: the shared %s picture is not in the generic list", e.ID, mustBe)
			}
			break
		}
		if !found {
			t.Errorf("no manifest entry shows %s", mustBe)
		}
	}
}

func TestItemPicturesAreNamedInTheNotices(t *testing.T) {
	notice, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	third, err := os.ReadFile("../notices/THIRD-PARTY-NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"internal/web/static/item-pictures/", "item-pictures-manifest.json", "belongs to Funcom", "CC BY-NC-SA 4.0", "removed on request", "game_pixel_sha256"} {
		if !strings.Contains(string(notice), must) {
			t.Errorf("docs/art-notice.md does not say %q about the item pictures", must)
		}
	}
	for _, must := range []string{"internal/web/static/item-pictures/", "item pictures", "Funcom", "CC BY-NC-SA 4.0", "removed on request"} {
		if !strings.Contains(string(third), must) {
			t.Errorf("THIRD-PARTY-NOTICES.md does not say %q about the item pictures", must)
		}
	}
	// the generator is not in the repository, and the notice and the manifest say so instead of pointing at a private run (#1443)
	if !strings.Contains(string(notice), "The tool that exported and scaled the item textures is not in this repository") {
		t.Error("docs/art-notice.md does not say that the tool that made the item pictures is not in this repository")
	}
	if m, err := os.ReadFile("../../docs/art/item-pictures-manifest.json"); err != nil {
		t.Fatal(err)
	} else if strings.Contains(string(m), "verify-game") || !strings.Contains(string(m), "is not in this repository") {
		t.Error("item-pictures-manifest.json must say the tool is not in this repository and not point at a private run")
	}
	// the README licence paragraph is the front-door statement: it must list this folder among the game art too (#1440)
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"internal/web/static/item-pictures/", "1,265", "game's own textures"} {
		if !strings.Contains(string(readme), must) {
			t.Errorf("README.md does not say %q about the item pictures", must)
		}
	}
}

// The pictures and the map are served from the fixed list of embedded files; another name, a path out of the folder and another extension are never pictures.
func TestItemPicturesAreServedFromAFixedList(t *testing.T) {
	s := newTestServer(t)
	get := func(path string) (int, string, []byte) {
		w := do(t, s, "GET", "http://127.0.0.1"+path, loop, nil, nil)
		return w.Code, w.Header().Get("Content-Type"), w.Body.Bytes()
	}
	m := readItemPictureManifest(t)
	checked := 0
	for _, e := range m.Items {
		if e.File == "" || checked >= 25 {
			continue
		}
		want, err := static.ReadFile("static/item-pictures/" + e.File)
		if err != nil {
			t.Fatal(err)
		}
		code, ct, body := get("/item-pictures/" + e.File)
		if code != http.StatusOK || ct != "image/png" || !bytes.Equal(body, want) {
			t.Errorf("%s: %d %q %d bytes", e.File, code, ct, len(body))
		}
		checked++
	}
	code, ct, body := get("/item-pictures/map.json")
	if code != http.StatusOK || ct != "application/json" || !json.Valid(body) {
		t.Errorf("map.json: %d %q", code, ct)
	}
	for _, bad := range []string{"/item-pictures/nope.png", "/item-pictures/../app.js", "/item-pictures/%2e%2e/app.js", "/item-pictures/", "/item-pictures", "/item-pictures/000000000000.webp", "/item-pictures/T_UI_IconTmogItemVariant_D.png", "/item-pictures/Alexin_HeavyArmor_Swatch.png"} {
		if code, ct, _ := get(bad); code == http.StatusOK && strings.HasPrefix(ct, "image/") {
			t.Errorf("%s must not be served as a picture: %d %q", bad, code, ct)
		}
	}
}
