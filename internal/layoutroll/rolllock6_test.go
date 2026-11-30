package layoutroll

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// #1296: --save may name the folder that holds game.db. The lock of a run is taken on the file the editor opens (game.db in the folder), so a lock held on that file refuses a run given
// the folder, and a run given the folder asks for the lock of game.db and of nothing else.
func TestARunGivenTheSaveFolderTakesTheLockOfGameDb(t *testing.T) {
	e := newEnv(t, iniWith("11"))
	if filepath.Base(e.save) != "game.db" {
		t.Fatalf("the test save is %s, not game.db", filepath.Base(e.save))
	}
	folder := filepath.Dir(e.save)
	release, err := save.LockSave(e.save) // another run (or the editor) holds the lock of the file
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	o := e.opts()
	o.SavePath = folder
	beforeIni, beforeSave := e.ini(), sha(t, e.save)
	r, err := Roll(o)
	if err == nil || r.Wrote {
		t.Fatalf("a run given the folder was not refused although game.db is locked: %v", err)
	}
	mustContain(t, err.Error(), "not changed", "another layout roll is running", "did not wait")
	if e.ini() != beforeIni || sha(t, e.save) != beforeSave {
		t.Fatal("something was changed")
	}
	if _, serr := os.Stat(e.state); serr == nil {
		t.Fatal("the record was written")
	}
}

// The same for the lock of `vet N`, and the path handed to the lock is game.db in the folder.
func TestAVetGivenTheSaveFolderTakesTheLockOfGameDb(t *testing.T) {
	e := newEnv(t, iniWith("11"))
	folder := filepath.Dir(e.save)
	_, _, paths := countLock(t)
	o := e.opts()
	o.SavePath = folder
	if _, err := VetSet(o, 3); err != nil {
		t.Logf("vet ended with: %v", err) // the outcome does not matter here, only which file was locked
	}
	if len(*paths) != 1 || (*paths)[0] != filepath.Join(folder, "game.db") {
		t.Fatalf("the lock was asked for %v, want game.db in the folder", *paths)
	}
}
