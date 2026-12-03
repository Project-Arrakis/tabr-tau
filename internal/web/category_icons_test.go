package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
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

// The category icons of the Research, Crafting and Skills rails (#1388): 28 PNG files (14 categories, a plain and a selected file each) copied unchanged from the Dune Docker console. Every file is listed in the art manifest
// (categoryIcons) with its path and commit in the console repository, size and hash; the embedded file is exactly that file; the notices name the folder, the console and the console's own caveat about game art; the page's table
// (CATICONS) maps each category key to two listed files by the console's naming rule; and the files are served from the fixed list of embedded files. They are static assets: nothing here is a write path, and the file a button shows
// comes from the table in the page, never from the save.

type categoryIconFile struct {
	File   string `json:"file"`
	Key    string `json:"key"`
	Role   string `json:"role"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Source string `json:"source"`
}

type categoryIconSection struct {
	RuntimeRoot   string             `json:"runtimeRoot"`
	SourceRepo    string             `json:"sourceRepo"`
	SourceCommit  string             `json:"sourceCommit"`
	SourceLicence string             `json:"sourceLicence"`
	Files         []categoryIconFile `json:"files"`
}

func readCategoryIcons(t *testing.T) categoryIconSection {
	t.Helper()
	b, err := os.ReadFile(lccManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		CategoryIcons categoryIconSection `json:"categoryIcons"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("art-manifest.json: %v", err)
	}
	return m.CategoryIcons
}

// the two file names the console's rule gives a category key: <key>_icon.png and <key>_icon_selected.png; All Categories is the one exception (all_categories_icon.png, all_categories_selected.png)
func categoryFileNames(key string) (plain, selected string) {
	if key == "all_categories" {
		return "all_categories_icon.png", "all_categories_selected.png"
	}
	return key + "_icon.png", key + "_icon_selected.png"
}

func pngSize(b []byte) (int, int, bool) {
	if len(b) < 24 || !bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
		return 0, 0, false
	}
	return int(binary.BigEndian.Uint32(b[16:20])), int(binary.BigEndian.Uint32(b[20:24])), true
}

func TestCategoryIconsMatchTheArtManifestAndTheNotice(t *testing.T) {
	sec := readCategoryIcons(t)
	if sec.RuntimeRoot != "internal/web/static/categories/" {
		t.Fatalf("categoryIcons runtimeRoot %q", sec.RuntimeRoot)
	}
	if sec.SourceRepo != "https://github.com/Red-Blink/dune-awakening-selfhost-docker" || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(sec.SourceCommit) || !strings.Contains(sec.SourceLicence, "MIT") || !strings.Contains(sec.SourceLicence, "RedBlink") {
		t.Errorf("the section must name the console repository, a full commit and its licence: %+v", sec)
	}
	notice, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	third, err := os.ReadFile("../notices/THIRD-PARTY-NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]categoryIconFile{}
	total := 0
	for _, f := range sec.Files {
		if f.File == "" || strings.Contains(f.File, "/") || !strings.HasSuffix(f.File, ".png") || f.Key == "" || (f.Role != "selected" && f.Role != "not selected") || f.Source != "console/web/public/assets/dune/"+f.File {
			t.Errorf("entry %+v: needs a .png name, its category key, its role and its path in the console repository (console/web/public/assets/dune/<file>)", f)
			continue
		}
		plain, selected := categoryFileNames(f.Key)
		if (f.Role == "selected" && f.File != selected) || (f.Role == "not selected" && f.File != plain) {
			t.Errorf("%s: not the file the console's naming rule gives the %s state of %s", f.File, f.Role, f.Key)
		}
		if _, dup := listed[f.File]; dup {
			t.Errorf("%s is listed twice", f.File)
		}
		listed[f.File] = f
		embedded, err := static.ReadFile("static/categories/" + f.File)
		if err != nil {
			t.Errorf("%s is in the manifest but not embedded: %v", f.File, err)
			continue
		}
		sum := sha256.Sum256(embedded)
		if len(embedded) != f.Bytes || hex.EncodeToString(sum[:]) != f.SHA256 {
			t.Errorf("%s: %d bytes / hash %s, manifest says %d / %s", f.File, len(embedded), hex.EncodeToString(sum[:]), f.Bytes, f.SHA256)
		}
		if w, h, ok := pngSize(embedded); !ok || w != f.Width || h != f.Height || w != 55 || h != 55 {
			t.Errorf("%s is %dx%d (manifest %dx%d), the icons are 55 x 55 PNG", f.File, w, h, f.Width, f.Height)
		}
		if len(embedded) > 12<<10 {
			t.Errorf("%s is %d bytes: keep the icons small", f.File, len(embedded))
		}
		total += len(embedded)
	}
	if len(sec.Files) != 28 {
		t.Errorf("%d files in the manifest, want 28 (14 categories, plain and selected)", len(sec.Files))
	}
	if total > 200<<10 {
		t.Errorf("the icons are %d bytes together; keep them under 200 KiB", total)
	}
	// no stray: every embedded file of the folder is in the manifest
	entries, err := fs.ReadDir(static, "static/categories")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, ok := listed[e.Name()]; !ok || e.IsDir() {
			t.Errorf("static/categories/%s is embedded but not listed in the manifest", e.Name())
		}
	}
	if len(entries) != len(sec.Files) {
		t.Errorf("%d embedded files, %d in the manifest", len(entries), len(sec.Files))
	}
	// the notices name the folder, the manifest section, the source and the caveats
	for _, must := range []string{"internal/web/static/categories/", "categoryIcons", "Dune Docker console", "RedBlink", "MIT", "NOTICE", "belongs to Funcom", "not covered by this repository's MIT licence", "removed on request"} {
		if !strings.Contains(string(notice), must) {
			t.Errorf("docs/art-notice.md does not say %q about the category icons", must)
		}
	}
	for _, must := range []string{"internal/web/static/categories/", "category icons", "Dune Docker console", "RedBlink", "Funcom", "removed on request"} {
		if !strings.Contains(string(third), must) {
			t.Errorf("THIRD-PARTY-NOTICES.md does not say %q about the category icons", must)
		}
	}
}

// the table CATICONS of the page, read from app.js
func categoryTable(t *testing.T) (map[string][2]string, string) {
	t.Helper()
	b, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	block := regexp.MustCompile(`(?s)const CATICONS = \{(.*?)\r?\n\};`).FindStringSubmatch(page)
	if block == nil {
		t.Fatal("CATICONS not found in app.js")
	}
	table := map[string][2]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s+([a-z_]+): \['([a-z_]+\.png)', '([a-z_]+\.png)'\],?\r?$`).FindAllStringSubmatch(block[1], -1) {
		if _, dup := table[m[1]]; dup {
			t.Errorf("CATICONS names %s twice", m[1])
		}
		table[m[1]] = [2]string{m[2], m[3]}
	}
	return table, page
}

// The key-to-file table: the 14 categories the three rails use, each mapped to the plain and the selected file by the console's rule, both listed in the manifest; the manifest lists no file the table does not use.
func TestCategoryIconTableNamesListedFiles(t *testing.T) {
	sec := readCategoryIcons(t)
	table, page := categoryTable(t)
	want := []string{"all_categories", "essentials", "water_discipline", "combat", "construction", "exploration", "vehicles", "augmentations", "uniques", "trooper", "swordmaster", "bene_gesserit", "mentat", "planetologist"}
	var got []string
	for k := range table {
		got = append(got, k)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("CATICONS has %v, want %v", got, want)
	}
	listed := map[string]bool{}
	for _, f := range sec.Files {
		listed[f.File] = true
	}
	used := map[string]bool{}
	for k, files := range table {
		plain, selected := categoryFileNames(k)
		if files[0] != plain || files[1] != selected {
			t.Errorf("%s: the page says %v, the console's rule gives %s and %s", k, files, plain, selected)
		}
		for _, f := range files {
			if !listed[f] {
				t.Errorf("%s: %s is not listed in the manifest", k, f)
			}
			used[f] = true
		}
	}
	for f := range listed {
		if !used[f] {
			t.Errorf("%s is in the manifest but no category of the page uses it", f)
		}
	}
	// the one place a file name is built is the picture of a rail button, from the table (f is the pair of files of a key found in CATICONS); no other string puts anything after /categories/
	if n := strings.Count(page, "categories/${") + strings.Count(page, "categories/' +") + strings.Count(page, "categories/\" +"); n != 1 || !strings.Contains(page, "src=\"/categories/${f[on ? 1 : 0]}\"") {
		t.Errorf("app.js builds a /categories/ file name %d times; the one use is the picture of a rail button, from the table", n)
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{".catbtn{", ".catbtn img{", ".catbtn.on{", ".catbtn:focus-visible", ".catbtn.cattext", ".catrail-label{", ".catrail::before{"} {
		if !strings.Contains(string(css), must) {
			t.Errorf("app.css has no %s rule for the category rail", must)
		}
	}
}

// The icons are served from the fixed list of embedded files with their picture type; an unknown name, a path out of the folder and another extension are never pictures.
func TestCategoryIconsAreServedFromAFixedList(t *testing.T) {
	s := newTestServer(t)
	get := func(path string) (int, string, []byte) {
		w := do(t, s, "GET", "http://127.0.0.1"+path, loop, nil, nil)
		return w.Code, w.Header().Get("Content-Type"), w.Body.Bytes()
	}
	for _, f := range readCategoryIcons(t).Files {
		want, err := static.ReadFile("static/categories/" + f.File)
		if err != nil {
			t.Fatal(err)
		}
		code, ct, body := get("/categories/" + f.File)
		if code != http.StatusOK || ct != "image/png" || !bytes.Equal(body, want) {
			t.Errorf("%s: %d %q %d bytes (manifest %d)", f.File, code, ct, len(body), f.Bytes)
		}
	}
	for _, bad := range []string{"/categories/nope.png", "/categories/../app.js", "/categories/%2e%2e/app.js", "/categories/", "/categories", "/categories/combat_icon.webp", "/categories/COMBAT_ICON.png", "/categories/login_background.png"} {
		if code, ct, _ := get(bad); code == http.StatusOK && strings.HasPrefix(ct, "image/") {
			t.Errorf("%s must not be served as a picture: %d %q", bad, code, ct)
		}
	}
}
