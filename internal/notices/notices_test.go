package notices

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
)

// The datasets taken from the game's own item tables have a notice (audit GRC-6).
func TestGameTableDatasetsHaveANotice(t *testing.T) {
	for _, must := range []string{"## Stack sizes and cosmetic unlock ids", "internal/catalog/stacks.json", "internal/catalog/customization_unlocks.json", "does not record"} {
		if !strings.Contains(Text, must) {
			t.Errorf("expected %q in the notices", must)
		}
	}
}

// Every file of data taken from the game that is embedded in the executable is named in the notices (audit 2026-11-13, D11-3).
// The list is checked against the disk, so a game-derived file added without an entry has to be added to this list and to the notices.
func TestEveryEmbeddedGameDataFileHasANotice(t *testing.T) {
	for _, file := range []string{
		"internal/catalog/stacks.json",
		"internal/catalog/volumes.json",
		"internal/catalog/customization_unlocks.json",
		"internal/catalog/buildcosts.json",
		"internal/catalog/cold.json",
		"internal/catalog/emote_no_ability.json",
		"internal/catalog/keystones.json",
		"internal/catalog/recipes.json",
		"internal/skills/skill-trees.json",
		"internal/ops/decree-names.json",
		"internal/layoutroll/worldlayouts-line.txt",
		"kit/gamedata/vehicles/vehicles.json",
		"kit/gamedata/regions/hagga-regions.json",
		"kit/gamedata/fillables/item_table_fillables.json",
		"internal/ops/place-names.json",
		"internal/ops/place-arrivals.json",
		"internal/ops/deep-desert-taxis.json",
		"internal/ops/landsraad_fixed_places.go",
		"kit/schema/schema.sql",
		"kit/schema/schema_map_names.sql",
		"kit/schema/schema_1_6_0_0.sql",
	} {
		if _, err := os.Stat("../../" + file); err != nil {
			t.Errorf("%s is listed here as embedded game data but is not on disk: %v", file, err)
		}
		if !strings.Contains(Text, file) {
			t.Errorf("%s holds data taken from the game but THIRD-PARTY-NOTICES.md does not name it", file)
		}
	}
	for _, must := range []string{"DT_StaticLocationData", "ST_Localization_Dialogue", "DeepDesert_1_Travel", "DT_ItemTableFillables", "select sql from sqlite_master", "DefaultGame.ini", "not affiliated with or endorsed by Funcom"} {
		if !strings.Contains(Text, must) {
			t.Errorf("expected %q in the notices", must)
		}
	}
}

// Every data file that a package embeds in the executable (a //go:embed line naming one JSON, SQL or text file) is named in the notices by its path.
// The explicit list above says which of them come from the game; this one walks the tree, so an embedded data file that is added to any package without
// an entry in the notices fails here (audit D11-3: the check must not depend on someone remembering to extend a list).
func TestEveryEmbeddedDataFileIsNamedInTheNotices(t *testing.T) {
	embed := regexp.MustCompile(`(?m)^//go:embed\s+(.+)$`)
	root := "../.."
	seen := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "node_modules" || n == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range embed.FindAllStringSubmatch(string(src), -1) {
			for _, pat := range strings.Fields(m[1]) {
				switch path.Ext(pat) {
				case ".json", ".sql", ".txt":
				default:
					continue // folders and picture or page sets are covered by their own notices
				}
				if strings.ContainsAny(pat, "*?[") {
					t.Errorf("%s embeds %q with a pattern; name the data files one by one so each one needs an entry", p, pat)
					continue
				}
				rel, err := filepath.Rel(root, filepath.Join(filepath.Dir(p), pat))
				if err != nil {
					return err
				}
				rel = filepath.ToSlash(rel)
				seen++
				if !strings.Contains(Text, rel) {
					t.Errorf("%s is embedded in the executable but THIRD-PARTY-NOTICES.md does not name it", rel)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 14 {
		t.Fatalf("found only %d embedded data files; the walk or the pattern is wrong", seen)
	}
}

// Every module the project depends on must have its licence reproduced under a heading with the version go.mod requires, so adding a dependency without
// its notice, or bumping one without refreshing the heading, fails here (audit D11-4).
func TestEveryModuleHasItsLicenceText(t *testing.T) {
	gomod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^\s+([a-z0-9.\-]+\.[a-z]+/\S+)\s+(v\S+)`)
	text := strings.ReplaceAll(Text, "\r\n", "\n")
	found := 0
	for _, m := range re.FindAllStringSubmatch(string(gomod), -1) {
		// The nested modules of this repository (kit) are the project's own code under its own LICENSE, not a third party's.
		if strings.HasPrefix(m[1], "github.com/Project-Arrakis/tabr-tau/") {
			continue
		}
		found++
		heading := "\n## " + m[1] + " " + m[2] + "\n"
		if !strings.Contains(text, heading) {
			t.Errorf("go.mod requires %s %s but THIRD-PARTY-NOTICES.md has no licence section headed %q (a bumped module needs its heading and its licence text refreshed)", m[1], m[2], strings.TrimSpace(heading))
		}
	}
	if found < 5 {
		t.Fatalf("parsed only %d modules from go.mod; the pattern is wrong", found)
	}
	for _, must := range []string{"MIT License", "ISC License", "Redistribution and use in source and binary forms", "Microsoft WebView2 loader", "Copyright (c) 2026 RedBlink"} {
		if !strings.Contains(Text, must) {
			t.Errorf("expected licence text %q in the notices", must)
		}
	}
}

// The item catalog notice names the commits and blobs the file was copied from (#405).
func TestItemCatalogNoticeNamesTheRefresh(t *testing.T) {
	for _, must := range []string{"82548d72", "ecffc834", "v1.4.52", "MTX_IxianTotem_Patent", "1bde840c", "a9d50345", "739ecaef", "v1.4.54", "cc4fd0ed", "394b71bc", "3a6c8fc9", "7fef31c8", "v1.4.71"} {
		if !strings.Contains(Text, must) {
			t.Errorf("expected %q in the item catalog notice", must)
		}
	}
}

// The item catalog notice states the number of items the file holds and says that the corrections of #1367 are the project's own, not the console's, so the
// count and the claim "taken from the console" cannot go stale when the catalog changes (audit TAU-D02-204, #1441).
func TestItemCatalogNoticeCountMatchesTheCatalog(t *testing.T) {
	n := len(catalog.All())
	s := fmt.Sprintf("%d", n)
	if n >= 1000 {
		s = fmt.Sprintf("%d,%03d", n/1000, n%1000)
	}
	if want := s + " items in all"; !strings.Contains(Text, want) {
		t.Errorf("the item catalog notice does not say %q: internal/catalog/items.json holds %d entries", want, n)
	}
	for _, must := range []string{"#1367", "by hand", "MTX_Neut_DesertMechanicSet_02_Patent", "PCContractLuvennesBody"} {
		if !strings.Contains(Text, must) {
			t.Errorf("the item catalog notice does not say %q about the entries that are not the console's", must)
		}
	}
}

// The files of the data section "Stack sizes and cosmetic unlock ids" are numbered in the order they are listed: "Three files", then "A fourth file",
// "A fifth file" and so on, with none repeated or out of order (audit TAU-D02-207, #1444).
func TestCatalogDataSectionNumbersItsFilesInOrder(t *testing.T) {
	const head = "## Stack sizes and cosmetic unlock ids"
	i := strings.Index(Text, head)
	if i < 0 {
		t.Fatal("the section on stack sizes and cosmetic unlock ids is missing")
	}
	sec := Text[i+len(head):]
	if j := strings.Index(sec, "\n## "); j >= 0 {
		sec = sec[:j]
	}
	if !strings.Contains(sec, "Three files under `internal/catalog/`") {
		t.Error("the section no longer opens with its three files; update this test with the numbering")
	}
	ordinals := regexp.MustCompile(`(?m)^A (\w+) file `).FindAllStringSubmatch(sec, -1)
	want := []string{"fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth"}
	if len(ordinals) == 0 || len(ordinals) > len(want) {
		t.Fatalf("found %d numbered files after the first three, want between 1 and %d", len(ordinals), len(want))
	}
	for k, m := range ordinals {
		if m[1] != want[k] {
			t.Errorf("file %d after the first three is called %q, want %q", k+1, m[1], want[k])
		}
	}
}

// The notice names the game's 1.6.0.0 research tab as the page and the art notice do (Water Discipline, settled in #1351), in the heading and in the text of its
// section, not by the name it was first given (audit TAU-D02-208, #1445). The old name is written in two pieces so this file does not carry it.
func TestResearchTabIsNamedWaterDisciplineInTheNotice(t *testing.T) {
	const head = "## Research entries of the Water Discipline research tab: taken from the game's own tech-tree files"
	i := strings.Index(Text, head)
	if i < 0 {
		t.Fatalf("the section heading %q is missing", head)
	}
	sec := Text[i+len(head):]
	if j := strings.Index(sec, "\n## "); j >= 0 {
		sec = sec[:j]
	}
	old := "Po" + "lar"
	for _, bad := range []string{old + " research tab", old + " tab", old + " chapter"} {
		if strings.Contains(Text, bad) {
			t.Errorf("the notice names the research tab %q; the settled name is Water Discipline", bad)
		}
	}
	for _, must := range []string{"Water Discipline research tab", "Research screen's Water Discipline tab"} {
		if !strings.Contains(sec, must) {
			t.Errorf("the section does not say %q", must)
		}
	}
}

// The marker pictures in the Live Map's icon folder are counted in the notices and the README, and the 36 that are the game's own interface textures
// (not copied from the console) are named as such, so adding a picture without updating the counts fails here (audit TAU-D01-1, #1324).
func TestMarkerPictureCountsMatchTheFolder(t *testing.T) {
	entries, err := os.ReadDir("../web/static/maps/icons")
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, e := range entries {
		if !e.IsDir() {
			total++
		}
	}
	const fromGame = 36 // the hub pictures (#1314) and the four of #1307; the rest, total - 36, are copied from the console
	if total <= fromGame {
		t.Fatalf("the icon folder holds %d pictures; expected more than the %d taken from the game", total, fromGame)
	}
	text := strings.ReplaceAll(Text, "\r\n", "\n")
	for _, must := range []string{
		fmt.Sprintf("and %d marker pictures (`internal/web/static/maps/icons/`). Of these, %d (", total, total-fromGame),
		fmt.Sprintf("**The other %d marker pictures are not from the console.**", fromGame),
	} {
		if !strings.Contains(text, must) {
			t.Errorf("the icon folder holds %d pictures but THIRD-PARTY-NOTICES.md does not say %q", total, must)
		}
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("Hagga Basin map picture and %d marker icons", total); !strings.Contains(string(readme), want) {
		t.Errorf("the icon folder holds %d pictures but README.md does not say %q", total, want)
	}
	if want := fmt.Sprintf("%d of the icons", total-fromGame); !strings.Contains(string(readme), want) {
		t.Errorf("README.md does not say %q", want)
	}
}

// The pictures of the Water Discipline research cards (#1359, game art that belongs to Funcom) are counted in the notices, the art notice and the README, so adding or dropping a picture without updating the counts fails here.
func TestResearchPictureCountsMatchTheFolder(t *testing.T) {
	entries, err := os.ReadDir("../web/static/research")
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".webp") {
			total++
		}
	}
	if total < 2 {
		t.Fatalf("the research folder holds %d pictures", total)
	}
	text := strings.ReplaceAll(Text, "\r\n", "\n")
	if want := fmt.Sprintf("`internal/web/static/research/`: %d item pictures and a padlock", total-1); !strings.Contains(text, want) {
		t.Errorf("the research folder holds %d pictures but THIRD-PARTY-NOTICES.md does not say %q", total, want)
	}
	notice, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%d item pictures and one padlock", total-1); !strings.Contains(string(notice), want) {
		t.Errorf("docs/art-notice.md does not say %q", want)
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("the %d pictures of the Water Discipline research cards", total); !strings.Contains(string(readme), want) {
		t.Errorf("README.md does not say %q", want)
	}
}

// The art notice says, for every picture folder under internal/web/static, whether a read-only viewer may serve it (#1546). A folder that holds pictures and
// has no entry in the section "Read-only hosted use" (itself or the folder it is inside) fails here, and so does an entry for a folder that is not there,
// so adding a picture folder without saying what the hosted use may do with it needs an entry in the notice first.
func TestEveryPictureFolderHasAHostedUseEntry(t *testing.T) {
	raw, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	const head = "\n## Read-only hosted use"
	i := strings.Index(text, head)
	if i < 0 {
		t.Fatalf("docs/art-notice.md has no section %q", strings.TrimSpace(head))
	}
	sec := text[i+len(head):]
	if j := strings.Index(sec, "\n## "); j >= 0 {
		sec = sec[:j]
	}
	// One entry is a list item that opens with the folder in backticks. A nested list item is indented, so it stays inside its entry.
	entries := map[string]string{}
	for _, item := range strings.Split(sec, "\n- ")[1:] {
		m := regexp.MustCompile("^`(internal/web/static/[^`]+/)`").FindStringSubmatch(item)
		if m == nil {
			continue
		}
		entries[m[1]] = item
		offered, notOffered := strings.Contains(item, "**Offered"), strings.Contains(item, "**Not offered")
		switch {
		case notOffered:
			// the statement that the folder is not offered (until confirmed, or as whole pictures) is the entry
		case offered:
			for _, must := range []string{"signed-in", "unchanged", "removed on request"} {
				if !strings.Contains(item, must) {
					t.Errorf("the entry for %s says it is offered but does not say %q", m[1], must)
				}
			}
		default:
			t.Errorf("the entry for %s says neither **Offered nor **Not offered", m[1])
		}
		if _, err := os.Stat("../../" + m[1]); err != nil {
			t.Errorf("the notice has an entry for %s, which is not a folder of this repository: %v", m[1], err)
		}
	}
	// The map pictures sit directly in maps/, so the entry for maps/ must name each of them, and each one the Landsraad quick peek draws (LB_PIC in app.js)
	// must be named in it, so a picture that is added or drawn without being named fails here.
	maps := entries["internal/web/static/maps/"]
	files, err := os.ReadDir("../web/static/maps")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !f.IsDir() && !strings.Contains(maps, "`"+f.Name()+"`") {
			t.Errorf("the entry for internal/web/static/maps/ does not name %s", f.Name())
		}
	}
	app, err := os.ReadFile("../web/static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	peek := regexp.MustCompile(`src: '/maps/([a-z-]+\.png)'`).FindAllStringSubmatch(string(app), -1)
	if len(peek) != 3 {
		t.Fatalf("found %d pictures in LB_PIC of app.js, want 3; the pattern is wrong", len(peek))
	}
	// Two of the pictures the peek draws are offered (the game renders of the two hubs); the console copy is held back until replaced (#1548). The Deep Desert's picture is not in LB_PIC: the server names the picture of
	// the weekly layout (#1551), and the notice holds those twelve back until the project owner confirms (checked below).
	offeredPart, heldPart, _ := strings.Cut(maps, "**Not offered until replaced by game renders (refs #1548):**")
	if !strings.Contains(offeredPart, "**Offered for two pictures only:**") || heldPart == "" {
		t.Error("the entry for internal/web/static/maps/ no longer has its offered part and its held-back part (refs #1548)")
	}
	offered := map[string]bool{"arrakeen.png": true, "harko-village.png": true}
	held := map[string]bool{"hagga-basin.png": true}
	for _, m := range peek {
		name := m[1]
		switch {
		case offered[name]:
			if !strings.Contains(offeredPart, "`"+name+"`") {
				t.Errorf("the quick peek draws maps/%s but the entry for internal/web/static/maps/ does not offer it by name", name)
			}
		case held[name]:
			if strings.Contains(offeredPart, "`"+name+"`") || !strings.Contains(heldPart, "`"+name+"`") {
				t.Errorf("maps/%s is a copy of a console picture: the entry for internal/web/static/maps/ must hold it back, not offer it (refs #1548)", name)
			}
		default:
			t.Errorf("the quick peek draws maps/%s but the test and the entry for internal/web/static/maps/ do not know it", name)
		}
	}
	if relief := strings.Index(maps, "**Not offered until confirmed (#1551):** the twelve Deep Desert pictures in `relief/`"); relief < 0 || strings.Index(maps, "**Offered for two pictures only:**") > relief || strings.Contains(offeredPart, "relief/") {
		t.Error("the entry for internal/web/static/maps/ must hold the twelve Deep Desert pictures in relief/ back as not offered until confirmed (#1551), and must not offer them")
	}
	if !strings.Contains(maps, "**Not offered:** `sink-basin.png`") || !strings.Contains(maps, "`maps/icons/`") {
		t.Error("the entry for internal/web/static/maps/ no longer says that sink-basin.png and the marker icons are not offered")
	}
	root := "../web/static"
	pictures := map[string]bool{".png": true, ".webp": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".avif": true}
	seen := 0
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !pictures[strings.ToLower(filepath.Ext(p))] {
			return nil
		}
		// filepath.Rel cleans both paths, so this is the same on every platform; ToSlash then makes the separators the ones the notice uses.
		rel, err := filepath.Rel(root, filepath.Dir(p))
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(rel)
		if dir == "." {
			// A picture directly in the static folder is not in a picture folder. The one there is the page's own icon, a plain shape drawn for this
			// project, which is not game art; any other loose picture there needs a folder and an entry.
			if d.Name() != "favicon.svg" {
				t.Errorf("internal/web/static/%s is a picture outside any picture folder: put it in a folder with an entry in the notice", d.Name())
			}
			return nil
		}
		for q := dir; q != "." && q != "/"; q = path.Dir(q) {
			if _, ok := entries["internal/web/static/"+q+"/"]; ok {
				seen++
				return nil
			}
		}
		t.Errorf("%s holds a picture (%s) but the section \"Read-only hosted use\" of docs/art-notice.md has no entry for internal/web/static/%s/ or a folder around it", dir, d.Name(), dir)
		return filepath.SkipDir
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 100 || len(entries) < 11 {
		t.Fatalf("matched only %d pictures and found %d entries; the walk or the pattern is wrong", seen, len(entries))
	}
}

// The text of the viewer's own Notices page is a file of this repository (#1546). It carries the licence texts in full, as they stand in the files they come
// from, the one paragraph about the game art, and the contact for a removal, so a change to a licence file or a dropped paragraph fails here.
func TestHostedNoticesCarryEveryLicenceInFull(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	hosted := read("HOSTED-NOTICES.txt")
	all := read("THIRD-PARTY-NOTICES.md")
	mitFrom := func(holder string) string {
		start := strings.Index(all, "MIT License\n\n"+holder+"\n")
		if start < 0 {
			t.Fatalf("THIRD-PARTY-NOTICES.md has no MIT licence text for %q", holder)
		}
		rest := all[start:]
		end := strings.Index(rest, "SOFTWARE.\n")
		if end < 0 {
			t.Fatalf("the MIT licence text for %q does not end", holder)
		}
		return rest[:end+len("SOFTWARE.")]
	}
	// The five texts are of one kind (four MIT licences that differ in one line), so each one is looked for in its own numbered section:
	// a copy in another section does not stand in for it.
	sections := map[string]string{}
	heads := regexp.MustCompile(`(?m)^=+\n([1-6])\. .*\n=+\n`).FindAllStringSubmatchIndex(hosted, -1)
	for k, m := range heads {
		end := len(hosted)
		if k+1 < len(heads) {
			end = heads[k+1][0]
		}
		sections[hosted[m[2]:m[3]]] = hosted[m[1]:end]
	}
	if len(sections) != 6 {
		t.Fatalf("HOSTED-NOTICES.txt has %d numbered sections, want 6", len(sections))
	}
	for _, c := range []struct{ section, name, want string }{
		{"2", "the MIT licence of this project (LICENSE)", read("../../LICENSE")},
		{"3", "the MIT licence of the design module (design/LICENSE)", read("../../design/LICENSE")},
		{"4", "the MIT licence of the Dune Docker console", mitFrom("Copyright (c) 2026 RedBlink")},
		{"5", "the MIT licence of the Fremen palette values (FedaykinDev)", mitFrom("Copyright (c) 2025 FedaykinDev")},
		{"6", "the OFL text of Dune Rise (design/assets/fonts/DuneRise-OFL.txt)", read("../../design/assets/fonts/DuneRise-OFL.txt")},
	} {
		if !strings.Contains(sections[c.section], strings.TrimRight(c.want, "\n")) {
			t.Errorf("section %s of HOSTED-NOTICES.txt does not carry %s in full, word for word", c.section, c.name)
		}
	}
	flat := strings.Join(strings.Fields(hosted), " ")
	for _, must := range []string{
		"with Reserved Font Name Dune Rise.",
		"not subset, converted or changed",
		"The artwork belongs to Funcom.",
		"this project's own renders of Dune: Awakening game data (landscape and map data read from the installed game's files)",
		"It is not licensed by this project and is not covered by the MIT licence",
		"shown only so that a signed-in player can tell which item, skill, house, category or place a row of their own data means",
		"unofficial and is not affiliated with or endorsed by Funcom",
		"open an issue at https://github.com/Project-Arrakis/tabr-tau/issues and it will be taken out",
		"No picture from a companion app or from any other third party is used.",
	} {
		if !strings.Contains(flat, must) {
			t.Errorf("HOSTED-NOTICES.txt does not say %q", must)
		}
	}
	// The contact for a removal is the one line the art notice already gives: an issue on this repository.
	art := strings.Join(strings.Fields(read("../../docs/art-notice.md")), " ")
	if !strings.Contains(art, "open an issue on this repository and they will be taken out") {
		t.Error("docs/art-notice.md no longer says where to ask for a removal; HOSTED-NOTICES.txt names the same place")
	}
}
