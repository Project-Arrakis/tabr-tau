package save

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// #419: the editor's automatic pass wrote the save at the character-selection screen, 23 seconds after the player left the world, while the game process was still
// running. #419 then refused every write while a game process exists; #449 relaxed that for edits made by hand and for restoring a backup: they are written when the
// evidence says the game is at its menu with the save unloaded (spsession.go, processState), and queued otherwise. The pass at launch has the same rule since #499 (it
// writes through Flush).

// gameSituations are the ways a game process can be there that must NOT let a write through.
var gameSituations = map[string]func(t *testing.T){
	"logged out to character selection 23 s ago (the #419 case)": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-23 * time.Second), LastSaveAt: time.Now().Add(-20 * time.Second)}, nil)
	},
	"the session ended 10 s ago, the game's last write 8 s ago (inside the measured grace, #470)": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-10 * time.Second), LastSaveAt: time.Now().Add(-8 * time.Second)}, nil)
	},
	"the session ended 40 s ago but the game wrote again 12 s ago (later than anything measured)": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-40 * time.Second), LastSaveAt: time.Now().Add(-12 * time.Second)}, nil)
	},
	"the session ended 1 minute ago, no write after it in the log": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-time.Minute)}, nil)
	},
	"a single-player session is active": func(t *testing.T) { fakeGame(t, duneProc, "", spStatus{Active: true}, nil) },
	"the log cannot be read":            func(t *testing.T) { fakeGame(t, duneProc, "", spStatus{}, errors.New("no log")) },
	"the process list cannot be read":   func(t *testing.T) { fakeGame(t, nil, "process snapshot: access denied", spStatus{}, nil) },
	"the game at its menu but another program has the save file open": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{}, nil)
		fakeHeld(true, nil)
	},
	"the game at its menu but the file check cannot be made": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{}, nil)
		fakeHeld(false, errors.New("access is denied"))
	},
}

// menuSituations are the ways a game process can be there that let a manual write through (#449).
var menuSituations = map[string]func(t *testing.T){
	"the game at its menu (no session in the log)": func(t *testing.T) { fakeGame(t, duneProc, "", spStatus{}, nil) },
	"the session ended an hour ago, its last write seen": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-time.Hour), LastSaveAt: time.Now().Add(-time.Hour + 5*time.Second)}, nil)
	},
	"the session ended 2 minutes ago, the game's last write 100 s ago (past the measured grace, #470)": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-2 * time.Minute), LastSaveAt: time.Now().Add(-100 * time.Second)}, nil)
	},
	"the game was quiet for 4 minutes after the session ended": func(t *testing.T) {
		fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-5 * time.Minute), LastSaveAt: time.Now().Add(-4 * time.Minute)}, nil)
	},
}

// writeEntryPoints lists every route by which the editor can put bytes into the save file. A new route must be added here, and
// TestTheSaveFileHasOneWriterBehindTheGate fails when the code has a route this list does not know about.
var writeEntryPoints = map[string]func(t *testing.T, s *Save, p string, backup string) (wrote bool){
	"Flush (the automatic write after every edit and the 3 s retry, and the pass at launch)": func(t *testing.T, s *Save, _ string, _ string) bool {
		return s.Flush().Saved
	},
	"commit quick (what Flush calls)": func(t *testing.T, s *Save, _ string, _ string) bool {
		res, err := s.commit(true)
		return err == nil && res["saved"] == true
	},
	"commit full (Write now)": func(t *testing.T, s *Save, _ string, _ string) bool {
		res, err := s.CommitForTests()
		return err == nil && res["saved"] == true
	},
	"Restore a backup": func(t *testing.T, s *Save, _ string, backup string) bool {
		s.Discard() // restoring refuses with edits pending for another reason; the gate is what is under test
		return s.Restore(backup) == nil
	},
}

func TestNoWriteRouteWritesWhileAGameProcessExists(t *testing.T) {
	for sname, setup := range gameSituations {
		for ename, enter := range writeEntryPoints {
			t.Run(sname+" / "+ename, func(t *testing.T) {
				p := makeSave(t, `create table t(a integer);`)
				s, err := Open(p)
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				// a backup to restore, made while the game is closed
				if _, err := s.ExecScript(`insert into t values (1)`); err != nil {
					t.Fatal(err)
				}
				if _, err := s.CommitForTests(); err != nil {
					t.Fatal(err)
				}
				backup := s.Backups()[0]["name"].(string)
				if _, err := s.ExecScript(`insert into t values (2)`); err != nil {
					t.Fatal(err)
				}
				before, _ := os.ReadFile(p)
				nBackups := len(s.Backups())
				setup(t)
				if enter(t, s, p, backup) {
					t.Fatal("the route wrote while a game process exists or the check cannot say")
				}
				after, _ := os.ReadFile(p)
				if !bytes.Equal(before, after) {
					t.Fatal("the save file changed")
				}
				// commit(true) is what Flush calls after its own check; it may take a backup before installBlob refuses at the gate, so only the file is compared there
				if len(s.Backups()) != nBackups && !strings.HasPrefix(ename, "commit quick") {
					t.Fatalf("a refused write made a backup: %d", len(s.Backups()))
				}
			})
		}
	}
}

// The incident case queues the edit with a reason that says what is being waited for; with the game gone, or at its menu after the quiet time, the same edit is written.
func TestTheQueuedEditIsWrittenWhenTheEvidenceAllows(t *testing.T) {
	p := makeSave(t, `create table t(a integer);`)
	s, _ := Open(p)
	defer s.Close()
	s.ExecScript(`insert into t values (1)`)
	gameSituations["logged out to character selection 23 s ago (the #419 case)"](t)
	f := s.Flush()
	if f.Saved || f.Queued != 1 || !strings.Contains(f.Why, "the game saved 2") || !strings.Contains(f.Why, "they are written in about") || strings.Contains(f.Why, "is running") {
		t.Fatalf("just after leaving the world: %+v", f)
	}
	// the same game, the player long gone from the world: the queued edit is written without anyone asking
	fakeGame(t, duneProc, "", spStatus{EndedAt: time.Now().Add(-10 * time.Minute), LastSaveAt: time.Now().Add(-10 * time.Minute)}, nil)
	if f := s.Flush(); !f.Saved || f.Queued != 0 {
		t.Fatalf("at the menu after the quiet time: %+v", f)
	}
	s.ExecScript(`insert into t values (2)`)
	fakeGame(t, nil, "", spStatus{}, nil)
	if f := s.Flush(); !f.Saved || f.Queued != 0 {
		t.Fatalf("after the game closed: %+v", f)
	}
}

// The positive half of #449: with a game process open at its menu, the evidence satisfied, every route that may write does write.
func TestWriteRoutesWriteAtTheMenuWhenTheEvidenceAllows(t *testing.T) {
	for sname, setup := range menuSituations {
		for ename, enter := range writeEntryPoints {
			t.Run(sname+" / "+ename, func(t *testing.T) {
				p := makeSave(t, `create table t(a integer);`)
				s, err := Open(p)
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				if _, err := s.ExecScript(`insert into t values (1)`); err != nil {
					t.Fatal(err)
				}
				if _, err := s.CommitForTests(); err != nil {
					t.Fatal(err)
				}
				backup := s.Backups()[0]["name"].(string)
				if _, err := s.ExecScript(`insert into t values (2)`); err != nil {
					t.Fatal(err)
				}
				setup(t)
				if strings.HasPrefix(ename, "Restore") {
					if !enter(t, s, p, backup) {
						t.Fatal("the restore was refused at the menu")
					}
					return
				}
				before, _ := os.ReadFile(p)
				if !enter(t, s, p, backup) {
					t.Fatal("the edit was queued at the menu although the evidence allows the write")
				}
				if after, _ := os.ReadFile(p); bytes.Equal(before, after) {
					t.Fatal("the save file did not change")
				}
			})
		}
	}
}

// The journal of edits left by an earlier run comes back as waiting edits and is written by the same gate.
func TestJournalReplayDoesNotWriteWhileAGameProcessExists(t *testing.T) {
	for sname, setup := range gameSituations {
		t.Run(sname, func(t *testing.T) {
			p := makeSave(t, journalDDL)
			dir := t.TempDir()
			s1 := openJournaled(t, p, dir)
			if _, err := s1.Mutate("rename one", func(m *Mut) error {
				_, err := m.Exec(`update jt set name='uno' where a=1`)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			s1.Close()
			before, _ := os.ReadFile(p)
			setup(t)
			s2 := openJournaled(t, p, dir)
			if _, err := s2.RestoreJournal(); err != nil {
				t.Fatal(err)
			}
			if s2.Flush().Saved {
				t.Fatal("the replayed edits were written under the game")
			}
			after, _ := os.ReadFile(p)
			if !bytes.Equal(before, after) {
				t.Fatal("the save file changed")
			}
			if !s2.Dirty() {
				t.Fatal("the replayed edit must stay queued")
			}
		})
	}
}

// The static half: the only code that puts bytes into the save path is installBlob, it is reached from commit and Restore only, and it runs the game gate before the rename.
// A new route to the file (a second rename, another caller of installBlob, a direct write of the save path) fails here until it is put behind the gate and listed.
func TestTheSaveFileHasOneWriterBehindTheGate(t *testing.T) {
	root := filepath.Join("..", "..")
	callers := map[string][]string{} // function called -> "pkg.Func" of the functions that call it
	watch := map[string]bool{"installBlob": true, "renameRetry": true, "commit": true, "Rename": true, "WriteFile": true, "WriteNew": true, "OpenFile": true, "Create": true, "Truncate": true}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".claude", "node_modules", "web-tests", "testsave":
				return filepath.SkipDir
			case "kit":
				// kit is a library: its functions write the path their caller gives them and know nothing of the save. What is watched is the calls into it (durable.Rename,
				// durable.WriteFile, durable.WriteNew), below.
				if filepath.Dir(path) == root {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		dir := filepath.ToSlash(filepath.Dir(rel))
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				var name string
				switch fun := c.Fun.(type) {
				case *ast.SelectorExpr:
					name = fun.Sel.Name
					if name == "Rename" || name == "WriteFile" || name == "WriteNew" || name == "OpenFile" || name == "Create" || name == "Truncate" {
						// the os function, or kit/durable's (the editor's renames and file writes go through it)
						if x, ok := fun.X.(*ast.Ident); !ok || (x.Name != "os" && x.Name != "durable") {
							return true // a method of something else with that name, not the os function
						}
					}
				case *ast.Ident:
					name = fun.Name
				}
				if watch[name] {
					callers[name] = append(callers[name], dir+"."+fn.Name.Name)
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for k := range callers {
		sort.Strings(callers[k])
	}
	// who may reach installBlob, and who may call commit (Flush is the automatic write; CommitForTests only in tests)
	wantExact := map[string][]string{
		"installBlob": {"internal/save.Restore", "internal/save.commit"},
		"commit":      {"internal/save.CommitForTests", "internal/save.Flush"},
		"renameRetry": {"internal/save.installBlob"},
	}
	for name, want := range wantExact {
		got := callers[name]
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s is called from %v, want exactly %v: a new route to the save file must go through the game gate and be listed here and in writeEntryPoints", name, got, want)
		}
	}
	// the other writers of files are the known ones: none of them is given the save's path (the journal, the write log, the backups, the work copy, the
	// lock, the config files, the command line's decode and encode of a file the person names)
	for _, name := range []string{"Rename", "WriteFile", "WriteNew", "OpenFile", "Create", "Truncate"} {
		for _, c := range callers[name] {
			if !knownFileWriters[c] {
				t.Errorf("os.%s (or durable.%[1]s) is called from %s, which is not a known file writer: if it can reach the save file it must go through installBlob", name, c)
			}
		}
	}
	// installBlob asks the gate before the rename, in source order
	b, err := os.ReadFile("durable.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	i := strings.Index(src, "func (s *Save) installBlob(")
	if i < 0 {
		t.Fatal("installBlob not found")
	}
	body := src[i:]
	g, r := strings.Index(body, "s.gate()"), strings.Index(body, "renameRetry(tmp, s.Path,")
	if g < 0 || r < 0 || g > r {
		t.Fatalf("installBlob must ask the game gate (s.gate) before the rename (gate at %d, rename at %d)", g, r)
	}
}

// knownFileWriters are the functions that create or replace files other than the save: none of them writes the save path.
var knownFileWriters = map[string]bool{
	"internal/save.writeDurable":        true, // the temp file next to the save and the journal's temp file; the rename into the save is installBlob's
	"internal/save.renameRetry":         true, // the rename of that temp file into the save: its only caller is installBlob, which asks the game gate first (wantExact above)
	"internal/save.skipJournal":         true, // moves an unreadable journal aside
	"internal/save.writeLogAppend":      true, // the editor's own write log
	"internal/save.lockFile":            true, // the lock file
	"internal/save.markIncomplete":      true, // the journal's incomplete-write mark
	"internal/config.write":             true, // the game's config files, never the save
	"internal/settings.writeFileAtomic": true, // the editor's own settings file, its backup copy and its damaged copy
	"internal/layoutroll.Roll":          true, // Game.ini in the game's config folder (fixed name, never the save), after a backup; refuses while the game runs (#1141)
	"internal/layoutroll.writeBackup":   true, // the copy of Game.ini beside it
	"internal/layoutroll.writeState":    true, // the small record of the last roll beside the editor's settings
	"internal/layoutroll.noteRefusal":   true, // the append-only layout-roll.log beside it: one dated line for a run that was refused without touching the record (#1201), never the save
	"internal/layoutroll.exportBases":   true, // the base files of a refused roll (#1167): new files, created exclusively in a new dated folder beside the state file, never the save
	"internal/layoutroll.VetSet":        true, // Game.ini in the game's config folder (fixed name, never the save), after a backup and the roll's refusals; refuses while the game runs (#1222)
	"internal/layoutroll.writeVetFile":  true, // the vetted list and the vetting results beside the editor's settings: whole-file replace, never the save (#1222)
	"internal/ops.Record":               true, // the editor's own record of the Landsraad ground it paid (landsraad_paid.go): a file in its own folder, whose path is the journal's folder and never the save's
	"internal/ops.moveAside":            true, // moves that same record aside (landsraad_paid.go) when it is damaged, so the next write does not destroy it: the record's own file, never the save's
	"internal/gui.AttachConsole":        true, // the console handles of the process
	"cmd/tabr-tau.runCommand":           true, // decode and encode write the file the person names
	"tools/vehiclegen.main":             true, // the developer tool that makes kit/gamedata/vehicles/vehicles.json from table dumps; it never opens a save
	"tools/placenamesgen.main":          true, // the developer tool that makes internal/ops/place-names.json from table dumps; it never opens a save
	"tools/buildcostsgen.main":          true, // the developer tool that makes internal/catalog/buildcosts.json from table dumps; it never opens a save
	"tools/itemtablesgen.main":          true, // the developer tool that makes the item-table files of internal/catalog from table dumps; it never opens a save
	"tools/deepdeserttaxisgen.main":     true, // the developer tool that makes internal/ops/deep-desert-taxis.json from a dump of the game's level data; it never opens a save
	"tools/journeytagsgen.main":         true, // the developer tool that adds the journeys and contracts of a game update to internal/journey/journey-tags.json from dumps of the game's assets; it never opens a save
	"tools/coldstatsgen.main":           true, // the developer tool that makes internal/catalog/cold.json from dumps of two of the game's item tables; it never opens a save
	"tools/emoteabilitygen.main":        true, // the developer tool that makes internal/catalog/emote_no_ability.json from the emote item table and the client's package list; it never opens a save
	"tools/keystonesgen.main":           true, // the developer tool that makes internal/catalog/keystones.json from dumps of the game's specialization assets; it never opens a save
	"tools/augmentfitgen.main":          true, // the developer tool that makes internal/augments/augment-fit-client.json from dumps of the game's augment tables; it never opens a save
	"tools/recipesgen.main":             true, // the developer tool that makes internal/catalog/recipes.json from dumps of the game's recipe, item, category and research tree files; it never opens a save
}
