package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// POST /api/player/clear-heat-cold (#1376): the heat and cold values of the character set to nothing. It goes through the same gates as Fill hydration: the request guard, the
// write when the file can be written (with a backup and a line in the write log), the queue while the game holds the file.

const heatColdWorld = `update actors set
  gas_attributes=jsonb('{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":42.5,"CurrentValue":42.5}},"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":17.5,"CurrentValue":17.5}}}'),
  properties=jsonb('{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":2},"BP_DunePlayerCharacter_C":{"m_bHeatstroke":true}}') where id=2;`

// heatColdOf reads the six values from the file on disk: the cold level (current), the stacks, the heat exhaustion (current) and the flag
func heatColdOf(t *testing.T, path string) map[string]any {
	t.Helper()
	chk, err := save.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer chk.Close()
	r, err := chk.One(`select json_extract(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue') cold,
		json_extract(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount') stacks,
		json_extract(gas_attributes,'$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue') heat,
		json_extract(properties,'$.BP_DunePlayerCharacter_C.m_bHeatstroke') flag from actors where id=2`)
	if err != nil || r == nil {
		t.Fatal(err)
	}
	return r
}

func TestClearHeatColdIsWrittenAtOnceWithABackupAndALogLine(t *testing.T) {
	s := New(testsave.PlayerWithSQL(t, heatColdWorld), config.Dir{Path: t.TempDir()})
	dir := t.TempDir()
	s.KeepPendingEdits(dir)
	w := postEdit(t, s, "/api/player/clear-heat-cold", `{}`)
	m := decodeBody(t, w)
	if w.Code != 200 || m["ok"] != true || m["outcome"] != "written" || len(m["cleared"].([]any)) != 6 || len(m["missing"].([]any)) != 0 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if got := heatColdOf(t, s.Save.Path); got["cold"] != 0.0 || got["stacks"] != int64(0) || got["heat"] != 0.0 || got["flag"] != int64(0) {
		t.Fatalf("the file holds %v", got)
	}
	if len(s.Save.Backups()) == 0 {
		t.Fatal("a backup was made before the write")
	}
	if b, err := os.ReadFile(filepath.Join(dir, "write-log.jsonl")); err != nil || len(b) == 0 {
		t.Fatalf("the write is recorded: %v", err)
	}
}

// while the game holds the file the edit is queued, the file is not touched, and the answer says so
func TestClearHeatColdWhileTheGameHoldsTheFileIsQueued(t *testing.T) {
	restore := save.ActiveSessionForTests()
	defer restore()
	s := New(testsave.PlayerWithSQL(t, heatColdWorld), config.Dir{Path: t.TempDir()})
	w := postEdit(t, s, "/api/player/clear-heat-cold", `{}`)
	if m := decodeBody(t, w); w.Code != 200 || m["outcome"] != "queued" || m["ok"] != true {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if got := heatColdOf(t, s.Save.Path); got["cold"] != 17.5 || got["flag"] != int64(1) {
		t.Fatalf("the file is not touched while the game holds it: %v", got)
	}
	if p := s.Save.Pending(); len(p) != 1 || p[0] != "clear heat and cold (cold level (base), cold level, frostbite stacks, heat exhaustion (base), heat exhaustion, sunstroke)" {
		t.Fatalf("the edit waits as one entry: %v", p)
	}
}

// a refusal carries a code and leaves the file, the queue and the backups alone
func TestClearHeatColdOfAWrongTypeIsRefusedWithACode(t *testing.T) {
	s := New(testsave.PlayerWithSQL(t, `update actors set properties=jsonb('{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":"true"}}'), gas_attributes=jsonb('{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":42.5,"CurrentValue":42.5}}}') where id=2;`), config.Dir{Path: t.TempDir()})
	w := postEdit(t, s, "/api/player/clear-heat-cold", `{}`)
	if m := decodeBody(t, w); w.Code < 400 || m["error"] == nil || m["outcome"] != nil {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if s.Save.Dirty() || len(s.Save.Backups()) != 0 {
		t.Fatal("a refusal changed something or made a backup")
	}
}

// the request guard is the one every edit has: no session, or an Origin from elsewhere, is refused before anything is read or written
func TestClearHeatColdIsBehindTheRequestGuard(t *testing.T) {
	s := New(testsave.PlayerWithSQL(t, heatColdWorld), config.Dir{Path: t.TempDir()})
	for name, h := range map[string]map[string]string{
		"no session":       {"Host": "127.0.0.1:8090", "Content-Type": "application/json"},
		"another origin":   {"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token, "Content-Type": "application/json", "Origin": "http://evil.example"},
		"another host":     {"Host": "evil.example", "Cookie": "tabr_session=" + s.token, "Content-Type": "application/json"},
		"cross-site fetch": {"Host": "127.0.0.1:8090", "Cookie": "tabr_session=" + s.token, "Content-Type": "application/json", "Sec-Fetch-Site": "cross-site"},
	} {
		if w := do(t, s, "POST", "http://127.0.0.1/api/player/clear-heat-cold", loop, h, []byte(`{}`)); w.Code != http.StatusForbidden && w.Code != http.StatusUnauthorized {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}
	if s.Save.Dirty() || heatColdOf(t, s.Save.Path)["cold"] != 17.5 {
		t.Fatal("a refused request changed the save")
	}
}

// a second press finds everything clear: the answer says so, there is no outcome (nothing was queued or written), no second backup and no second line in the write log (#1383)
func TestClearHeatColdSecondPressChangesNothing(t *testing.T) {
	s := New(testsave.PlayerWithSQL(t, heatColdWorld), config.Dir{Path: t.TempDir()})
	dir := t.TempDir()
	s.KeepPendingEdits(dir)
	if w := postEdit(t, s, "/api/player/clear-heat-cold", `{}`); w.Code != 200 || decodeBody(t, w)["outcome"] != "written" {
		t.Fatalf("first press: %d %s", w.Code, w.Body.String())
	}
	backups := len(s.Save.Backups())
	log := func() int {
		b, err := os.ReadFile(filepath.Join(dir, "write-log.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(b), "\n")
	}
	lines := log()
	w := postEdit(t, s, "/api/player/clear-heat-cold", `{}`)
	m := decodeBody(t, w)
	if w.Code != 200 || m["ok"] != true || m["outcome"] != nil || len(m["cleared"].([]any)) != 0 || len(m["alreadyClear"].([]any)) != 6 {
		t.Fatalf("second press: %d %s", w.Code, w.Body.String())
	}
	if len(s.Save.Backups()) != backups || log() != lines || s.Save.Dirty() {
		t.Fatal("the second press made a backup, a log line or an edit")
	}
}

// an edit queued while the game holds the file is written, with its backup and its line in the write log, once the file is free (#1383)
func TestClearHeatColdQueuedIsWrittenOnceTheFileIsFree(t *testing.T) {
	s := New(testsave.PlayerWithSQL(t, heatColdWorld), config.Dir{Path: t.TempDir()})
	dir := t.TempDir()
	s.KeepPendingEdits(dir)
	restore := save.ActiveSessionForTests()
	w := postEdit(t, s, "/api/player/clear-heat-cold", `{}`)
	if m := decodeBody(t, w); w.Code != 200 || m["outcome"] != "queued" {
		restore()
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	restore() // the game lets go of the file
	if f := s.Save.Flush(); !f.Saved || len(s.Save.Pending()) != 0 {
		t.Fatalf("written once the file is free: %+v", f)
	}
	if got := heatColdOf(t, s.Save.Path); got["cold"] != 0.0 || got["stacks"] != int64(0) || got["heat"] != 0.0 || got["flag"] != int64(0) {
		t.Fatalf("the file holds %v", got)
	}
	if len(s.Save.Backups()) == 0 {
		t.Fatal("a backup was made before the write")
	}
	if b, err := os.ReadFile(filepath.Join(dir, "write-log.jsonl")); err != nil || len(b) == 0 {
		t.Fatalf("the write is recorded: %v", err)
	}
}
