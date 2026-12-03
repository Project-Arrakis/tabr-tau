package hygiene

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

// fixtureWord is a word of this test's own: the tests prove the check against a digest of it, so no real reserved word is spelled here.
const fixtureWord = "zorblax"

func fixtureChecker() *Checker { return NewWithDigests(Digest(fixtureWord), Digest("two", "parts")) }

func TestCheckFindsAReservedWordWhereverItIsWritten(t *testing.T) {
	c := fixtureChecker()
	for _, s := range []string{
		fixtureWord,
		"see " + fixtureWord + ".exe for the details",
		"`" + fixtureWord + "`'s repository",
		strings.ToUpper(fixtureWord),
		"- Zorblax's notes",
		"a pair: Two PARTS",
		"line one\nline two " + fixtureWord,
	} {
		if len(c.Check(s)) == 0 {
			t.Errorf("Check(%q) found nothing", s)
		}
	}
	for _, s := range []string{"", "a tabr-tau editor", "the NPC trainers of the map", "two other parts", "zorblaxes are a different word"} {
		if h := c.Check(s); len(h) != 0 {
			t.Errorf("Check(%q) = %d hits, want none", s, len(h))
		}
	}
}

func TestCheckReportsTheLine(t *testing.T) {
	h := fixtureChecker().Check("a\nb\nc " + fixtureWord + "\nd")
	if len(h) != 1 || h[0].Line != 3 || h[0].Kind != KindReserved {
		t.Fatalf("hits = %+v, want one reserved word on line 3", h)
	}
}

func TestBuiltInDigestsAreWellFormed(t *testing.T) {
	// the built-in list is hashed; this pins its shape without spelling a word: 64 lower-case hex characters, no duplicates
	seen := map[string]bool{}
	for _, d := range reservedDigests {
		if len(d) != 64 || !isHex(d) || seen[d] {
			t.Errorf("digest %q is not 64 distinct lower-case hex characters", d)
		}
		seen[d] = true
	}
	if len(mustNew(t, "", "").digests) != len(reservedDigests) {
		t.Error("New with no extra digests must hold the built-in list only")
	}
}

func mustNew(t *testing.T, extra, key string) *Checker {
	t.Helper()
	c, err := New(extra, key)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

// A made-up key of its own for the tests; it is not a secret of the repository.
const testKey = "test-only-key-0123456789abcdef-0123456789"

func keyedEntry(t *testing.T, key string, words ...string) string {
	t.Helper()
	d, err := KeyedDigest(key, words...)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestKeyedDigestIsFoundUnderTheKey(t *testing.T) {
	list := keyedEntry(t, testKey, fixtureWord) + "\n" + keyedEntry(t, testKey, "two", "parts")
	c := mustNew(t, list, testKey)
	if h := c.Check("a " + fixtureWord + " b"); len(h) != 1 || h[0].Kind != KindReserved {
		t.Errorf("hits = %+v, want the keyed word found", h)
	}
	for _, s := range []string{"Two  Parts", "two-parts", "two_parts", "two\nparts"} {
		if len(c.Check(s)) == 0 {
			t.Errorf("%q: a keyed phrase must be found however it is written, as a plain one is", s)
		}
	}
	if len(c.Check("nothing to see")) != 0 {
		t.Error("a clean text must stay clean")
	}
}

// The point of the keyed form: the plain digest of the word, which is all a guesser can compute, is not the entry, and the entry is not stored as a plain one.
func TestKeyedEntryDoesNotEqualThePlainDigest(t *testing.T) {
	k := keyedEntry(t, testKey, fixtureWord)
	if strings.TrimPrefix(k, "hmac:") == Digest(fixtureWord) {
		t.Fatal("the keyed digest of a word equals its plain digest: the key is not used")
	}
	if len(mustNew(t, k, testKey).digests) != len(reservedDigests) {
		t.Error("a keyed entry must not be stored as a plain one")
	}
	// the other direction: a plain entry still works when a key is set, and is not read as keyed
	c := mustNew(t, Digest(fixtureWord), testKey)
	if len(c.Check(fixtureWord)) == 0 {
		t.Error("a plain entry must still match when a key is set")
	}
}

func TestAnotherKeyFindsNothing(t *testing.T) {
	k := keyedEntry(t, testKey, fixtureWord)
	c := mustNew(t, k, "another-key-0123456789abcdef-0123456789")
	if len(c.Check(fixtureWord)) != 0 {
		t.Error("an entry made under one key must not match under another")
	}
}

// Fail safe: a list that holds a keyed entry and has no key is an error, never a check that quietly has fewer entries.
func TestKeyedEntryWithoutAKeyIsAnError(t *testing.T) {
	k := keyedEntry(t, testKey, fixtureWord)
	for _, key := range []string{"", "short"} {
		c, err := New(k, key)
		if err == nil || c != nil {
			t.Errorf("key %q: New = (%v, %v), want an error and no checker", key, c, err)
		}
	}
	if _, err := New(k, ""); err != ErrKeyMissing {
		t.Errorf("err = %v, want ErrKeyMissing", err)
	}
	// a key with no keyed entry is fine, and so is a list of plain entries with no key
	if _, err := New(Digest(fixtureWord), testKey); err != nil {
		t.Errorf("key and a plain list: %v", err)
	}
	if _, err := New(Digest(fixtureWord), ""); err != nil {
		t.Errorf("no key and a plain list: %v", err)
	}
	// a set key that is too short is refused even with no keyed entry, so a typo of the secret is seen at once
	if _, err := New("", "short"); err == nil {
		t.Error("a set key shorter than the minimum must be refused")
	}
}

func TestMalformedKeyedEntryIsAnError(t *testing.T) {
	for _, bad := range []string{"hmac:", "hmac:abc", "hmac:" + strings.Repeat("z", 64), "hmac:" + strings.Repeat("a", 63), "HMAC:" + strings.Repeat("a", 65)} {
		if _, err := New(bad, testKey); err == nil {
			t.Errorf("%q: a malformed keyed entry must be an error, not skipped", bad)
		}
	}
	// the prefix is read in any case, like the hex
	if _, err := New(strings.ToUpper(keyedEntry(t, testKey, fixtureWord)), testKey); err != nil {
		t.Errorf("an upper-case keyed entry: %v", err)
	}
}

// A near miss of the keyed form is an error, never a skipped entry: it could be a keyed entry that the typo would otherwise turn into no check at all.
func TestNearMissOfAKeyedEntryIsAnError(t *testing.T) {
	h := strings.Repeat("ab", 32)
	for _, bad := range []string{
		`"hmac:` + h + `"`, `'hmac:` + h + `'`, "hmac :" + h, "hmac=" + h, "hmac: " + h, "\ufeffhmac:" + h, "\u200bhmac:" + h, "hmac:" + h + "x",
		"hmac-" + h, "HmAc;" + h, "sha256:hmac:" + h, "hmac:" + h[:63],
	} {
		c, err := New(bad, testKey)
		if err == nil || c != nil {
			t.Errorf("a near miss of a keyed entry (%d bytes) was accepted: (%v, %v)", len(bad), c, err)
			continue
		}
		if strings.Contains(err.Error(), h) {
			t.Errorf("the error repeats the entry: %v", err)
		}
	}
	// plain entries are not made strict here: junk that does not mention hmac is still ignored, as before
	if _, err := New("not-a-digest "+strings.Repeat("a", 63), ""); err != nil {
		t.Errorf("a plain entry that is not 64 hex characters is ignored, not an error: %v", err)
	}
	// the exact form, upper case and padded by white space, is accepted
	if _, err := New("  \nHMAC:"+strings.ToUpper(h)+"\t", testKey); err != nil {
		t.Errorf("the exact keyed form was refused: %v", err)
	}
}

// Known answer: the keyed digest of "alpha beta" under this made-up key, computed outside this package (Python's hmac with SHA-256, key as the HMAC key and
// the lower-cased words as the message), so a swap of key and message or any change of the construction fails.
func TestKeyedDigestKnownAnswer(t *testing.T) {
	const key = "known-answer-key-0123456789abcdef-0123"
	const want = "hmac:8a11a45cc6033cca8d88b5247530cd735aa7dd37e8cb5587e454bb493cbb1f6e"
	got, err := KeyedDigest(key, "Alpha", "beta")
	if err != nil || got != want {
		t.Fatalf("KeyedDigest = %q, %v; want %q", got, err, want)
	}
	c := mustNew(t, want, key)
	if len(c.Check("an Alpha  Beta here")) == 0 {
		t.Error("the known-answer entry did not match its words")
	}
}

func TestKeyLengthBoundary(t *testing.T) {
	k31, k32 := strings.Repeat("k", 31), strings.Repeat("k", 32)
	if _, err := KeyedDigest(k31, "w"); err == nil {
		t.Error("KeyedDigest: a 31-character key was accepted")
	}
	if _, err := KeyedDigest(k32, "w"); err != nil {
		t.Errorf("KeyedDigest: a 32-character key was refused: %v", err)
	}
	if _, err := New("", k31); err == nil {
		t.Error("New: a 31-character key was accepted")
	}
	if _, err := New("", k32); err != nil {
		t.Errorf("New: a 32-character key was refused: %v", err)
	}
}

// Both entry points trim the key, so a secret pasted with a newline or spaces gives the same digests everywhere and a caller cannot diverge.
func TestKeyIsTrimmedInNewAndKeyedDigest(t *testing.T) {
	padded := " \n" + testKey + "\r\n\t"
	a, errA := KeyedDigest(padded, fixtureWord)
	b, errB := KeyedDigest(testKey, fixtureWord)
	if errA != nil || errB != nil || a != b {
		t.Fatalf("padded key gives %q (%v), plain key %q (%v)", a, errA, b, errB)
	}
	if len(mustNew(t, b, padded).Check(fixtureWord)) == 0 {
		t.Error("New with a padded key did not match an entry made with the plain key")
	}
	// a key that is only white space is no key
	if _, err := New(b, "  \n "); err != ErrKeyMissing {
		t.Errorf("a white-space key: err = %v, want ErrKeyMissing", err)
	}
	// 31 characters plus padding is still short
	if _, err := KeyedDigest(" "+strings.Repeat("k", 31)+" ", "w"); err == nil {
		t.Error("padding counted towards the key length")
	}
}

func TestKeyedDigestNeedsALongKey(t *testing.T) {
	if _, err := KeyedDigest("short", "word"); err == nil {
		t.Error("a short key must be refused")
	}
	a, _ := KeyedDigest(testKey, "Two", "Parts")
	b, _ := KeyedDigest(testKey, "two parts")
	if a != b || len(a) != len("hmac:")+64 {
		t.Errorf("keyed digests of the same words differ or are malformed: %q %q", a, b)
	}
}

// Both digest variables travel together: a workflow that hands the list to the check hands the key too, so a keyed entry is never given without it.
func TestWorkflowsPassTheKeyWhereTheyPassTheList(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "public-text*.yml"))
	if len(files) < 3 {
		t.Fatalf("expected the public-text workflows, found %v", files)
	}
	for _, f := range files {
		s := readWorkflow(t, filepath.Base(f))
		list := strings.Count(s, "PUBLIC_TEXT_EXTRA_DIGESTS: ${{ secrets.PUBLIC_TEXT_EXTRA_DIGESTS }}")
		key := strings.Count(s, "PUBLIC_TEXT_DIGEST_KEY: ${{ secrets.PUBLIC_TEXT_DIGEST_KEY }}")
		if list == 0 || list != key {
			t.Errorf("%s passes the digest list %d time(s) and the key %d time(s); they go together", filepath.Base(f), list, key)
		}
	}
}

func TestExtraDigestsComeFromTheEnvironmentValue(t *testing.T) {
	extra := Digest(fixtureWord)
	c := mustNew(t, " "+strings.ToUpper(extra)+";not-a-digest,\n"+Digest("a", "b")+"\r\n", "")
	if len(c.Check("x "+fixtureWord)) == 0 || len(c.Check("a b")) == 0 {
		t.Error("an extra digest (any case, any separator) must be honoured")
	}
	if len(c.digests) != len(reservedDigests)+2 {
		t.Errorf("held %d digests, want the built-in ones and exactly two extra", len(c.digests))
	}
	if len(mustNew(t, "", "").Check(fixtureWord)) != 0 {
		t.Error("without the extra list the fixture word is not reserved")
	}
}

func TestProfilePaths(t *testing.T) {
	c := fixtureChecker()
	bad := []string{
		`C:\Users@\jane.doe\AppData\Local\Game\Logs`,
		`the folder c:/users@/jdoe/Documents is`,
		`"D:\Users@\Pat Smith\x"`,
		`open /Users@/jdoe/Library/x`,
		`see (/home@/jdoe/.config)`,
		`path=/home@/jdoe`,
		// the other ways to write the same folder (#700)
		`bash: /c/Users@/jdoe/proj/x.sh: No such file`,
		`at /mnt/c/Users@/jdoe/proj/x.go:12`,
		`at /cygdrive/d/Users@/jdoe/x`,
		`at file:///home@/jdoe/proj/x.mjs:3:9`,
		`at file:///Users@/jdoe/proj/x.mjs`,
		`at file://localhost/Users@/jdoe/x`,
		`PATH=/usr/bin:/home@/jdoe/bin`,
		`dirs [/home@/jdoe/a]`,
		`dir>/Users@/jdoe/a`,
		`\\host\Users@\jdoe\Documents`,
		`\\host\C$\Users@\jdoe\Documents`,
		`\\wsl$\Ubuntu\home@\jdoe\x`,
		`file:///C:/Users@/jdoe/x`,
		// account names that are first names are accounts, not placeholders
		`C:\Users@\john\x`, `C:\Users@\jane\x`, `/home@/alice/x`, `/Users@/bob/x`,
	}
	for _, s := range bad {
		s = strings.ReplaceAll(s, "@", "") // the marker keeps this file from containing a profile path itself
		h := c.Check(s)
		if len(h) != 1 || h[0].Kind != KindProfilePath {
			t.Errorf("Check(%q) = %+v, want one profile path", s, h)
		}
	}
	good := []string{
		`%USERPROFILE%\AppData\Local`, `$HOME/.config`, `C:\Users\<name>\x`, `C:\Users\Public\Documents`, `C:\Users\you\x`,
		`/home/runner/work/tabr-tau`, `~/.config`, `C:\Users\%USERNAME%\x`, `the /users/ pattern`, `/home/<you>/x`, `C:\Users\Default\NTUSER.DAT`,
		`https://example.com/users/jdoe`, `a/home/jdoe`,
		`http://localhost:8080/home/jdoe`, `https://example.com/mnt/c/users/jdoe`, `host:/home/<account>/x`, `/home/runner:/usr/bin`, `/home/user:/bin`,
		`file:///home/you/x`, `${ROOT}/home/jdoe`, `\\host\share\Users\Public`, `../home/jdoe`, `~/users/jdoe`, `/c/Users/<name>/x`,
	}
	for _, s := range good {
		if h := c.Check(s); len(h) != 0 {
			t.Errorf("Check(%q) = %+v, want nothing", s, h)
		}
	}
}

func TestAttribution(t *testing.T) {
	for _, s := range []string{"Co-Authored-By: Some Assistant <noreply@anthropic.com>", "text\nco-authored-by: x (Claude)", "Generated with [Claude Code](https://x)", "  generated by ChatGPT"} {
		if len(CheckAttribution(s)) == 0 {
			t.Errorf("CheckAttribution(%q) found nothing", s)
		}
	}
	for _, s := range []string{"", "Co-authored-by: Pat Human <pat@example.com>", "refs #1; the generated code is formatted", "a note about an assistant"} {
		if h := CheckAttribution(s); len(h) != 0 {
			t.Errorf("CheckAttribution(%q) = %+v, want nothing", s, h)
		}
	}
}

// textExtensions are the extensions of files that are text by kind: one of them that cannot be read as text fails the scan instead of being skipped.
var textExtensions = map[string]bool{
	".go": true, ".md": true, ".txt": true, ".json": true, ".yml": true, ".yaml": true, ".html": true, ".htm": true, ".css": true, ".js": true,
	".mjs": true, ".cjs": true, ".ts": true, ".sql": true, ".sh": true, ".ps1": true, ".toml": true, ".csv": true, ".xml": true, ".svg": true,
	".mod": true, ".sum": true, ".ini": true, ".cfg": true, ".log": true, ".tsv": true, ".bat": true, ".cmd": true, ".ddl": true,
}

// scanText returns the text of a file's bytes for the scan, and whether the file is text at all. A file that starts with a two-byte byte-order
// mark is decoded from UTF-16; a file with no NUL byte is text whether or not it is valid UTF-8 (the rules are ASCII, so a stray byte only
// splits a word, and the checker also joins the words on either side of it); a file with a NUL byte in its first 8 KiB and no such mark is
// binary (images, fonts, archives). err is set for a file that starts with a mark but is not whole UTF-16, and for a file with a known text
// extension that is not text, so that neither is skipped without a word; it names the path only.
func scanText(path string, b []byte) (text string, isText bool, err error) {
	if len(b) >= 2 && (b[0] == 0xFF && b[1] == 0xFE || b[0] == 0xFE && b[1] == 0xFF) {
		body := b[2:]
		if len(body)%2 != 0 {
			return "", false, fmt.Errorf("%s starts with a UTF-16 byte-order mark but is not whole UTF-16 text", path)
		}
		u := make([]uint16, len(body)/2)
		for i := range u {
			if b[0] == 0xFF {
				u[i] = uint16(body[2*i]) | uint16(body[2*i+1])<<8
			} else {
				u[i] = uint16(body[2*i])<<8 | uint16(body[2*i+1])
			}
		}
		return string(utf16.Decode(u)), true, nil
	}
	head := b
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.Contains(head, []byte{0}) {
		if textExtensions[strings.ToLower(filepath.Ext(path))] {
			return "", false, fmt.Errorf("%s has a text extension but holds NUL bytes and no UTF-16 byte-order mark, so it cannot be scanned", path)
		}
		return "", false, nil
	}
	return string(b), true, nil
}

// No tracked file of the repository names a reserved word or a personal profile path, in its text or in its path: docs, code and comments,
// test names and fixtures, web files, workflows, issue and pull request templates, labels and changelogs. Any file that is text is read,
// whatever its extension (CODEOWNERS and LICENSE have none), so a new kind of file is covered without a change here.
func TestNoReservedWordIsInThePublicRepository(t *testing.T) {
	root := filepath.Join("..", "..")
	c, err := New(os.Getenv("PUBLIC_TEXT_EXTRA_DIGESTS"), strings.TrimSpace(os.Getenv("PUBLIC_TEXT_DIGEST_KEY")))
	if err != nil {
		t.Fatal(err) // a list with a keyed entry and no key must fail this test, never shrink it
	}
	checked := 0
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == ".git" { // a worktree's pointer file holds the checkout's own path, which is not tracked
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		for _, h := range c.Check(rel) {
			t.Errorf("the path %s breaks the public text rule (%s); the report names the rule, never the text", rel, h.Kind)
		}
		if info, err := d.Info(); err != nil || info.Size() > 8<<20 {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		text, isText, err := scanText(rel, b)
		if err != nil {
			t.Error(err) // a known text file that cannot be read as text fails the scan; the message names the path only
			return nil
		}
		if !isText {
			return nil
		}
		checked++
		for _, h := range c.Check(text) {
			t.Errorf("%s:%d breaks the public text rule (%s); the report names the rule, never the text", rel, h.Line, h.Kind)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 100 {
		t.Fatalf("only %d files were checked; the walk is wrong", checked)
	}
}

// The workflow that runs the check on issue and pull request text must exist and name the events that matter, so it cannot be dropped by accident.
func TestThePublicTextWorkflowCoversIssuesPullRequestsAndComments(t *testing.T) {
	for _, file := range []string{"public-text.yml", "public-text-discussion.yml"} {
		s := readWorkflow(t, file)
		for _, want := range []string{"edited", "./cmd/publictextcheck"} {
			if !strings.Contains(s, want) {
				t.Errorf("%s does not mention %q", file, want)
			}
		}
		if strings.Contains(s, "pull_request_target") {
			t.Errorf("%s must not use pull_request_target: it would run with a write token over text from a fork", file)
		}
		for _, bad := range []string{"github.event.issue.title", "github.event.issue.body", "github.event.comment.body", "github.event.review.body", "github.event.pull_request.title", "github.event.pull_request.body", "github.event.pull_request.head.ref", "github.head_ref"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s must read the event from the payload file, never interpolate %s into a step", file, bad)
			}
		}
	}
	// Between them the two workflows still cover every event the check covered before the split (#701).
	all := readWorkflow(t, "public-text.yml") + readWorkflow(t, "public-text-discussion.yml")
	for _, want := range []string{"issues:", "issue_comment:", "pull_request:", "pull_request_review:", "pull_request_review_comment:"} {
		if !strings.Contains(all, "\n  "+want+"\n") {
			t.Errorf("no public-text workflow runs on %q", want)
		}
	}
}

// Two check runs with one name on one head commit: the newest decides (and GitHub's documentation warns that one job name in several
// workflows gives ambiguous results). A review run checks less than a pull request run, so it must never report under the name of the
// required check, not even as a skipped job (#701). The required check "public-text" belongs to the workflow that runs on the
// pull_request event and on nothing else, and no other job or workflow in the repository may use that name.
func TestThePublicTextCheckNameBelongsToThePullRequestWorkflowAlone(t *testing.T) {
	pr := readWorkflow(t, "public-text.yml")
	if got := workflowEvents(pr); len(got) != 1 || got[0] != "pull_request" {
		t.Errorf("public-text.yml must run on the pull_request event only, it runs on %v", got)
	}
	if got := workflowJobNames(pr); len(got) != 1 || got[0] != "public-text" {
		t.Errorf("public-text.yml must hold one job named public-text, it holds %v", got)
	}
	if strings.Contains(pr, "\n        if:") || strings.Contains(pr, "\n    if:") {
		t.Error("public-text.yml must not skip a step or the job on a condition: every run of the required check checks the same things")
	}
	if !strings.Contains(pr, "-commits") {
		t.Error("public-text.yml must check the commit messages of the pull request")
	}

	disc := readWorkflow(t, "public-text-discussion.yml")
	for _, e := range workflowEvents(disc) {
		if e == "pull_request" {
			t.Error("public-text-discussion.yml must not run on the pull_request event: that is the required check's event")
		}
	}
	if got := workflowJobNames(disc); len(got) != 1 || got[0] != "public-text-discussion" {
		t.Errorf("public-text-discussion.yml must hold one job named public-text-discussion, it holds %v", got)
	}

	files, err := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "*.yml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflow files found: %v", err)
	}
	for _, f := range files {
		base := filepath.Base(f)
		if base == "public-text.yml" {
			continue
		}
		s := readWorkflow(t, base)
		for _, n := range workflowJobNames(s) {
			if n == "public-text" {
				t.Errorf("%s has a job named public-text: that name is the required check of public-text.yml alone", base)
			}
		}
	}
}

func readWorkflow(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// workflowEvents lists the event names under the top-level "on:" key of a workflow (block style, two-space indent, as the repository writes them).
func workflowEvents(s string) []string {
	var out []string
	in := false
	for _, line := range strings.Split(s, "\n") {
		switch {
		case line == "on:":
			in = true
		case in && strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") && strings.HasSuffix(line, ":"):
			out = append(out, strings.TrimSuffix(strings.TrimSpace(line), ":"))
		case in && line != "" && !strings.HasPrefix(line, " "):
			in = false
		}
	}
	return out
}

// workflowJobNames lists the "name:" of every job (the line indented four spaces right under a job id), or the job id when it has none.
func workflowJobNames(s string) []string {
	var out []string
	in := false
	id := ""
	named := false
	flush := func() {
		if id != "" && !named {
			out = append(out, id)
		}
	}
	for _, line := range strings.Split(s, "\n") {
		switch {
		case line == "jobs:":
			in = true
		case in && line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#"):
			flush()
			in, id = false, ""
		case in && strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") && strings.HasSuffix(line, ":"):
			flush()
			id, named = strings.TrimSuffix(strings.TrimSpace(line), ":"), false
		case in && strings.HasPrefix(line, "    name:"):
			named = true
			out = append(out, strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "    name:")), `"'`))
		}
	}
	flush()
	return out
}

func TestPhrasesOfUpToFourWordsAndTheTextIsKeptAsWritten(t *testing.T) {
	c := NewWithDigests(Digest("Alpha", "beta", "gamma", "delta"))
	h := c.Check("so Alpha Beta, gamma  delta here") // punctuation and spaces between the words do not hide a phrase
	if len(h) != 1 || h[0].Text != "Alpha Beta gamma delta" {
		t.Fatalf("hits = %+v, want the four-word phrase as written", h)
	}
	if len(c.Check("alpha beta gamma")) != 0 || len(c.Check("beta gamma delta")) != 0 {
		t.Error("a part of the phrase must not be a hit")
	}
}

// with writes s with the placeholder # replaced by the character of that code point (the file holds no invisible character itself).
func with(s string, cp rune) string { return strings.ReplaceAll(s, "#", string(cp)) }

// A hyphenated reserved name is found when it is written with a part added, with a space, with markup, with another dash or with a hidden
// character in it (#689). The fixture name is made up; the entry is the digest of "zor-blax".
func TestAHyphenatedNameIsFoundInEveryWayItIsWritten(t *testing.T) {
	c := NewWithDigests(Digest("zor-blax"))
	for _, s := range []string{
		"zor-blax",
		"fix/zor-blax-crash",                     // a part added after
		"feature/new-zor-blax",                   // a part added before
		"zor-blax-notes.md", "zor_blax_notes.md", // file names
		"zor blax",
		"**zor**-blax", "zor-**blax**", "_zor_ blax", "`zor` `blax`",
		"zor_blax",
		"zor\nblax", "zor\r\nblax", // a line break where the hyphen was
		"ZOR-Blax", "Zor Blax's notes",
	} {
		if len(c.Check(s)) == 0 {
			t.Errorf("Check(%q) found nothing", s)
		}
	}
	for _, cp := range []rune{
		0x2010, 0x2011, 0x2013, 0x2014, 0x2212, 0xFE63, 0xFF0D, // dashes, the minus sign, the full-width hyphen
		0x200B, 0x200D, 0x00AD, 0xFEFF, 0x202E, 0x2060, // zero-width characters, the soft hyphen, the byte-order mark, a direction mark
	} {
		for _, form := range []string{"zor#blax", "zor#-blax", "zor-#blax", "fix/zor#blax-crash"} {
			if s := with(form, cp); len(c.Check(s)) == 0 {
				t.Errorf("Check(%q) found nothing", s)
			}
		}
	}
	if s := "zo" + string(rune(0x0301)) + "r-blax"; len(c.Check(s)) == 0 { // a combining mark inside a letter
		t.Errorf("Check(%q) found nothing", s)
	}
	if s := string([]rune{0xFF5A, 0xFF4F, 0xFF52}) + "-blax"; len(c.Check(s)) == 0 { // full-width letters
		t.Errorf("Check(%q) found nothing", s)
	}
	for _, s := range []string{"zor", "blax", "zor-bla", "zorro-blax", "zor blaxes", "azor-blax", "zor-blaxes", "zor and blax", "zor, then blax", "x zor"} {
		if h := c.Check(s); len(h) != 0 {
			t.Errorf("Check(%q) = %+v, want none", s, h)
		}
	}
}

// A reserved single word is found when it is written in parts (#689): a hyphen, an underscore, a space or markup inside it.
func TestASingleWordIsFoundWhenWrittenInParts(t *testing.T) {
	c := NewWithDigests(Digest(fixtureWord))
	for _, s := range []string{"zor-blax", "zor_blax", "zor blax", "**zor**blax", "zor\x80blax", "a-zor-blax-b", "zorb-lax", "zorbl_ax"} {
		if len(c.Check(s)) == 0 {
			t.Errorf("Check(%q) found nothing", s)
		}
	}
	if len(c.Check("zorbla xx")) != 0 || len(c.Check("zorb")) != 0 {
		t.Error("words that do not make the word are not a hit")
	}
}

// A phrase is found over a line break, LF or CRLF, and the hit is on the line of its first word (#702).
func TestAPhraseIsFoundOverALineBreak(t *testing.T) {
	c := NewWithDigests(Digest("two", "parts"), Digest("Alpha", "beta", "gamma", "delta"))
	for _, s := range []string{"two\nparts", "two\r\nparts", "two\n\nparts", "wrapped at fixed width, two\nparts of it", "Alpha beta\r\ngamma\ndelta", "Alpha\nbeta gamma delta"} {
		h := c.Check(s)
		if len(h) != 1 || h[0].Kind != KindReserved {
			t.Errorf("Check(%q) = %+v, want one reserved phrase", s, h)
		}
	}
	h := c.Check("a\nb\nc two\r\nparts\nd")
	if len(h) != 1 || h[0].Line != 3 {
		t.Errorf("hits = %+v, want one on line 3, the line of the first word", h)
	}
	if h := c.Check("two\nother parts"); len(h) != 0 {
		t.Errorf("hits = %+v, want none", h)
	}
}

func TestFoldKeepsLineEndsAndFoldsHiddenForms(t *testing.T) {
	in := "a" + string(rune(0x200B)) + "b" + string(rune(0x2013)) + "c" + string(rune(0x2212)) + "d\n" + string([]rune{0xFF21, 0xFF11}) + "\r\n\te" + string(rune(0x0301))
	if got, want := fold(in, " "), "a b-c-d\nA1\r\n\te"; got != want {
		t.Errorf("fold(in, \" \") = %q, want %q", got, want)
	}
	if got, want := fold(in, ""), "ab-c-d\nA1\r\n\te"; got != want {
		t.Errorf("fold(in, \"\") = %q, want %q", got, want)
	}
}

// A hidden character inside the folder name or the account name does not break the path rule.
func TestAHiddenCharacterDoesNotHideAProfilePath(t *testing.T) {
	for _, s := range []string{`C:\Us#ers@\jdoe\x`, `/ho#me@/jdoe/x`, `C:\Users@\jd#oe\x`, `/c/Users@/jdoe#/x`} {
		s = strings.ReplaceAll(s, "@", "") // the marker keeps this file from containing a profile path itself
		s = with(s, 0x200B)
		if h := NewWithDigests().Check(s); len(h) != 1 || h[0].Kind != KindProfilePath {
			t.Errorf("Check(%q) = %+v, want one profile path", s, h)
		}
	}
}

// utf16Of encodes s as UTF-16 with a byte-order mark, little-endian (what an older Windows shell redirect writes) or big-endian.
func utf16Of(s string, bigEndian bool) []byte {
	out := []byte{0xFF, 0xFE}
	if bigEndian {
		out = []byte{0xFE, 0xFF}
	}
	for _, u := range utf16.Encode([]rune(s)) {
		if bigEndian {
			out = append(out, byte(u>>8), byte(u))
		} else {
			out = append(out, byte(u), byte(u>>8))
		}
	}
	return out
}

// The file scan reads a file in a two-byte encoding and a file with one stray byte, and fails for a text file it cannot read (#703).
func TestTheFileScanReadsWhatItUsedToSkip(t *testing.T) {
	c := fixtureChecker()
	line := "a log line with " + fixtureWord + " in it\n"
	for name, b := range map[string][]byte{
		"x.txt (UTF-16LE with a mark)": utf16Of(line, false),
		"x.log (UTF-16BE with a mark)": utf16Of(line, true),
		"x.md (a stray byte)":          []byte("caf\xe9 " + line),
		"x.go (a stray byte inside)":   []byte("zor\x80blax and " + line),
		"x (UTF-8 with a mark)":        append([]byte{0xEF, 0xBB, 0xBF}, line...),
	} {
		path := name[:strings.Index(name, " ")]
		text, isText, err := scanText(path, b)
		if err != nil || !isText {
			t.Errorf("%s: scanText = (%v, %v), want text", name, isText, err)
			continue
		}
		if len(c.Check(text)) == 0 {
			t.Errorf("%s: the reserved word was not found", name)
		}
	}
	// a UTF-16 file whose text is a path under a profile is found too
	p := strings.ReplaceAll(`C:\Users@\jdoe\x`, "@", "")
	if text, ok, err := scanText("x.txt", utf16Of(p, false)); err != nil || !ok || len(c.Check(text)) != 1 {
		t.Errorf("a profile path in a UTF-16 file was not found (%v, %v)", ok, err)
	}
}

func TestTheFileScanFailsForATextFileItCannotReadAndSkipsBinary(t *testing.T) {
	nul := []byte("abc\x00def")
	for _, path := range []string{"notes.txt", "NOTES.MD", "a/b/data.json", "w.yml", "x.go"} {
		if _, _, err := scanText(path, nul); err == nil {
			t.Errorf("%s: a text file with NUL bytes and no mark must fail the scan", path)
		} else if strings.Contains(err.Error(), "abc") {
			t.Errorf("%s: the error must name the path, not the content: %v", path, err)
		}
	}
	for _, path := range []string{"a.png", "font.woff2", "x.zip", "LICENSE.bin", "noextension"} {
		if _, isText, err := scanText(path, nul); err != nil || isText {
			t.Errorf("%s: binary file = (%v, %v), want skipped without error", path, isText, err)
		}
	}
	if _, _, err := scanText("x.txt", []byte{0xFF, 0xFE, 'a'}); err == nil {
		t.Error("a UTF-16 mark with an odd number of bytes after it must fail the scan")
	}
}

// The text a stranger can write must never reach a shell or an expression: every ${{ }} in a public-text workflow holds a secret, a number,
// an id or a commit id, and nothing else. The comparison is exact, so a new expression (a title, a body, a ref name, a commit message) fails
// until it is reviewed and added here on purpose (#704).
func TestPublicTextWorkflowsInterpolateOnlyNumbersIdsAndShas(t *testing.T) {
	allowed := map[string]bool{
		"secrets.PUBLIC_TEXT_EXTRA_DIGESTS":  true,
		"secrets.PUBLIC_TEXT_DIGEST_KEY":     true,
		"github.event.pull_request.number":   true,
		"github.event.pull_request.base.sha": true,
		"github.event.pull_request.head.sha": true,
		"github.event.before":                true,
		"github.sha":                         true,
		"github.run_id":                      true,
		"github.event_name":                  true,
		"github.event.issue.number":          true,
		"github.event.release.id":            true,
		"github.event.comment.id":            true,
		"github.event.review.id":             true,
		"github.event.issue.number || github.event.pull_request.number || github.event.release.id || github.run_id": true,
		"github.event.comment.id || github.event.review.id || '0'":                                                  true,
	}
	files, err := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "public-text*.yml"))
	if err != nil || len(files) < 3 {
		t.Fatalf("expected at least the three public-text workflows, found %v (%v)", files, err)
	}
	for _, f := range files {
		s := readWorkflow(t, filepath.Base(f))
		for rest := s; ; {
			i := strings.Index(rest, "${{")
			if i < 0 {
				break
			}
			rest = rest[i+3:]
			j := strings.Index(rest, "}}")
			if j < 0 {
				t.Errorf("%s: an unclosed expression", filepath.Base(f))
				break
			}
			if e := strings.TrimSpace(rest[:j]); !allowed[e] {
				t.Errorf("%s interpolates %q: only numbers, ids, commit ids and the digest secret may reach a workflow expression", filepath.Base(f), e)
			}
			rest = rest[j+2:]
		}
		if !strings.Contains(s, "\npermissions:\n  contents: read\n") {
			t.Errorf("%s must hold the read-only token (permissions: contents: read)", filepath.Base(f))
		}
	}
}

// The surfaces added by #704 stay covered: a release and a created branch or tag run in the discussion workflow, and the
// commit messages of a push to main run in their own workflow whose check is not the required one.
func TestPublicTextCoversCommitCommentsReleasesCreatesAndPushes(t *testing.T) {
	disc := readWorkflow(t, "public-text-discussion.yml")
	got := strings.Join(workflowEvents(disc), " ")
	for _, want := range []string{"release", "create"} {
		if !strings.Contains(" "+got+" ", " "+want+" ") {
			t.Errorf("public-text-discussion.yml does not run on %q (it runs on %s)", want, got)
		}
	}
	// A comment on a commit has no workflow trigger: GitHub refuses a file that names one, and the whole workflow stops for every event.
	if strings.Contains(" "+got+" ", " commit_comment ") {
		t.Error("public-text-discussion.yml must not name commit_comment: it is not a workflow trigger and GitHub refuses the file")
	}
	// A published release also fires created, so listing created only runs the check twice.
	if !strings.Contains(disc, "\n  release:\n    types: [published, edited]\n") {
		t.Error("public-text-discussion.yml must run on release types published and edited only")
	}
	push := readWorkflow(t, "public-text-push.yml")
	if ev := workflowEvents(push); len(ev) != 1 || ev[0] != "push" {
		t.Errorf("public-text-push.yml must run on the push event only, it runs on %v", ev)
	}
	if !strings.Contains(push, "\n    branches: [main]\n") {
		t.Error("public-text-push.yml must run on pushes to main")
	}
	if n := workflowJobNames(push); len(n) != 1 || n[0] != "public-text-push" {
		t.Errorf("public-text-push.yml must hold one job named public-text-push, it holds %v", n)
	}
	for _, want := range []string{"fetch-depth: 0", "-commits", "./cmd/publictextcheck", "BEFORE_SHA", "HEAD_SHA"} {
		if !strings.Contains(push, want) {
			t.Errorf("public-text-push.yml does not mention %q", want)
		}
	}
	for _, f := range []string{"public-text.yml", "public-text-discussion.yml", "public-text-push.yml"} {
		s := readWorkflow(t, f)
		for _, bad := range []string{"github.event.release.name", "github.event.release.body", "github.event.release.tag_name", "github.event.comment.body", "github.event.ref", "github.ref_name", "github.ref}", "github.event.head_commit", "github.event.commits"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s must not interpolate %s into a step: text written by a stranger is read from the payload file or from git", f, bad)
			}
		}
	}
}

// The page that explains the check must keep naming every workflow, every check name and the two switches an operator uses, so a workflow
// added or renamed without the page fails here (#653).
func TestThePublicTextPageNamesEveryWorkflowAndCheck(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "public-text-check.md"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	files, err := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "public-text*.yml"))
	if err != nil || len(files) < 3 {
		t.Fatalf("expected at least the three public-text workflows, found %v (%v)", files, err)
	}
	for _, f := range files {
		base := filepath.Base(f)
		if !strings.Contains(page, "`"+base+"`") {
			t.Errorf("docs/public-text-check.md does not name the workflow %s", base)
		}
		for _, n := range workflowJobNames(readWorkflow(t, base)) {
			if !strings.Contains(page, "`"+n+"`") {
				t.Errorf("docs/public-text-check.md does not name the check %s", n)
			}
		}
	}
	for _, want := range []string{"PUBLIC_TEXT_EXTRA_DIGESTS", "-items", "-digest", "-show", "permissions: contents: read", "pull_request_target"} {
		if !strings.Contains(page, want) {
			t.Errorf("docs/public-text-check.md does not mention %q", want)
		}
	}
}

// The name of the offline extraction tool is private (#1439). The built-in list must refuse it in every way it is written; the name is
// assembled from parts so that this file does not spell it either.
func TestBuiltInListRefusesTheExtractionToolName(t *testing.T) {
	name := reverse("daerkap")
	c := mustNew(t, "", "")
	for _, s := range []string{
		name,
		"read with " + strings.ToUpper(name[:1]) + name[1:3] + strings.ToUpper(name[3:4]) + name[4:] + " from the installed client",
		"`" + name + " dumpassets`",
		"the dumps of " + strings.ToUpper(name),
		name[:3] + " " + name[3:],
	} {
		if len(c.Check(s)) == 0 {
			t.Errorf("Check(%q) found nothing", s)
		}
	}
	if len(c.Check("an offline extraction tool")) != 0 {
		t.Error("the generic wording must not be a hit")
	}
}

// reverse spells a word backwards, so a test can hold a reserved word without the file spelling it (a split literal is still found by the scan).
func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
