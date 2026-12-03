package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/skills"
)

// The pictures of the Skills tab (#1418): one PNG per game texture in static/skill-pictures/ (the skill icons, the schools' navigation icons and a square picture of each school), named neutrally (sk-NNN, school-<school>-nav or -art,
// never by the game's texture name), a map from skill id to file (map.json), and a manifest with the provenance of every file and the picture, or the reason for none, of every skill (docs/art/skill-pictures-manifest.json).
// These tests need no game: they re-hash every embedded picture (file bytes and decoded pixels) and compare it with the manifest, require that the table in internal/skills/skill-trees.json, the map and the manifest agree,
// and that the notices and the page agree. The private step with the installed game re-reads the textures and checks game_pixel_sha256; it is not a test.

const skillPicturesManifestPath = "../../docs/art/skill-pictures-manifest.json"

type skillPictureFile struct {
	File            string   `json:"file"`
	Kind            string   `json:"kind"`
	Texture         string   `json:"texture"`
	GameAsset       string   `json:"game_asset"`
	Source          string   `json:"source"`
	PixelSHA256     string   `json:"pixel_sha256"`
	FileSHA256      string   `json:"file_sha256"`
	GamePixelSHA256 string   `json:"game_pixel_sha256"`
	Size            []int    `json:"size"`
	ResizedFrom     []int    `json:"resized_from"`
	Bytes           int      `json:"bytes"`
	Skills          []string `json:"skills"`
	School          string   `json:"school"`
}

type skillPictureManifest struct {
	HashDef       string `json:"hash_definition"`
	RuntimeRoot   string `json:"runtimeRoot"`
	MapFile       string `json:"mapFile"`
	SourceLicence string `json:"sourceLicence"`
	Summary       struct {
		SkillsWithPicture    int `json:"skills_with_picture"`
		SkillsWithoutPicture int `json:"skills_without_picture"`
		SkillIconFiles       int `json:"skill_icon_files"`
		SchoolFiles          int `json:"school_files"`
		Bytes                int `json:"bytes"`
	} `json:"summary"`
	Files  map[string]skillPictureFile `json:"files"`
	Skills map[string]struct {
		File   *string `json:"file"`
		Reason string  `json:"reason"`
	} `json:"skills"`
}

type skillPictureMap struct {
	Icons   []string                     `json:"icons"`
	Skills  map[string]int               `json:"skills"`
	Schools map[string]map[string]string `json:"schools"`
}

func readSkillPictureManifest(t *testing.T) skillPictureManifest {
	t.Helper()
	b, err := os.ReadFile(skillPicturesManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m skillPictureManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("skill-pictures-manifest.json: %v", err)
	}
	return m
}

func readSkillPictureMap(t *testing.T) skillPictureMap {
	t.Helper()
	b, err := static.ReadFile("static/skill-pictures/map.json")
	if err != nil {
		t.Fatal(err)
	}
	var mp skillPictureMap
	if err := json.Unmarshal(b, &mp); err != nil {
		t.Fatalf("map.json: %v", err)
	}
	return mp
}

var (
	skillFileRe  = regexp.MustCompile(`^(sk-\d{3}|school-[a-z]+-(?:nav|art))$`) // the page accepts no other file name (SKFILE in app.js)
	skillAssetRe = regexp.MustCompile(`^(Dune|DLC)/[A-Za-z0-9_/]+/T_[A-Za-z0-9_]+$`)
)

const (
	skillIconSide = 80
	skillIconWide = 128 // Skills.Science.m_PowerMax: the one game icon that is not 80 px, kept as it is
	skillArtSide  = 200
	skillMaxFile  = 80 << 10
	skillMaxTotal = 1 << 20
)

// Every file is a listed, embedded, neutrally named file with its hashes, a game source and a small size; no embedded file is unlisted.
func TestSkillPicturesMatchTheManifest(t *testing.T) {
	m := readSkillPictureManifest(t)
	if m.RuntimeRoot != "internal/web/static/skill-pictures/" || m.MapFile != "internal/web/static/skill-pictures/map.json" {
		t.Fatalf("runtimeRoot %q, mapFile %q", m.RuntimeRoot, m.MapFile)
	}
	if !strings.Contains(m.HashDef, "pixel_sha256") || !strings.Contains(m.SourceLicence, "Funcom") {
		t.Errorf("the manifest must define its hash and name the owner of the art: %q / %q", m.HashDef, m.SourceLicence)
	}
	blob, _ := json.Marshal(m)
	for _, bad := range []string{"gaming.tools", "timesaver", "companion app\"", "companion-app"} {
		if strings.Contains(strings.ToLower(string(blob)), bad) {
			t.Errorf("the manifest mentions %q: only game textures may be shipped", bad)
		}
	}
	listed := map[string]bool{}
	total, icons, school := 0, 0, 0
	for name, f := range m.Files {
		if !skillFileRe.MatchString(name) || f.File != name+".png" {
			t.Errorf("%s: needs a neutral name (sk-NNN, school-<school>-nav or -art) and the file <name>.png, not %q", name, f.File)
			continue
		}
		listed[f.File] = true
		if !skillAssetRe.MatchString(f.GameAsset) || !strings.HasSuffix(f.GameAsset, "/"+f.Texture) || f.Source == "" || !strings.Contains(f.Source, "game") {
			t.Errorf("%s: game_asset %q / texture %q / source %q: needs the texture's path in the game's content (Dune/... or DLC/...) and a game source", name, f.GameAsset, f.Texture, f.Source)
		}
		for _, h := range []string{f.PixelSHA256, f.FileSHA256, f.GamePixelSHA256} {
			if !sha256Hex.MatchString(h) {
				t.Errorf("%s: %q is not a SHA-256", name, h)
			}
		}
		b, err := static.ReadFile("static/skill-pictures/" + f.File)
		if err != nil {
			t.Errorf("%s is in the manifest but not embedded: %v", f.File, err)
			continue
		}
		sum := sha256.Sum256(b)
		if len(b) != f.Bytes || hex.EncodeToString(sum[:]) != f.FileSHA256 {
			t.Errorf("%s: %d bytes / file hash %s, manifest says %d / %s", f.File, len(b), hex.EncodeToString(sum[:]), f.Bytes, f.FileSHA256)
		}
		ph, w, h := pixelHash(t, b)
		if ph != f.PixelSHA256 {
			t.Errorf("%s: pixel hash %s, manifest says %s", f.File, ph, f.PixelSHA256)
		}
		if len(f.Size) != 2 || f.Size[0] != w || f.Size[1] != h {
			t.Errorf("%s is %dx%d, manifest says %v", f.File, w, h, f.Size)
		}
		switch f.Kind {
		case "skill-icon":
			icons++
			if len(f.Skills) == 0 || w != h || (w != skillIconSide && w != skillIconWide) || f.ResizedFrom != nil || f.PixelSHA256 != f.GamePixelSHA256 {
				t.Errorf("%s: a skill icon is shipped unchanged at %d px (one game file is %d) and names the skills that use it: %dx%d, resized %v, skills %v", name, skillIconSide, skillIconWide, w, h, f.ResizedFrom, f.Skills)
			}
		case "school-nav":
			school++
			if f.School == "" || w != skillIconSide || h != skillIconSide || f.ResizedFrom != nil || f.PixelSHA256 != f.GamePixelSHA256 {
				t.Errorf("%s: a navigation icon is shipped unchanged at %d px: %dx%d", name, skillIconSide, w, h)
			}
		case "school-art":
			school++
			if f.School == "" || w != skillArtSide || h != skillArtSide || len(f.ResizedFrom) != 2 || f.ResizedFrom[0] < w || f.ResizedFrom[1] < h || f.PixelSHA256 == f.GamePixelSHA256 {
				t.Errorf("%s: a school picture is the banner's top square scaled to %d px: %dx%d from %v", name, skillArtSide, w, h, f.ResizedFrom)
			}
		default:
			t.Errorf("%s: kind %q", name, f.Kind)
		}
		if len(b) > skillMaxFile {
			t.Errorf("%s is %d bytes: keep the pictures small", f.File, len(b))
		}
		total += len(b)
	}
	if total > skillMaxTotal {
		t.Errorf("the pictures are %d bytes together; keep them under %d", total, skillMaxTotal)
	}
	if m.Summary.SkillIconFiles != icons || m.Summary.SchoolFiles != school || m.Summary.Bytes != total || icons != 97 || school != 10 {
		t.Errorf("summary %+v does not match %d icons, %d school files, %d bytes (97 and 10 are expected)", m.Summary, icons, school, total)
	}
	entries, err := fs.ReadDir(static, "static/skill-pictures")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "map.json" && (!listed[e.Name()] || e.IsDir()) {
			t.Errorf("static/skill-pictures/%s is embedded but not listed in the manifest", e.Name())
		}
		// shipped files carry no game-internal name and no word the repository keeps out of its static files
		if strings.Contains(e.Name(), "T_") || strings.Contains(strings.ToLower(e.Name()), "polar") {
			t.Errorf("static/skill-pictures/%s: name shipped files neutrally", e.Name())
		}
	}
	if len(entries) != len(m.Files)+1 {
		t.Errorf("%d embedded files, %d files and the map in the manifest", len(entries), len(m.Files))
	}
	raw, _ := static.ReadFile("static/skill-pictures/map.json")
	if strings.Contains(string(raw), "T_UI") || strings.Contains(strings.ToLower(string(raw)), "polar") {
		t.Error("map.json names a game texture: it holds the neutral file names only")
	}
}

// The table, the map and the manifest say the same: each skill of a tree (and each hidden skill with a picture) has the file the table names, the manifest lists a picture or a reason for every one of them, and no file is unused.
func TestSkillPictureTableMapAndManifestAgree(t *testing.T) {
	m := readSkillPictureManifest(t)
	mp := readSkillPictureMap(t)
	schools, other := skills.TreeTable()
	want := map[string]string{} // skill id -> picture file ("" for none)
	for _, s := range schools {
		for _, tr := range s.Trees {
			for _, k := range tr.Skills {
				want[k.ID] = k.Icon
			}
		}
	}
	for _, k := range other {
		want[k.ID] = k.Icon
	}
	if len(want) != 115 {
		t.Fatalf("%d skills in the table, want the 108 of the trees and the 7 hidden ones", len(want))
	}
	if !sort.StringsAreSorted(mp.Icons) || len(mp.Icons) != 97 {
		t.Errorf("map.json lists %d icons (sorted: %v)", len(mp.Icons), sort.StringsAreSorted(mp.Icons))
	}
	used := map[string]bool{}
	with, without := 0, 0
	for id, icon := range want {
		e, listed := m.Skills[id]
		if !listed {
			t.Errorf("%s: no entry in the manifest (a file, or a reason)", id)
			continue
		}
		i, inMap := mp.Skills[id]
		if icon == "" {
			without++
			if e.File != nil || e.Reason == "" || inMap {
				t.Errorf("%s has no picture: the manifest needs a reason and no file, the map no entry: %+v / %v", id, e, inMap)
			}
			continue
		}
		with++
		used[icon] = true
		if e.File == nil || *e.File != icon || !inMap || i < 0 || i >= len(mp.Icons) || mp.Icons[i] != icon {
			t.Errorf("%s: the table says %s, the manifest %v, the map index %d (%v)", id, icon, e.File, i, inMap)
		}
		f, ok := m.Files[icon]
		if !ok {
			t.Errorf("%s: the file %s is not in the manifest", id, icon)
			continue
		}
		found := false
		for _, s := range f.Skills {
			found = found || s == id
		}
		if !found {
			t.Errorf("%s uses %s and the manifest's list of its skills does not say so", id, icon)
		}
	}
	for id := range m.Skills {
		if _, ok := want[id]; !ok {
			t.Errorf("%s is in the manifest and not in the table", id)
		}
	}
	for _, name := range mp.Icons {
		if !used[name] || !skillFileRe.MatchString(name) {
			t.Errorf("map.json icon %q is unused or not a name the page accepts", name)
		}
	}
	if len(mp.Skills) != with || m.Summary.SkillsWithPicture != with || m.Summary.SkillsWithoutPicture != without || without != 1 {
		t.Errorf("map %d, summary %+v, counted %d with a picture and %d without (only Control Space has none)", len(mp.Skills), m.Summary, with, without)
	}
	if e := m.Skills["Skills.Ability.ControlSpace"]; e.File != nil {
		t.Error("Control Space has no picture in the game")
	}
	if len(mp.Schools) != 5 {
		t.Fatalf("map.json lists %d schools", len(mp.Schools))
	}
	for _, s := range skills.Schools {
		for _, which := range []string{"nav", "art"} {
			name := mp.Schools[s.Key][which]
			f, ok := m.Files[name]
			if !ok || !skillFileRe.MatchString(name) || !strings.HasSuffix(name, "-"+which) || f.School != s.Key || f.Kind != "school-"+which {
				t.Errorf("%s %s: map says %q, manifest %+v", s.Key, which, name, f)
			}
		}
	}
}

// The notices name the folder, the manifest, the owner of the art and the removal on request; the page builds a file name in two places only, each from a name of the fixed table that passes the name check.
func TestSkillPicturesAreInTheNoticesAndThePageUsesTheTable(t *testing.T) {
	notice, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	third, err := os.ReadFile("../notices/THIRD-PARTY-NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"internal/web/static/skill-pictures/", "skill-pictures-manifest.json", "belongs to Funcom", "not covered by this repository's MIT licence", "removed on request"} {
		if !strings.Contains(string(notice), must) {
			t.Errorf("docs/art-notice.md does not say %q about the skill pictures", must)
		}
	}
	for _, must := range []string{"internal/web/static/skill-pictures/", "skill-pictures-manifest.json", "internal/skills/skill-trees.json", "Funcom", "removed on request"} {
		if !strings.Contains(string(third), must) {
			t.Errorf("THIRD-PARTY-NOTICES.md does not say %q about the skill pictures", must)
		}
	}
	b, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	if n := strings.Count(page, "'/skill-pictures/' +"); n != 2 || !strings.Contains(page, "const SKFILE = /^(sk-\\d{3}|school-[a-z]+-(?:nav|art))$/;") {
		t.Errorf("app.js builds a /skill-pictures/ file name %d times (want 2: the icon and the school picture), from the table's names that pass SKFILE", n)
	}
	if strings.Contains(page, "/skill-pictures/${") {
		t.Error("app.js builds a /skill-pictures/ file name from a template: only a name of the table may make one")
	}
	if strings.Contains(page, "T_UI_") {
		t.Error("app.js names a game texture")
	}
}
