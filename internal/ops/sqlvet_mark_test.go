package ops

import "testing"

// The console check reads a table name as SQLite does: an invisible character at the start of a name does not make another name.
var invisibleMark = string([]byte{0xEF, 0xBB, 0xBF})

func TestTheConsoleChecksTheLockedTablesWhateverInvisibleCharacterStartsTheName(t *testing.T) {
	for name := range lockedTables {
		for _, q := range []string{
			"update " + invisibleMark + name + " set a=1",
			"insert into " + invisibleMark + name + "(a) values (1)",
			"insert into main." + invisibleMark + name + "(a) values (1)",
			"delete from " + invisibleMark + name,
			"with v(n) as (select 1) insert into " + invisibleMark + name + "(a) select n from v",
			"replace into " + invisibleMark + name + "(a) values (1)",
			invisibleMark + "update " + name + " set a=1",
		} {
			if err := vetWrite(q); err == nil {
				t.Errorf("%q should be refused as a write to %s", q, name)
			}
		}
	}
	// the same statements without the mark are refused, and a statement on another table is not
	if err := vetWrite("update " + invisibleMark + "items set stack_size=1 where id=1"); err != nil {
		t.Errorf("an ordinary table with the mark in front is allowed: %v", err)
	}
}

func TestTheConsoleChecksForbiddenNamesWhateverInvisibleCharacterStartsTheName(t *testing.T) {
	for _, q := range []string{
		"select " + invisibleMark + "load_extension('x')",
		"select " + invisibleMark + "zeroblob(10)",
		"select * from " + invisibleMark + "pragma_table_xinfo('items') x, " + invisibleMark + "pragma_user_version",
		"select * from " + invisibleMark + "sqlite_sequence",
	} {
		if err := vetRead(q); err == nil {
			t.Errorf("%q should be refused", q)
		}
	}
	// a mark inside a word is part of it, as in SQLite: this is another name
	if err := vetWrite("update accounts" + invisibleMark + " set a=1"); err != nil {
		t.Errorf("a name with the mark inside is another name: %v", err)
	}
}
