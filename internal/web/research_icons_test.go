package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The pictures of the Water Discipline research cards (#1359): the game's own grey item textures of the tab's 64 entries, 59 files at 128 px, and the game's padlock. Every file is listed in the art manifest (researchIcons) with its source
// texture, size and hash, the embedded file is exactly that file, the notice names the folder, the page maps every one of the tab's 64 keys to a listed file, and the stylesheet draws the padlock from the one fixed file. The files are
// static assets: nothing here is a write path, and the file a card shows comes from a table in the page, never from the save.

type researchIconFile struct {
	File         string   `json:"file"`
	Role         string   `json:"role"`
	ResearchKeys []string `json:"researchKeys"`
	Bytes        int      `json:"bytes"`
	SHA256       string   `json:"sha256"`
	Width        int      `json:"width"`
	Height       int      `json:"height"`
	GameTexture  string   `json:"gameTexture"`
	GameFolder   string   `json:"gameFolder"`
	Source       string   `json:"source"`
}

func readResearchIcons(t *testing.T) []researchIconFile {
	t.Helper()
	b, err := os.ReadFile(lccManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		ResearchIcons struct {
			RuntimeRoot string             `json:"runtimeRoot"`
			Files       []researchIconFile `json:"files"`
		} `json:"researchIcons"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("art-manifest.json: %v", err)
	}
	if m.ResearchIcons.RuntimeRoot != "internal/web/static/research/" {
		t.Fatalf("researchIcons runtimeRoot %q", m.ResearchIcons.RuntimeRoot)
	}
	return m.ResearchIcons.Files
}

// the 64 keys of the tab, read from the table in internal/ops/research_polar.go (gameResearch), so a key added there without a picture fails here
func researchTabKeys(t *testing.T) []string {
	t.Helper()
	src, err := os.ReadFile("../ops/research_polar.go")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)var gameResearch = map\[string\]researchNode\{(.*?)\r?\n\}`).FindStringSubmatch(string(src))
	if block == nil {
		t.Fatal("gameResearch not found in research_polar.go")
	}
	var keys []string
	for _, m := range regexp.MustCompile(`(?m)^\s*"([A-Za-z0-9_]+)":\s*\{`).FindAllStringSubmatch(block[1], -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	if len(keys) != 64 {
		t.Fatalf("%d keys read from gameResearch, the tab has 64", len(keys))
	}
	return keys
}

func TestResearchIconsMatchTheArtManifestAndTheNotice(t *testing.T) {
	files := readResearchIcons(t)
	notice, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	third, err := os.ReadFile("../notices/THIRD-PARTY-NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]researchIconFile{}
	total := 0
	for _, f := range files {
		if f.File == "" || strings.Contains(f.File, "/") || !strings.HasSuffix(f.File, ".webp") || f.Source == "" || !strings.HasPrefix(f.GameTexture, "T_UI_") || !regexp.MustCompile(`^(Dune|DLC)/[A-Za-z0-9_/]+$`).MatchString(f.GameFolder) {
			t.Errorf("entry %+v: needs a .webp name in the folder, the game texture (T_UI_...), its folder in the game's content (Dune/... or DLC/..., no /Game/ root) and a source", f)
			continue
		}
		if _, dup := listed[f.File]; dup {
			t.Errorf("%s is listed twice", f.File)
		}
		listed[f.File] = f
		embedded, err := static.ReadFile("static/research/" + f.File)
		if err != nil {
			t.Errorf("%s is in the manifest but not embedded: %v", f.File, err)
			continue
		}
		sum := sha256.Sum256(embedded)
		if len(embedded) != f.Bytes || hex.EncodeToString(sum[:]) != f.SHA256 {
			t.Errorf("%s: %d bytes / hash %s, manifest says %d / %s", f.File, len(embedded), hex.EncodeToString(sum[:])[:12], f.Bytes, f.SHA256[:12])
		}
		if w, h, ok := webpSize(embedded); !ok || w != 128 || h != 128 || f.Width != 128 || f.Height != 128 {
			t.Errorf("%s is %dx%d (manifest %dx%d), the pictures are 128 x 128 WebP", f.File, w, h, f.Width, f.Height)
		}
		if len(embedded) > 24<<10 {
			t.Errorf("%s is %d bytes: keep the pictures small", f.File, len(embedded))
		}
		total += len(embedded)
		if f.File == "padlock.webp" {
			if f.GameTexture != "T_UI_IconTechtreeLocked_D" || len(f.ResearchKeys) != 0 {
				t.Errorf("padlock entry: %+v", f)
			}
		} else if len(f.ResearchKeys) == 0 {
			t.Errorf("%s names no research key", f.File)
		}
	}
	if len(files) != 60 {
		t.Errorf("%d files in the manifest, want the 59 pictures and the padlock", len(files))
	}
	if total > 600<<10 {
		t.Errorf("the pictures are %d bytes together; keep them under 600 KiB", total)
	}
	// no stray: every embedded file of the folder is in the manifest
	entries, err := fs.ReadDir(static, "static/research")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, ok := listed[e.Name()]; !ok || e.IsDir() {
			t.Errorf("static/research/%s is embedded but not listed in the manifest", e.Name())
		}
	}
	if len(entries) != len(files) {
		t.Errorf("%d embedded files, %d in the manifest", len(entries), len(files))
	}
	// the notice names the folder, the manifest section and the terms
	for _, must := range []string{"internal/web/static/research/", "researchIcons", "Water Discipline", "belongs to Funcom", "not covered by this repository's MIT licence", "removed on request"} {
		if !strings.Contains(string(notice), must) {
			t.Errorf("docs/art-notice.md does not say %q about the research pictures", must)
		}
	}
	for _, must := range []string{"internal/web/static/research/", "Water Discipline research", "Funcom", "removed on request"} {
		if !strings.Contains(string(third), must) {
			t.Errorf("THIRD-PARTY-NOTICES.md does not say %q about the research pictures", must)
		}
	}
}

// Every one of the tab's 64 keys has a picture in the table of the page, the table names a listed file for it, and the manifest says the same keys for each file; the file a key resolves to is the one the manifest lists for it.
func TestEveryResearchTabKeyHasAListedPicture(t *testing.T) {
	files := readResearchIcons(t)
	keyFile := map[string]string{}
	for _, f := range files {
		for _, k := range f.ResearchKeys {
			if prev, dup := keyFile[k]; dup {
				t.Errorf("%s is listed for %s and %s", k, prev, f.File)
			}
			keyFile[k] = f.File
		}
	}
	page, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)const RSICONS = \{(.*?)\r?\n\};`).FindStringSubmatch(string(page))
	if block == nil {
		t.Fatal("RSICONS not found in app.js")
	}
	table := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s+([A-Za-z0-9_]+): '([A-Za-z0-9_]+)',?\r?$`).FindAllStringSubmatch(block[1], -1) {
		if _, dup := table[m[1]]; dup {
			t.Errorf("RSICONS names %s twice", m[1])
		}
		table[m[1]] = m[2]
	}
	keys := researchTabKeys(t)
	if len(table) != len(keys) || len(keyFile) != len(keys) {
		t.Errorf("RSICONS has %d keys, the manifest lists %d, the tab has %d", len(table), len(keyFile), len(keys))
	}
	for _, k := range keys {
		f, ok := table[k]
		if !ok {
			t.Errorf("RSICONS has no picture for %s", k)
			continue
		}
		if keyFile[k] != f+".webp" {
			t.Errorf("%s: the page says %s.webp, the manifest lists %q", k, f, keyFile[k])
		}
	}
	// the stylesheet draws the padlock from the one fixed file, and the page never builds a file name from anything but the table
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), "research/padlock.webp") {
		t.Error("app.css does not draw the padlock from research/padlock.webp")
	}
	// the one place a file name is built is the picture of a card, from c.icon (which is rsIcon(key): a value of the table); no other template or concatenation puts anything after /research/
	if n := strings.Count(string(page), "research/${") + strings.Count(string(page), "research/' +") + strings.Count(string(page), "research/\" +"); n != 1 || !strings.Contains(string(page), "src=\"/research/${c.icon}.webp\"") {
		t.Errorf("app.js builds a /research/ file name %d times; the one use is the picture of a card, from c.icon (the table)", n)
	}
}

// The pictures are served from the fixed list of embedded files with their picture type; an unknown name, a path out of the folder and another extension are never pictures.
func TestResearchIconsAreServedFromAFixedList(t *testing.T) {
	s := newTestServer(t)
	get := func(path string) (int, string, int) {
		w := do(t, s, "GET", "http://127.0.0.1"+path, loop, nil, nil)
		return w.Code, w.Header().Get("Content-Type"), w.Body.Len()
	}
	for _, f := range readResearchIcons(t) {
		code, ct, n := get("/research/" + f.File)
		if code != http.StatusOK || ct != "image/webp" || n != f.Bytes {
			t.Errorf("%s: %d %q %d bytes (manifest %d)", f.File, code, ct, n, f.Bytes)
		}
	}
	for _, bad := range []string{"/research/nope.webp", "/research/../app.js", "/research/%2e%2e/app.js", "/research/", "/research", "/research/padlock.png", "/research/PADLOCK.webp"} {
		if code, ct, _ := get(bad); code == http.StatusOK && strings.HasPrefix(ct, "image/") {
			t.Errorf("%s must not be served as a picture: %d %q", bad, code, ct)
		}
	}
}
