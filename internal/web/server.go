// Package web serves the local UI and JSON API.
package web

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Project-Arrakis/tabr-tau/design"
	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/settings"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Project-Arrakis/tabr-tau/internal/config"
	"github.com/Project-Arrakis/tabr-tau/internal/layoutroll"
	"github.com/Project-Arrakis/tabr-tau/internal/ops"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/kit/webguard"
)

//go:embed static/*
var static embed.FS

type Server struct {
	Save  *save.Save
	Ops   *ops.Ops
	Cfg   config.Dir
	token string // session token: the value of the HttpOnly session cookie. Never sent to a script or placed in a page.
	mux   *http.ServeMux

	now    func() time.Time // injectable for tests
	bootMu sync.Mutex
	boots  map[string]time.Time // one-time bootstrap tokens -> expiry

	// SettingsPath is the editor's own preferences file (see internal/settings); tests point it at a temp folder.
	SettingsPath string
	startupMu    sync.Mutex
	startupNote  string // what the open-time refill did, shown once by the UI
	startupWarn  bool   // the note is a problem or a skip, so the UI keeps it on screen
	lastAuto     string // the last automatic save, kept for the Automatic refill card
	autoWaiting  bool   // the automatic pass is waiting because the game may still hold the save's rows (#419, #499); RunAutosave runs it once that clears
	autoWaitWhy  string // what it is waiting for, in the words of an edit made by hand (the reason of save.GameStateFor); empty when it is not waiting
	autoWaitHand bool   // the wait began as "Run the automatic pass now" (#1135): the person asked for it, so it runs with the master switch off too; it has the rules of the pass at launch all the same
	cancelGen    uint64 // bumped by Cancel in the queue view: a retry that started before it must not run the pass, or arm the wait again (#1124)
	beforeReload func() // test hook: called by a pass that starts fresh (the countdown, or Run the automatic pass now) just before it reads the file again; nil in production
	beforeRead   func() // test hook: called by retryWaitingPass between its check of the queue and the read, where an edit can come in; nil in production
	afterReload  func() // test hook: called between the re-read of the save and the pass (by retryWaitingPass, and by a pass that starts fresh); nil in production
	afterPass    func() // test hook: called between the pass's edit and its own flush, where another flush can write or drop the edit; nil in production
	lastAutoFail string // why the last automatic pass could not finish, kept for the card
	autoReadFail int    // consecutive times the wait could not read the save again (#1275); the wait ends as a failure at passReadTries
	settingsNote string // the last "settings.json was damaged, the backup copy is used" note that was written to the log (#442)

	launch launchPass // the countdown before the automatic pass at launch (#460)

	// bound is the address the editor listens on, set by BindAddr once it is known ("" until then, as in most tests). It scopes the
	// session cookie to this port and the accepted Host header to this listener (NET-1, NET-2, SEC-7 of the 2026-10-15 audit).
	bound string
	port  string

	// EditorVersion is written into a base file so that a file says which version of the editor made it ("" when the caller does not set it).
	EditorVersion string

	// NotesDir is the folder where the About panel looks for notes.md (the folder of the running editor); "" shows no notes.
	NotesDir string
}

func New(s *save.Save, cfg config.Dir) *Server {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed; refusing to start without an unpredictable token: " + err.Error())
	}
	srv := &Server{Save: s, Ops: &ops.Ops{S: s, Layout: func() (int, bool) { return layoutroll.CurrentLayout(cfg.Path) }}, Cfg: cfg, token: hex.EncodeToString(b), mux: http.NewServeMux(), now: time.Now, boots: map[string]time.Time{}, SettingsPath: settings.Path()}
	srv.routes()
	return srv
}

// KeepPendingEdits keeps the edits that are waiting to be written in a journal file in dir (the editor's own folder), so they survive the editor being closed, and puts back
// the edits an earlier run left for this save. They come back as waiting edits like any other (RunAutosave writes them when the file can be written); one that no longer applies is reported, not forced.
func (s *Server) KeepPendingEdits(dir string) {
	h := sha256.Sum256([]byte(strings.ToLower(s.Save.Path)))
	s.Save.EnableJournal(filepath.Join(dir, "pending-"+hex.EncodeToString(h[:6])+".json"))
	// what the Landsraad board paid is remembered in a file of the editor's own next to the journal, written once the edit that paid it is in the game's file (#777); the sink is set
	// before the journal is read, so edits put back from an earlier run hand their notes over as they are written
	s.Ops.Paid = ops.NewPaidLedger(filepath.Join(dir, ops.PaidLedgerName(hex.EncodeToString(h[:6]))), s.Save.Path)
	s.Save.SetNoteSink(s.Ops.Paid.Record)
	s.Save.EnableWriteLog(filepath.Join(dir, "write-log.jsonl"))
	r, err := s.Save.RestoreJournal()
	switch {
	case err != nil:
		log.Printf("pending edits: could not read the journal: %v", err)
	case r != nil && s.Save.Held() != nil:
		log.Printf("pending edits: held, not written: %d of them conflict with the game's file", len(r.Conflicts))
	case r != nil:
		log.Printf("pending edits: %d put back, %d could not be", r.Applied, len(r.Conflicts))
	}
}

const (
	cookieName = "tabr_session"
	bootTTL    = 10 * time.Minute
)

// notSignedIn is what a page is told when its session is gone (the editor was restarted, or the cookie was cleared). It is right for both
// ways of running: the editor's own window has no terminal, and a browser tab needs the new link.
const notSignedIn = "This window is no longer signed in to the editor, usually because the editor was closed and started again. " +
	"Close tabr-tau completely and start it again: the editor's own window opens signed in; in a browser, open the new link printed in the terminal."

// NewBootToken returns a single-use token, valid for bootTTL, that a browser can exchange for the session cookie
// by opening /?boot=<token>. The process prints it (and opens the browser with it) at startup.
func (s *Server) NewBootToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed; refusing to issue a bootstrap token: " + err.Error())
	}
	tok := hex.EncodeToString(b)
	s.bootMu.Lock()
	defer s.bootMu.Unlock()
	now := s.now()
	for k, exp := range s.boots { // drop expired entries
		if now.After(exp) {
			delete(s.boots, k)
		}
	}
	s.boots[tok] = now.Add(bootTTL)
	return tok
}

// BootURL is base (for example http://127.0.0.1:8090) plus a fresh one-time bootstrap query.
func (s *Server) BootURL(base string) string { return base + "/?boot=" + s.NewBootToken() }

func (s *Server) consumeBoot(tok string) bool {
	if tok == "" {
		return false
	}
	s.bootMu.Lock()
	defer s.bootMu.Unlock()
	exp, ok := s.boots[tok]
	delete(s.boots, tok) // single use, even if expired
	return ok && !s.now().After(exp)
}

// BindAddr tells the server the address its listener has (for example 127.0.0.1:8090). From then on the session cookie is named after
// the port, and a request is served only when its Host header names this listener. Browsers share cookies between ports of one host,
// so two editors on one machine (the second one starts on another port when 8090 is busy) used to overwrite each other's cookie, and
// the cookie of one was sent to the other.
func (s *Server) BindAddr(addr string) {
	s.bound = addr
	if _, p, err := net.SplitHostPort(addr); err == nil {
		s.port = p
	}
}

// sessionCookie is the name of this editor's session cookie: per port once the listener is known.
func (s *Server) sessionCookie() string {
	if s.port == "" {
		return cookieName
	}
	return cookieName + "_" + s.port
}

// hasSession accepts the request when any cookie of this editor's name holds the token. A request can carry several cookies of one
// name (another program on the same host may plant a shadow one, which a browser sends before or after the real one), so the first is
// not the only one looked at.
func (s *Server) hasSession(r *http.Request) bool {
	name := s.sessionCookie()
	for _, c := range r.Cookies() {
		if c.Name == name && subtle.ConstantTimeCompare([]byte(c.Value), []byte(s.token)) == 1 {
			return true
		}
	}
	return false
}

// hostOK is hostAllowed once the listener is known: the Host header must be this listener's own address, or localhost with its port.
func (s *Server) hostOK(hostport string) bool {
	if s.bound == "" {
		return hostAllowed(hostport)
	}
	if strings.EqualFold(hostport, s.bound) || strings.EqualFold(hostport, "localhost:"+s.port) {
		return true
	}
	return s.port == "80" && hostAllowed(hostport) // a browser leaves the port off for the default one
}

// Handler enforces, in order: response security headers, loopback Host, loopback peer,
// the session cookie on /api/, and for /api/ requests: same-origin fetch metadata / Origin, and a JSON
// Content-Type on anything that changes state. See docs/design (section 4.4) and findings F-04 / #5.
func (s *Server) Handler() http.Handler {
	return recoverPanic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)
		if !s.hostOK(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if !webguard.Peer(r.RemoteAddr) {
			http.Error(w, "forbidden: this editor only accepts connections from this computer", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if !s.hasSession(r) {
				// JSON, so the page can show this sentence: a plain-text body made the page fall back to a generic message (UX-10).
				writeJSON(w, http.StatusForbidden, map[string]any{"error": notSignedIn, "code": "not_signed_in"})
				return
			}
			if !webguard.SameOrigin(r, sameOriginPolicy) {
				http.Error(w, "forbidden: cross-origin request", http.StatusForbidden)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				if !webguard.JSONRequest(r) {
					http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
					return
				}
			}
		}
		s.mux.ServeHTTP(w, r)
	}))
}

// recoverPanic turns a panic in any handler into a JSON 500. net/http would recover it too, but by closing the connection, and the page
// would see a reset instead of a message (SEC-5 of the 2026-10-15 audit: a hostile save with a NULL where the code expected text).
// The panic and its stack go to the terminal log; the page gets a sentence that carries no detail from the save.
func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			log.Printf("tabr-tau: %s %s panicked: %v\n%s", r.Method, r.URL.Path, rec, debug.Stack())
			setSecurityHeaders(w)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "The editor hit an internal error while answering this request. Nothing was changed. If it keeps happening, the save may hold a value the editor does not expect; the details are in the terminal window."})
		}()
		next.ServeHTTP(w, r)
	})
}

// setSecurityHeaders applies to every response, including errors. The CSP allows only same-origin scripts and
// styles (no inline code, no eval), same-origin connections, and forbids framing, base tags, plugins and forms.
func setSecurityHeaders(w http.ResponseWriter) { webguard.SecurityHeaders(w, headerPolicy) }

// headerPolicy is this editor's part of its response headers; the rest (nosniff, no referrer, same-origin resource policy) is the kit's.
var headerPolicy = webguard.Policy{
	ContentSecurityPolicy: "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; font-src 'self'; " +
		"frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'none'",
	FrameOptions: "DENY",
	CacheControl: "no-store",
}

// sameOriginPolicy is this editor's choice for the same-origin test: a request the person started in the address bar (Sec-Fetch-Site
// none) passes, and the host of Origin is compared with the Host header without regard to case. The session cookie still gates both.
var sameOriginPolicy = webguard.OriginPolicy{AllowFetchSiteNone: true, FoldHostCase: true}

func hostAllowed(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	switch host {
	case "127.0.0.1", "localhost", "[::1]", "::1":
		return true
	}
	return false
}

// writeJSON marshals first and only then writes the status line, so a value JSON cannot carry (a NaN or infinite number that
// came out of a hostile save, say) answers a clear JSON 500 and not a 200 with an empty body (SEC-1 of the 2026-10-15 audit).
func writeJSON(w http.ResponseWriter, status int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		status = http.StatusInternalServerError
		b = []byte(`{"error":"The editor could not encode this answer. A value in the save is not representable (for example a number that is not finite)."}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(b, '\n')) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter (JSON built by encoding/json; nosniff and CSP set)
}

// publicError is err's message with the places a person's name hides taken out: a file path in an operating-system error
// is cut to its file name, and the user's home folder anywhere in the text becomes "~" (SEC-10 of the 2026-10-15 audit). Text copied from
// the page into a bug report then does not carry the Windows user name.
func publicError(err error) string {
	msg := err.Error()
	var paths []string
	collectPaths(err, &paths)
	for _, p := range paths {
		// either separator, whatever system the editor runs on; a root such as "/" or `C:\` has no file name to keep, so it is left alone
		if base := p[strings.LastIndexAny(p, `/\`)+1:]; p != "" && base != "" {
			msg = strings.ReplaceAll(msg, p, base)
		}
	}
	if re := homeRe(); re != nil {
		msg = re.ReplaceAllString(msg, "~")
	}
	return msg
}

// homeRe matches the user's home folder in either spelling, ignoring case; nil when the folder is not known or too short to be safe.
func homeRe() *regexp.Regexp {
	home, e := os.UserHomeDir()
	if e != nil || len(home) <= 3 {
		return nil
	}
	homeReCache.Lock()
	defer homeReCache.Unlock()
	if homeReCache.re == nil || homeReCache.home != home { // compiled once per home folder, not once per error
		homeReCache.home = home
		homeReCache.re = regexp.MustCompile(`(?i)` + regexp.QuoteMeta(home) + `|` + regexp.QuoteMeta(filepath.ToSlash(home)))
	}
	return homeReCache.re
}

var homeReCache struct {
	sync.Mutex
	home string
	re   *regexp.Regexp
}

func collectPaths(err error, out *[]string) {
	switch e := err.(type) {
	case nil:
		return
	case *fs.PathError:
		*out = append(*out, e.Path)
	case *os.LinkError:
		*out = append(*out, e.Old, e.New)
	}
	switch u := err.(type) {
	case interface{ Unwrap() error }:
		collectPaths(u.Unwrap(), out)
	case interface{ Unwrap() []error }:
		for _, e := range u.Unwrap() {
			collectPaths(e, out)
		}
	}
}

// errorCode is the stable code of a refusal and the HTTP status that goes with it; a caller keys on these and never on the words of the message, which may change.
//
//	changed_on_disk   409  the game saved since the editor loaded the file
//	conflict          409  the value an edit was made from is not what the save holds now (a cell edited from a table that has changed since it was shown)
//	queue_held        409  edits waiting from before conflict with the game's newer file; nothing new is accepted until they are discarded
//	queued            409  the action needs an empty queue and edits are still waiting
//	game_running      409  the game-running check refused the write, or could not be made
//	read_only         409  this save was opened for reading only
//	integrity_failed  500  the edited save failed its own checks (integrity check, round trip); nothing was written
//	write_failed      500  the file could not be written or replaced (a disk fault, or another program holding the file); the edits stay queued, except where nothing was queued: a Landsraad raise refused because the editor's own record of the ground it paid could not be read, or because it lost notes of ground it paid (a record that kept failing), writes and queues nothing
//	read_failed       503  the save could not be read to answer the request (a timeout, a closed connection, a locked file): nothing was written, and the same request can be sent again (a repeat of a Create whose check of the earlier vehicle could not read the save)
//	bad_argument      422  a value of the request is missing, of the wrong type, out of range or not allowed
//	not_found         404  the thing the request names is not in the save
//	bad_request       400  the request body is not JSON
//
// An error with none of these has no code and answers 400, as before (a refusal of the request, such as a name that does not exist).
func errorCode(err error) (string, int) {
	switch {
	case errors.Is(err, save.ErrChangedOnDisk):
		return "changed_on_disk", http.StatusConflict
	case errors.Is(err, apierr.ErrConflict):
		return "conflict", http.StatusConflict
	case errors.Is(err, apierr.ErrNoRoom):
		return "no_room", http.StatusConflict
	case errors.Is(err, apierr.ErrQueueHeld):
		return "queue_held", http.StatusConflict
	case errors.Is(err, apierr.ErrQueued):
		return "queued", http.StatusConflict
	case errors.Is(err, apierr.ErrGameBlocked):
		return "game_running", http.StatusConflict
	case errors.Is(err, apierr.ErrReadOnly):
		return "read_only", http.StatusConflict
	case errors.Is(err, apierr.ErrIntegrity):
		return "integrity_failed", http.StatusInternalServerError
	case errors.Is(err, apierr.ErrWriteFailed):
		return "write_failed", http.StatusInternalServerError
	case errors.Is(err, apierr.ErrReadFailed):
		return "read_failed", http.StatusServiceUnavailable
	case errors.Is(err, apierr.ErrBadArgument):
		return "bad_argument", http.StatusUnprocessableEntity
	case errors.Is(err, apierr.ErrNotFound):
		return "not_found", http.StatusNotFound
	case errors.Is(err, apierr.ErrBadRequest):
		return "bad_request", http.StatusBadRequest
	}
	return "", http.StatusBadRequest
}

func respond(w http.ResponseWriter, v any, err error) {
	if err != nil {
		body := map[string]any{"error": publicError(err)}
		code, status := errorCode(err)
		if code != "" {
			body["code"] = code
		}
		writeJSON(w, status, body)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// Outcomes of an edit request: the edit is in the game's file ("written"), or it is accepted and waits for the file to become writable ("queued").
const (
	outcomeWritten = "written"
	outcomeQueued  = "queued"
)

// withOutcome adds "outcome" to an answer that is a JSON object and leaves every other answer, and every field of this one, as it was.
func withOutcome(v any, outcome string) any {
	if outcome == "" {
		return v
	}
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(b, &m) != nil || m == nil {
		return v
	}
	m["outcome"] = json.RawMessage(strconv.Quote(outcome))
	return m
}

// withFields adds fields to an answer that is a JSON object and leaves every other answer as it was.
func withFields(v any, fields map[string]any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil || m == nil {
		return v
	}
	for k, f := range fields {
		m[k] = f
	}
	return m
}

// teleportAnswer adds what the page says after a teleport (#501): "message", and "warn" when the person has something to do or to know (the move waits, or a running game will not
// follow it). The state is asked again after the write, so the words follow what the game is doing now.
func (s *Server) teleportAnswer(v any, outcome string) any {
	if outcome == "" {
		return v
	}
	msg, warn := teleportMessage(save.GameStateFor(s.Save.Path, true), outcome, save.IsGamesOwnSave(s.Save.Path))
	return withFields(v, map[string]any{"message": msg, "warn": warn})
}

// teleportMessage says what a teleport did and what to do, in one or two short lines. The editor changes the save file; a running game keeps its own copy of the save in memory,
// so a move written to the file shows only when the game next loads the save. g is the state of the game after the write; outcome is "written" or "queued"; own is whether the
// file is the game's own save. warn is true when the message asks the person to do something or to wait.
func teleportMessage(g save.GameState, outcome string, own bool) (msg string, warn bool) {
	queued := outcome == outcomeQueued
	switch {
	case !own && !queued: // a file the game never opens
		return "Position saved to this file. This is a copy, so the game will not see it unless this file is installed as its game.db.", false
	case own && g.Mode == "single_player": // a world is running
		what := "saved in the file"
		if queued {
			what = "queued"
		}
		return "Position " + what + ", but the running game keeps its own copy of the save: it will not move you now, and the game may overwrite it when it saves. Leave the world, wait about 30 seconds, then teleport and press Continue.", true
	case queued: // the gate holds the write: say why, as the other edits do
		why := waitWhy(g)
		if why == "" {
			why = "the save cannot be written yet"
		}
		return "Position queued: " + why + ". It is written by itself as soon as that clears; press Continue to load it then.", true
	case g.Mode == "menu":
		return "Position saved. Press Continue to load it.", false
	}
	return "Position saved. You will be there when you load this save.", false
}

func (s *Server) get(path string, fn func(r *http.Request) (any, error)) {
	s.mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		v, err := fn(r)
		respond(w, v, err)
	})
}

// editWriteWindow is how long an edit request may take to be answered. The server's own write timeout (NewHTTPServer) is two minutes, which is for exports; an edit runs the
// whole write inside the request (backup, encode, rename with retries), and a very large save that took longer than that would have had its answer cut after the file was
// written, so the page would have shown a network error for an edit that was saved. Reading the request is still held to the server's read timeout.
const editWriteWindow = 10 * time.Minute

func allowLongWrite(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(editWriteWindow)) // a writer that cannot set one keeps the server's timeout
}

// postArgsMax reads the JSON object of a POST, a body of up to max bytes (4 MiB for most routes, more for a base file); when the body is not one it has answered already and says so.
func postArgsMax(w http.ResponseWriter, r *http.Request, max int64) (ops.Args, bool) {
	a := ops.Args{}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&a)
	if err == nil {
		// Nothing but white space may follow the object: a handler must not act on part of what was sent (#620, D10-1).
		if _, tail := dec.Token(); tail != io.EOF {
			err = tail
			if err == nil {
				err = errors.New("data after the JSON object")
			}
		}
	}
	if err != nil && err.Error() != "EOF" {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": fmt.Sprintf("The request is larger than the editor accepts for this action (%s at most).", sizeWords(tooBig.Limit)), "code": "too_large"})
			return nil, false
		}
		respond(w, nil, apierr.New(apierr.ErrBadRequest, "invalid JSON body"))
		return nil, false
	}
	return a, true
}

// sizeWords writes a limit in whole MiB when it is one ("4 MiB"), else in bytes.
func sizeWords(n int64) string {
	if n >= 1<<20 && n%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", n>>20)
	}
	return fmt.Sprintf("%d bytes", n)
}

func (s *Server) post(path string, fn func(a ops.Args) (any, error)) { s.postMax(path, 4<<20, fn) }

// postMax is post for a route whose body may be as large as max bytes.
func (s *Server) postMax(path string, max int64, fn func(a ops.Args) (any, error)) {
	s.postMaxAfter(path, max, fn, nil)
}

// postMaxAfter is postMax for a route whose answer is worded after the write: after gets the answer and the outcome ("written" or "queued"; empty when nothing was changed, and when the edits that were pending had gone by the flush: outcomeOfFlush) and
// gives back the answer to send.
func (s *Server) postMaxAfter(path string, max int64, fn func(a ops.Args) (any, error), after func(v any, outcome string) any) {
	s.mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		allowLongWrite(w)
		a, ok := postArgsMax(w, r, max)
		if !ok {
			return
		}
		v, err := fn(a)
		outcome := ""
		if err == nil && s.Save.Dirty() {
			if afterDirtyCheck != nil {
				afterDirtyCheck()
			}
			// An edit is written to the game's file as it is made, or queued when the file cannot be written; the answer says which.
			outcome = outcomeOfFlush(s.Save.Flush())
		}
		if err == nil {
			v = withOutcome(v, outcome)
			if after != nil {
				v = after(v, outcome)
			}
		}
		respond(w, v, err)
	})
}

func qint(r *http.Request, k string, def int) int {
	if n, err := strconv.Atoi(r.URL.Query().Get(k)); err == nil {
		return n
	}
	return def
}

func (s *Server) routes() {
	o := s.Ops
	// Static UI: a fixed list of asset paths, nothing else from the embedded folder is reachable.
	for path, ct := range map[string]string{
		"/app.css": "text/css; charset=utf-8", "/app.js": "text/javascript; charset=utf-8", "/html.js": "text/javascript; charset=utf-8", "/motion-boot.js": "text/javascript; charset=utf-8", "/look-boot.js": "text/javascript; charset=utf-8", "/theme-menu.js": "text/javascript; charset=utf-8",
		"/skin-boot.js": "text/javascript; charset=utf-8", "/skin-studio.js": "text/javascript; charset=utf-8", "/skin-studio.css": "text/css; charset=utf-8",
		"/livemap.js": "text/javascript; charset=utf-8", "/help.js": "text/javascript; charset=utf-8", "/favicon.svg": "image/svg+xml", "/maps/hagga-basin.png": "image/png", "/maps/arrakeen.png": "image/png", "/maps/harko-village.png": "image/png", "/maps/sink-basin.png": "image/png",
		// the Command Center's styles and scripts: the Landsraad tab's board view (and its Term and Decrees section) uses them and the Specialization tab's Command Center view
		"/lcc/lcc.css": "text/css; charset=utf-8", "/lcc/lcc.js": "text/javascript; charset=utf-8", "/lcc/lcc-model.js": "text/javascript; charset=utf-8",
		"/lcc/lcc-board.css": "text/css; charset=utf-8", "/lcc/lcc-board.js": "text/javascript; charset=utf-8",
		"/lcc/lcc-spec.css": "text/css; charset=utf-8", "/lcc/lcc-spec.js": "text/javascript; charset=utf-8",
		"/lcc/lcc-term.css": "text/css; charset=utf-8", "/lcc/lcc-term.js": "text/javascript; charset=utf-8"} {
		file, ctype := "static"+path, ct
		s.mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			b, err := static.ReadFile(file)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", ctype)
			w.Write(b) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter (embedded, fixed, non-HTML asset; nosniff + CSP set)
		})
	}

	// The shared design module's files (the tokens and components of the looks, the motion rules, the icon sprite and the heading typeface), embedded in the binary from the module in the tree
	// and served read-only from this origin: the page links the files of design.DefaultLook (#570). design.Handler lists no folder and sends each file with its own type.
	s.mux.Handle("/design/", http.StripPrefix("/design/", design.Handler()))

	// The Live Map's marker icons, the Landsraad tab's house symbols and the Command Center's art (house symbols, lane icons, path banners and emblems, decree pictures, faction crests, the cloth standards' feet, and the Water Discipline research cards' pictures in research/ with their padlock, #1359, the category icons of the Research and Crafting rails in categories/, #1388 (its ten school icons are unused since #1418), and the item pictures of the Give item browser in item-pictures/ with their map.json, #1389, and the skill and school pictures of the Skills tab in skill-pictures/ with their map.json, #1418): the files of the embedded folders, listed once
	// here. The list comes from the build, never from the request, so a request can only name a file that was embedded (anything else is a 404).
	for _, folder := range []string{"maps/icons", "maps/relief", "houses", "lcc/art/houses", "lcc/art/lanes", "lcc/art/banners", "lcc/art/emblems", "lcc/art/decrees", "lcc/art/factions", "lcc/art/standards", "lcc/art/items", "research", "categories", "item-pictures", "row-pictures", "category-glyphs", "skill-pictures"} {
		icons, err := static.ReadDir("static/" + folder)
		if err != nil {
			continue
		}
		for _, e := range icons {
			name := e.Name()
			ctype := map[string]string{".webp": "image/webp", ".png": "image/png", ".svg": "image/svg+xml", ".json": "application/json"}[strings.ToLower(filepath.Ext(name))]
			if e.IsDir() || ctype == "" {
				continue
			}
			file, ct := "static/"+folder+"/"+name, ctype
			s.mux.HandleFunc("GET /"+folder+"/"+name, func(w http.ResponseWriter, r *http.Request) {
				b, err := static.ReadFile(file)
				if err != nil {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", ct)
				w.Write(b) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter (embedded, fixed, non-HTML asset; nosniff + CSP set)
			})
		}
	}

	// Index: served only to a browser that holds the session cookie. A valid one-time boot token is exchanged for the
	// cookie and the URL is cleaned by redirect. Anyone else gets a static page that contains no secret.
	s.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if boot := r.URL.Query().Get("boot"); boot != "" {
			if s.consumeBoot(boot) {
				// Deliberately no Secure flag: the editor speaks plain HTTP on loopback, where there is no network path to sniff,
				// and some browsers refuse to store Secure cookies from an http origin, which would lock every user out.
				// The cookie is HttpOnly, SameSite=Strict and session-scoped.
				http.SetCookie(w, &http.Cookie{Name: s.sessionCookie(), Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode}) // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		} else if s.hasSession(r) {
			b, _ := static.ReadFile("static/index.html")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(b) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter (embedded, fixed page with no dynamic content)
			return
		}
		b, _ := static.ReadFile("static/locked.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write(b) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter (embedded, fixed page with no dynamic content)
	})

	s.get("/api/about", s.about)
	s.get("/api/help", s.helpAnswer)
	s.get("/api/overview", func(r *http.Request) (any, error) { return o.Overview() })
	s.get("/api/settings", func(r *http.Request) (any, error) {
		cur, note, perr := settings.LoadNote(s.SettingsPath)
		problem := ""
		if perr != nil { // reported, not hidden: changing a setting will be refused until the file is fixed or removed
			problem, cur = perr.Error(), settings.Load(s.SettingsPath)
		}
		out := s.autoPrefs(cur)
		out["problem"] = problem
		out["notice"] = s.logSettingsNote(note)
		return out, nil
	})
	// The switches of the automatic pass: the master switch and one per job, any of them in one request. A value that is not true or false is
	// refused and nothing is changed; so is a request that names none of them.
	s.post("/api/settings", func(a ops.Args) (any, error) {
		keys := append([]string{"autoRefillOnOpen"}, settings.JobKeys...)
		want := map[string]bool{}
		for _, k := range keys {
			if raw, present := a[k]; present {
				v, isBool := raw.(bool)
				if !isBool {
					return nil, errors.New(k + " must be true or false")
				}
				want[k] = v
			}
		}
		if len(want) == 0 {
			return nil, errors.New("autoRefillOnOpen must be true or false")
		}
		next, err := settings.Update(s.SettingsPath, func(cur *settings.Settings) error {
			for k, v := range want {
				if k == "autoRefillOnOpen" {
					cur.AutoRefillOnOpen = v
				} else {
					cur.SetJob(k, v)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		s.launchStatus() // a countdown whose switches were just turned off ends now
		return s.autoPrefs(next), nil
	})
	// The countdown before the automatic pass at launch (#460): its state (the first ask starts the clock), Skip, and "run the pass now".
	s.get("/api/autopass/launch", func(r *http.Request) (any, error) { return s.launchStatus(), nil })
	s.post("/api/autopass/skip", func(ops.Args) (any, error) { return s.SkipLaunchPass(), nil })
	// Cancel the refill that waits for the game (#1123): it stops waiting. Nothing is written and no setting changes; the next launch asks again.
	s.post("/api/autopass/cancel", func(ops.Args) (any, error) { return map[string]any{"cancelled": s.cancelWaitingPass()}, nil })
	s.post("/api/autopass/run", func(ops.Args) (any, error) {
		s.RunPassNow()
		note, warn := s.takeStartup()
		return map[string]any{"note": note, "warn": warn}, nil
	})
	s.get("/api/startup", func(r *http.Request) (any, error) {
		note, warn := s.takeStartup()
		return map[string]any{"note": note, "warn": warn}, nil
	})
	s.kitRoutes()
	s.baseBackupRoutes()
	s.get("/api/catalog/items", func(r *http.Request) (any, error) { return catalog.All(), nil })
	// The status the page polls, plus the automatic refill that waits for the game, so the queue view can list it (#1123): it is a job of its own, not one of the queued edits.
	s.get("/api/save/state", func(r *http.Request) (any, error) {
		v, err := o.State()
		if m, ok := v.(map[string]any); ok && err == nil {
			m["autoRefill"] = s.autoRefillWait()
		}
		return v, err
	})

	// players
	s.get("/api/player", func(r *http.Request) (any, error) { return o.Player() })
	s.postMaxAfter("/api/player/teleport", 4<<20, o.Teleport, s.teleportAnswer)
	s.get("/api/player/destinations", func(r *http.Request) (any, error) {
		return o.Destinations(r.URL.Query().Get("q"), r.URL.Query().Get("map"))
	})
	s.get("/api/player/inventory", func(r *http.Request) (any, error) { return o.Inventory() })
	s.post("/api/player/give", o.GiveItem)
	s.post("/api/player/give-items", o.GiveItems)
	s.post("/api/items/augment-options", o.AugmentOptions)
	s.post("/api/items/augment", o.AugmentItem)
	s.post("/api/player/repair", func(ops.Args) (any, error) { return o.RepairGear() })
	s.post("/api/player/refill", func(ops.Args) (any, error) { return o.RefillContainers() })
	s.post("/api/player/fill-blood-sacks", func(ops.Args) (any, error) { return o.FillBloodSacks() })
	s.get("/api/player/blood-sacks", func(r *http.Request) (any, error) { return o.BloodSacks() })
	s.post("/api/player/fill-all-liquids", o.FillAllLiquids)
	s.get("/api/player/liquids", func(r *http.Request) (any, error) { return o.LiquidsStatus() })
	s.post("/api/player/hydration", func(ops.Args) (any, error) { return o.FillHydration() })
	s.post("/api/player/clear-heat-cold", func(ops.Args) (any, error) { return o.ClearHeatCold() })
	s.post("/api/player/solari", o.AddSolari)
	s.post("/api/player/intel", o.AddIntel)
	s.post("/api/player/xp", o.AddXP)
	s.post("/api/player/currency", o.AddCurrency)
	s.post("/api/items/update", o.SetItem)
	s.post("/api/items/delete", o.DeleteItem)
	s.get("/api/inventories/clear-preview", func(r *http.Request) (any, error) {
		inv, err := strconv.ParseInt(r.URL.Query().Get("inventory_id"), 10, 64)
		if err != nil {
			return nil, apierr.New(apierr.ErrBadArgument, "inventory_id must be a container id")
		}
		cur := r.URL.Query().Get("include_currency")
		if cur != "" && cur != "true" && cur != "false" {
			return nil, apierr.New(apierr.ErrBadArgument, "include_currency must be true or false")
		}
		return o.ClearPreview(inv, cur == "true")
	})
	s.post("/api/inventories/clear", o.ClearContainer)
	s.get("/api/player/factions", func(r *http.Request) (any, error) { return o.Factions() })
	s.post("/api/player/factions", o.SetReputation)
	s.get("/api/player/specs", func(r *http.Request) (any, error) { return o.Specs(s.specNums()) })
	s.post("/api/player/specs/xp", func(a ops.Args) (any, error) { return o.AddSpecXP(s.specNums(), a) })
	s.post("/api/player/specs/max", func(a ops.Args) (any, error) { return o.GrantMaxSpec(s.specNums(), a) })
	s.post("/api/player/specs/reset", func(a ops.Args) (any, error) { return o.ResetSpec(s.specNums(), a) })
	s.post("/api/player/specs/reset-all", func(a ops.Args) (any, error) { return o.ResetSpecTracks(s.specNums(), a) })
	s.post("/api/player/level/reset", o.ResetLevel)
	s.post("/api/player/specs/keystones/grant", func(ops.Args) (any, error) { return o.GrantAllKeystones() })
	s.post("/api/player/specs/keystones/reset", func(ops.Args) (any, error) { return o.ResetAllKeystones() })
	s.post("/api/player/specs/assign", func(a ops.Args) (any, error) {
		n, err := a.Int("number")
		if err != nil {
			return nil, err
		}
		if _, err := settings.Update(s.SettingsPath, func(cur *settings.Settings) error {
			next, err := ops.CheckAssign(cur.TrackNumbers, a.Str("track"), n)
			if err != nil {
				return err
			}
			cur.TrackNumbers = next
			return nil
		}); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "track": a.Str("track"), "number": n}, nil
	})
	s.post("/api/player/specs", o.SetSpec)
	s.get("/api/player/journey", func(r *http.Request) (any, error) { return o.Journey(r.URL.Query().Get("q")) })
	s.get("/api/player/journey/browse", func(r *http.Request) (any, error) { return o.JourneyBrowse() })
	s.post("/api/player/journey", o.JourneySet)
	s.post("/api/player/journey/reset", o.ResetJourney)
	s.get("/api/player/tutorials", func(r *http.Request) (any, error) { return o.Tutorials() })
	s.post("/api/player/tutorials", o.TutorialSet)
	s.get("/api/player/tags", func(r *http.Request) (any, error) { return o.Tags() })
	s.post("/api/player/tags", o.TagSet)
	s.get("/api/player/recipes", func(r *http.Request) (any, error) { return o.Recipes() })

	// bases
	s.get("/api/bases/structures", func(r *http.Request) (any, error) { return o.BaseStructures(int64(qint(r, "base", 0))) })
	s.get("/api/bases/storage", func(r *http.Request) (any, error) { return o.Storage() })
	s.get("/api/bases/storage/items", func(r *http.Request) (any, error) { return o.StorageItems(int64(qint(r, "inventory", 0))) })
	s.post("/api/bases/give", o.GiveToInventory)
	s.post("/api/bases/repair", func(a ops.Args) (any, error) {
		id, err := a.Int("base_id")
		if err != nil {
			return nil, err
		}
		return o.RepairBase(id)
	})
	s.post("/api/bases/repair-all", func(ops.Args) (any, error) { return o.RepairBuildings() })
	s.post("/api/bases/clear-sand", func(a ops.Args) (any, error) {
		id, err := a.Int("base_id")
		if err != nil {
			return nil, err
		}
		return o.ClearSandBase(id)
	})
	s.post("/api/bases/clear-sand-all", func(ops.Args) (any, error) { return o.ClearSand() })
	// Back up and remove one base the way the game's own base backup does (#1127). The preview reads and changes nothing (it is the edit, rolled back); the write is the ordinary
	// edit (written after a backup at the main menu, or queued while a world is loaded or the game may still hold the save) and must be sent the fingerprint the preview gave.
	s.get("/api/bases/remove-preview", func(r *http.Request) (any, error) { return o.PreviewBaseRemoval(int64(qint(r, "base", 0))) })
	s.post("/api/bases/remove", func(a ops.Args) (any, error) {
		id, err := a.Int("base_id")
		if err != nil {
			return nil, err
		}
		return o.BackUpAndRemoveBase(id, a.Str("fingerprint"))
	})
	// Recycle one standing base and return everything to the character's Reserve (#1176). The preview reads and changes nothing (it is the edit, rolled back); the write is the
	// ordinary edit (written after a backup at the main menu, or queued while a world is loaded or the game may still hold the save) and must be sent the fingerprint the preview gave.
	// solido=1 (a Solido of the base is made first, in the same edit, #1187) is part of the question: the write must be sent the same choice with the fingerprint.
	s.get("/api/bases/recycle-preview", func(r *http.Request) (any, error) {
		return o.PreviewBaseRecycleWith(int64(qint(r, "base", 0)), ops.RecycleOptions{Solido: r.URL.Query().Get("solido") == "1"})
	})
	s.post("/api/bases/recycle", func(a ops.Args) (any, error) {
		id, err := a.Int("base_id")
		if err != nil {
			return nil, err
		}
		return o.RecycleBaseWith(id, a.Str("fingerprint"), ops.RecycleOptions{Solido: a.Bool("solido", false)})
	})
	// Move the Reserve into the storage boxes (#1191, #1214). The preview reads and changes nothing (it is the edit, rolled back); the write is the ordinary edit (written after a backup, or
	// queued while a world is loaded or the game may still hold the save) and must be sent the fingerprint the preview gave. Without "boxes" the boxes are the Developer storage containers the person named DD-1, DD-2 ...
	// DD-6 in the game, as many as run in a row from DD-1 (ops.ReserveBoxScan); "boxes" is an explicit comma list of up to six names. move-reserve-boxes says what the scan finds (read only).
	s.get("/api/bases/move-reserve-boxes", func(r *http.Request) (any, error) { return o.DetectReserveBoxes() })
	s.get("/api/bases/move-reserve-preview", func(r *http.Request) (any, error) {
		names, err := moveReserveBoxesQuery(r.URL.Query())
		if err != nil {
			return nil, err
		}
		return o.PreviewMoveReserve(names, ops.MoveReserveOptions{})
	})
	s.post("/api/bases/move-reserve", func(a ops.Args) (any, error) {
		names, err := moveReserveBoxesBody(a)
		if err != nil {
			return nil, err
		}
		return o.MoveReserve(names, a.Str("fingerprint"), ops.MoveReserveOptions{})
	})
	s.get("/api/bases/claim", func(r *http.Request) (any, error) { return o.LandClaims() })
	s.get("/api/player/summary", func(r *http.Request) (any, error) { return o.Summary() })
	s.get("/api/bases/list", func(r *http.Request) (any, error) { return o.BaseList() })
	s.get("/api/bases/power", func(r *http.Request) (any, error) { return o.BasePower(int64(qint(r, "base", 0))) })
	s.get("/api/bases/water", func(r *http.Request) (any, error) { return o.BaseWater(int64(qint(r, "base", 0))) })
	s.get("/api/bases/inventory", func(r *http.Request) (any, error) { return o.BaseInventory(int64(qint(r, "base", 0))) })
	s.get("/api/livemap", func(r *http.Request) (any, error) {
		return o.LiveMapFollowing(r.URL.Query().Get("map"), r.URL.Query().Get("follow") == "1")
	})
	s.post("/api/bases/claim/expand", o.ExpandLandClaim)
	s.post("/api/bases/claim/apply", o.ApplyLandClaim)
	s.post("/api/bases/claim/shrink", o.ShrinkLandClaim)
	s.post("/api/bases/claim/remove", o.RemoveLandClaimCells)
	s.post("/api/bases/refill-water", func(ops.Args) (any, error) { return o.RefillBaseWater() })
	s.post("/api/bases/refill-generators", func(ops.Args) (any, error) { return o.RefillGenerators() })

	// vehicles / vendors / landsraad
	s.get("/api/vehicles", func(r *http.Request) (any, error) { return o.Vehicles() })
	s.get("/api/vehicles/fuel", func(r *http.Request) (any, error) { return o.VehicleFuel() })
	s.post("/api/vehicles/refuel", func(ops.Args) (any, error) { return o.RefuelVehicles() })
	s.post("/api/vehicles/bring", o.BringVehicle)
	s.post("/api/vehicles/duplicate", o.DuplicateVehicle)
	s.get("/api/vehicles/catalog", func(r *http.Request) (any, error) { return o.VehicleCatalog() })
	s.post("/api/vehicles/spawn", o.SpawnVehicle)
	s.post("/api/vehicles/spawn-preview", o.SpawnVehiclePreview)
	s.post("/api/vehicles/repair", func(a ops.Args) (any, error) {
		pct := int64(100)
		if _, has := a["threshold"]; has {
			n, err := a.IntRange("threshold", 1, 100)
			if err != nil {
				return nil, err
			}
			pct = n
		}
		var vehicle int64
		if _, has := a["vehicle_id"]; has {
			v, err := a.Int("vehicle_id")
			if err != nil {
				return nil, err
			}
			vehicle = v
		}
		return o.RepairVehiclesWhere(pct, vehicle)
	})
	s.get("/api/player/faction", func(r *http.Request) (any, error) { return o.Faction() })
	s.post("/api/player/faction", o.SetFaction)
	s.get("/api/player/skills", func(r *http.Request) (any, error) { return o.Skills() })
	s.post("/api/player/skills/module", o.SetSkillModule)
	s.post("/api/player/skills/points", o.SetSkillPoints)
	s.post("/api/player/skills/starter", o.RestoreStarterSkills)
	s.post("/api/player/skills/reset", o.ResetSkills)
	s.get("/api/player/research", func(r *http.Request) (any, error) { return o.Research() })
	s.post("/api/player/research/unlock", o.UnlockResearch)
	s.post("/api/player/research/reset", o.ResetResearch)
	s.get("/api/player/crafting", func(r *http.Request) (any, error) { return o.Crafting() })
	s.post("/api/player/crafting/unlock", o.UnlockRecipe)
	s.get("/api/player/building-sets", func(r *http.Request) (any, error) { return o.BuildingSets() })
	s.get("/api/player/customizations", func(r *http.Request) (any, error) { return o.Customizations() })
	s.post("/api/player/customizations/grant", o.GrantCustomizations)
	s.post("/api/player/customizations/unlock", o.UnlockCustomizations)
	s.post("/api/player/building-sets/unlock-all", func(ops.Args) (any, error) { return o.UnlockAllBuildingSets() })
	s.post("/api/player/research/unlock-all", func(ops.Args) (any, error) { return o.UnlockAllResearch() })
	s.post("/api/player/crafting/unlock-all", func(ops.Args) (any, error) { return o.UnlockAllRecipes() })
	s.post("/api/player/skills/max", o.MaxSkills)
	s.get("/api/vendors", func(r *http.Request) (any, error) { return o.Vendors() })
	s.post("/api/vendors/reset", o.ResetVendors)
	s.get("/api/landsraad", func(r *http.Request) (any, error) {
		v, err := o.Landsraad()
		if m, ok := v.(map[string]any); ok && err == nil {
			g := s.grantSettings()
			pv := g.Preview() // what a raise grants, for the line before the click
			if room := o.SpecRoom(g); room != nil {
				pv["room"] = room // the experience each track still has room for, so the line before the click does not overstate near the last level (#762)
			}
			m["grant"] = pv
			if lv := o.SpecLevels(g); lv != nil {
				m["specialization_levels"] = lv // the character's level on each specialization line, read only, so the board shows Level N without the Specializations tab (#1108)
			}
		}
		return v, err
	})
	// the board's write goes through the same write path as every other edit (one transaction, the queue and the backup of Save); the two multipliers it scales a mission's
	// contribution and specialization XP by are read from the settings file the editor already edits, 1 where the key is not in it
	s.post("/api/landsraad/apply", func(a ops.Args) (any, error) { return o.LandsraadApplyWith(s.grantSettings(), a) })
	s.post("/api/landsraad/decree", o.SetDecree)
	s.post("/api/landsraad/term", o.SetTerm)

	// database
	s.get("/api/db/tables", func(r *http.Request) (any, error) { return o.Tables() })
	s.get("/api/db/table", func(r *http.Request) (any, error) {
		return o.TableRows(r.URL.Query().Get("name"), r.URL.Query().Get("q"), qint(r, "limit", 200), qint(r, "offset", 0))
	})
	s.post("/api/db/update", o.UpdateRow)
	s.post("/api/db/sql", func(a ops.Args) (any, error) { return o.SQL(a.Str("sql")) })
	s.post("/api/db/exec", func(a ops.Args) (any, error) { return o.ExecSQL(a.Str("sql")) })
	s.mux.HandleFunc("GET /api/db/export", func(w http.ResponseWriter, r *http.Request) {
		b, ct, err := o.Export(r.URL.Query().Get("name"), r.URL.Query().Get("format"))
		if err != nil {
			respond(w, nil, err)
			return
		}
		w.Header().Set("Content-Type", ct)
		ext := "csv"
		if ct == "application/json" {
			ext = "json"
		}
		w.Header().Set("Content-Disposition", `attachment; filename="`+safeFilename(r.URL.Query().Get("name"))+"."+ext+`"`)
		// CSV/JSON export of save data, not HTML: it is sent as an attachment with nosniff and its cells are escaped against formulas, so the rule (written for HTML) does not apply.
		w.Write(b) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter
	})

	// save file lifecycle
	// An edit is written as it is made (see post) and waits when the file cannot be written; this asks for another attempt now. The game-running check cannot be switched off from here.
	s.mux.HandleFunc("POST /api/save/flush", func(w http.ResponseWriter, r *http.Request) {
		allowLongWrite(w)
		respond(w, s.Save.Flush(), nil)
	})
	// Check again / Write now: the game check is made at once and the answer is a sentence (running, not running, or why the check failed). It reads the process list in
	// memory and starts no program. Like every POST it then tries to write what waits.
	s.post("/api/game/check", func(ops.Args) (any, error) { return save.CheckGameNow(s.Save.Path), nil })
	// ifClean is what the automatic refresh sends: it was decided from a status read that can be seconds old on a large save, so an edit made since must not be
	// thrown away with it (the page then leaves the file as it is and the next status shows the banner).
	s.post("/api/save/discard", func(a ops.Args) (any, error) {
		if a.Bool("ifClean", false) {
			cleaned, err := s.Save.DiscardIfClean() // decided under the save's locks: an edit made since the status was read is not thrown away
			if err != nil {
				return nil, err
			}
			if !cleaned {
				return map[string]any{"ok": true, "kept": true}, nil
			}
			// nothing was queued, so no edit was dropped: a vehicle Create answered for is in the file, and a retry of it must still get its answer (#760)
			return map[string]any{"ok": true}, nil
		}
		dropped, err := s.Save.DiscardReport()
		if dropped {
			ops.PruneSpawnAnswers(s.Save) // the vehicles of the queued Creates are gone with the edits (#740); the ones already in the file keep their answer (#760)
		}
		return map[string]any{"ok": true}, err
	})
	// Reload now with unsaved edits: the file is read again and the edits are put back onto it where they still apply.
	s.post("/api/save/rebase", func(ops.Args) (any, error) {
		r, err := s.Save.Rebase()
		if err != nil {
			return nil, err // refused before the file was read, or the read failed: the queue is as it was
		}
		if r != nil && len(r.Conflicts) > 0 {
			// an edit that could not be put back is gone, so an id is not answered with a vehicle that is not there (#740); the Creates that were put back, or are in the file, keep their answer (#760)
			ops.PruneSpawnAnswers(s.Save)
		}
		return map[string]any{"ok": true, "restored": r}, nil
	})
	s.post("/api/save/restored/dismiss", func(ops.Args) (any, error) { s.Save.DismissRestored(); return map[string]any{"ok": true}, nil })
	// The game-running guard looks at this computer only. For a save on a share, a removable drive or outside the game's own folder it asks
	// the person to say the game is closed everywhere; this is that answer, kept until the editor closes.
	s.post("/api/save/confirm-location", func(ops.Args) (any, error) {
		if !save.GameStateFor(s.Save.Path, true).NeedsConfirm { // only a location the guard is actually refusing can be confirmed
			return nil, errors.New("this save's location is not in question: there is nothing to confirm")
		}
		save.ConfirmLocation(s.Save.Path)
		return map[string]any{"ok": true}, nil
	})
	s.get("/api/save/backups", func(r *http.Request) (any, error) { return s.Save.Backups(), nil })
	// Back up now (#1168): a backup of the save file as it is, taken on the person's word. It reads the save and writes only into the backup folder, so it is not held by the game guard.
	s.post("/api/save/backup-now", func(ops.Args) (any, error) {
		b, err := s.Save.BackupNow()
		if err != nil {
			return nil, err
		}
		out := map[string]any{"ok": true, "name": b.Name, "size": b.Size, "sha256": b.SHA256, "at": b.At.Format(time.RFC3339)}
		if len(b.Pruned) > 0 { // older manual backups beyond the newest 8 that this one made room for (#1227): said in the answer so the page can tell the person
			out["pruned"] = b.Pruned
		}
		return out, nil
	})
	s.post("/api/save/restore", func(a ops.Args) (any, error) {
		err := s.Save.Restore(a.Str("name"))
		if err == nil {
			// the file was replaced by another one: the vehicles Create answered for may be gone from it, or another vehicle may have their id (#740)
			ops.ForgetSpawnAnswers(s.Save)
		}
		// An error leaves the answers as they are, on purpose (#760). A refused restore (edits queued, game running, no such backup) read nothing. One that reloaded the file and
		// failed blocks the editor until it is restarted, which empties the memory. One that replaced the file and could not read it back does not reload the working copy; the
		// next refresh loads the restored file with the answers intact, and each answer is then checked against the vehicle it made (same id, class and entities, not just the
		// same id), so a different vehicle under a remembered id is not taken for it unless it has the same class and the same entity ids (entity ids follow a rule, so a vehicle the editor re-creates with the same class has the same ids; the guard for that case is that a vehicle written by Create a vehicle or Duplicate vehicle drops every answer that names its id, #760, #793).
		return map[string]any{"ok": true}, err
	})

	// game config (.ini)
	s.get("/api/config/validate", func(r *http.Request) (any, error) { return s.Cfg.Validate(), nil })
	s.post("/api/config/create", func(a ops.Args) (any, error) {
		return map[string]any{"ok": true}, s.Cfg.Create(a.Str("name"))
	})
	s.get("/api/config/files", func(r *http.Request) (any, error) { return s.Cfg.List() })
	s.get("/api/config/file", func(r *http.Request) (any, error) { return s.Cfg.Read(r.URL.Query().Get("name")) })
	s.post("/api/config/set", func(a ops.Args) (any, error) {
		line := -1
		if _, has := a["line"]; has {
			l, err := a.Int("line")
			if err != nil {
				return nil, err
			}
			line = int(l)
		}
		return map[string]any{"ok": true}, s.Cfg.Set(a.Str("name"), a.Str("section"), a.Str("key"), a.Str("value"), line)
	})
	s.post("/api/config/delete", func(a ops.Args) (any, error) {
		l, err := a.Int("line")
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.Cfg.Delete(a.Str("name"), a.Str("key"), int(l))
	})
	// Reset to the game's default: one setting (line and key, as set does), or every known setting of the file (expect: the number the page showed). One edit, one backup.
	s.post("/api/config/reset", func(a ops.Args) (any, error) {
		line, expect := -1, 0
		if _, has := a["line"]; has {
			l, err := a.Int("line")
			if err != nil {
				return nil, err
			}
			line = int(l)
		} else {
			n, err := a.Int("expect")
			if err != nil {
				return nil, err
			}
			expect = int(n)
		}
		res, err := s.Cfg.Reset(a.Str("name"), line, a.Str("key"), expect)
		if err != nil {
			return nil, err
		}
		if res.Changed > 0 && s.Save != nil {
			s.Save.RecordConfigWrite(fmt.Sprintf("reset %d setting(s) in %s to the game's default", res.Changed, a.Str("name")))
		}
		return map[string]any{"ok": true, "result": res}, nil
	})
	s.post("/api/config/raw", func(a ops.Args) (any, error) {
		return map[string]any{"ok": true}, s.Cfg.WriteRaw(a.Str("name"), a.Str("text"))
	})
	s.get("/api/config/backups", func(r *http.Request) (any, error) { return s.Cfg.Backups(r.URL.Query().Get("name")), nil })
	s.post("/api/config/restore", func(a ops.Args) (any, error) {
		return map[string]any{"ok": true}, s.Cfg.Restore(a.Str("name"), a.Str("backup"))
	})
}

// RunAutosave writes the edits that are waiting (the file could not be written when they were made: the game was running, or it had saved since) as soon as the file can
// be. It looks every few seconds until stop is closed.
func (s *Server) RunAutosave(stop <-chan struct{}) {
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.Save.KeepObserving() // the editor's watch of the save file does not depend on a page being open and visible (#1139)
			if s.Save.Dirty() {
				s.Save.Flush()
			}
			s.retryWaitingPass()
		}
	}
}

// retryWaitingPass runs the automatic pass that was held back, once the gate for edits made by hand lets a write through (#499; save.GameStateFor) and nothing is queued: the file is read
// again first (the game saved while it ran), so the pass works from what the game left. It does nothing while the game, or the check, is in the way, and keeps the reason
// the card shows up to date.
func (s *Server) retryWaitingPass() {
	s.startupMu.Lock()
	waiting, byHand := s.autoWaiting, s.autoWaitHand
	gen := s.cancelGen // a Cancel after this point wins over this retry (#1124)
	s.startupMu.Unlock()
	if !waiting {
		return
	}
	// The switches may have been turned off while the pass waited (the master switch, or every job). Look before the file is read again: the reload below decodes the whole
	// save under its lock, and with nothing left to run it would be repeated at every tick for as long as the editor runs (#441).
	if cur := settings.Load(s.SettingsPath); !autoJobsWanted(cur) || (!byHand && !cur.AutoRefillOnOpen) { // a pass asked for by hand does not depend on the master switch (#1135)
		s.stopWaitingPass()
		return
	}
	g := save.GameStateFor(s.Save.Path, true)
	if g.Blocked {
		s.setWaitWhy(waitWhy(g))
		return
	}
	if s.Save.Dirty() {
		s.setWaitWhy(passWaitsForQueue)
		return
	}
	if s.beforeRead != nil {
		s.beforeRead()
	}
	kept, err := s.Save.DiscardIfClean()
	if err != nil { // the file could not be read: nothing was dropped; try again at the next tick, and say so when it keeps failing (#1275)
		s.passReadFailed(err, byHand, true, gen, "")
		return
	}
	if !kept { // an edit came in: try again at the next tick
		s.setWaitWhy(passWaitsForQueue)
		return
	}
	// the file was read again with nothing queued: no edit was dropped, so the ledger stays (#760)
	s.startupMu.Lock()
	s.autoReadFail = 0
	s.startupMu.Unlock()
	if s.afterReload != nil {
		s.afterReload()
	}
	s.runPassGuarded(false, true, gen)
}

// setWaitWhy keeps the reason the card shows up to date while the pass waits, and starts the count of failed reads again (#1275).
func (s *Server) setWaitWhy(why string) {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	if s.autoWaiting {
		s.autoWaitWhy, s.autoReadFail = why, 0
	}
}

// passWaitsForQueue is what the wait names while edits are still queued: the pass is never mixed into them.
const passWaitsForQueue = "edits from before are still waiting to be written"

// passReadTries is how many times in a row the wait may fail to read the save again before it is reported as a failure: the retry looks every 3 seconds, so about half a minute,
// long past a game that is only rewriting the file. A file that stays unreadable (cut short, over the size limit, gone) would otherwise be read in silence for the rest of the run (#1275).
const passReadTries = 10

// unreadableWhy words a failed re-read for the card and the note, without the folder of the save and without the full stop the error may end in (the sentence puts its own).
func unreadableWhy(err error) string {
	return "the editor could not read the save again (" + strings.TrimRight(save.ShortError(err), ". ") + ")"
}

// passReadFailed records that the save could not be read again with nothing queued, so nothing was changed. The first failures keep the pass waiting, with the reason of the
// latest one; after passReadTries in a row the wait ends and the card and the note say the pass could not run, with a warning, and "Run the automatic pass now" asks again. A pass's
// own read (retry false) arms the wait and says so in queuedNote, worded by the caller; a retry only keeps the wait and its reason, and a Cancel since it started (gen) wins. The
// wait, its reason and the note are set in one section (#1275).
func (s *Server) passReadFailed(err error, byHand, retry bool, gen uint64, queuedNote string) {
	why := unreadableWhy(err)
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	if retry {
		if !s.autoWaiting || s.cancelGen != gen {
			return
		}
		s.autoReadFail++
	} else {
		s.autoReadFail = 1
	}
	if s.autoReadFail < passReadTries {
		s.autoWaiting, s.autoWaitWhy = true, why
		if !retry {
			s.autoWaitHand = byHand
			s.startupNote, s.startupWarn = queuedNote, false
		}
		return
	}
	msg := fmt.Sprintf("Automatic refill could not run: %s, %d tries in a row. Nothing was changed. It is no longer waiting; press Run the automatic pass now to try again once the file can be read.", why, passReadTries)
	s.autoWaiting, s.autoWaitWhy, s.autoWaitHand, s.autoReadFail = false, "", false, 0
	s.lastAutoFail = time.Now().Format("2006-01-02 15:04") + ": " + strings.TrimSuffix(msg, ".")
	s.startupNote, s.startupWarn = msg, true
}

// waitWhy is what a blocked game state is waiting for, in the words the banner uses for an edit made by hand (a session is active, the game wrote N seconds ago, the
// session ended N ago, another program has the file open, the check cannot be made), without the sentence about edits that belongs to an edit.
func waitWhy(g save.GameState) string { return save.WaitFact(g.Reason) }

// autoPassWanted says whether the settings ask for an automatic pass at all: the master switch is on and at least one job that can run is switched on.
func autoPassWanted(cur settings.Settings) bool { return cur.AutoRefillOnOpen && autoJobsWanted(cur) }

// autoJobsWanted says whether at least one job that can run is switched on, whatever the master switch says (a pass asked for by hand ignores the master switch).
func autoJobsWanted(cur settings.Settings) bool {
	for _, j := range ops.AutoJobs() {
		if j.Ready && cur.JobOn(j.Key, j.Default) {
			return true
		}
	}
	return false
}

// autoRefillWait is what the status says of the automatic refill that waits for the game: whether it waits and what for (the words of waitWhy, as of the last check).
func (s *Server) autoRefillWait() map[string]any {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	return map[string]any{"waiting": s.autoWaiting, "why": s.autoWaitWhy}
}

// cancelWaitingPass is the Cancel button of the queue view: the refill that waits for the game stops waiting, and says whether there was one. It writes nothing and changes no setting.
// A retry that is already under way (it re-reads the save before it runs) sees the cancel through cancelGen and does not run: Cancel wins, and "cancelled" is true only when no write follows (#1124).
func (s *Server) cancelWaitingPass() bool {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	was := s.autoWaiting
	s.cancelGen++
	s.autoReadFail = 0
	if was {
		s.autoWaiting, s.autoWaitWhy, s.autoWaitHand = false, "", false
		s.startupNote, s.startupWarn = "", false
	}
	return was
}

// stopWaitingPass ends the wait of a pass that is not going to run: the person switched it off while it waited. The note that said it was queued is dropped with it, since
// it would promise a pass that will not happen.
func (s *Server) stopWaitingPass() {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	s.autoReadFail = 0
	if s.autoWaiting {
		s.autoWaiting, s.autoWaitWhy, s.autoWaitHand = false, "", false
		s.startupNote, s.startupWarn = "", false
	}
}

// autoPrefs is what the Automatic refill card shows: the master switch, the list of jobs with their switches (and, for a job that is not ready,
// why), and what the last pass did or why it could not finish.
// logSettingsNote writes the note that the settings come from the backup copy (the file itself was damaged) to the log once per distinct
// note, and gives it back for the page. The damaged file is kept aside by the next change (#442).
func (s *Server) logSettingsNote(note string) string {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	if note != "" && note != s.settingsNote {
		log.Printf("settings: %s", note)
	}
	s.settingsNote = note
	return note
}

func (s *Server) autoPrefs(cur settings.Settings) map[string]any {
	var jobs []map[string]any
	for _, j := range ops.AutoJobs() {
		jobs = append(jobs, map[string]any{"id": j.ID, "label": j.Label, "desc": j.Desc, "key": j.Key, "ready": j.Ready, "reason": j.Reason, "on": cur.JobOn(j.Key, j.Default)})
	}
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	return map[string]any{"autoRefillOnOpen": cur.AutoRefillOnOpen, "jobs": jobs, "last": s.lastAuto, "lastProblem": s.lastAutoFail, "waiting": s.autoWaiting, "waitingWhy": s.autoWaitWhy, "waitingByHand": s.autoWaiting && s.autoWaitHand, "copy": !save.IsGamesOwnSave(s.Save.Path)}
}

// The automatic pass never runs on a save that is not the game's own (#508): at launch the page is told it was not run, and "Run the automatic pass now" is told why.
const (
	passNotRunOnCopy    = "Automatic refill not run: this is a copy, not the game's save."
	passNotRunOnCopyWhy = "This is a copy, not the game's save: the automatic pass only runs on the game's own save."
)

// What the result of a pass adds when the pass filled blood sacks (#1240): the same words the page adds after Fill blood sacks.
const passBloodUnchecked = " The fill of blood sacks has not been checked in the game yet."

// What "Run the automatic pass now" says when the gate blocks it: it is queued, and the card and the queue view carry the reason (#1135).
const passQueuedByHand = "Queued: runs by itself when the save is free."

// waitingByHand says whether the pass that waits was asked for by hand ("Run the automatic pass now", #1135).
func (s *Server) waitingByHand() bool {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	return s.autoWaiting && s.autoWaitHand
}

// RunStartupTasks does what the editor's settings ask for when it opens; it is the pass at launch, which the countdown (launchpass.go) starts. See runPass.
func (s *Server) RunStartupTasks() { s.runPass(false) }

// runPass runs the automatic pass. Today that is the only start-up task: with the master switch on, every
// job that is switched on (base water and power, repairs, fills; see ops.AutoJobs) runs as ONE edit, which is written straight away like every
// other edit, so it takes effect the next time the game loads. It waits while save.GameStateFor says the game may still hold the save's rows, the same gate as an edit made by
// hand (#499; #419 had it wait for every game process, #449 kept that for the pass), and runs with the game still open once that clears: at the game's main menu, with no world
// loaded, the save is writable. A pass asked for by hand that the gate blocks is queued like the pass at launch (#1135). A pass that finds nothing to do writes nothing; a job
// that fails rolls the whole pass back. If the write is refused, the edit stays queued and is written as soon as the file can be.
func (s *Server) runPass(manual bool) { s.runPassGuarded(manual, false, 0) }

// runPassGuarded is runPass for a retry that captured the cancel generation when it started (guarded, gen): if Cancel has been pressed since, the pass neither runs nor
// waits again. The check is made under startupMu at the two places where the pass would act on the wait, so a Cancel is atomic with them (#1124).
func (s *Server) runPassGuarded(manual, guarded bool, gen uint64) {
	cur := settings.Load(s.SettingsPath)
	if !manual && !cur.AutoRefillOnOpen && !(guarded && s.waitingByHand()) { // the retry of a pass that was asked for by hand does not depend on the master switch (#1135)
		s.stopWaitingPass() // a pass that waited and was then switched off must not stay waiting (#441)
		return
	}
	on := func(j ops.AutoJob) bool { return cur.JobOn(j.Key, j.Default) }
	anyOn := false
	var switchedOff []string // the jobs the operator switched off, named in the result so a quiet job is never a mystery
	for _, j := range ops.AutoJobs() {
		anyOn = anyOn || (j.Ready && on(j))
		if j.Ready && !on(j) {
			switchedOff = append(switchedOff, j.Label)
		}
	}
	off := ""
	if len(switchedOff) > 0 {
		off = " Switched off: " + strings.Join(switchedOff, ", ") + "."
	}
	set := func(note string, warn bool) {
		s.startupMu.Lock()
		s.startupNote, s.startupWarn = note, warn
		s.startupMu.Unlock()
	}
	if !save.IsGamesOwnSave(s.Save.Path) { // a copy is never refilled or repaired by itself (#508); the manual Fill and Refill buttons are edits by hand and still work
		s.stopWaitingPass()
		if manual {
			set(passNotRunOnCopyWhy, true)
		} else if anyOn {
			set(passNotRunOnCopy, false)
		}
		return
	}
	if !anyOn { // the master switch is on but every job is off
		if manual {
			set("Nothing was run: every job of the automatic pass is switched off.", true)
			return
		}
		s.stopWaitingPass()
		return
	}
	if g := save.GameStateFor(s.Save.Path, true); g.Blocked {
		why := waitWhy(g)
		if manual { // asked for by hand (#1135): queued like the pass at launch, not refused. retryWaitingPass runs it once the gate is clear, and its edit is then named as the
			// pass at launch's is (save.AutoPassDesc).
			s.startupMu.Lock()
			s.autoWaiting, s.autoWaitWhy, s.autoWaitHand, s.autoReadFail = true, why, true, 0
			s.startupMu.Unlock()
			set(passQueuedByHand, false)
			return
		}
		// The pass at launch has the gate of an edit made by hand (#499): it writes nothing while the game may still hold the save's rows (a session is active, the game wrote
		// moments ago, the session ended moments ago, the file is open elsewhere, the process list or the log cannot be read), and not while the check cannot say. It is not prepared
		// against a file the game is about to rewrite either: it waits, and RunAutosave runs it on the fresh file as soon as the gate lets a write through, the game open or not.
		s.startupMu.Lock()
		if guarded && s.cancelGen != gen { // cancelled while the retry was under way: the wait does not come back
			s.startupMu.Unlock()
			return
		}
		s.autoWaiting, s.autoWaitWhy, s.autoReadFail = true, why, 0
		s.startupMu.Unlock()
		set("Automatic refill queued: "+why+". It runs by itself, on the file as the game left it, as soon as that clears."+off, false)
		return
	}
	s.startupMu.Lock()
	if guarded && s.cancelGen != gen { // cancelled while the retry was under way: nothing runs and nothing is written
		s.startupMu.Unlock()
		return
	}
	s.autoWaiting, s.autoWaitWhy, s.autoWaitHand, s.autoReadFail = false, "", false, 0
	s.startupMu.Unlock()
	if len(s.Save.Pending()) > 0 { // edits from an earlier run are still waiting: the refill is not mixed into them
		set("Automatic refill skipped: edits from before are still waiting to be written."+off, true)
		return
	}
	if !guarded {
		// The pass the countdown starts (#1262) builds its edit from the rows in memory, and those were read when the editor started: a page opened late, after a play session, would
		// have the pass work on old rows and lean on the check at write time. So the file is read again first, as the retry does. Nothing is queued here (the check above), and
		// DiscardIfClean decides that under the save's own locks, so no edit is dropped. A retry (guarded) has just done it. "Run the automatic pass now" reads again too (#1269): with
		// the automatic refresh off it would otherwise build on rows the game has since replaced and end in the same held conflict.
		if s.beforeReload != nil {
			s.beforeReload()
		}
		kept, err := s.Save.DiscardIfClean()
		if err != nil {
			// The file cannot be read now (the game may be rewriting it): nothing is written and the working copy is as it was. The pass is not dropped for the run: it waits like a pass
			// held by the gate, and retryWaitingPass reads the file again at the next tick and runs it on the fresh file, as it treats the same error there.
			s.passReadFailed(err, manual, false, 0, "Automatic refill queued: "+unreadableWhy(err)+". Nothing was changed. It runs by itself, on the file as the game left it, as soon as that clears; if the save still cannot be read after about half a minute it stops and says so."+off)
			return
		}
		if !kept { // an edit came in between the check above and the read
			set("Automatic refill skipped: edits from before are still waiting to be written."+off, true)
			return
		}
		if s.afterReload != nil {
			s.afterReload()
		}
	}
	runJobs := s.Ops.RunAutoPass
	if manual {
		runJobs = s.Ops.RunAutoPassByHand // run by hand: only the name of the edit differs, the write rules are those of the pass at launch (#499)
	}
	pass, err := runJobs(on)
	if err != nil {
		msg := "Automatic refill could not finish: " + err.Error() + ". Nothing was changed, so none of the other jobs were applied."
		var je *ops.AutoJobError
		if errors.As(err, &je) {
			msg = fmt.Sprintf("Automatic refill could not finish: the job \"%s\" failed (%v). Nothing was changed, so none of the other jobs were applied.", je.Label, je.Err)
		}
		s.startupMu.Lock()
		s.lastAutoFail = time.Now().Format("2006-01-02 15:04") + ": " + strings.TrimSuffix(msg, ".")
		s.startupMu.Unlock()
		set(msg, true)
		return
	}
	s.startupMu.Lock()
	s.lastAutoFail = ""
	s.startupMu.Unlock()
	notes := ""
	if len(pass.Notes) > 0 {
		notes = " Not done: " + strings.Join(pass.Notes, "; ") + "."
	}
	if !pass.Changed {
		set(pass.NothingNeeded()+notes+off, false)
		return
	}
	filledText := pass.Summary()
	unchecked := ""
	for _, d := range pass.Done {
		if d.ID == "fill-blood" {
			unchecked = passBloodUnchecked
		}
	}
	if s.afterPass != nil {
		s.afterPass()
	}
	res := s.Save.Flush()
	if res.At.IsZero() {
		// The empty Flush: nothing was pending when it ran, so another flush (the autosave tick, a request of the page) wrote the pass's edit first, or a discard dropped it. It shows only
		// that nothing is waiting, not which, so the note says that and gives no reason and no "queued" (#866, #1270).
		set("Automatic refill prepared "+filledText+". Nothing is waiting to be written now."+unchecked+notes+off, false)
		return
	}
	if !res.Saved {
		set(fmt.Sprintf("Automatic refill prepared %s but could not save it yet: %s. It is queued and is written as soon as the file can be.", filledText, res.Why)+unchecked+notes+off, true)
		return
	}
	msg := fmt.Sprintf("Automatic refill saved %s to the game (the previous file is backed up as %s).", filledText, filepath.Base(res.Backup)) + unchecked + off
	warn := false
	if res.Warning != "" { // written, but the editor could not reload the file
		msg += " Warning: " + res.Warning
		warn = true
	}
	s.startupMu.Lock()
	s.lastAuto = time.Now().Format("2006-01-02 15:04") + ": " + strings.TrimSuffix(msg, ".")
	s.startupMu.Unlock()
	set(msg+notes, warn)
}

// NoteStartup adds a sentence to what the page shows once when it opens (after what RunStartupTasks left, if anything). warn keeps it on
// screen until dismissed. The window has no console, so this is how a startup fact such as a changed port reaches a person who is not
// looking at a terminal.
func (s *Server) NoteStartup(msg string, warn bool) {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	if s.startupNote != "" {
		s.startupNote += " "
	}
	s.startupNote += msg
	s.startupWarn = s.startupWarn || warn
}

func (s *Server) takeStartup() (string, bool) {
	s.startupMu.Lock()
	defer s.startupMu.Unlock()
	n, w := s.startupNote, s.startupWarn
	s.startupNote, s.startupWarn = "", false
	return n, w
}

func (s *Server) takeStartupNote() string { n, _ := s.takeStartup(); return n }

// grantSettings is what a Landsraad write scales a mission by: LandsraadContributionMultiplier and LandsraadSpecializationXpMultiplier of ServerCustomSettings.ini (1 when the
// file or the key is not there) and the specialization track numbers the editor learned. A value that is not a number from 0 to 10 is not guessed at: the write that needs it is
// refused with the reason (Problem).
func (s *Server) grantSettings() ops.GrantSettings {
	g := ops.DefaultGrantSettings()
	g.TrackNumbers = s.specNums() // the same numbers the Specialization tab writes with, so the two cannot drift apart
	var problems []string
	keys := []struct {
		key  string
		dst  *float64
		zero string // what a 0 would mean, when 0 cannot be used
	}{{"LandsraadContributionMultiplier", &g.ContributionMultiplier, "a mission would add no contribution and the missions a click stands for could not be counted"},
		{"LandsraadSpecializationXpMultiplier", &g.SpecializationXPMultiplier, ""}}
	want := make([]config.NumberKey, len(keys))
	for i, k := range keys {
		want[i] = config.NumberKey{Key: k.key, Min: 0, Max: 10}
	}
	vals, err := s.Cfg.Numbers("ServerCustomSettings.ini", config.DefaultSection, want) // one read of the file for both keys
	// a file that cannot be read: a value to correct is the wrong advice, and the error text holds the full folder (#753)
	unreadable := err != nil
	for i, k := range keys {
		if unreadable {
			break
		}
		v := vals[i]
		var bad *config.BadValueError
		switch {
		case errors.As(v.Err, &bad):
			problems = append(problems, bad.Error())
		case v.Found && v.Value == 0 && k.zero != "":
			problems = append(problems, k.key+" in ServerCustomSettings.ini is 0, so "+k.zero)
		case v.Found:
			*k.dst = v.Value
		}
	}
	switch {
	case unreadable && s.Cfg.Path == "":
		// no folder is known, so there is no file to fall back on: fail closed and say how to name the folder
		g.Problem = "The Landsraad amounts cannot be worked out: " + config.NoFolderMessage + ". Nothing was changed."
	case unreadable:
		g.Problem = "ServerCustomSettings.ini could not be read, so the Landsraad amounts cannot be worked out. Nothing was changed."
	case len(problems) > 0:
		g.Problem = "The Landsraad amounts cannot be worked out: " + strings.Join(problems, "; and ") + ". Nothing was changed; correct the value in ServerCustomSettings.ini (Config tab) and try again."
	}
	return g
}

// specNums are the track numbers the Specialization tab works with: the ones assigned in the settings, and the measured numbers for every track with none.
func (s *Server) specNums() map[string]int64 {
	return ops.EffectiveTrackNumbers(settings.Load(s.SettingsPath).TrackNumbers)
}

// boxNameList reads the "boxes" of the move-reserve routes: absent gives none, which asks for the boxes DD-1, DD-2 ... to be found; a comma list ("DD-1,DD-2") or a list of names gives those
// names. A "boxes" that is given but names no box (an empty text, ",", a list with nothing in it) is refused, as the command refuses an empty --boxes: an empty list is never taken as "find them".
// The old box1 and box2 are refused too, because a client that still sends them would otherwise get the boxes DD-1, DD-2 ... without knowing it.
func boxNameList(vals []any, given bool, legacy bool) ([]string, error) {
	if legacy {
		return nil, apierr.New(apierr.ErrBadArgument, "box1 and box2 are no longer used: send \"boxes\" (a list of up to six names such as DD-1, DD-2), or nothing to use the boxes DD-1, DD-2 ... DD-6. Nothing was changed.")
	}
	if !given {
		return nil, nil
	}
	var names []string
	var add func(v any) error
	add = func(v any) error {
		switch x := v.(type) {
		case string:
			for _, n := range strings.Split(x, ",") {
				if n = strings.TrimSpace(n); n != "" {
					names = append(names, n)
				}
			}
		case []any:
			for _, e := range x {
				if err := add(e); err != nil {
					return err
				}
			}
		default:
			return apierr.New(apierr.ErrBadArgument, "boxes must be a list of names (or one text with the names separated by commas). Nothing was changed.")
		}
		return nil
	}
	for _, v := range vals {
		if err := add(v); err != nil {
			return nil, err
		}
	}
	if len(names) == 0 {
		return nil, apierr.New(apierr.ErrBadArgument, "boxes was given but names no box. Name the boxes (DD-1, DD-2 ...), or leave boxes out to use the boxes DD-1, DD-2 ... DD-6. Nothing was changed.")
	}
	return names, nil
}

// moveReserveBoxesQuery reads the boxes of a preview (the query) of the move-reserve routes.
func moveReserveBoxesQuery(q url.Values) ([]string, error) {
	var vals []any
	for _, v := range q["boxes"] {
		vals = append(vals, v)
	}
	return boxNameList(vals, q.Has("boxes"), q.Has("box1") || q.Has("box2"))
}

// moveReserveBoxesBody reads the boxes of the write of the move-reserve routes (a JSON body).
func moveReserveBoxesBody(a ops.Args) ([]string, error) {
	v, given := a["boxes"]
	_, l1 := a["box1"]
	_, l2 := a["box2"]
	return boxNameList([]any{v}, given, l1 || l2)
}

// afterDirtyCheck is called by a test between the check for pending edits and the flush of an edit request, where another request can write or discard them.
var afterDirtyCheck func()

// outcomeOfFlush words what the flush of an edit request came to: "written" for a flush that wrote everything, "queued" for one that left edits waiting, and nothing for the empty
// Flush (its At is zero: nothing was pending when it ran). An empty Flush shows only that nothing was pending, not what happened to the edit the request saw pending a moment
// before: another request may have written it (a repeat of a request that is still being written is answered from memory and makes no edit of its own), or a discard or a
// reload may have dropped it. Reading it as "queued" told a person that a vehicle already in the file was waiting (#826). With no outcome the page reads the status again before it words its message (#1279).
func outcomeOfFlush(f save.Flush) string {
	switch {
	case f.At.IsZero():
		return ""
	case f.Saved && f.Queued == 0:
		return outcomeWritten
	}
	return outcomeQueued
}
