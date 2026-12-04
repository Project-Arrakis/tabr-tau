package save

import (
	"errors"
	"strings"
)

// The layout guard (layoutguard.go) has to know which tables a statement creates rows in. It reads the statement the way SQLite does, as tokens, not as text: comments are
// dropped, string literals and quoted names are single tokens (so a word inside them is not a keyword and a keyword inside them is not seen), a statement ends at a semicolon
// outside those, and a WITH clause is stepped over to the verb it leads into. A statement that cannot be read this way, or whose verb the guard does not know, is not guessed
// at: the guard refuses it (errUnclassified), because a write it cannot place could be a write into a table whose layout it must check.

// errUnclassified says a statement could not be read well enough to tell which tables it writes.
var errUnclassified = errors.New("the statement could not be classified")

type sqlTokKind byte

const (
	tokWord  sqlTokKind = 'w' // an unquoted word, in lower case (SQLite folds the case of ASCII letters only, and so does this)
	tokQuote sqlTokKind = 'q' // a name in "", ``, or [], with its quotes taken off
	tokStr   sqlTokKind = 's' // a string literal, quotes taken off (SQLite accepts one where a table name is expected)
	tokPunct sqlTokKind = 'p' // one other character
)

type sqlTok struct {
	kind sqlTokKind
	text string
}

func (t sqlTok) isWord(w string) bool  { return t.kind == tokWord && t.text == w }
func (t sqlTok) isPunct(c string) bool { return t.kind == tokPunct && t.text == c }

// isName says whether a token can stand where SQLite expects the name of a table: a word, a quoted name, or a string literal.
func (t sqlTok) isName() bool { return t.kind == tokWord || t.kind == tokQuote || t.kind == tokStr }

func isSQLSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }

// isSQLWordByte is what SQLite takes as part of an unquoted word: letters, digits, underscore, dollar sign, and every byte of a multi-byte character.
func isSQLWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// scanSQL splits q into statements of tokens. ok is false when q has a character or an unfinished quote that SQLite would not read as the tokens seen here (a NUL byte ends the
// text for SQLite's C interface; an unfinished quote is an error there): the caller must then refuse the statement.
func scanSQL(q string) (stmts [][]sqlTok, ok bool) {
	var cur []sqlTok
	flush := func() {
		if len(cur) > 0 {
			stmts = append(stmts, cur)
			cur = nil
		}
	}
	n := len(q)
	for i := 0; i < n; {
		c := q[i]
		switch {
		case c == 0:
			return nil, false
		case isSQLSpace(c):
			i++
		case c == 0xEF && i+2 < n && q[i+1] == 0xBB && q[i+2] == 0xBF:
			// a UTF-8 byte order mark at the start of a token is white space to SQLite (inside a word it stays part of the word, below)
			i += 3
		case (c == ':' || c == '@' || c == '#' || c == '$') && variableHasParen(q, i):
			// SQLite reads a variable that is followed by a parenthesis as one token up to the closing one, quotes and semicolons included; the guard does not follow that
			return nil, false
		case c == '-' && i+1 < n && q[i+1] == '-':
			// a comment to the end of the line (the line feed itself is not part of it)
			j := strings.IndexByte(q[i:], '\n')
			if j < 0 {
				i = n
			} else {
				i += j
			}
		case c == '/' && i+1 < n && q[i+1] == '*':
			// a comment to the closing */, or to the end of the text when it is never closed (SQLite accepts that); comments do not nest
			j := strings.Index(q[i+2:], "*/")
			if j < 0 {
				i = n
			} else {
				i += 2 + j + 2
			}
		case c == '\'' || c == '"' || c == '`':
			text, next, closed := scanQuoted(q, i, c)
			if !closed {
				return nil, false
			}
			kind := tokQuote
			if c == '\'' {
				kind = tokStr
			}
			cur = append(cur, sqlTok{kind, text})
			i = next
		case c == '[':
			j := strings.IndexByte(q[i+1:], ']')
			if j < 0 {
				return nil, false
			}
			cur = append(cur, sqlTok{tokQuote, q[i+1 : i+1+j]})
			i += j + 2
		case c == ';':
			flush()
			i++
		case isSQLWordByte(c):
			j := i
			for j < n && isSQLWordByte(q[j]) {
				j++
			}
			cur = append(cur, sqlTok{tokWord, lowerASCII(q[i:j])})
			i = j
		default:
			cur = append(cur, sqlTok{tokPunct, string(c)})
			i++
		}
	}
	flush()
	return stmts, true
}

// variableHasParen says whether the variable that starts at q[i] (a colon, at sign, hash or dollar sign, then word characters, with :: allowed inside) is followed by a
// parenthesis, which SQLite reads as part of the one token.
func variableHasParen(q string, i int) bool {
	n := 0
	for j := i + 1; j < len(q); j++ {
		switch c := q[j]; {
		case isSQLWordByte(c):
			n++
		case c == '(' && n > 0:
			return true
		case c == ':' && j+1 < len(q) && q[j+1] == ':':
			j++
		default:
			return false
		}
	}
	return false
}

// scanQuoted reads the quoted text that starts at q[i] (the quote is q[i]); a doubled quote inside stands for one quote. It returns the text, where the next token starts, and
// whether the closing quote was found.
func scanQuoted(q string, i int, quote byte) (text string, next int, closed bool) {
	var b strings.Builder
	for j := i + 1; j < len(q); j++ {
		if q[j] != quote {
			b.WriteByte(q[j])
			continue
		}
		if j+1 < len(q) && q[j+1] == quote {
			b.WriteByte(quote)
			j++
			continue
		}
		return b.String(), j + 1, true
	}
	return "", len(q), false
}

// skipWith steps over a WITH clause. i is the index just after the WITH keyword; it returns the index of the verb the clause leads into.
func skipWith(t []sqlTok, i int) (int, bool) {
	if i < len(t) && t[i].isWord("recursive") {
		i++
	}
	for {
		if i >= len(t) || !t[i].isName() {
			return 0, false
		}
		i++
		if i < len(t) && t[i].isPunct("(") { // the column names of the table expression
			var ok bool
			if i, ok = skipParens(t, i); !ok {
				return 0, false
			}
		}
		if i >= len(t) || !t[i].isWord("as") {
			return 0, false
		}
		i++
		if i < len(t) && t[i].isWord("not") {
			i++
		}
		if i < len(t) && t[i].isWord("materialized") {
			i++
		}
		if i >= len(t) || !t[i].isPunct("(") {
			return 0, false
		}
		var ok bool
		if i, ok = skipParens(t, i); !ok {
			return 0, false
		}
		if i < len(t) && t[i].isPunct(",") {
			i++
			continue
		}
		return i, true
	}
}

// skipParens steps over the parenthesis that opens at t[i] and everything up to its closing one; it returns the index after it.
func skipParens(t []sqlTok, i int) (int, bool) {
	depth := 0
	for ; i < len(t); i++ {
		switch {
		case t[i].isPunct("("):
			depth++
		case t[i].isPunct(")"):
			depth--
			if depth == 0 {
				return i + 1, true
			}
		}
	}
	return 0, false
}

// noWriteVerbs are the verbs of statements that create no rows. A WITH clause may lead into the first four only.
var noWriteVerbs = map[string]bool{
	"select": true, "values": true, "update": true, "delete": true,
	"create": true, "drop": true, "alter": true, "pragma": true, "begin": true, "commit": true, "end": true, "rollback": true, "savepoint": true, "release": true,
	"analyze": true, "reindex": true, "vacuum": true,
}

var withVerbs = map[string]bool{"select": true, "values": true, "update": true, "delete": true}

var conflictWords = map[string]bool{"rollback": true, "abort": true, "replace": true, "fail": true, "ignore": true}

// insertedTable returns the table a statement creates rows in, in lower case: "" when it creates none (UPDATE, DELETE, SELECT, DDL, or an INSERT into the temp schema, which
// is not the save). It returns errUnclassified when it cannot tell. The statements that create rows are INSERT, INSERT OR ..., REPLACE, each of them with or without a WITH clause
// in front. UPDATE and DELETE are not row-creating: the guard leaves them alone on purpose (they name the columns they need and fail on a missing one).
func insertedTable(t []sqlTok) (string, error) {
	i := 0
	if len(t) > 0 && t[0].isWord("explain") { // EXPLAIN runs nothing, but it is read like the statement it explains
		i = 1
		if i < len(t) && t[i].isWord("query") {
			i++
			if i >= len(t) || !t[i].isWord("plan") {
				return "", errUnclassified
			}
			i++
		}
	}
	withed := false
	if i < len(t) && t[i].isWord("with") {
		var ok bool
		if i, ok = skipWith(t, i+1); !ok {
			return "", errUnclassified
		}
		withed = true
	}
	if i >= len(t) || t[i].kind != tokWord {
		return "", errUnclassified
	}
	verb := t[i].text
	switch verb {
	case "insert", "replace":
		return insertTarget(t, i)
	}
	allowed := noWriteVerbs[verb]
	if withed {
		allowed = withVerbs[verb] // a WITH clause leads into a SELECT, VALUES, UPDATE or DELETE here (an INSERT or REPLACE was dealt with above)
	}
	if !allowed {
		return "", errUnclassified
	}
	// INSERT is a word SQLite does not take as a name, so one that turns up in a statement read as a SELECT, VALUES, UPDATE or DELETE is not a statement the guard has classified:
	// it is refused rather than left to pass. (A statement of DDL names INSERT as the event of a trigger. The text is split at every semicolon, so the statements of a
	// trigger's body after the first are each read as the statement they are; the first one is part of the CREATE TRIGGER statement and is not read. That is harmless: a trigger makes no
	// rows when it is created, and the rows it makes later are what the schema fingerprint at load is for.)
	if withVerbs[verb] {
		for _, tk := range t[i+1:] {
			if tk.isWord("insert") {
				return "", errUnclassified
			}
		}
	}
	return "", nil
}

// insertTarget reads the table of an INSERT or REPLACE whose verb is at t[i].
func insertTarget(t []sqlTok, i int) (string, error) {
	if t[i].text == "insert" && i+1 < len(t) && t[i+1].isWord("or") {
		if i+2 >= len(t) || t[i+2].kind != tokWord || !conflictWords[t[i+2].text] {
			return "", errUnclassified
		}
		i += 2
	}
	i++
	if i >= len(t) || !t[i].isWord("into") {
		return "", errUnclassified
	}
	i++
	if i >= len(t) || !t[i].isName() {
		return "", errUnclassified
	}
	name := t[i].text
	if i+1 < len(t) && t[i+1].isPunct(".") { // schema.table
		if i+2 >= len(t) || !t[i+2].isName() {
			return "", errUnclassified
		}
		switch schema := lowerASCII(name); schema {
		case "main":
		case "temp":
			return "", nil // the temp schema is not the save
		default:
			return "", errUnclassified // an attached database or a schema this guard does not know
		}
		name = t[i+2].text
	}
	return lowerASCII(name), nil
}

// insertedTables returns the tables the statements of q create rows in (each once, in lower case, in the order they appear), or errUnclassified.
func insertedTables(q string) ([]string, error) {
	stmts, ok := scanSQL(q)
	if !ok {
		return nil, errUnclassified
	}
	var out []string
	seen := map[string]bool{}
	for _, st := range stmts {
		tbl, err := insertedTable(st)
		if err != nil {
			return nil, err
		}
		if tbl != "" && !seen[tbl] {
			seen[tbl] = true
			out = append(out, tbl)
		}
	}
	return out, nil
}
