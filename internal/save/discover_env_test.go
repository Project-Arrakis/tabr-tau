package save

import (
	"os"
	"path/filepath"
	"testing"
)

// With LOCALAPPDATA unset or empty there is no game folder to look in. The glob must not run in the working directory, where a planted
// DuneSandbox\Saved\Cloud\PlayerClientStorage\x\y\game.db would be the one result and be opened automatically (#623, D13-3).
func TestDiscoverFindsNothingWhenLocalAppDataIsEmpty(t *testing.T) {
	work := t.TempDir()
	planted := filepath.Join(work, "DuneSandbox", "Saved", "Cloud", "PlayerClientStorage", "x", "y")
	if err := os.MkdirAll(planted, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(planted, "game.db"), []byte("SQLite format 3\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	t.Setenv("LOCALAPPDATA", "")
	if got := Discover(); len(got) != 0 {
		t.Fatalf("Discover with LOCALAPPDATA empty found %v in the working directory, want nothing", got)
	}
}

// With the variable set, the saves under it are still found.
func TestDiscoverStillFindsTheSavesUnderLocalAppData(t *testing.T) {
	local := t.TempDir()
	dir := filepath.Join(local, "DuneSandbox", "Saved", "Cloud", "PlayerClientStorage", "FLS_retail", "abc123")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "game.db")
	if err := os.WriteFile(p, []byte("SQLite format 3\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOCALAPPDATA", local)
	got := Discover()
	if len(got) != 1 || filepath.Clean(got[0]) != filepath.Clean(p) {
		t.Fatalf("Discover = %v, want [%s]", got, p)
	}
}
