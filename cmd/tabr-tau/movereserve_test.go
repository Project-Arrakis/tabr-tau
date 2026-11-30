package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The move-reserve verb (#1191) works on a scratch save in a temp folder only: no real save, game process or config is touched.
const moveReserveCLIWorld = `
insert into inventories(id,actor_id,inventory_type,max_item_count,max_item_volume) values (12,2,33,-1,0.0),(7001,701,4,3,1000.0),(7002,702,4,3,1000.0);
insert into actors(id,class,map,location_x,location_y,location_z,rotation_x,rotation_y,rotation_z,rotation_w,state) values
  (601,'/Game/BP_Totem.BP_Totem_C','HaggaBasin',5000,6000,7,0,0,0,1,0),
  (701,'/Game/BP_Box.BP_Box_C','HaggaBasin',5001,6000,7,0,0,0,1,0),(702,'/Game/BP_Box.BP_Box_C','HaggaBasin',5002,6000,7,0,0,0,1,0);
insert into fgl_entities(entity_id,components) values (5764607523034234881, jsonb('{}'));
insert into actor_fgl_entities(actor_id,entity_id,slot_name) values (601,5764607523034234881,'Actor');
insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child,edited_by_player_id) values (601,'Home',3,3,0,0),(701,'DD-1',1,3,1,0),(702,'DD-2',1,3,1,0);
insert into permission_actor_rank(permission_actor_id,player_id,rank) values (601,1,1);
insert into placeables(id,owner_entity_id,building_type,has_buildable_support) values (601,5764607523034234881,'Totem_Placeable',1),
  (701,5764607523034234881,'Developer_StorageContainer_Placeable',1),(702,5764607523034234881,'Developer_StorageContainer_Placeable',1);
insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values
  (9001,12,30,0,'Stone',0,1790000001,'{}',0),(9002,12,20,1,'Stone',0,1790000002,'{}',0),(9003,12,10,2,'ScrapMetal',0,1790000003,'{}',0),(9004,7001,5,0,'Stone',0,1790000004,'{}',0);
insert into totems(id) values (601);`

// moveEnv stands in for the machine: a gate that lets the write through, or (inSession) one that says a single-player session is active. Tests of the real gate replace Gate.
func moveEnv(inSession bool) moveReserveEnv {
	gate := func(string) save.GameState { return save.GameState{Mode: "none"} }
	if inSession {
		gate = sessionGate
	}
	return moveReserveEnv{
		Gate:     gate,
		Pause:    func(time.Duration) {},
		Discover: func() []string { return nil },
		Flush:    func(s *save.Save) save.Flush { return s.Flush() },
	}
}

func moveSavePath(t *testing.T) string {
	t.Helper()
	return testsave.PlayerWithSQL(t, moveReserveCLIWorld).Path
}

func reserveCount(t *testing.T, path string) (reserve, boxA, boxB int64) {
	t.Helper()
	s, err := save.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r, err := s.One(`select (select count(*) from items where inventory_id=12) r, (select count(*) from items where inventory_id=7001) a, (select count(*) from items where inventory_id=7002) b`)
	if err != nil {
		t.Fatal(err)
	}
	return r["r"].(int64), r["a"].(int64), r["b"].(int64)
}

func TestMoveReserveDryRunWritesNothingAndSaysWhatItWouldDo(t *testing.T) {
	p := moveSavePath(t)
	before, _ := os.ReadFile(p)
	var out bytes.Buffer
	if err := runMoveReserve([]string{"--dry-run"}, p, &out, moveEnv(false)); err != nil { // no --boxes: the boxes DD-1, DD-2 ... are found
		t.Fatal(err)
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(before, after) {
		t.Fatal("a dry run wrote the save")
	}
	for _, w := range []string{"Dry run: nothing is written", "Would move: 3 item stacks (60 items)", `Box "DD-1"`, "would go in"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("the output lacks %q:\n%s", w, out.String())
		}
	}
	// a dry run is allowed while the game runs: it only reads
	if err := runMoveReserve([]string{"--boxes", "DD-1,DD-2", "--dry-run"}, p, &out, moveEnv(true)); err != nil {
		t.Fatalf("a dry run reads only: %v", err)
	}
}

func TestMoveReserveWritesAndReadsBack(t *testing.T) {
	p := moveSavePath(t)
	var out bytes.Buffer
	if err := runMoveReserve([]string{"--boxes", " DD-1 , DD-2 "}, p, &out, moveEnv(false)); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if r, a, b := reserveCount(t, p); r != 0 || a != 3 || b != 1 {
		t.Fatalf("Reserve %d, Box A %d, Box B %d", r, a, b)
	}
	for _, w := range []string{"Backup copy of the save:", "Written, and read back from the written file: the Reserve is empty.", "Moved: 3 item stacks"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("the output lacks %q:\n%s", w, out.String())
		}
	}
	// the backup copies are in the save's backup folder
	if ents, _ := os.ReadDir(filepath.Join(filepath.Dir(p), "tabr-tau-backups")); len(ents) == 0 {
		t.Fatal("no backup copy in the backup folder")
	}
	// the second run has nothing to do and says so
	out.Reset()
	if err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, moveEnv(false)); err != nil || !strings.Contains(out.String(), "The Reserve is empty. Nothing was moved") {
		t.Fatalf("%v\n%s", err, out.String())
	}
}

func TestMoveReserveRefusesWhileTheGameRunsAndOnBadBoxes(t *testing.T) {
	p := moveSavePath(t)
	before, _ := os.ReadFile(p)
	var out bytes.Buffer
	if err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, moveEnv(true)); err == nil || !strings.Contains(err.Error(), "a single-player session is active") || !strings.Contains(err.Error(), "not changed") {
		t.Fatalf("%v", err)
	}
	if err := runMoveReserve([]string{"--boxes", "DD-1,dd-2"}, p, &out, moveEnv(false)); err == nil || !strings.Contains(err.Error(), `named "dd-2"`) {
		t.Fatalf("%v", err)
	}
	if err := runMoveReserve([]string{"--boxes", "DD-1,DD-1"}, p, &out, moveEnv(false)); err == nil || !strings.Contains(err.Error(), "named twice") {
		t.Fatalf("%v", err)
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(before, after) {
		t.Fatal("a refusal wrote the save")
	}
	if r, _, _ := reserveCount(t, p); r != 3 {
		t.Fatalf("the Reserve changed: %d", r)
	}
}

// The edit was worked out but the save cannot be written: the edit is thrown away, the run says "not changed", and the save is as it was.
func TestMoveReserveWhenTheWriteFailsNothingIsLeftQueued(t *testing.T) {
	p := moveSavePath(t)
	before, _ := os.ReadFile(p)
	env := moveEnv(false)
	var seen *save.Save
	env.Flush = func(s *save.Save) save.Flush {
		seen = s
		if !s.Dirty() {
			t.Error("the edit was not made before the write")
		}
		return save.Flush{Saved: false, Why: "the file is in use"}
	}
	var out bytes.Buffer
	err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, env)
	if err == nil || !strings.Contains(err.Error(), "not changed") || !strings.Contains(err.Error(), "could not be written (the file is in use)") {
		t.Fatalf("%v", err)
	}
	if seen == nil || seen.Dirty() {
		t.Fatal("the edit must be discarded, not left queued")
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(before, after) {
		t.Fatal("the save was written")
	}
	if r, _, _ := reserveCount(t, p); r != 3 {
		t.Fatalf("the Reserve changed: %d", r)
	}
}

func TestMoveReserveChecksItsArguments(t *testing.T) {
	var out bytes.Buffer
	for _, args := range [][]string{{"--boxes", ""}, {"--boxes", "A,B,C,D,E,F,G"}, {"--boxes", "A,B", "extra"}, {"--bogus"}} {
		if err := runMoveReserve(args, "x.db", &out, moveEnv(false)); err == nil || !strings.Contains(err.Error(), "usage: move-reserve") {
			t.Errorf("%v: %v", args, err)
		}
	}
	// no save to name: the run does not guess
	if err := runMoveReserve([]string{"--boxes", "A,B"}, "", &out, moveEnv(false)); err == nil || !strings.Contains(err.Error(), "no save (game.db) was found") {
		t.Fatalf("%v", err)
	}
}

// the verb is wired into the command list: a bad argument reaches its own usage text.
func TestMoveReserveIsInTheCommandList(t *testing.T) {
	if err := runCommand([]string{"move-reserve", "extra"}, t.TempDir(), ""); err == nil || !strings.Contains(err.Error(), "usage: move-reserve") {
		t.Fatalf("%v", err)
	}
}

// A fake game that is in a session: the gate's own wording, no wait.
func sessionGate(string) save.GameState {
	return save.GameState{Blocked: true, Mode: "single_player", Processes: []string{"Dune.exe"}, Reason: "a single-player session is active" + save.QueuedUntilClears}
}

func noCloseTheGameText(t *testing.T, what, text string) {
	t.Helper()
	if strings.Contains(strings.ToLower(text), "close the game") {
		t.Errorf("%s asks for the game to be closed:\n%s", what, text)
	}
}

// #1286: a game process alone is not a reason to refuse. At the main menu, with the real gate and a clock the test moves, the first look holds the run (the editor has only just
// started watching the save); the run says so, watches for the minute the gate asks, and then writes. Nothing is written before the minute is over.
func TestMoveReserveWatchesTheSaveAtTheMenuThenWrites(t *testing.T) {
	for _, noSessionLine := range []bool{false, true} {
		p := moveSavePath(t)
		before, _ := os.ReadFile(p)
		advance, restore := save.GameAtMenuOnAClockForTests(noSessionLine)
		env := moveEnv(false)
		env.Gate = func(path string) save.GameState { return save.GameStateFor(path, true) }
		pauses := 0
		env.Pause = func(d time.Duration) {
			pauses++
			if after, _ := os.ReadFile(p); !bytes.Equal(before, after) {
				t.Error("the save was written while the gate was still holding")
			}
			advance(d)
		}
		var out bytes.Buffer
		err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, env)
		restore()
		if err != nil {
			t.Fatalf("no session line %v: %v\n%s", noSessionLine, err, out.String())
		}
		if pauses < 5 || pauses > 7 {
			t.Errorf("the run should watch for about a minute in 10-second steps, paused %d times", pauses)
		}
		for _, w := range []string{"The game is open: watching the save before anything is written", "the editor has only just started watching the save file", "Written, and read back from the written file: the Reserve is empty."} {
			if !strings.Contains(out.String(), w) {
				t.Errorf("the output lacks %q:\n%s", w, out.String())
			}
		}
		noCloseTheGameText(t, "the output", out.String())
		if r, a, b := reserveCount(t, p); r != 0 || a != 3 || b != 1 {
			t.Fatalf("Reserve %d, Box A %d, Box B %d", r, a, b)
		}
	}
}

// With a world loaded the gate says so and the run refuses at once with the gate's own words: nothing is written, no backup is taken, nothing waits, nothing says to close the game.
func TestMoveReserveRefusesInASessionWithTheGatesOwnReason(t *testing.T) {
	p := moveSavePath(t)
	before, _ := os.ReadFile(p)
	restore := save.ActiveSessionForTests()
	defer restore()
	env := moveEnv(false)
	env.Gate = func(path string) save.GameState { return save.GameStateFor(path, true) } // the real gate, a fake game in a session
	env.Pause = func(time.Duration) { t.Error("a session is not waited out") }
	var out bytes.Buffer
	err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, env)
	if err == nil || !strings.Contains(err.Error(), "not changed: a single-player session is active") {
		t.Fatalf("%v", err)
	}
	noCloseTheGameText(t, "the refusal", err.Error())
	if after, _ := os.ReadFile(p); !bytes.Equal(before, after) {
		t.Fatal("a refusal wrote the save")
	}
	if ents, _ := os.ReadDir(filepath.Join(filepath.Dir(p), "tabr-tau-backups")); len(ents) != 0 {
		t.Fatal("a refused run took a backup")
	}
	if strings.Contains(out.String(), "The question") {
		t.Fatalf("the edit was worked out before the gate let it:\n%s", out.String())
	}
}

// A wait that does not clear is given up after the patience, with the gate's reason, and nothing is written.
func TestMoveReserveGivesUpWhenTheGateDoesNotClear(t *testing.T) {
	p := moveSavePath(t)
	before, _ := os.ReadFile(p)
	env := moveEnv(false)
	env.Gate = func(string) save.GameState {
		return save.GameState{Blocked: true, Mode: "session_ended", Reason: "the game saved 5 seconds ago" + save.WrittenInMarker + "55 seconds, or when the game closes"}
	}
	pauses := 0
	env.Pause = func(time.Duration) { pauses++ }
	env.Patience = 30 * time.Second
	var out bytes.Buffer
	err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, env)
	if err == nil || !strings.Contains(err.Error(), "not changed: the game saved 5 seconds ago") || !strings.Contains(err.Error(), "did not clear") || pauses != 3 {
		t.Fatalf("%v (paused %d times)", err, pauses)
	}
	noCloseTheGameText(t, "the refusal", err.Error())
	if strings.Count(out.String(), "watching the save") != 1 {
		t.Errorf("the same reason is said once:\n%s", out.String())
	}
	if after, _ := os.ReadFile(p); !bytes.Equal(before, after) {
		t.Fatal("a refusal wrote the save")
	}
}

// A refusal that has no time to wait (the save is in a place that must be confirmed, the log cannot be read) is a refusal at once; the command line cannot confirm a location.
func TestMoveReserveRefusesAtOnceWhenTheGateHasNoTimeToWait(t *testing.T) {
	p := moveSavePath(t)
	env := moveEnv(false)
	env.Pause = func(time.Duration) { t.Error("nothing to wait for") }
	env.Gate = func(string) save.GameState {
		return save.GameState{Blocked: true, NeedsConfirm: true, Mode: "unknown", Reason: "the save is on a network share, so this computer cannot tell whether the game is using it"}
	}
	var out bytes.Buffer
	err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, env)
	if err == nil || !strings.Contains(err.Error(), "not changed: the save is on a network share") || !strings.Contains(err.Error(), "cannot confirm this") {
		t.Fatalf("%v", err)
	}
	noCloseTheGameText(t, "the refusal", err.Error())
}

// The command's own text, its help line and its guide do not tell a person to close the game for a save write (#1286); layout-roll's lines (it edits Game.ini) are not read here.
func TestMoveReserveTextsDoNotAskToCloseTheGame(t *testing.T) {
	src, err := os.ReadFile("movereserve.go")
	if err != nil {
		t.Fatal(err)
	}
	noCloseTheGameText(t, "movereserve.go", string(src))
	main, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(main), "\n") {
		if strings.Contains(l, "move-reserve") || strings.Contains(l, "all-or-nothing edit") {
			if strings.Contains(l, "refuses while the game runs") {
				t.Errorf("the help of move-reserve still says it refuses while the game runs: %s", l)
			}
		}
	}
	guide, err := os.ReadFile(filepath.Join("..", "..", "docs", "recycle-a-base.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, stale := range []string{
		"a real run refuses while the game runs",
		"Save and **close the game**",
		"While a world is loaded (or the game may still hold the save) the edit is only queued",
		"If anything looks wrong, close the game and",
		"**With the editor (the normal way).** Close the game.",
		"the game saved a moment ago and the wait is not over, or another program",
	} {
		if strings.Contains(string(guide), stale) {
			t.Errorf("the guide still says %q", stale)
		}
	}
	// the Recycle base and Move the Reserve questions no longer end with "close the game first to be sure"
	app, err := os.ReadFile(filepath.Join("..", "..", "internal", "web", "static", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(app), "Close the game first to be sure") {
		t.Error("app.js still tells the person to close the game first to be sure")
	}
}

// A fake game at the menu with the real gate and a clock the test moves; Pause moves the clock.
func menuEnvOnAClock(t *testing.T) (env moveReserveEnv, advance func(time.Duration), restore func()) {
	t.Helper()
	advance, restore = save.GameAtMenuOnAClockForTests(false)
	env = moveEnv(false)
	env.Gate = func(path string) save.GameState { return save.GameStateFor(path, true) }
	env.Pause = advance
	return env, advance, restore
}

func gameDBPath(t *testing.T) string {
	t.Helper()
	p := moveSavePath(t)
	if filepath.Base(p) != "game.db" {
		t.Fatalf("the scratch save is not named game.db: %s", p)
	}
	return p
}

// #1286 review: --save may name the folder that holds game.db. The lock, the gate and the watch are for the file Open reads, so an editor that holds the file's lock still refuses the run.
func TestMoveReserveByFolderStillSeesTheEditorsLock(t *testing.T) {
	p := gameDBPath(t)
	release, err := save.LockSave(p)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	before, _ := os.ReadFile(p)
	for name, arg := range map[string]string{"the file": p, "its folder": filepath.Dir(p)} {
		var out bytes.Buffer
		err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, arg, &out, moveEnv(false))
		if err == nil || !strings.Contains(err.Error(), "the save is open in another TABR TAU window or program") {
			t.Errorf("--save naming %s: %v", name, err)
		}
		if after, _ := os.ReadFile(p); !bytes.Equal(before, after) {
			t.Errorf("--save naming %s: the save was written while another editor held it", name)
		}
	}
}

// #1286 review: with --save naming the folder, the wait watches the same file Flush gates on, so the run writes at the menu after the minute, as it does for the file's own path.
func TestMoveReserveByFolderWritesAtTheMenuAfterTheWatch(t *testing.T) {
	p := gameDBPath(t)
	env, _, restore := menuEnvOnAClock(t)
	defer restore()
	var out bytes.Buffer
	if err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, filepath.Dir(p), &out, env); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if r, a, b := reserveCount(t, p); r != 0 || a != 3 || b != 1 {
		t.Fatalf("Reserve %d, Box A %d, Box B %d\n%s", r, a, b, out.String())
	}
}

// #1286 review: from the gate's last look to the write there are steps that can take long on a large save. The run keeps the watch of the file unbroken meanwhile (a look at every tick),
// so the gate before the write is not the first look after a gap; without the watch the same step makes the write refuse, after the work was done, and nothing is written.
func TestMoveReserveKeepsTheWatchUnbrokenThroughALongStep(t *testing.T) {
	for _, watched := range []bool{true, false} {
		p := moveSavePath(t)
		before, _ := os.ReadFile(p)
		env, advance, restore := menuEnvOnAClock(t)
		ticks := make(chan time.Time)
		env.Ticks = func(time.Duration) (<-chan time.Time, func()) {
			if !watched {
				return nil, func() {} // no tick ever comes
			}
			return ticks, func() {}
		}
		tick := func() { // nobody takes the tick when the run keeps no watch: do not hang
			select {
			case ticks <- time.Now():
			case <-time.After(3 * time.Second):
				t.Error("no one takes the ticks: the run keeps no watch")
			}
		}
		inner := env.Flush
		env.Flush = func(s *save.Save) save.Flush {
			for i := 0; i < 4; i++ { // a step of 40 seconds, more than the 30 the gate allows between two looks
				advance(10 * time.Second)
				if watched {
					tick()
				}
			}
			if watched {
				tick() // the tick before has been seen to the end once this one is taken
			}
			return inner(s)
		}
		var out bytes.Buffer
		err := runMoveReserve([]string{"--boxes", "DD-1,DD-2"}, p, &out, env)
		restore()
		after, _ := os.ReadFile(p)
		if watched {
			if err != nil || bytes.Equal(before, after) {
				t.Fatalf("with the watch the run must write: %v\n%s", err, out.String())
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), "could not be written") || !bytes.Equal(before, after) {
			t.Fatalf("without the watch the step breaks it and the write is refused, nothing written: %v", err)
		}
	}
}
