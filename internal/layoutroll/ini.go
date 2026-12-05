// Package layoutroll changes which Deep Desert layout the single-player game loads, by writing the game's own layout setting into the user's Game.ini (#1141).
//
// The layout is not in the save. The game picks it at launch from the line m_WorldLayoutsPerWorld=(... WorldLayoutIndexInSingleplayer=<n> ...) of its own DefaultGame.ini, and the
// same whole line in the user's Saved\Config\Windows\Game.ini overrides it. This package only edits that one number in that one line of that one file, after a backup, and never
// while the game is running. It never adds the line: a Game.ini without it is refused with a message that says how to get it in (#1166). It does not read or write a save.
//
// ini.go holds the pure part: finding the line and changing the number. roll.go holds the part that touches files.
package layoutroll

import (
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"math/big"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	// Section and Key are where the game's layout setting lives in an ini file.
	Section = "/Script/DuneSandbox.WorldLayoutSubsystem"
	Key     = "m_WorldLayoutsPerWorld"
	// MinIndex and MaxIndex are the layouts a roll may pick: 0 to 11, the ones measured to work. Indexes 15 to 17 are QA or special layouts and stay out; 12 to 14 were not measured.
	MinIndex = 0
	MaxIndex = 11
	// DefaultIndex is the layout the game's own DefaultGame.ini names (measured in the game): the layout in use when Game.ini holds no line of its own.
	DefaultIndex = 11
)

// lineTemplate is the whole line, as the game's DefaultGame.ini has it (the list of every layout's data and the index in the last place), with DefaultIndex as the number. It is
// never written into Game.ini (#1166): it is only counted, to say how many layouts the game lists when Game.ini has no line (knownLayouts). It was read from the game as measured on
// 2026-10-27; a game update that changes the list of layouts makes it stale, which is why nothing is written from it and a line that is already in Game.ini is only ever edited in its one number.
//
//go:embed worldlayouts-line.txt
var lineTemplate string

// indexPattern finds the number in the value of the line. Spaces around the "=" are tolerated.
var indexPattern = regexp.MustCompile(`(WorldLayoutIndexInSingleplayer\s*=\s*)(-?[0-9]+)`)

// iniLine is one line of the file: its text without the line end, and the line end ("\r\n", "\n" or "" for a last line without one).
type iniLine struct{ text, eol string }

func splitLines(text string) []iniLine {
	var out []iniLine
	for len(text) > 0 {
		i := strings.IndexByte(text, '\n')
		if i < 0 {
			out = append(out, iniLine{text: text})
			break
		}
		line, eol := text[:i], "\n"
		if strings.HasSuffix(line, "\r") {
			line, eol = line[:len(line)-1], "\r\n"
		}
		out = append(out, iniLine{line, eol})
		text = text[i+1:]
	}
	return out
}

func joinLines(ls []iniLine) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(l.text)
		b.WriteString(l.eol)
	}
	return b.String()
}

// sectionName returns the name when the line is a section header ("[name]"), else ok is false.
func sectionName(line string) (string, bool) {
	t := strings.TrimSpace(line)
	if len(t) >= 2 && t[0] == '[' && t[len(t)-1] == ']' {
		return t[1 : len(t)-1], true
	}
	return "", false
}

// keyOf returns the key and the value of a "key=value" line; ok is false for a blank line, a comment, a header or a line with no "=".
func keyOf(line string) (key, value string, ok bool) {
	t := strings.TrimSpace(line)
	if t == "" || t[0] == ';' || t[0] == '#' || t[0] == '[' {
		return "", "", false
	}
	i := strings.IndexByte(t, '=')
	if i < 0 {
		return "", "", false
	}
	return strings.TrimSpace(t[:i]), t[i+1:], true
}

// found is where the layout line is in a parsed file.
type found struct {
	at      int // index of the layout line; -1 when there is none
	header  int // index of the first header of the section; -1 when the section is not there
	section bool
}

// find looks for the layout line inside the layout section (a section may be written more than once; the same key under another section is not this setting and is left alone).
// A key that is written more than once in the section, or with an ini operator in front of it (+, -, . or !), is a form this package does not know how to edit: an error, and nothing is changed.
func find(ls []iniLine) (found, error) {
	f := found{at: -1, header: -1}
	in := false
	for i, l := range ls {
		if name, ok := sectionName(l.text); ok {
			in = strings.EqualFold(name, Section)
			if in && f.header < 0 {
				f.header = i
			}
			continue
		}
		if !in {
			continue
		}
		k, _, ok := keyOf(l.text)
		if !ok {
			continue
		}
		bare := strings.TrimLeft(k, "+-.!")
		if !strings.EqualFold(bare, Key) {
			continue
		}
		if bare != k {
			return f, fmt.Errorf("the line for %s in Game.ini starts with an ini operator (%q); this form is not edited", Key, k[:len(k)-len(bare)])
		}
		if f.at >= 0 {
			return f, fmt.Errorf("the file Game.ini has %s more than once in [%s]; it is not clear which one the game uses, so nothing is changed", Key, Section)
		}
		f.at = i
	}
	f.section = f.header >= 0
	return f, nil
}

// CurrentIndex reads the layout number that Game.ini sets. present is false when the file has no line for it (the game then uses DefaultIndex). An error means the line is there
// but is not in a form that can be read or edited safely.
func CurrentIndex(text string) (idx int, present bool, err error) {
	ls := splitLines(text)
	f, err := find(ls)
	if err != nil {
		return 0, false, err
	}
	if f.at < 0 {
		return DefaultIndex, false, nil
	}
	_, v, _ := keyOf(ls[f.at].text)
	m := indexPattern.FindAllStringSubmatch(v, -1)
	if len(m) != 1 {
		return 0, true, fmt.Errorf("the %s line in Game.ini does not hold WorldLayoutIndexInSingleplayer exactly once; nothing is changed", Key)
	}
	n, err := strconv.Atoi(m[0][2])
	if err != nil {
		return 0, true, fmt.Errorf("the layout number in Game.ini is not a number this program reads: %v", err)
	}
	return n, true, nil
}

// errNoLine is the refusal when Game.ini has no layout line (#1166). The program never adds the line: the built-in copy of it can be stale after a game update and would then override the
// game's new list of layouts for every world. The text says what is missing and where the help page tells how to get it in.
var errNoLine = errors.New("the file Game.ini has no " + Key + " line, and this program does not add it. The line has to be in Game.ini already: it is the game's own layout setting, and it is in Game.ini " +
	"after the layout has been changed by hand once. The program then only changes the one number in it. Otherwise copy the line from the game's own default layout setting " +
	"into Game.ini under [" + Section + "]. See \"The line in Game.ini\" in docs/help/deep-desert-layout-roll.md")

// SetIndex returns text with the layout number set to idx (0 to 11). Everything else in the text stays byte for byte as it was: only the digits of the number in the line change. A text with
// no layout line is an error (errNoLine) and nothing is returned: the line is never added.
func SetIndex(text string, idx int) (string, error) {
	if idx < MinIndex || idx > MaxIndex {
		return "", fmt.Errorf("layout %d is outside %d to %d", idx, MinIndex, MaxIndex)
	}
	ls := splitLines(text)
	f, err := find(ls)
	if err != nil {
		return "", err
	}
	if f.at < 0 {
		return "", errNoLine
	}
	key, v, _ := keyOf(ls[f.at].text)
	if m := indexPattern.FindAllStringSubmatchIndex(v, -1); len(m) != 1 {
		return "", fmt.Errorf("the %s line in Game.ini does not hold WorldLayoutIndexInSingleplayer exactly once; nothing is changed", key)
	}
	// replace the digits inside the original line text, so spacing and everything else stays as written
	line := ls[f.at].text
	eq := strings.IndexByte(line, '=')
	head, rest := line[:eq+1], line[eq+1:]
	loc := indexPattern.FindStringSubmatchIndex(rest)
	ls[f.at].text = head + rest[:loc[4]] + strconv.Itoa(idx) + rest[loc[5]:]
	return joinLines(ls), nil
}

// Pick chooses the layout of a roll: one of the vetted layouts (#1219), never the current one and never one outside 0 to 11. intn is the random source (intn(n) is in [0, n)); a test passes
// its own. It is an error when the vetted list has no layout left to pick.
func Pick(current int, vetted []int, intn func(n int) int) (int, error) {
	var cand []int
	seen := map[int]bool{}
	for _, i := range vetted {
		if i >= MinIndex && i <= MaxIndex && i != current && !seen[i] {
			seen[i] = true
			cand = append(cand, i)
		}
	}
	sort.Ints(cand)
	if len(cand) == 0 {
		return 0, fmt.Errorf("no vetted layout is left to pick (the layout set now, %d, is never picked)", current)
	}
	p := intn(len(cand))
	if p < 0 || p >= len(cand) { // a broken source never gives a number outside the list
		p = 0
	}
	return cand[p], nil
}

// randomIntn is the random source of a real roll. A source that fails gives -1, which Pick turns into the first candidate: a vetted layout, never a write outside 0 to 11.
func randomIntn(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return -1
	}
	return int(v.Int64())
}

// CurrentLayout is the layout the game is set to load, read from the Game.ini in dir, for the Saved map's Deep Desert picture (#1551). It is a read only: it takes no lock and writes nothing. known is
// false when the layout cannot be told: no folder, no Game.ini, a Game.ini that is not plain 8-bit text, no layout line in it (the game then uses its own default, which the Saved map does not assume), a
// line that cannot be read, or a number that is not one of the layouts 0 to 11. The Saved map then shows no picture of the Deep Desert, never one of another week's terrain.
func CurrentLayout(dir string) (idx int, known bool) {
	if dir == "" {
		return 0, false
	}
	text, existed, _, err := readIni(filepath.Join(dir, FileName))
	if err != nil || !existed {
		return 0, false
	}
	idx, present, err := CurrentIndex(text)
	if err != nil || !present || idx < MinIndex || idx > MaxIndex {
		return 0, false
	}
	return idx, true
}
