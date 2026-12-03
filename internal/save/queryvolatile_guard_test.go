package save

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Mut.QueryVolatile reads without keeping the read with the edit, so a queued edit is put back without comparing it (#1383). That is right only for a value the edit overwrites with a fixed
// amount whatever it read, so the files that call it are pinned: a new caller fails here until the person reviewing it has decided that its value is of that kind, and has added the file.
func TestQueryVolatileIsCalledOnlyByTheReviewedFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	allowed := map[string]bool{
		filepath.Join("internal", "save", "mutate.go"):                   true, // defines it
		filepath.Join("internal", "save", "queryvolatile_guard_test.go"): true, // this test
		filepath.Join("internal", "ops", "hydration.go"):                 true, // Fill hydration: the water is set to the maximum
		filepath.Join("internal", "ops", "heatcold.go"):                  true, // Clear heat and cold: six values set to zero
		filepath.Join("internal", "ops", "queued_volatile_test.go"):      true, // its tests
	}
	checked := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".claude", "node_modules", "web-tests":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		checked++
		rel, _ := filepath.Rel(root, path)
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), "QueryVolatile(") && !allowed[rel] {
			t.Errorf("%s calls QueryVolatile: only a value the edit overwrites with a fixed amount may be read that way; review it and add the file to this list", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 100 {
		t.Fatalf("only %d files were checked: the walk is not seeing the tree", checked)
	}
}
