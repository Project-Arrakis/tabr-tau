package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/kit/savefile"
)

// An oversized input is refused from its size, before any byte of it is read into memory (#623, D13-2). os.ReadFile would read the whole file and only then let
// Decode refuse it, so the memory the command allocated is what tells the two apart.
func TestDecodeAndEncodeRefuseAnOversizedFileBeforeReadingIt(t *testing.T) {
	dir := t.TempDir()
	big := filepath.Join(dir, "big.bin")
	f, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(savefile.Limit + 1); err != nil {
		f.Close()
		t.Skipf("cannot make a file of %d bytes here: %v", savefile.Limit+1, err)
	}
	f.Close()
	for _, cmd := range []string{"decode", "encode"} {
		out := filepath.Join(dir, cmd+".out")
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		err := runCommand([]string{cmd, big, out}, dir, "")
		runtime.ReadMemStats(&after)
		if err == nil || !strings.Contains(err.Error(), "byte limit") {
			t.Fatalf("%s of a file over the limit: err = %v, want a refusal that names the byte limit", cmd, err)
		}
		if grown := after.TotalAlloc - before.TotalAlloc; grown > 64<<20 {
			t.Errorf("%s allocated %d bytes for a file it refuses by size: the input must be read through savefile.ReadCapped", cmd, grown)
		}
		if _, statErr := os.Stat(out); statErr == nil {
			t.Errorf("%s left an output file after refusing", cmd)
		}
	}
}
