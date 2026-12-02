package settings

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRoundTripAndDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "settings.json")
	if got := Load(p); got.AutoRefillOnOpen {
		t.Fatal("a missing file means the defaults, everything off")
	}
	if err := Save(p, Settings{AutoRefillOnOpen: true}); err != nil {
		t.Fatal(err)
	}
	if !Load(p).AutoRefillOnOpen {
		t.Fatal("saved value not read back")
	}
	if err := Save(p, Settings{}); err != nil || Load(p).AutoRefillOnOpen {
		t.Fatalf("turning it off must stick: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(p), "*.tmp")); len(left) != 0 {
		t.Fatalf("temp files left behind: %v", left)
	}
}

func TestDamagedOrHostileFilesGiveDefaults(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"junk.json":    "not json at all",
		"wrong.json":   `{"autoRefillOnOpen": "yes"}`,
		"array.json":   `[true]`,
		"unknown.json": `{"somethingNew": 1}`,
		"empty.json":   ``,
	} {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(content), 0o600)
		if Load(p).AutoRefillOnOpen {
			t.Errorf("%s must not turn the feature on", name)
		}
	}
	big := filepath.Join(dir, "big.json")
	os.WriteFile(big, append([]byte(`{"autoRefillOnOpen": true}`), make([]byte, 520<<10)...), 0o600)
	if Load(big).AutoRefillOnOpen {
		t.Error("an oversized file must be ignored")
	}
	if Load("").AutoRefillOnOpen {
		t.Error("no path means defaults")
	}
	if err := Save("", Settings{}); err == nil {
		t.Error("saving without a path must fail loudly")
	}
}

// A relative user config folder (APPDATA set to "." or "rel") would put the settings file under the working directory, which may be the game's save folder, so there is no
// settings file; "" is what every caller already treats as "no settings folder" (#1332).
func TestPathIsNeverRelative(t *testing.T) {
	bad := []string{"", ".", "rel", filepath.Join("rel", "dir"), ".."}
	if runtime.GOOS == "windows" {
		bad = append(bad, "C:", `\rooted`)
	}
	for _, dir := range bad {
		if got := pathIn(func() (string, error) { return dir, nil }); got != "" {
			t.Errorf("pathIn(%q) = %q, want no path", dir, got)
		}
	}
	if got := pathIn(func() (string, error) { return t.TempDir(), errors.New("no folder") }); got != "" {
		t.Errorf("a lookup error gives no path, got %q", got)
	}
	full := t.TempDir()
	if got := pathIn(func() (string, error) { return full, nil }); got != filepath.Join(full, "tabr-tau", "settings.json") {
		t.Errorf("pathIn(%q) = %q", full, got)
	}
}

// Path itself, with the environment the platform reads for the user config folder set to a relative folder, gives no path.
func TestPathWithARelativeAppDataGivesNoPath(t *testing.T) {
	for _, k := range []string{"AppData", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(k, "rel")
	}
	if got := Path(); got != "" {
		t.Errorf("Path() with a relative user config folder = %q, want none", got)
	}
}
