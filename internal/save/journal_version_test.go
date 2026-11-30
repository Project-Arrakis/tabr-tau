package save

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A journal of another version whose write already landed (#778 L4): the version check used to come first, so an old journal whose edits are in the file was reported as "could not be put back".
// The journal is of an older or a newer version here; ops carry a statement that would change the row if it were replayed, so a replay shows.
func oldJournal(t *testing.T, p, dir string, version int, writing string, writingOps int) string {
	t.Helper()
	return oldJournalBased(t, p, dir, version, "", writing, writingOps)
}

// oldJournalBased is oldJournal with the hash of the file its edits were based on (empty: not known).
func oldJournalBased(t *testing.T, p, dir string, version int, base, writing string, writingOps int) string {
	t.Helper()
	jp := filepath.Join(dir, "pending.json")
	ops := `[{"desc":"landsraad Kenola: your contribution 1300 -> 6000","rows":1,"stmts":[{"q":"update jt set name='from the old build' where a=1"}]},{"desc":"landsraad Vernius: reopened","rows":1,"stmts":[{"q":"update jt set name='from the old build' where a=2"}]}]`
	body := fmt.Sprintf(`{"version":%d,"path":"%s","baseHash":"%s","ops":%s,"writing":"%s","writingOps":%d}`, version, strings.ReplaceAll(p, `\`, `\\`), base, ops, writing, writingOps)
	if err := os.WriteFile(jp, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return jp
}

func TestAnOldJournalWhoseWriteAlreadyLandedIsDroppedWithoutANotice(t *testing.T) {
	p := makeSave(t, journalDDL)
	probe := openJournaled(t, p, t.TempDir())
	onDisk := hex.EncodeToString(probe.diskHash[:])
	before, _ := probe.One(`select name from jt where a=1`)
	dir := t.TempDir()
	jp := oldJournal(t, p, dir, 1, onDisk, 0)
	s := openJournaled(t, p, dir)
	r, err := s.RestoreJournal()
	if err != nil || r != nil {
		t.Fatalf("a journal whose edits are in the file is no notice: %+v %v", r, err)
	}
	if s.Restored() != nil || s.Dirty() {
		t.Fatalf("notice=%v dirty=%v", s.Restored() != nil, s.Dirty())
	}
	if _, err := os.Stat(jp); err == nil {
		t.Fatal("the journal of a write that landed is removed")
	}
	if m, _ := filepath.Glob(jp + ".skipped*"); len(m) != 0 {
		t.Fatalf("nothing is set aside: %v", m)
	}
	if after, _ := s.One(`select name from jt where a=1`); after["name"] != before["name"] {
		t.Fatalf("the old journal was replayed: %v", after)
	}
}

func TestAnOldJournalIsSetAsideWhenItsWriteDidNotLandOrEditsFollowedIt(t *testing.T) {
	p := makeSave(t, journalDDL)
	probe := openJournaled(t, p, t.TempDir())
	onDisk := hex.EncodeToString(probe.diskHash[:])
	other := strings.Repeat("0", 64)
	for name, c := range map[string]struct {
		version    int
		base       string
		writing    string
		writingOps int
		say        string
	}{
		"the file is still the one the write was based on": {1, onDisk, other, 0, "Make them again"},
		"no write recorded":                 {1, "", "", 0, "Make them again"},
		"an edit was made after that write": {1, "", onDisk, 1, "Make them again"},
		// #1280: states production can produce (a write changes the file, so the base and the write are never the same file)
		"a journal of a newer build, no write begun":             {journalVersion + 1, other, "", 0, "Make them again"},
		"a journal of a newer build, the file is still its base": {journalVersion + 1, onDisk, other, 0, "Make them again"},
		"a journal of a newer build, no write begun and no base": {journalVersion + 1, "", "", 0, "Make them again"},
		// #1256: the write may have landed and the game saved since: not told to make them again as if they were not in the file
		"the file changed since a write that was begun":    {1, other, other, 0, "They may already be in the file"},
		"no base known and another file than the write":    {1, "", other, 0, "They may already be in the file"},
		"a journal of a newer build whose write landed":    {journalVersion + 1, other, onDisk, 0, "They may already be in the file"},
		"a journal of a newer build, the game saved since": {journalVersion + 1, other, other, 0, "They may already be in the file"},
	} {
		dir := t.TempDir()
		jp := oldJournalBased(t, p, dir, c.version, c.base, c.writing, c.writingOps)
		s := openJournaled(t, p, dir)
		r, err := s.RestoreJournal()
		if err != nil || r == nil || len(r.Conflicts) != 1 || !strings.Contains(r.Conflicts[0].Why, "different version of the editor") {
			t.Fatalf("%s: the journal must be set aside with the notice: %+v %v", name, r, err)
		}
		if c.say == "Make them again" && strings.Contains(r.Conflicts[0].Why, "may already be in the file") || c.say != "Make them again" && strings.Contains(r.Conflicts[0].Why, "Make them again") {
			t.Fatalf("%s: the reason says the wrong thing about the file: %s", name, r.Conflicts[0].Why)
		}
		// the reason lists what the journal held, so the person knows what to check or make again
		for _, w := range []string{"landsraad Kenola: your contribution 1300 -> 6000", "landsraad Vernius: reopened", c.say} {
			if !strings.Contains(r.Conflicts[0].Why, w) {
				t.Fatalf("%s: the reason does not say %q: %s", name, w, r.Conflicts[0].Why)
			}
		}
		if m, _ := filepath.Glob(jp + ".skipped*"); len(m) == 0 {
			t.Fatalf("%s: the journal is kept aside, not deleted", name)
		}
		// #1300: the reason lists what to check or make again, so the page adds no instruction of its own after it
		if !r.Conflicts[0].SaysWhatToDo {
			t.Fatalf("%s: the notice must say that its reason carries its own instruction", name)
		}
	}
}

// #1300: the field reaches the page as saysWhatToDo, and a notice whose reason carries no instruction of its own leaves it off (the page then adds "Make it again.").
func TestSaysWhatToDoIsSerialisedOnlyWhenSet(t *testing.T) {
	on, err := json.Marshal(Conflict{Desc: "a", Why: "b", SaysWhatToDo: true})
	if err != nil || !strings.Contains(string(on), `"saysWhatToDo":true`) {
		t.Fatalf("set: %s %v", on, err)
	}
	off, err := json.Marshal(Conflict{Desc: "a", Why: "b"})
	if err != nil || strings.Contains(string(off), "saysWhatToDo") {
		t.Fatalf("unset: %s %v", off, err)
	}
}

// An older journal with no edits to list has nothing to say about what to do: the page's own sentence stays.
func TestAnOtherVersionJournalWithNothingToListLeavesTheFixedSentence(t *testing.T) {
	p := makeSave(t, journalDDL)
	dir := t.TempDir()
	jp := filepath.Join(dir, "pending.json")
	body := fmt.Sprintf(`{"version":1,"path":"%s","ops":[]}`, strings.ReplaceAll(p, `\`, `\\`))
	if err := os.WriteFile(jp, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s := openJournaled(t, p, dir)
	r, err := s.RestoreJournal()
	if err != nil || r == nil || len(r.Conflicts) != 1 {
		t.Fatalf("set aside with the notice: %+v %v", r, err)
	}
	if r.Conflicts[0].SaysWhatToDo || strings.Contains(r.Conflicts[0].Why, "Make them again") {
		t.Fatalf("nothing was listed, so the reason carries no instruction: %+v", r.Conflicts[0])
	}
}

// A journal whose WritingOps is every op it holds: all of them were in that write, so it is dropped like one with no count.
func TestAnOldJournalWhoseWriteHeldEveryOpIsDropped(t *testing.T) {
	p := makeSave(t, journalDDL)
	probe := openJournaled(t, p, t.TempDir())
	onDisk := hex.EncodeToString(probe.diskHash[:])
	dir := t.TempDir()
	jp := oldJournal(t, p, dir, 1, onDisk, 2) // two ops, both written
	s := openJournaled(t, p, dir)
	if r, err := s.RestoreJournal(); err != nil || r != nil {
		t.Fatalf("no notice: %+v %v", r, err)
	}
	if _, err := os.Stat(jp); err == nil {
		t.Fatal("the journal is removed")
	}
}

// A journal of another save is never judged by its hash: it is set aside whatever file is on disk.
func TestAnOldJournalOfAnotherSaveIsSetAsideEvenWhenItsHashMatches(t *testing.T) {
	p := makeSave(t, journalDDL)
	probe := openJournaled(t, p, t.TempDir())
	onDisk := hex.EncodeToString(probe.diskHash[:])
	dir := t.TempDir()
	jp := oldJournal(t, filepath.Join(dir, "another-save", "game.db"), dir, 1, onDisk, 0)
	s := openJournaled(t, p, dir)
	r, err := s.RestoreJournal()
	if err != nil || r == nil || len(r.Conflicts) != 1 {
		t.Fatalf("set aside with the notice: %+v %v", r, err)
	}
	if m, _ := filepath.Glob(jp + ".skipped*"); len(m) == 0 {
		t.Fatal("kept aside, not deleted")
	}
}

// When the journal of a landed write cannot be removed (the file is in use, Windows), the mark names the file the edits were written as, so the next start drops it without a notice instead of
// reporting changes that are in the file.
func TestAnOldJournalThatCannotBeRemovedIsDroppedQuietlyAtTheNextStart(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("a file in use cannot be removed on Windows only")
	}
	p := makeSave(t, journalDDL)
	probe := openJournaled(t, p, t.TempDir())
	onDisk := hex.EncodeToString(probe.diskHash[:])
	dir := t.TempDir()
	jp := oldJournal(t, p, dir, 1, onDisk, 0)
	held, err := os.Open(jp) // an open handle without delete sharing: os.Remove fails
	if err != nil {
		t.Fatal(err)
	}
	s := openJournaled(t, p, dir)
	r, err := s.RestoreJournal()
	if err != nil || r != nil {
		t.Fatalf("no notice for a write that landed: %+v %v", r, err)
	}
	if _, err := os.Stat(s.markPath()); err != nil {
		held.Close()
		t.Fatalf("the failed removal is marked: %v", err)
	}
	held.Close()
	s2 := openJournaled(t, p, dir)
	if r, err := s2.RestoreJournal(); err != nil || r != nil {
		t.Fatalf("the next start drops it quietly: %+v %v", r, err)
	}
	if _, err := os.Stat(jp); err == nil {
		t.Fatal("the journal is gone")
	}
	if _, err := os.Stat(s2.markPath()); err == nil {
		t.Fatal("and so is the mark")
	}
}

// A journal of version 2, kept by an earlier build, may hold a queued Recycle base that never read the Reserve (#1208), so putting it back would write it into a Reserve that holds
// stacks. It is set aside with the notice and never replayed, for this very save and with edits that would apply.
func TestAJournalOfVersion2IsSetAsideNotReplayed(t *testing.T) {
	p := makeSave(t, journalDDL)
	before, _ := openJournaled(t, p, t.TempDir()).One(`select name from jt where a=1`)
	dir := t.TempDir()
	jp := filepath.Join(dir, "pending.json")
	old := `{"version":2,"path":"` + strings.ReplaceAll(p, `\`, `\\`) + `","baseHash":"","ops":[{"desc":"Recycle base Home","rows":1,"stmts":[{"q":"update jt set name='from the old build' where a=1"}]}]}`
	if err := os.WriteFile(jp, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s := openJournaled(t, p, dir)
	r, err := s.RestoreJournal()
	if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 || !strings.Contains(r.Conflicts[0].Why, "different version of the editor") || !strings.Contains(r.Conflicts[0].Why, "Recycle base Home") {
		t.Fatalf("a version 2 journal must be set aside with the notice: %+v %v", r, err)
	}
	if s.Dirty() || len(s.Pending()) != 0 {
		t.Fatalf("dirty=%v pending=%v", s.Dirty(), s.Pending())
	}
	if after, _ := s.One(`select name from jt where a=1`); after["name"] != before["name"] {
		t.Fatalf("the old journal was replayed: %v", after)
	}
	if m, _ := filepath.Glob(jp + ".skipped*"); len(m) == 0 {
		t.Fatal("the old journal is kept aside, not deleted")
	}
}

// A version 2 journal can hold notes (the Landsraad board's record of what it paid). Edits of it that are in the file hand their notes over, whether the journal is then dropped, set
// aside because edits followed the write, or found marked incomplete. The notes of edits that cannot be in the file are never handed over.
func TestTheNotesOfAVersion2JournalOfAWrittenQueueAreHandedOver(t *testing.T) {
	p := makeSave(t, journalDDL)
	probe := openJournaled(t, p, t.TempDir())
	onDisk := hex.EncodeToString(probe.diskHash[:])
	edit := func(v int) string {
		return fmt.Sprintf(`{"desc":"edit %d","rows":1,"stmts":[{"q":"update jt set name='from the old build' where a=1"}],"notes":[{"kind":"x","data":{"v":%d}}]}`, v, v)
	}
	for name, c := range map[string]struct {
		writing    string
		writingOps int
		marked     bool
		want       []int
		aside      bool
	}{
		"every edit written":            {onDisk, 0, false, []int{1, 2}, false},
		"an edit made after that write": {onDisk, 1, false, []int{1}, true},
		// a write that may have landed with the game saved since is TestTheNotesOfAJournalWhoseWriteMayHaveLandedAreHandedOverAndTheNoticeSaysSo (#1256)
		"marked incomplete, written": {onDisk, 0, true, []int{1, 2}, false},
	} {
		dir := t.TempDir()
		jp := filepath.Join(dir, "pending.json")
		body := fmt.Sprintf(`{"version":2,"path":"%s","baseHash":"","ops":[%s,%s],"writing":"%s","writingOps":%d}`, strings.ReplaceAll(p, `\`, `\\`), edit(1), edit(2), c.writing, c.writingOps)
		if err := os.WriteFile(jp, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if c.marked {
			if err := os.WriteFile(jp+".incomplete", []byte(`{"version":2,"reason":"the kept file could not be removed","writing":"`+c.writing+`"}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		s := openJournaled(t, p, dir)
		var k sunk
		s.SetNoteSink(k.sink)
		r, err := s.RestoreJournal()
		if err != nil || (r != nil) != c.aside || s.Dirty() {
			t.Fatalf("%s: %+v %v dirty=%v", name, r, err, s.Dirty())
		}
		if got := values(t, k.got); fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Fatalf("%s: notes %v, want %v", name, got, c.want)
		}
		for _, n := range k.got {
			if !n.Again {
				t.Fatalf("%s: a journal that outlived the write may have delivered before: its notes are marked as a repeat", name)
			}
		}
		if c.aside { // the person is told to make again only what is not in the file
			why := r.Conflicts[0].Why
			if !strings.Contains(why, "edit 2") || strings.Contains(why, "edit 1") != (len(c.want) == 0) {
				t.Fatalf("%s: the reason: %s", name, why)
			}
		}
		if m, _ := filepath.Glob(jp + ".skipped*"); (len(m) != 0) != c.aside {
			t.Fatalf("%s: set aside: %v", name, m)
		}
		if _, err := os.Stat(jp); err == nil {
			t.Fatalf("%s: the journal is still in place", name)
		}
	}
}

// #1256: a journal that began a write and finds the file changed since (the game saved after the crash) cannot tell whether that write landed. Its notes (the record of what the
// Landsraad board paid) are handed over for the edits that write held, as notes that may be a repeat, so a raise is not paid a second time; the reason says the changes may already be in the
// file. A write that cannot have landed (the file is still the one it was based on), a journal of a version that has no notes, a journal of a newer version and a journal of another save hand over nothing.
func TestTheNotesOfAJournalWhoseWriteMayHaveLandedAreHandedOverAndTheNoticeSaysSo(t *testing.T) {
	p := makeSave(t, journalDDL)
	probe := openJournaled(t, p, t.TempDir())
	onDisk := hex.EncodeToString(probe.diskHash[:])
	other := strings.Repeat("0", 64)
	edit := func(v int) string {
		return fmt.Sprintf(`{"desc":"edit %d","rows":1,"stmts":[{"q":"update jt set name='from the old build' where a=1"}],"notes":[{"kind":"x","data":{"v":%d}}]}`, v, v)
	}
	for name, c := range map[string]struct {
		version    int
		path       string
		base       string
		writing    string
		writingOps int
		want       []int
		unsure     bool
	}{
		"the game saved after the write":                   {2, p, other, other, 0, []int{1, 2}, true},
		"no base known":                                    {2, p, "", other, 0, []int{1, 2}, true},
		"only the edits that write held":                   {2, p, other, other, 1, []int{1}, true},
		"the file is still the one the write was based on": {2, p, onDisk, other, 0, nil, false},
		"no write was begun":                               {2, p, other, "", 0, nil, false},
		"a version without notes":                          {1, p, other, other, 0, nil, true},
		"a newer version":                                  {journalVersion + 1, p, other, other, 0, nil, true},
		"another save":                                     {2, filepath.Join(t.TempDir(), "other", "game.db"), other, other, 0, nil, false},
	} {
		dir := t.TempDir()
		jp := filepath.Join(dir, "pending.json")
		body := fmt.Sprintf(`{"version":%d,"path":"%s","baseHash":"%s","ops":[%s,%s],"writing":"%s","writingOps":%d}`, c.version, strings.ReplaceAll(c.path, `\`, `\\`), c.base, edit(1), edit(2), c.writing, c.writingOps)
		if err := os.WriteFile(jp, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		s := openJournaled(t, p, dir)
		var k sunk
		s.SetNoteSink(k.sink)
		r, err := s.RestoreJournal()
		if err != nil || r == nil || len(r.Conflicts) != 1 || s.Dirty() {
			t.Fatalf("%s: set aside with the notice: %+v %v dirty=%v", name, r, err, s.Dirty())
		}
		if got := values(t, k.got); fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Fatalf("%s: notes %v, want %v", name, got, c.want)
		}
		for _, n := range k.got {
			if !n.Again {
				t.Fatalf("%s: a note that may be a repeat is marked as one", name)
			}
		}
		why := r.Conflicts[0].Why
		if !strings.Contains(why, "edit 1") || !strings.Contains(why, "edit 2") {
			t.Fatalf("%s: the reason lists what the journal held: %s", name, why)
		}
		// the edits made after the write cannot be in the file: when the write held only some of them (#1280), the reason says to make the rest again as well
		again := !c.unsure || c.writingOps > 0 && c.writingOps < 2 && c.version <= journalVersion
		if c.unsure != strings.Contains(why, "They may already be in the file") || again != strings.Contains(why, "Make them again") {
			t.Fatalf("%s: the reason: %s", name, why)
		}
		if m, _ := filepath.Glob(jp + ".skipped*"); len(m) == 0 {
			t.Fatalf("%s: the journal is kept aside, not deleted", name)
		}
		if after, _ := s.One(`select name from jt where a=1`); after["name"] == "from the old build" {
			t.Fatalf("%s: the journal was replayed", name)
		}
	}
}

// #1280: an edit made after the write that may have landed cannot be in the file, so the reason says to make it again; the edits that write held may already be in it. A journal of a newer
// version has a count this build does not know, so it keeps the one wording for all of its edits.
func TestAnUnsureJournalSaysToMakeAgainTheEditsMadeAfterTheWrite(t *testing.T) {
	p := makeSave(t, journalDDL)
	other := strings.Repeat("0", 64)
	edit := func(v int) string {
		return fmt.Sprintf(`{"desc":"edit %d","rows":1,"stmts":[{"q":"update jt set name='from the old build' where a=1"}],"notes":[{"kind":"x","data":{"v":%d}}]}`, v, v)
	}
	for name, c := range map[string]struct {
		version    int
		writingOps int
		again      bool
		wantNotes  []int
	}{
		"the write held the first edit": {2, 1, true, []int{1}},
		"the write held both edits":     {2, 2, false, []int{1, 2}},
		"no count":                      {2, 0, false, []int{1, 2}},
		"a newer version, a count of 1": {journalVersion + 1, 1, false, nil},
	} {
		dir := t.TempDir()
		jp := filepath.Join(dir, "pending.json")
		body := fmt.Sprintf(`{"version":%d,"path":"%s","baseHash":"%s","ops":[%s,%s],"writing":"%s","writingOps":%d}`, c.version, strings.ReplaceAll(p, `\`, `\\`), other, edit(1), edit(2), other, c.writingOps)
		if err := os.WriteFile(jp, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		s := openJournaled(t, p, dir)
		var k sunk
		s.SetNoteSink(k.sink)
		r, err := s.RestoreJournal()
		if err != nil || r == nil || len(r.Conflicts) != 1 {
			t.Fatalf("%s: set aside with the notice: %+v %v", name, r, err)
		}
		why := r.Conflicts[0].Why
		if !strings.Contains(why, "They may already be in the file") {
			t.Fatalf("%s: the reason: %s", name, why)
		}
		if got := strings.Contains(why, "Make them again"); got != c.again {
			t.Fatalf("%s: make-again wording %v, want %v: %s", name, got, c.again, why)
		}
		if c.again {
			// edit 1 comes before the "may already be in the file" and edit 2 only after it, in the part that says to make it again
			maybe, later, _ := strings.Cut(why, "They may already be in the file")
			if !strings.Contains(maybe, "edit 1") || strings.Contains(maybe, "edit 2") || strings.Contains(later, "edit 1") || !strings.Contains(later, "edit 2") {
				t.Fatalf("%s: the edits are listed under the wrong words: %s", name, why)
			}
		}
		if got := values(t, k.got); fmt.Sprint(got) != fmt.Sprint(c.wantNotes) {
			t.Fatalf("%s: notes %v, want %v", name, got, c.wantNotes)
		}
	}
}

// #1280: a sink that fails does not change what is done with a journal of another version: it is set aside with its notice. The notes of an older journal's written edits are kept for the next
// write (the problem is reported); a journal of a newer version hands over none, so the sink is never asked.
func TestAJournalOfAnotherVersionWithAFailingNoteSink(t *testing.T) {
	p := makeSave(t, journalDDL)
	other := strings.Repeat("0", 64)
	edit := `{"desc":"edit 1","rows":1,"stmts":[{"q":"update jt set name='from the old build' where a=1"}],"notes":[{"kind":"x","data":{"v":1}}]}`
	for name, c := range map[string]struct {
		version int
		asked   bool
	}{
		"an older version": {2, true},
		"a newer version":  {journalVersion + 1, false},
	} {
		dir := t.TempDir()
		jp := filepath.Join(dir, "pending.json")
		body := fmt.Sprintf(`{"version":%d,"path":"%s","baseHash":"%s","ops":[%s],"writing":"%s"}`, c.version, strings.ReplaceAll(p, `\`, `\\`), other, edit, other)
		if err := os.WriteFile(jp, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		s := openJournaled(t, p, dir)
		asked := false
		s.SetNoteSink(func([]Note) error { asked = true; return fmt.Errorf("busy") })
		r, err := s.RestoreJournal()
		if err != nil || r == nil || len(r.Conflicts) != 1 || !strings.Contains(r.Conflicts[0].Why, "They may already be in the file") {
			t.Fatalf("%s: set aside with the notice: %+v %v", name, r, err)
		}
		if asked != c.asked || (s.NotesProblem() != "") != c.asked {
			t.Fatalf("%s: sink asked %v (want %v), problem %q", name, asked, c.asked, s.NotesProblem())
		}
		if m, _ := filepath.Glob(jp + ".skipped*"); len(m) == 0 {
			t.Fatalf("%s: the journal is kept aside", name)
		}
	}
}
