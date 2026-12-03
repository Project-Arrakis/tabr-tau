package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The row pictures of the Research and Crafting lists (#1393): per research key the game's icon texture (shown when the row is not selected) and rendered texture (shown when it is), one PNG per texture in static/row-pictures/,
// a map from key to the two files (map.json) and a manifest with the provenance of every file and the picture, or the reason for none, of every key (docs/art/row-pictures-manifest.json). These tests need no game: they
// re-hash every embedded picture (file bytes and decoded pixels) and compare it with the manifest, require that every texture a key names is a listed, existing, embedded file, that a key with no picture has a reason, that the map
// is exactly what the manifest says, and that the notices and the page agree. The private refresh step re-reads the game's textures and checks game_pixel_sha256; it is not a test.

const rowPicturesManifestPath = "../../docs/art/row-pictures-manifest.json"

type rowPictureFile struct {
	File            string   `json:"file"`
	Role            []string `json:"role"`
	GameAsset       string   `json:"game_asset"`
	Source          string   `json:"source"`
	PixelSHA256     string   `json:"pixel_sha256"`
	FileSHA256      string   `json:"file_sha256"`
	GamePixelSHA256 string   `json:"game_pixel_sha256"`
	Size            []int    `json:"size"`
	ResizedFrom     []int    `json:"resized_from"`
	Bytes           int      `json:"bytes"`
}

type rowPictureKey struct {
	Icon     *string `json:"icon"`
	Rendered *string `json:"rendered"`
	Reason   string  `json:"reason"`
	Node     string  `json:"node"`
	Kind     string  `json:"kind"`
}

type rowPictureManifest struct {
	Note          string `json:"note"`
	HashDef       string `json:"hash_definition"`
	RuntimeRoot   string `json:"runtimeRoot"`
	MapFile       string `json:"mapFile"`
	SourceLicence string `json:"sourceLicence"`
	Summary       struct {
		Keys     int `json:"keys"`
		WithBoth int `json:"with_both"`
		WithOne  int `json:"with_one"`
		WithNone int `json:"with_none"`
		Textures int `json:"textures"`
		Bytes    int `json:"bytes"`
		MaxSide  int `json:"max_side"`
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

var (
	rowSha256Hex  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	rowTextureRe  = regexp.MustCompile(`^T_[A-Za-z0-9_]+$`) // the page accepts no other file name (rowPicFile in app.js)
	rowGameAssets = regexp.MustCompile(`^(Dune|DLC)/[A-Za-z0-9_/]+/T_[A-Za-z0-9_]+$`)
)

const (
	rowPicMaxSide  = 48
	rowPicMaxFile  = 16 << 10
	rowPicMaxTotal = 4 << 20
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
	total := 0
	for name, f := range m.Textures {
		if !rowTextureRe.MatchString(name) || f.File != name+".png" {
			t.Errorf("%s: needs a T_ texture name and the file <texture>.png, not %q", name, f.File)
			continue
		}
		listed[f.File] = true
		if !rowGameAssets.MatchString(f.GameAsset) || !strings.HasSuffix(f.GameAsset, "/"+name) || f.Source == "" || !strings.Contains(f.Source, "game") {
			t.Errorf("%s: game_asset %q / source %q: needs the texture's path in the game's content (Dune/... or DLC/...) and a game source", name, f.GameAsset, f.Source)
		}
		for _, h := range []string{f.PixelSHA256, f.FileSHA256, f.GamePixelSHA256} {
			if !rowSha256Hex.MatchString(h) {
				t.Errorf("%s: %q is not a SHA-256", name, h)
			}
		}
		if len(f.Role) == 0 {
			t.Errorf("%s: no role (icon or rendered)", name)
		}
		for _, r := range f.Role {
			if r != "icon" && r != "rendered" {
				t.Errorf("%s: role %q", name, r)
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
		if len(b) > rowPicMaxFile {
			t.Errorf("%s is %d bytes: keep the pictures small", f.File, len(b))
		}
		total += len(b)
	}
	if total > rowPicMaxTotal {
		t.Errorf("the pictures are %d bytes together; keep them under %d", total, rowPicMaxTotal)
	}
	if m.Summary.Textures != len(m.Textures) || m.Summary.Bytes != total || m.Summary.MaxSide != rowPicMaxSide {
		t.Errorf("summary %+v does not match %d textures / %d bytes", m.Summary, len(m.Textures), total)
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
	if len(entries) != len(m.Textures)+1 {
		t.Errorf("%d embedded files, %d textures and the map in the manifest", len(entries), len(m.Textures))
	}
}

// Every key names only listed textures (so the file exists), uses each texture in the role the manifest gives, a key with no picture has a reason, no texture is unused, and the shared water cistern texture is never a picture.
func TestRowPictureKeysReferenceExistingTextures(t *testing.T) {
	m := readRowPictureManifest(t)
	used := map[string]map[string]bool{}
	use := func(tex *string, role, key string) {
		if tex == nil {
			return
		}
		f, ok := m.Textures[*tex]
		if !ok {
			t.Errorf("%s: the %s texture %s is not a listed file", key, role, *tex)
			return
		}
		has := false
		for _, r := range f.Role {
			has = has || r == role
		}
		if !has {
			t.Errorf("%s: %s is used as the %s texture but the manifest gives it the roles %v", key, *tex, role, f.Role)
		}
		if used[*tex] == nil {
			used[*tex] = map[string]bool{}
		}
		used[*tex][role] = true
		if *tex == "T_UI_IconPlacChoamWatercisternSmall01I_D" {
			t.Errorf("%s: the shared water cistern texture is never a picture", key)
		}
	}
	both, one, none := 0, 0, 0
	for key, e := range m.Keys {
		if key == "" || e.Node == "" || e.Kind == "" {
			t.Errorf("key %q: needs its game node and kind: %+v", key, e)
		}
		use(e.Icon, "icon", key)
		use(e.Rendered, "rendered", key)
		switch {
		case e.Icon != nil && e.Rendered != nil:
			both++
		case e.Icon != nil || e.Rendered != nil:
			one++
		default:
			none++
		}
		if (e.Icon == nil || e.Rendered == nil) && e.Reason == "" {
			t.Errorf("key %s has no picture (or one) and no reason", key)
		}
	}
	for name, f := range m.Textures {
		for _, r := range f.Role {
			if !used[name][r] {
				t.Errorf("%s is listed with the role %s but no key uses it that way", name, r)
			}
		}
	}
	if m.Summary.Keys != len(m.Keys) || m.Summary.WithBoth != both || m.Summary.WithOne != one || m.Summary.WithNone != none {
		t.Errorf("summary %+v, counted %d keys: %d with both, %d with one, %d with none", m.Summary, len(m.Keys), both, one, none)
	}
	if both < 1100 {
		t.Errorf("only %d keys have both pictures: the table has been emptied", both)
	}
	// a few keys the page relies on (a recipe, a building patent and a group), and the crafting rule (a recipe id is the key without RCP_)
	for _, k := range []string{"RCP_HarkAr5_Recipe", "BLD_AmmoContainer_Patent", "DA_GRP_ChromiumBuggy"} {
		if e, ok := m.Keys[k]; !ok || e.Icon == nil || e.Rendered == nil {
			t.Errorf("%s must have both pictures: %+v", k, e)
		}
	}
}

type rowPictureMap struct {
	Textures []string          `json:"textures"`
	Keys     map[string][]*int `json:"keys"`
}

// map.json is exactly what the manifest says: the textures in order, and for each key with a picture the index of its icon and of its rendered texture (null for none); a key with no picture is not in it.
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
	want := make([]string, 0, len(m.Textures))
	for n := range m.Textures {
		want = append(want, n)
	}
	sort.Strings(want)
	if strings.Join(mp.Textures, ",") != strings.Join(want, ",") {
		t.Fatalf("map.json lists %d textures, the manifest %d (or in another order)", len(mp.Textures), len(want))
	}
	for _, n := range mp.Textures {
		if !rowTextureRe.MatchString(n) {
			t.Errorf("texture name %q is not one the page will accept", n)
		}
	}
	pick := func(i *int) *string {
		if i == nil {
			return nil
		}
		if *i < 0 || *i >= len(mp.Textures) {
			t.Errorf("index %d is out of the texture list", *i)
			return nil
		}
		s := mp.Textures[*i]
		return &s
	}
	same := func(a, b *string) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
	withPicture := 0
	for key, e := range m.Keys {
		pair, ok := mp.Keys[key]
		if e.Icon == nil && e.Rendered == nil {
			if ok {
				t.Errorf("%s has no picture in the manifest but is in the map", key)
			}
			continue
		}
		withPicture++
		if !ok || len(pair) != 2 {
			t.Errorf("%s is missing from the map or has %d entries", key, len(pair))
			continue
		}
		if !same(pick(pair[0]), e.Icon) || !same(pick(pair[1]), e.Rendered) {
			t.Errorf("%s: the map and the manifest name different textures", key)
		}
	}
	if len(mp.Keys) != withPicture {
		t.Errorf("the map has %d keys, the manifest %d with a picture", len(mp.Keys), withPicture)
	}
}

// The notices name the folder, the manifest, the owner of the art and the removal on request; the page builds a file name in one place only, from a texture name of the table.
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
	b, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	if n := strings.Count(page, "'/row-pictures/' + t"); n != 1 || !strings.Contains(page, "/^T_[A-Za-z0-9_]+$/.test(t)") {
		t.Errorf("app.js builds a /row-pictures/ file name %d times; the one use must come from a texture name of the table and pass the name check", n)
	}
	if strings.Contains(page, "/row-pictures/${") {
		t.Error("app.js builds a /row-pictures/ file name from a template: only the table's texture name may make one")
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
	for _, bad := range []string{"/row-pictures/nope.png", "/row-pictures/../app.js", "/row-pictures/%2e%2e/app.js", "/row-pictures/", "/row-pictures", "/row-pictures/map.png", "/row-pictures/T_UI_IconWpn2HHarkRifle01_T4_D.webp"} {
		if code, ct, _ := get(bad); code == http.StatusOK && strings.HasPrefix(ct, "image/") {
			t.Errorf("%s must not be served as a picture: %d %q", bad, code, ct)
		}
	}
}
