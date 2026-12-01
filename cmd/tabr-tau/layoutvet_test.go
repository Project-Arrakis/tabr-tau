package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// layout-roll vet (#1222) works in temp folders only: the options come from layoutTestOptions, so no real Game.ini, settings folder or process list is touched.

func TestLayoutRollVetSetsThenRecordsThenLists(t *testing.T) {
	o, dir := layoutTestOptions(t, false)
	settings := filepath.Dir(o.StatePath)
	var out bytes.Buffer
	if err := runLayoutRoll([]string{"vet", "8"}, dir, &out, o); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "Game.ini")); !strings.Contains(string(b), "Singleplayer=8)") {
		t.Fatal("layout 8 was not set")
	}
	if !strings.Contains(out.String(), "Sandworm Threat") || !strings.Contains(out.String(), "vet 8 fail") {
		t.Fatalf("%s", out.String())
	}
	out.Reset()
	if err := runLayoutRoll([]string{"vet", "8", "fail", "worm", "threat", "100%", "on", "rock"}, dir, &out, o); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(settings, "layout-roll-vetting.txt")); !strings.HasSuffix(string(b), " layout 8 fail worm threat 100% on rock\r\n") {
		t.Fatalf("%q", b)
	}
	out.Reset()
	if err := runLayoutRoll([]string{"vet", "10", "pass"}, dir, &out, o); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(settings, "layout-roll-vetted.txt")); !strings.Contains(string(b), "9, 10, 11") {
		t.Fatalf("%q", b)
	}
	out.Reset()
	if err := runLayoutRoll([]string{"vet", "list"}, dir, &out, o); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Vetted list in use: 9, 10, 11", "Game.ini sets layout 8 now", "fail ", "note: worm threat 100% on rock", "pass "} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}

// With no game config folder known, `vet N pass` refuses (Game.ini must be read to check that layout N exists), but `vet N fail` and `vet list` still work: they write only
// layout-roll-vetting.txt (and the list) in the settings folder and never touch Game.ini (#1332).
func TestLayoutRollVetFailAndListWorkWithoutAGameConfigFolder(t *testing.T) {
	o, _ := layoutTestOptions(t, false)
	settings := filepath.Dir(o.StatePath)
	work := t.TempDir()
	t.Chdir(work)
	var out bytes.Buffer
	if err := runLayoutRoll([]string{"vet", "4", "pass"}, "", &out, o); err == nil || !strings.Contains(err.Error(), "LOCALAPPDATA is not set") {
		t.Fatalf("vet 4 pass: %v", err)
	}
	out.Reset()
	if err := runLayoutRoll([]string{"vet", "4", "fail", "worm", "on", "rock"}, "", &out, o); err != nil {
		t.Fatalf("vet 4 fail: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(settings, "layout-roll-vetting.txt")); !strings.HasSuffix(string(b), " layout 4 fail worm on rock\r\n") {
		t.Fatalf("the result was not recorded: %q", b)
	}
	out.Reset()
	if err := runLayoutRoll([]string{"vet", "list"}, "", &out, o); err != nil {
		t.Fatalf("vet list: %v", err)
	}
	if !strings.Contains(out.String(), "note: worm on rock") {
		t.Fatalf("the list does not show the result:\n%s", out.String())
	}
	if ents, err := os.ReadDir(work); err != nil || len(ents) != 0 {
		t.Fatalf("the working directory was touched: %v %v", ents, err)
	}
}

func TestLayoutRollVetArgumentsAreChecked(t *testing.T) {
	o, dir := layoutTestOptions(t, false)
	var out bytes.Buffer
	for _, args := range [][]string{
		{"vet"}, {"vet", "x"}, {"vet", "-1"}, {"vet", "+3"}, {"vet", "list", "x"}, {"vet", "3", "maybe"}, {"vet", "3", "maybe", "pass"}, {"vet", "12"}, {"vet", "--set", "3"},
	} {
		if err := runLayoutRoll(args, dir, &out, o); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "Game.ini")); string(b) != layoutTestIni {
		t.Fatal("a refused argument wrote Game.ini")
	}
	if _, err := os.Stat(filepath.Dir(o.StatePath)); err == nil {
		t.Fatal("a refused argument made the settings folder")
	}
}

func TestLayoutRollVetRefusesWhileTheGameRunsAndPrintsTheReason(t *testing.T) {
	o, dir := layoutTestOptions(t, true)
	var out bytes.Buffer
	if err := runLayoutRoll([]string{"vet", "8"}, dir, &out, o); err == nil || !strings.Contains(err.Error(), "Dune.exe is running") {
		t.Fatalf("%v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "Game.ini")); string(b) != layoutTestIni {
		t.Fatal("Game.ini written while the game ran")
	}
}
