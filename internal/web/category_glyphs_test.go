package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"testing"
)

// The one glyph picture of the Research rail (#1416): the game's cube texture T_UI_CatIconPolar_D for the Water Discipline tab button, embedded unchanged. It is listed in the art manifest (categoryGlyphs) with its size, file hash and
// decoded-pixel hash, the notices name the folder and the caveat, the style sheet shows it as a mask, and it is served from the fixed list of embedded files. A static asset: nothing here is a write path.

type categoryGlyphFile struct {
	File        string `json:"file"`
	Key         string `json:"key"`
	Bytes       int    `json:"bytes"`
	SHA256      string `json:"sha256"`
	PixelSHA256 string `json:"pixelSha256"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	GameTexture string `json:"gameTexture"`
	GameFolder  string `json:"gameFolder"`
	Source      string `json:"source"`
}

func readCategoryGlyphs(t *testing.T) (string, []categoryGlyphFile) {
	t.Helper()
	b, err := os.ReadFile(lccManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		CategoryGlyphs struct {
			RuntimeRoot string              `json:"runtimeRoot"`
			Files       []categoryGlyphFile `json:"files"`
		} `json:"categoryGlyphs"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("art-manifest.json: %v", err)
	}
	return m.CategoryGlyphs.RuntimeRoot, m.CategoryGlyphs.Files
}

func TestCategoryGlyphsMatchTheArtManifestAndTheNotice(t *testing.T) {
	root, files := readCategoryGlyphs(t)
	if root != "internal/web/static/category-glyphs/" {
		t.Fatalf("categoryGlyphs runtimeRoot %q", root)
	}
	if len(files) != 1 {
		t.Fatalf("%d glyph files in the manifest, want 1 (the cube of the Water Discipline tab)", len(files))
	}
	f := files[0]
	if f.File != "water-discipline-cube.png" || f.Key != "tab_water_discipline" || f.GameTexture != "T_UI_CatIconPolar_D" || f.GameFolder == "" || !strings.Contains(f.Source, "installed game") {
		t.Errorf("the entry must name the game texture, its folder in the game, its key and where it was read: %+v", f)
	}
	embedded, err := static.ReadFile("static/category-glyphs/" + f.File)
	if err != nil {
		t.Fatalf("%s is in the manifest but not embedded: %v", f.File, err)
	}
	sum := sha256.Sum256(embedded)
	if len(embedded) != f.Bytes || hex.EncodeToString(sum[:]) != f.SHA256 {
		t.Errorf("%s: %d bytes / hash %s, manifest says %d / %s", f.File, len(embedded), hex.EncodeToString(sum[:]), f.Bytes, f.SHA256)
	}
	if w, h, ok := pngSize(embedded); !ok || w != f.Width || h != f.Height || w != 80 || h != 80 {
		t.Errorf("%s is %dx%d (manifest %dx%d), the game's glyph texture is an 80 x 80 PNG", f.File, w, h, f.Width, f.Height)
	}
	if len(f.PixelSHA256) != 64 {
		t.Errorf("the manifest must carry the decoded-pixel hash: %q", f.PixelSHA256)
	}
	entries, err := fs.ReadDir(static, "static/category-glyphs")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != f.File {
		t.Errorf("static/category-glyphs holds %d entries, want only %s", len(entries), f.File)
	}
	notice, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"internal/web/static/category-glyphs/", "T_UI_CatIconPolar_D", "categoryGlyphs", "belongs to Funcom", "not covered by this repository's MIT licence", "removed on request"} {
		if !strings.Contains(string(notice), must) {
			t.Errorf("docs/art-notice.md does not say %q about the cube glyph", must)
		}
	}
	third, err := os.ReadFile("../notices/THIRD-PARTY-NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"internal/web/static/category-glyphs/water-discipline-cube.png", "Funcom", "removed on request"} {
		if !strings.Contains(string(third), must) {
			t.Errorf("THIRD-PARTY-NOTICES.md does not say %q about the cube glyph", must)
		}
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), "mask:url(category-glyphs/water-discipline-cube.png)") {
		t.Error("app.css does not show the glyph as a mask")
	}
	page, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(page), "category-glyphs/") != 1 { // only the comment names the folder: the page builds no file name from data
		t.Errorf("app.js names category-glyphs/ %d times, want the one comment", strings.Count(string(page), "category-glyphs/"))
	}
}

func TestCategoryGlyphIsServedFromAFixedList(t *testing.T) {
	s := newTestServer(t)
	get := func(path string) (int, string, []byte) {
		w := do(t, s, "GET", "http://127.0.0.1"+path, loop, nil, nil)
		return w.Code, w.Header().Get("Content-Type"), w.Body.Bytes()
	}
	want, err := static.ReadFile("static/category-glyphs/water-discipline-cube.png")
	if err != nil {
		t.Fatal(err)
	}
	if code, ct, body := get("/category-glyphs/water-discipline-cube.png"); code != http.StatusOK || ct != "image/png" || !bytes.Equal(body, want) {
		t.Errorf("the glyph: %d %q %d bytes", code, ct, len(body))
	}
	for _, bad := range []string{"/category-glyphs/nope.png", "/category-glyphs/../app.js", "/category-glyphs/%2e%2e/app.js", "/category-glyphs/", "/category-glyphs", "/category-glyphs/T_UI_CatIconPolar_D.webp", "/category-glyphs/t_ui_caticonpolar_d.png"} {
		if code, ct, _ := get(bad); code == http.StatusOK && strings.HasPrefix(ct, "image/") {
			t.Errorf("%s must not be served as a picture: %d %q", bad, code, ct)
		}
	}
}
