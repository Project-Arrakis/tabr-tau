package config

import (
	"os"
	"path/filepath"
	"testing"
)

// The default config folder is built from LOCALAPPDATA. With the variable empty or not a full path (".", "rel", "C:") the folder would be relative to the working directory, and
// every config write that goes through the default of --config would land there (#1330). There is then no default folder.
func TestDefaultDirIsEmptyWhenLocalAppDataIsEmptyOrNotAFullPath(t *testing.T) {
	for _, local := range []string{"", ".", "rel", "C:"} {
		t.Setenv("LOCALAPPDATA", local)
		if got := DefaultDir(); got != "" {
			t.Fatalf("DefaultDir with LOCALAPPDATA=%q = %q, want no folder", local, got)
		}
	}
	full := t.TempDir()
	t.Setenv("LOCALAPPDATA", full)
	want := filepath.Join(full, "DuneSandbox", "Saved", "Config", "Windows")
	if got := DefaultDir(); got != want {
		t.Fatalf("DefaultDir = %q, want %q", got, want)
	}
}

// A Dir with no folder (what DefaultDir gives then, and so what the editor holds) refuses every read and write: it must never fall back to the working directory, where a
// planted Engine.ini or tabr-tau-backups folder would be read, changed or restored.
func TestDirWithNoFolderTouchesNothingInTheWorkingDirectory(t *testing.T) {
	work := t.TempDir()
	const text = "[Core.System]\r\nA=1\r\n"
	if err := os.WriteFile(filepath.Join(work, "Engine.ini"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	bk := filepath.Join(work, "tabr-tau-backups")
	if err := os.MkdirAll(bk, 0o755); err != nil {
		t.Fatal(err)
	}
	const old = "[Core.System]\r\nA=0\r\n"
	if err := os.WriteFile(filepath.Join(bk, "Engine-20260101-000000.000.ini"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	d := Dir{}

	if _, err := d.Read("Engine.ini"); err == nil {
		t.Error("Read of a Dir with no folder succeeded")
	}
	if _, err := d.List(); err == nil {
		t.Error("List of a Dir with no folder succeeded")
	}
	if v := d.Validate(); v["ok"] != false || v["error"] == nil {
		t.Errorf("Validate of a Dir with no folder = %v, want not ok with an error", v)
	}
	if err := d.Set("Engine.ini", "Core.System", "A", "2", 1); err == nil {
		t.Error("Set on a Dir with no folder succeeded")
	}
	if err := d.Delete("Engine.ini", "A", 1); err == nil {
		t.Error("Delete on a Dir with no folder succeeded")
	}
	if err := d.WriteRaw("Engine.ini", "[Core.System]\r\nA=9\r\n"); err == nil {
		t.Error("WriteRaw on a Dir with no folder succeeded")
	}
	if err := d.Create("Engine.ini"); err == nil {
		t.Error("Create on a Dir with no folder succeeded")
	}
	if err := d.Restore("Engine.ini", "Engine-20260101-000000.000.ini"); err == nil {
		t.Error("Restore on a Dir with no folder succeeded")
	}
	if b := d.Backups("Engine.ini"); len(b) != 0 {
		t.Errorf("Backups of a Dir with no folder listed %v", b)
	}
	if _, err := d.Numbers("Engine.ini", "Core.System", nil); err == nil {
		t.Error("Numbers of a Dir with no folder succeeded")
	}
	if b, _ := os.ReadFile(filepath.Join(work, "Engine.ini")); string(b) != text {
		t.Errorf("Engine.ini in the working directory changed: %q", b)
	}
	ents, _ := os.ReadDir(work)
	if len(ents) != 2 {
		t.Errorf("the working directory has %d entries, want the 2 that were planted", len(ents))
	}
	ents, _ = os.ReadDir(bk)
	if len(ents) != 1 {
		t.Errorf("tabr-tau-backups has %d entries, want the 1 that was planted", len(ents))
	}
}
