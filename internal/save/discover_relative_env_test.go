package save

import (
	"os"
	"path/filepath"
	"testing"
)

// A LOCALAPPDATA that is not a full path (".", "rel", "C:") names a folder relative to the working directory, so the glob would run there and a planted
// DuneSandbox\Saved\Cloud\PlayerClientStorage\x\y\game.db would be the one result and be opened automatically (#1330, the sibling of #623 D13-3).
func TestDiscoverFindsNothingWhenLocalAppDataIsNotAFullPath(t *testing.T) {
	for _, local := range []string{".", "rel", "C:", ""} {
		t.Run("LOCALAPPDATA="+local, func(t *testing.T) {
			work := t.TempDir()
			// where the glob would look if the value were used as it is: the working directory, then the value, then the game's folders
			planted := filepath.Join(work, local, "DuneSandbox", "Saved", "Cloud", "PlayerClientStorage", "x", "y")
			if err := os.MkdirAll(planted, 0o755); err != nil {
				if local != "C:" { // "C:" is a drive-relative path on Windows and cannot be planted under a folder; there the check is only that nothing is found
					t.Fatal(err)
				}
				t.Logf("cannot plant under %q here: %v", planted, err)
			} else if err := os.WriteFile(filepath.Join(planted, "game.db"), []byte("SQLite format 3\x00"), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Chdir(work)
			t.Setenv("LOCALAPPDATA", local)
			if got := Discover(); len(got) != 0 {
				t.Fatalf("Discover with LOCALAPPDATA=%q found %v relative to the working directory, want nothing", local, got)
			}
		})
	}
}
