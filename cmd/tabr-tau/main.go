// tabr-tau inspects and edits a Dune: Awakening single-player save and its game configs.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/Project-Arrakis/tabr-tau/internal/buildinfo"
	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/diff"
	"github.com/Project-Arrakis/tabr-tau/internal/gui"
	"github.com/Project-Arrakis/tabr-tau/internal/notices"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/settings"
	"github.com/Project-Arrakis/tabr-tau/internal/web"
	"github.com/Project-Arrakis/tabr-tau/internal/winpath"
	"github.com/Project-Arrakis/tabr-tau/kit/savefile"
)

// versionLine is the one line that names this build, for example "tabr-tau v0.14.2 (build 317, a1b2c3d)"; the stamp is set when the program is built (scripts/buildinfo.ps1).
func versionLine() string { return "tabr-tau " + buildinfo.Get().Line() }

func usage() {
	fmt.Fprintf(os.Stderr, `%s

Usage:
  tabr-tau [flags]                      start the local web UI
  tabr-tau decode <save> <out.sqlite>   unpack a save (game.db / *.bak) to plain SQLite
  tabr-tau encode <in.sqlite> <out.db>  pack a SQLite file into the game's save format
  tabr-tau find                         list saves found on this machine
  tabr-tau licenses                     print the third-party licence notices
  tabr-tau layout-roll [--dry-run] [--set N] [--vetted 9,11] [--force] [--recycle-bases] [--keep-markers]
                                        change the single-player Deep Desert layout in the game's Game.ini (0 to 11; random unless --set, picked only from the vetted layouts (file layout-roll-vetted.txt beside layout-roll.json, built-in 9 and 11; --vetted overrides it for one run) and never the current one; once per Tuesday-05:00 week
                                        unless --force; backs the file up first, refuses while the game runs; takes a checkpoint of the save and refuses while a base or the character of yours is in the Deep Desert
                                        (exporting those bases first); stores or moves your vehicles out of the Deep Desert (writes the save); removes the Deep Desert markers from the save (the game adds them again as you discover places; --keep-markers leaves them); the game must be restarted; --config names the config folder, --save the save;
                                        --recycle-bases recycles your Deep Desert bases first, one at a time with a Solido each, instead of refusing while one stands: see docs/help/deep-desert-layout-roll.md)
                                        known limitation (issue #1242): layouts other than 11 can show worm sign at labs, caves and wrecks; the built-in vetted list still includes 9, predicted to be affected (not tested in the game)
  tabr-tau layout-roll vet <N> | vet <N> pass|fail [note] | vet list
                                        check one layout in the game: vet N sets layout N in Game.ini (game closed; backs the file up; never opens the save) and says how to read the Sandworm Threat; vet N pass or fail records
                                        the result in layout-roll-vetting.txt and adds N to or takes N out of the vetted list; vet list shows layouts 0 to 11 with their last result and whether a roll may pick them (see docs/help/deep-desert-layout-roll.md)
  tabr-tau diff <before> <after> [--tables a,b] [--ignore-tables a,b] [--ignore-columns t.c,c] [--noise] [--float-eps E] [--max-rows N] [--no-redact]
                                        row- and JSON-path-level diff of two saves (read-only; ids redacted by default)
  tabr-tau move-reserve [--boxes "DD-1,DD-2,DD-3"] [--dry-run]
                                        move every stack of your character's Reserve into your Developer storage boxes DD-1, DD-2 ... DD-6 (as many as you named in a row; whole and unchanged,
                                        one all-or-nothing edit; --dry-run says what would happen and writes nothing; a real run follows the same write gate as the editor: at the game's main menu it watches the save for about a minute and then writes, and it refuses, saying why, while a world is loaded; --save names the save)

Flags:
`, versionLine())
	flag.PrintDefaults()
}

func main() {
	savePath := flag.String("save", "", "save file or folder (default: auto-detect game.db)")
	cfgDir := flag.String("config", config.DefaultDir(), "game config folder containing the .ini files")
	addr := flag.String("addr", "127.0.0.1:8090", "listen address (must be a loopback address: the editor has no login)")
	noOpen := flag.Bool("no-browser", false, "do not open the browser")
	showVersion := flag.Bool("version", false, "print the version of this build and exit")
	forceWeb := flag.Bool("web", false, "use the browser instead of the built-in window (Windows opens its own window by default)")
	noAuto := flag.Bool("no-auto", false, "do not run the automatic refill and repair pass in this run, whatever the setting says (for scripts, tests and helpers; the setting is not changed)")
	flag.Usage = usage
	gui.AttachConsole() // a GUI-subsystem exe has no console of its own; reattach to the parent's so CLI output shows
	flag.Parse()
	if *showVersion {
		fmt.Println(versionLine())
		return
	}
	addrExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "addr" {
			addrExplicit = true
		}
	})

	if args := flag.Args(); len(args) > 0 {
		if err := runCommand(args, *cfgDir, *savePath); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	window := gui.WantWindow(runtime.GOOS, gui.Supported(), *forceWeb, false)
	if window { // a GUI-subsystem exe has no console: report a crash in a box instead of vanishing
		defer func() {
			if r := recover(); r != nil {
				gui.MessageBox("TABR TAU", fmt.Sprintf("Unexpected internal error: %v\n\nThe editor writes your changes to the save as you make them, after a backup (the tabr-tau-backups folder next to the save), so some may already be in it. If the save looks wrong, restore the newest backup from there.", r))
				os.Exit(2)
			}
		}()
	}
	// die reports a startup problem on stderr and, in window mode (where there may be no console), in a message box.
	die := func(format string, a ...any) {
		msg := fmt.Sprintf(format, a...)
		fmt.Fprintln(os.Stderr, msg)
		if window {
			gui.MessageBox("TABR TAU", msg)
		}
		os.Exit(1)
	}

	path := *savePath
	if path == "" {
		found := save.Discover()
		switch {
		case len(found) == 1:
			path = found[0]
		case window:
			picked, err := gui.PickFile("Choose the save to edit (game.db)")
			if err != nil {
				die("error: %v", err)
			}
			if picked == "" {
				return // cancelled
			}
			path = picked
		case len(found) == 0:
			die("No game.db found automatically; pass --save <path>.")
		default:
			fmt.Fprintln(os.Stderr, "Several saves found; pass --save <path> with one of:")
			for _, f := range found {
				fmt.Fprintln(os.Stderr, "  ", f)
			}
			os.Exit(1)
		}
	}
	s, err := save.Open(path)
	if err != nil {
		die("error: %v", err)
	}
	defer s.Close()
	// Only one editor at a time may have a save open: a second one used to start on another port and work on the same file.
	releaseLock, err := save.LockSave(s.Path)
	if err != nil {
		s.Close()
		die("error: %v", err)
	}
	defer releaseLock()
	// os.Exit skips deferred calls, and Close deletes the decoded copies of the save from the temp folder, so every
	// exit after this point goes through here.
	die = func(format string, a ...any) {
		s.Close()
		releaseLock()
		msg := fmt.Sprintf(format, a...)
		fmt.Fprintln(os.Stderr, msg)
		if window {
			gui.MessageBox("TABR TAU", msg)
		}
		os.Exit(1)
	}
	// Ctrl+C (or Ctrl+Break, or a termination request) in a terminal ends the process without running deferred calls, which would leave the decoded copy of the save in the
	// temp folder: give the copy up first.
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-interrupt
		s.Close()
		releaseLock()
		os.Exit(130)
	}()

	cd := config.Dir{Path: *cfgDir}
	cd.SweepStaleTemps(time.Now()) // temp files of a config write that a crash left (only ones older than this start)
	if *cfgDir == "" {
		// no default folder (LOCALAPPDATA is not set or not a full path) and no --config: the editor starts, and the Config tab and the config settings refuse (#1330)
		fmt.Fprintln(os.Stderr, "note: "+config.NoFolderMessage+"; the Config tab is unavailable in this run")
	} else if v := cd.Validate(); v["ok"] != true {
		fmt.Fprintln(os.Stderr, "warning: config check found problems (see the Config tab):")
		if e, has := v["error"]; has {
			fmt.Fprintln(os.Stderr, "  ", e)
		}
		for _, f := range v["files"].([]map[string]any) {
			if f["exists"] != true {
				fmt.Fprintln(os.Stderr, "   missing:", f["name"])
			} else if m := f["missingSections"].([]string); len(m) > 0 {
				fmt.Fprintln(os.Stderr, "   ", f["name"], "lacks sections:", m)
			}
		}
	}

	if err := web.CheckListenAddr(*addr); err != nil {
		die("error: %v", err)
	}

	ln, err := web.Listen(*addr, addrExplicit)
	if err != nil {
		die("error: %v", err)
	}
	base := "http://" + ln.Addr().String()
	editorDir := "" // the editor's own folder, where the pending edits are kept
	if p := settings.Path(); p != "" {
		editorDir = filepath.Dir(p)
	}
	ws := newWebServer(s, *cfgDir, editorDir, *noAuto, web.LaunchDelay)
	if *noAuto {
		fmt.Fprintln(os.Stderr, "note: -no-auto given: the automatic refill and repair pass does not run in this run")
	}
	// edits that are waiting (the game was running) are written when the file can be, for as long as the editor runs
	go ws.RunAutosave(nil)
	ws.BindAddr(ln.Addr().String()) // the session cookie and the accepted Host header are per port
	if note := web.PortChangeNote(*addr, ln); note != "" && !addrExplicit {
		fmt.Fprintln(os.Stderr, "note: "+note)
		ws.NoteStartup(note, true)
	}
	bootURL := ws.BootURL(base) // single use, valid for 10 minutes; sets this browser's session cookie
	shownCfg := *cfgDir
	if shownCfg == "" {
		shownCfg = "(none: no game config folder is known)"
	}
	fmt.Printf("%s\n  save:   %s\n  config: %s\n  ui:     %s\n", versionLine(), s.Path, shownCfg, bootURL)
	if !save.IsGamesOwnSave(s.Path) {
		fmt.Println("  note:   " + notLiveLabel + ": this is not the game's save; edits are written at once and do not reach the game unless this file is installed as its game.db")
	}
	srv := web.NewHTTPServer(ws.Handler())
	if window {
		// Serve in the background and show the editor in its own window; closing the window ends the program.
		// Closing with edits still queued asks first (the window host destroys the window directly on close, so the
		// page's own beforeunload prompt, which still guards browser mode, would never run). Queued edits are kept in the journal and written the next
		// time the editor runs with the file free; with no journal they would be lost, and the question says which.
		serveErr := make(chan error, 1)
		go func() { serveErr <- srv.Serve(ln) }()
		confirmClose := func() bool {
			if !s.Dirty() {
				return true
			}
			if why := s.JournalOff(); why != "" {
				return gui.Confirm("TABR TAU", "Some changes are queued because the game is running and have not been written to your save. They are not kept if you close now ("+why+").\n\nClose anyway?")
			}
			return gui.Confirm("TABR TAU", "Some changes are queued because the game is running and have not been written to your save yet. They are kept and written the next time the editor runs and the save can be written (at the game's main menu, for example).\n\nClose now?")
		}
		err := gui.Run(bootURL, windowTitle(s.Path), 1280, 860, confirmClose)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			srv.Shutdown(ctx)
			return
		}
		// No window could be created (typically the WebView2 runtime is missing). Do not fall back silently to a
		// browser: this exe has no console or tray icon, so an invisible background server could only be stopped from
		// Task Manager. Say what to do instead.
		select {
		case e := <-serveErr:
			die("the local server stopped: %v", e)
		default:
		}
		die("%v\n\nInstall the WebView2 runtime, or start from a terminal with:\n  tabr-tau.exe --web", err)
	}
	fmt.Println("  (open the ui link above; it works once, for 10 minutes)")
	if !*noOpen {
		go func() { time.Sleep(300 * time.Millisecond); openBrowser(bootURL) }()
	}
	if err := srv.Serve(ln); err != nil {
		die("error: %v", err)
	}
}

// notLiveLabel is what the header, the tab title, the window title and the banner call a save that is not the game's own (the page has the same words).
const notLiveLabel = "NOT LIVE: a copy"

// windowTitle is the title of the native window. For a save that is not the game's own it says so, with the file name only, ahead of the product name (#498); the full path would
// show the Windows user name in the taskbar, Alt+Tab and every screenshot (#619, as the header and the banner do). For the game's own save it is what it always was.
func windowTitle(savePath string) string {
	if save.IsGamesOwnSave(savePath) {
		return "TABR TAU - Dune: Awakening save editor"
	}
	return "TABR TAU - " + notLiveLabel + " - " + filepath.Base(savePath) + " - Dune: Awakening save editor"
}

// newWebServer builds the editor's server and sets up what the settings ask for when the editor opens (the optional refill): the pass does not start at once but after
// launchDelay, counted down on the page where Skip and the switch are (#460), and not at all with noAuto. A delay of zero starts it at once. It is its own function so a test
// can prove main does both.
func newWebServer(s *save.Save, cfgDir, editorDir string, noAuto bool, launchDelay time.Duration) *web.Server {
	ws := web.New(s, config.Dir{Path: cfgDir})
	ws.EditorVersion = buildinfo.Get().Version
	if exe, err := os.Executable(); err == nil {
		ws.NotesDir = filepath.Dir(exe) // the About panel shows notes.md from here when there is one
	}
	if editorDir != "" {
		ws.KeepPendingEdits(editorDir) // before the startup tasks: the edits put back are pending, and the refill leaves a save with pending edits alone
	}
	ws.ScheduleLaunchPass(launchDelay, noAuto)
	return ws
}

func runCommand(args []string, cfgDir, savePath string) error {
	switch args[0] {
	case "find":
		for _, f := range save.Discover() {
			fmt.Println(f)
		}
	case "decode":
		if len(args) != 3 {
			return fmt.Errorf("usage: decode <save> <out.sqlite>")
		}
		b, err := savefile.ReadCapped(args[1]) // refuses a file over the limit from its size, before reading it
		if err != nil {
			return err
		}
		raw, err := savefile.Decode(b)
		if err != nil {
			return err
		}
		return os.WriteFile(args[2], raw, 0o644)
	case "encode":
		if len(args) != 3 {
			return fmt.Errorf("usage: encode <in.sqlite> <out.db>")
		}
		b, err := savefile.ReadCapped(args[1])
		if err != nil {
			return err
		}
		blob, err := savefile.Encode(b)
		if err != nil {
			return err
		}
		return os.WriteFile(args[2], blob, 0o644)
	case "diff":
		return runDiff(args[1:])
	case "licenses":
		fmt.Print(notices.Text)
	case "move-reserve":
		return runMoveReserve(args[1:], savePath, os.Stdout, realMoveReserveEnv())
	case "layout-roll":
		return runLayoutRoll(args[1:], cfgDir, os.Stdout, realLayoutRollOptions(savePath))
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}

func openBrowser(url string) {
	// Windows only (the game runs only on Windows, #87).
	_ = browserCommand(url).Start()
}

// browserCommand hands the link to the default browser through rundll32, started by its full path in the Windows system folder and not
// found through PATH (SEC-8 of the 2026-10-15 audit).
func browserCommand(url string) *exec.Cmd {
	return exec.Command(winpath.System32("rundll32.exe"), "url.dll,FileProtocolHandler", url) // nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command (the program is a fixed name under the Windows system folder; the arguments are fixed or the editor's own loopback link)
}

func runDiff(args []string) error {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	tables := fs.String("tables", "", "only these tables (comma separated)")
	noise := fs.Bool("noise", false, "hide columns that change without player action")
	maxRows := fs.Int("max-rows", 40, "rows listed per table and kind")
	noRedact := fs.Bool("no-redact", false, "show identifiers (private local analysis only)")
	ignoreTables := fs.String("ignore-tables", "", "skip these tables (comma separated)")
	ignoreCols := fs.String("ignore-columns", "", "skip these columns: name or table.name (comma separated)")
	eps := fs.Float64("float-eps", 1e-6, "relative tolerance for fractional numbers (integers always compare exactly)")
	// accept flags after the two paths as well as before them
	var paths []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return err
		}
		args = fs.Args()
		if len(args) > 0 {
			paths = append(paths, args[0])
			args = args[1:]
		}
	}
	if len(paths) != 2 {
		return fmt.Errorf("usage: diff <before> <after> [flags]")
	}
	a, closeA, err := save.OpenReadOnly(paths[0])
	if err != nil {
		return err
	}
	defer closeA()
	b, closeB, err := save.OpenReadOnly(paths[1])
	if err != nil {
		return err
	}
	defer closeB()
	opt := diff.Options{Noise: *noise, MaxRows: *maxRows, NoRedact: *noRedact, FloatEps: *eps}
	if *ignoreTables != "" {
		opt.IgnoreTables = strings.Split(*ignoreTables, ",")
	}
	if *ignoreCols != "" {
		opt.IgnoreColumns = map[string]bool{}
		for _, c := range strings.Split(*ignoreCols, ",") {
			opt.IgnoreColumns[c] = true
		}
	}
	if *tables != "" {
		opt.Tables = strings.Split(*tables, ",")
	}
	res, err := diff.Compare(a, b, opt)
	if err != nil {
		return err
	}
	res.WriteText(os.Stdout)
	return nil
}
