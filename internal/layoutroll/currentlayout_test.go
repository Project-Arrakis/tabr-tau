package layoutroll

import (
	"os"
	"path/filepath"
	"testing"
)

// CurrentLayout is the read the Saved map's Deep Desert picture goes by (#1551): the layout of the line when Game.ini holds one that can be read, and "not known" in every other case.
func TestCurrentLayoutIsKnownOnlyFromAReadableLine(t *testing.T) {
	write := func(dir, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, FileName), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name, text string
		want       int
		known      bool
	}{
		{"line with layout 7", sec + "\n" + lineWith("7") + "\n", 7, true},
		{"layout 0", sec + "\n" + lineWith("0") + "\n", 0, true},
		{"layout 11", sec + "\r\n" + lineWith("11") + "\r\n", 11, true},
		{"no line: the game's own default is not assumed", "[Other]\nA=1\n", 0, false},
		{"empty file", "", 0, false},
		{"layout out of the range 0 to 11", sec + "\n" + lineWith("15") + "\n", 0, false},
		{"negative layout", sec + "\n" + lineWith("-1") + "\n", 0, false},
		{"line that cannot be read", sec + "\n" + Key + "=((no index here))\n", 0, false},
		{"line twice", sec + "\n" + lineWith("3") + "\n" + lineWith("4") + "\n", 0, false},
	} {
		dir := t.TempDir()
		write(dir, c.text)
		if got, known := CurrentLayout(dir); got != c.want || known != c.known {
			t.Errorf("%s: got %d, %v; want %d, %v", c.name, got, known, c.want, c.known)
		}
	}
	if _, known := CurrentLayout(t.TempDir()); known {
		t.Error("a folder with no Game.ini is not a known layout")
	}
	if _, known := CurrentLayout(""); known {
		t.Error("no folder is not a known layout")
	}
	// UTF-16 text (what the game's editor tools sometimes write) is refused, not guessed at
	dir := t.TempDir()
	write(dir, "\xff\xfe"+"[\x00")
	if _, known := CurrentLayout(dir); known {
		t.Error("a UTF-16 Game.ini is not read")
	}
	// the read never writes: the file is as it was
	b, _ := os.ReadFile(filepath.Join(dir, FileName))
	if string(b) != "\xff\xfe[\x00" {
		t.Error("CurrentLayout changed the file")
	}
}
