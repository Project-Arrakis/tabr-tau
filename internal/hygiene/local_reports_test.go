package hygiene

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// localReportRE finds a path under a local "reports" folder written the way a note of where data came from is ("reports/<name>"). No such folder is in
// the repository, so a reader of the public text can never open it (audit TAU-D02-205, #1442). The folder name is written in two pieces so this file
// does not match its own rule; a path that merely ends in the word (internal/reports/...) and a backslash path in a test fixture are not hits.
var localReportRE = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_./~\-])` + "reports" + `/[a-z0-9]`)

func TestLocalReportPathRule(t *testing.T) {
	for _, s := range []string{"(" + "reports" + "/x-2026-12-02)", "see " + "reports" + "/a/b.md", "\"" + "reports" + "/a\"", "`" + "reports" + "/a`", "reports" + "/a"} {
		if !localReportRE.MatchString(s) {
			t.Errorf("%q: a local report path was not found", s)
		}
	}
	for _, s := range []string{"internal/" + "reports" + "/a", `C:\` + "reports" + `\a`, "the reports are here", "reports", "docs/" + "reports" + "/x"} {
		if localReportRE.MatchString(s) {
			t.Errorf("%q: found as a local report path, but it is not one", s)
		}
	}
}

// No tracked text file names a local report folder as the source of anything: say what was read (asset names, game build) or give a public issue.
func TestNoTrackedFileNamesALocalReportFolder(t *testing.T) {
	root := filepath.Join("..", "..")
	checked := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if info, err := d.Info(); err != nil || info.Size() > 8<<20 {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, root+string(filepath.Separator)))
		text, isText, err := scanText(rel, b)
		if err != nil {
			t.Error(err)
			return nil
		}
		if !isText {
			return nil
		}
		checked++
		for i, line := range strings.Split(text, "\n") {
			if localReportRE.MatchString(line) {
				t.Errorf("%s:%d names a local report folder as a source; say what was read, or give a public issue", rel, i+1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 100 {
		t.Fatalf("only %d files were checked; the walk is wrong", checked)
	}
}
