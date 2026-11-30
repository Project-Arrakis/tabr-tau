package web

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func repoFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile("../../" + rel)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r", "")
}

// Review 2026-10-23 B4: text that describes something the editor no longer has or no longer does.
func TestNoStaleTextAboutSaveButtonsTabNamesOrTokens(t *testing.T) {
	if s := repoFile(t, "cmd/tabr-tau/main.go"); strings.Contains(s, "pressed Save") {
		t.Error("the crash box mentions a Save button; edits are written as they are made")
	}
	readme := repoFile(t, "README.md")
	if strings.Contains(readme, "Live Map") {
		t.Error("README names the Live Map; the tab is called Saved map")
	}
	if strings.Contains(readme, "per-run token on every API call") {
		t.Error("README calls the page guard a token on every call; it is a session cookie")
	}
	if inv := repoFile(t, "docs/design/feature-inventory.md"); !strings.Contains(inv, "/api/save/review") || !strings.Contains(inv, "Historical") {
		t.Error("the feature inventory still lists routes that are gone and must say that part is historical")
	}
}

// The [Unreleased] part of the changelog has each entry once, and one entry to a line.
func TestChangelogUnreleasedHasNoDuplicateOrRunTogetherEntries(t *testing.T) {
	cl := repoFile(t, "CHANGELOG.md")
	i := strings.Index(cl, "## [Unreleased]")
	j := strings.Index(cl, "## [0.0.0]")
	if i < 0 || j < i {
		t.Fatal("the changelog layout changed; this test looks for [Unreleased] up to [0.0.0]")
	}
	seen := map[string]int{}
	for n, line := range strings.Split(cl[i:j], "\n") {
		if strings.Contains(line, ".- **") {
			t.Errorf("line %d of [Unreleased] runs two entries together", n+1)
		}
		if strings.HasPrefix(line, "- ") {
			if prev, dup := seen[line]; dup {
				t.Errorf("an entry is in [Unreleased] twice (lines %d and %d): %.80s", prev, n+1, line)
			}
			seen[line] = n + 1
		}
	}
}

// Public documents do not print a personal mailbox address (register row CLD-12 names the finding without the address).
func TestNoPersonalMailboxAddressInThePublicDocuments(t *testing.T) {
	re := regexp.MustCompile(`(?i)[a-z0-9._%+-]+@(gmail|googlemail|outlook|hotmail|live|yahoo|icloud|proton|protonmail)\.[a-z.]+`)
	var files []string
	for _, root := range []string{"../../docs", "../../README.md", "../../SECURITY.md", "../../CHANGELOG.md"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
				files = append(files, p)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(files) < 5 {
		t.Fatalf("the documents were not found: %v", files)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if re.Match(b) {
			t.Errorf("%s prints a personal mailbox address", f)
		}
	}
}

// #1261, decision record 2026-11-27: at the game's main menu the save is writable for every write, so no text says an edit waits for the game to close.
// Config files are different (the game rewrites them on exit) and keep "close the game"; they are not in this list.
func TestNoTextSaysASaveWriteWaitsForTheGameToClose(t *testing.T) {
	stale := []string{"queued until the game closes", "applied when the game closes", "after the game closes", "when the game has closed", "written when the game has closed", "until the game closes"}
	for _, rel := range []string{"internal/web/static/app.js", "docs/recycle-a-base.md", "docs/back-up-and-remove-a-base.md", "docs/import-a-base-file.md", "docs/help/specializations.md"} {
		s := repoFile(t, rel)
		for _, w := range stale {
			if strings.Contains(s, w) {
				t.Errorf("%s says a write waits for the game to close (%q); at the main menu it is written once the checks pass", rel, w)
			}
		}
	}
}

// #1268: more texts that said a save write waits for the game to close. The queue is "waiting to be written", and the save is not writable only while a world is loaded.
// The CHANGELOG is scanned for the one phrase of the #1208 entry, not for the older entries that describe what was true when they were written.
func TestNoQueueTextSaysItWaitsForTheGameToClose(t *testing.T) {
	phrases := map[string][]string{
		"cmd/tabr-tau/main.go":           {"runs with the game closed"},
		"internal/web/static/app.js":     {"waiting for the game to close"},
		"internal/web/static/index.html": {"waiting for the game to close"},
		"CHANGELOG.md":                   {"close the game with the editor open"},
	}
	for rel, stale := range phrases {
		s := repoFile(t, rel)
		for _, w := range stale {
			if strings.Contains(s, w) {
				t.Errorf("%s says queued changes wait for the game to close (%q); they are written once the save can be written, at the main menu too", rel, w)
			}
		}
	}
}
