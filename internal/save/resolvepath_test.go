package save

import (
	"path/filepath"
	"testing"
)

// #1286: a caller that locks, gates or watches a save before it opens it uses the file Open reads: game.db in a folder, any other path as it is.
func TestResolveSavePathIsTheFileOpenReads(t *testing.T) {
	dir := t.TempDir()
	if got, want := ResolveSavePath(dir), filepath.Join(dir, "game.db"); got != want {
		t.Errorf("a folder: %q, want %q", got, want)
	}
	file := filepath.Join(dir, "other.db")
	if got := ResolveSavePath(file); got != file {
		t.Errorf("a file that does not exist: %q", got)
	}
}
