package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// internal/catalog/recipes.json: every crafting recipe of the game's recipe table (DT_ItemsCraftingRecipes), with what the game says about it, by recipe id (the row name).
//
//	{"build": "...", "read": "...", "categories": ["Essentials", ...],
//	 "recipes": {"<recipe id>": {"outcome": ["<item id>"], "stations": ["<production type>"], "tags": ["<gameplay tag>"], "categories": ["<category id>"], "tree": true}}}
//
//	outcome     the item ids the recipe makes (the row's Outcome map), in the table's order; none for a recipe the table gives no outcome. The item is found in the item tables
//	            without regard to case (the recipe table writes two ids in another case than the item table's row) and the id is written as the item table spells it
//	stations    the production types the recipe can be made at (the row's stations: Personal, Fabricator, MediumOreRefinery, ...)
//	tags        the gameplay tags of the first outcome item (StaticData.ItemTags of its base item row); none when the row has none or no base item table lists the item
//	categories  the crafting categories of the game's personal crafting menu (DA_PersonalCraftingCategoryTree) whose item filter the first outcome item's tags satisfy, in the
//	            order of the menu; none when it is in no category (raw and refined materials, refinery products, retired items)
//	tree        the recipe is a node of the research tree (a TechTreeNodeDataRecipe asset names it)
//
// The category rule is the game's own and not a name rule: each category asset carries an item filter, a gameplay tag query (the tag dictionary and the token stream the
// engine stores a query as), evaluated on the outcome item's tags with the engine's rule that a tag also satisfies its parent tags (a tag "A.B.C" is "A.B" and "A").
//
// The inputs are what the extraction step writes, all read-only dumps of the game's own files:
//
//	recipes     the recipe verb's output: {"rows": n, "readerWarnings": 0, "records": [{"row", "stations", "outcome": [{"item", "amount"}], ...}]} (the recipe table's
//	            Ingredients and Outcome are map properties the plain table dump returns empty)
//	items       the folder of the DT_BaseItems_* table dumps and CDT_BaseItems (a one-element array whose first object has "Rows"; the composite lists its parent tables in order,
//	            and an id that two tables list takes the row of the later one, as the game's composite table does)
//	categories  the folder with DA_PersonalCraftingCategoryTree and the DA_Category_* assets it lists
//	tree        the folder of the research tree node assets (Dune/Systems/TechKnowledge/Data/TechTreeNodes)
//
// Anything the rules cannot read is refused, not guessed.

// Recipe is one entry of the file.
type Recipe struct {
	Outcome    []string `json:"outcome,omitempty"`
	Stations   []string `json:"stations,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Categories []string `json:"categories,omitempty"`
	Tree       bool     `json:"tree,omitempty"`
}

// Result is what Generate returns: the file's bytes and the counts the summary names.
type Result struct {
	JSON                                                         []byte
	Recipes, NoOutcome, OutcomeNotInTables, NoCategory, Multiple int
	InTree, TreeNotInTable                                       int
	Categories                                                   []string
	TagConflicts                                                 []string // ids two tables list with different tags (the later table's row is used)
}

// asset is the part of a dump that is read: a table dump has Rows, an asset dump has Properties.
type asset struct {
	Name       string                     `json:"Name"`
	Type       string                     `json:"Type"`
	Rows       map[string]json.RawMessage `json:"Rows"`
	Properties json.RawMessage            `json:"Properties"`
}

func readDumps(path string) ([]asset, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d []asset
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(d) == 0 {
		return nil, fmt.Errorf("%s: no object in the dump", path)
	}
	return d, nil
}

func readDump(path string) (*asset, error) {
	d, err := readDumps(path)
	if err != nil {
		return nil, err
	}
	// the dump of one asset or table is the first object (the asset dumps of a package may list more after it)
	return &d[0], nil
}

// ---------- the recipe table

type recipeFile struct {
	Rows           int `json:"rows"`
	ReaderWarnings int `json:"readerWarnings"`
	Records        []struct {
		Row      string   `json:"row"`
		Stations []string `json:"stations"`
		Outcome  []struct {
			Item string `json:"item"`
		} `json:"outcome"`
	} `json:"records"`
}

func readRecipes(path string) (*recipeFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f recipeFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if f.ReaderWarnings != 0 {
		return nil, fmt.Errorf("%s: the reader gave %d warnings; a recipe table that was not read cleanly is not used", path, f.ReaderWarnings)
	}
	if len(f.Records) == 0 || f.Rows != len(f.Records) {
		return nil, fmt.Errorf("%s: the table has %d rows and the file %d records", path, f.Rows, len(f.Records))
	}
	seen := map[string]string{}
	for _, r := range f.Records {
		if r.Row == "" {
			return nil, fmt.Errorf("%s: a record has no row name", path)
		}
		// the game compares names without regard to case, so two rows that differ only in case would be one
		if o, dup := seen[strings.ToLower(r.Row)]; dup {
			return nil, fmt.Errorf("%s: rows %q and %q differ only in case", path, o, r.Row)
		}
		seen[strings.ToLower(r.Row)] = r.Row
	}
	return &f, nil
}

// ---------- the item tables

var tableObj = regexp.MustCompile(`'(DT_BaseItems_[A-Za-z0-9_]+)'`)

// itemTable is what the item tables say about the ids: the ItemTags and the spelling of the id, both by the id in lower case (the game compares item ids without regard to case, and the
// recipe table spells two outcome items in another case than the item table's row).
type itemTable struct {
	Tags map[string][]string // lower-case id to ItemTags
	Name map[string]string   // lower-case id to the spelling of the item table's own row
}

// readItemTags returns the ItemTags of every id in the item tables. An id two tables list takes the later table's row in the order of CDT_BaseItems.ParentTables.
func readItemTags(dir string) (items *itemTable, conflicts []string, err error) {
	cdt, err := filepath.Glob(filepath.Join(dir, "*CDT_BaseItems.json"))
	if err != nil || len(cdt) != 1 {
		return nil, nil, fmt.Errorf("%s: expected one CDT_BaseItems.json, found %d%s", dir, len(cdt), errText(err))
	}
	d, err := readDump(cdt[0])
	if err != nil {
		return nil, nil, err
	}
	var props struct {
		Parents []struct {
			ObjectName string `json:"ObjectName"`
		} `json:"ParentTables"`
	}
	if err := json.Unmarshal(d.Properties, &props); err != nil || len(props.Parents) == 0 {
		return nil, nil, fmt.Errorf("%s: no ParentTables%s", cdt[0], errText(err))
	}
	files, err := filepath.Glob(filepath.Join(dir, "*DT_BaseItems_*.json"))
	if err != nil {
		return nil, nil, err
	}
	byTable := map[string]string{}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		name = name[strings.LastIndex(name, "DT_BaseItems_"):]
		if old, dup := byTable[name]; dup {
			return nil, nil, fmt.Errorf("%s: two dumps of %s (%s and %s)", dir, name, old, f)
		}
		byTable[name] = f
	}
	items = &itemTable{Tags: map[string][]string{}, Name: map[string]string{}}
	listed := map[string]bool{}
	for _, p := range props.Parents {
		m := tableObj.FindStringSubmatch(p.ObjectName)
		if m == nil {
			return nil, nil, fmt.Errorf("%s: a parent table %q is not a DT_BaseItems_ table", cdt[0], p.ObjectName)
		}
		file, ok := byTable[m[1]]
		if !ok {
			return nil, nil, fmt.Errorf("%s: the composite table lists %s and there is no dump of it", dir, m[1])
		}
		listed[m[1]] = true
		t, err := readDump(file)
		if err != nil {
			return nil, nil, err
		}
		if t.Rows == nil {
			return nil, nil, fmt.Errorf("%s: no Rows", file)
		}
		inTable := map[string]string{}
		for id, raw := range t.Rows {
			low := strings.ToLower(id)
			if o, dup := inTable[low]; dup {
				first, second := o, id
				if second < first {
					first, second = second, first
				}
				return nil, nil, fmt.Errorf("%s: rows %q and %q differ only in case", file, first, second)
			}
			inTable[low] = id
			var r struct {
				Static struct {
					ItemTags []string `json:"ItemTags"`
				} `json:"StaticData"`
			}
			if err := json.Unmarshal(raw, &r); err != nil {
				return nil, nil, fmt.Errorf("%s: row %s: %w", file, id, err)
			}
			if old, dup := items.Tags[low]; dup && strings.Join(old, "\x00") != strings.Join(r.Static.ItemTags, "\x00") {
				conflicts = append(conflicts, id)
			}
			items.Tags[low] = r.Static.ItemTags
			items.Name[low] = id
		}
	}
	for name := range byTable {
		if !listed[name] {
			return nil, nil, fmt.Errorf("%s: a dump of %s is here and the composite table does not list it", dir, name)
		}
	}
	sort.Strings(conflicts)
	return items, conflicts, nil
}

// errText is ": <err>" for an error and nothing for none, so a message about a wrong value does not end in "<nil>".
func errText(err error) string {
	if err == nil {
		return ""
	}
	return ": " + err.Error()
}

// ---------- the categories

type category struct {
	ID   string
	Expr *expr
}

// expr is a gameplay tag query: Kind is the engine's expression type (1 any tag, 2 all tags, 3 no tag, 4 any expression, 5 all expressions, 6 no expression).
type expr struct {
	Kind int
	Tags []string
	Sub  []*expr
}

type filter struct {
	TagDictionary []struct {
		TagName string `json:"TagName"`
	} `json:"TagDictionary"`
	QueryTokenStream []int `json:"QueryTokenStream"`
}

// parseQuery reads the token stream of a gameplay tag query: a version (0), whether there is a root expression, then the expression: its type, and for a tag expression a count and
// that many indexes into the dictionary, for an expression expression a count and that many sub expressions. The whole stream must be used.
func parseQuery(f filter) (*expr, error) {
	st := f.QueryTokenStream
	i := 0
	next := func() (int, error) {
		if i >= len(st) {
			return 0, fmt.Errorf("the token stream ends early")
		}
		v := st[i]
		i++
		return v, nil
	}
	ver, err := next()
	if err != nil || ver != 0 {
		return nil, fmt.Errorf("token stream version %d is not the one this reads (0)%s", ver, errText(err))
	}
	root, err := next()
	if err != nil || (root != 0 && root != 1) {
		return nil, fmt.Errorf("bad root flag %d%s", root, errText(err))
	}
	if root == 0 {
		if i != len(st) {
			return nil, fmt.Errorf("a query with no root expression has %d more tokens", len(st)-i)
		}
		return nil, nil
	}
	var read func(depth int) (*expr, error)
	read = func(depth int) (*expr, error) {
		if depth > 16 {
			return nil, fmt.Errorf("the query nests deeper than 16 levels")
		}
		kind, err := next()
		if err != nil {
			return nil, err
		}
		n, err := next()
		if err != nil || n < 0 {
			return nil, fmt.Errorf("bad count after expression type %d%s", kind, errText(err))
		}
		e := &expr{Kind: kind}
		switch kind {
		case 1, 2, 3:
			for k := 0; k < n; k++ {
				idx, err := next()
				if err != nil || idx < 0 || idx >= len(f.TagDictionary) {
					return nil, fmt.Errorf("tag index %d is outside the dictionary of %d%s", idx, len(f.TagDictionary), errText(err))
				}
				e.Tags = append(e.Tags, f.TagDictionary[idx].TagName)
			}
		case 4, 5, 6:
			for k := 0; k < n; k++ {
				s, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				e.Sub = append(e.Sub, s)
			}
		default:
			return nil, fmt.Errorf("expression type %d is not one this reads", kind)
		}
		return e, nil
	}
	e, err := read(0)
	if err != nil {
		return nil, err
	}
	if i != len(st) {
		return nil, fmt.Errorf("%d tokens are left after the expression", len(st)-i)
	}
	return e, nil
}

// hasTag is the engine's HasTag on a container of explicit tags: the container satisfies a tag when it holds that tag or a child of it. Tag names are compared without regard to case,
// as the engine's names are.
func hasTag(set []string, tag string) bool {
	for _, t := range set {
		if strings.EqualFold(t, tag) || (len(t) > len(tag) && t[len(tag)] == '.' && strings.EqualFold(t[:len(tag)], tag)) {
			return true
		}
	}
	return false
}

// eval is the engine's evaluation of a tag query. A query with no expression matches nothing.
func (e *expr) eval(set []string) bool {
	if e == nil {
		return false
	}
	switch e.Kind {
	case 1:
		for _, t := range e.Tags {
			if hasTag(set, t) {
				return true
			}
		}
		return false
	case 2:
		for _, t := range e.Tags {
			if !hasTag(set, t) {
				return false
			}
		}
		return true
	case 3:
		for _, t := range e.Tags {
			if hasTag(set, t) {
				return false
			}
		}
		return true
	case 4:
		for _, s := range e.Sub {
			if s.eval(set) {
				return true
			}
		}
		return false
	case 5:
		for _, s := range e.Sub {
			if !s.eval(set) {
				return false
			}
		}
		return true
	default: // 6
		for _, s := range e.Sub {
			if s.eval(set) {
				return false
			}
		}
		return true
	}
}

var categoryObj = regexp.MustCompile(`'(DA_Category_[A-Za-z0-9_]+)'`)

// assetFile finds the dump of one asset by its name: the file is named by the package path with "__" for "/", so it ends with "__<name>.json".
func assetFile(dir, name string) (string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*"+name+".json"))
	if err != nil {
		return "", err
	}
	var hit []string
	for _, f := range files {
		b := filepath.Base(f)
		if b == name+".json" || strings.HasSuffix(b, "__"+name+".json") {
			hit = append(hit, f)
		}
	}
	if len(hit) != 1 {
		return "", fmt.Errorf("%s: expected one dump of %s, found %d", dir, name, len(hit))
	}
	return hit[0], nil
}

func readCategories(dir string) ([]category, error) {
	tf, err := assetFile(dir, "DA_PersonalCraftingCategoryTree")
	if err != nil {
		return nil, err
	}
	td, err := readDump(tf)
	if err != nil {
		return nil, err
	}
	var tree struct {
		Sub []struct {
			ObjectName string `json:"ObjectName"`
		} `json:"SubCategories"`
	}
	if err := json.Unmarshal(td.Properties, &tree); err != nil || len(tree.Sub) == 0 {
		return nil, fmt.Errorf("%s: no SubCategories%s", tf, errText(err))
	}
	var out []category
	seen := map[string]bool{}
	for _, s := range tree.Sub {
		m := categoryObj.FindStringSubmatch(s.ObjectName)
		if m == nil {
			return nil, fmt.Errorf("%s: a sub category %q is not a DA_Category_ asset", tf, s.ObjectName)
		}
		if seen[m[1]] {
			return nil, fmt.Errorf("%s: %s is listed twice", tf, m[1])
		}
		seen[m[1]] = true
		cf, err := assetFile(dir, m[1])
		if err != nil {
			return nil, err
		}
		cd, err := readDump(cf)
		if err != nil {
			return nil, err
		}
		if cd.Name != m[1] {
			return nil, fmt.Errorf("%s: the asset is named %q, want %s", cf, cd.Name, m[1])
		}
		var props struct {
			Filter *filter `json:"ItemFilter"`
		}
		if err := json.Unmarshal(cd.Properties, &props); err != nil || props.Filter == nil {
			return nil, fmt.Errorf("%s: no ItemFilter%s", cf, errText(err))
		}
		e, err := parseQuery(*props.Filter)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", cf, err)
		}
		out = append(out, category{ID: strings.TrimPrefix(m[1], "DA_Category_"), Expr: e})
	}
	return out, nil
}

// ---------- the research tree

// readTree returns the recipe ids that a node of the research tree unlocks, lower case. A node of the two other kinds the tree has (a group, a building set) is skipped; a node of
// any other type is refused, so a renamed node type in a later game build does not empty the flag unseen. A recipe node must be the only object of its dump.
func readTree(dir string) (map[string]bool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*TechTreeNodes__*.json"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, f := range files {
		all, err := readDumps(f)
		if err != nil {
			return nil, err
		}
		d := all[0]
		switch d.Type {
		case "TechTreeNodeDataRecipe":
			for _, more := range all[1:] {
				if more.Type == "TechTreeNodeDataRecipe" {
					return nil, fmt.Errorf("%s: a second recipe node (%s) in one dump", f, more.Name)
				}
			}
		case "TechTreeNodeDataGroup", "TechTreeNodeDataBuildable":
			continue
		default:
			return nil, fmt.Errorf("%s: a research tree node of type %q, which this does not read", f, d.Type)
		}
		var p struct {
			ID struct {
				Name string `json:"Name"`
			} `json:"m_RecipeID"`
		}
		if err := json.Unmarshal(d.Properties, &p); err != nil || p.ID.Name == "" {
			return nil, fmt.Errorf("%s: a recipe node with no recipe id%s", f, errText(err))
		}
		out[strings.ToLower(p.ID.Name)] = true
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no research tree recipe node found", dir)
	}
	return out, nil
}

// ---------- the file

// Options are the inputs of Generate.
type Options struct {
	Recipes, Items, Categories, Tree string
	Build, Read                      string
}

// Generate reads the four inputs and builds the file.
func Generate(o Options) (*Result, error) {
	rf, err := readRecipes(o.Recipes)
	if err != nil {
		return nil, err
	}
	items, conflicts, err := readItemTags(o.Items)
	if err != nil {
		return nil, err
	}
	cats, err := readCategories(o.Categories)
	if err != nil {
		return nil, err
	}
	tree, err := readTree(o.Tree)
	if err != nil {
		return nil, err
	}
	res := &Result{TagConflicts: conflicts}
	for _, c := range cats {
		res.Categories = append(res.Categories, c.ID)
	}
	recipes := make(map[string]Recipe, len(rf.Records))
	for _, r := range rf.Records {
		rec := Recipe{Stations: r.Stations}
		for _, o := range r.Outcome {
			if o.Item != "" && o.Item != "None" {
				// the item is found without regard to case and written in the item table's own spelling, so a later lookup by exact id finds it
				if own, ok := items.Name[strings.ToLower(o.Item)]; ok {
					rec.Outcome = append(rec.Outcome, own)
				} else {
					rec.Outcome = append(rec.Outcome, o.Item)
				}
			}
		}
		if len(rec.Outcome) == 0 {
			res.NoOutcome++
		} else if t, ok := items.Tags[strings.ToLower(rec.Outcome[0])]; !ok {
			res.OutcomeNotInTables++
		} else {
			rec.Tags = t
			for _, c := range cats {
				if c.Expr.eval(t) {
					rec.Categories = append(rec.Categories, c.ID)
				}
			}
		}
		switch len(rec.Categories) {
		case 0:
			res.NoCategory++
		case 1:
		default:
			res.Multiple++
		}
		if tree[strings.ToLower(r.Row)] {
			rec.Tree = true
			res.InTree++
		}
		recipes[r.Row] = rec
	}
	rows := make(map[string]bool, len(rf.Records))
	for _, r := range rf.Records {
		rows[strings.ToLower(r.Row)] = true
	}
	for id := range tree {
		if !rows[id] {
			res.TreeNotInTable++
		}
	}
	res.Recipes = len(recipes)
	res.JSON, err = encode(o.Build, o.Read, res.Categories, recipes)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// encode writes the file with one recipe to a line, in the order of the recipe ids, so a change to one recipe is one line of a diff and the same inputs give the same bytes.
func encode(build, read string, cats []string, recipes map[string]Recipe) ([]byte, error) {
	enc := func(v any) ([]byte, error) {
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		if err := e.Encode(v); err != nil {
			return nil, err
		}
		return bytes.TrimRight(b.Bytes(), "\n"), nil
	}
	ids := make([]string, 0, len(recipes))
	for id := range recipes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out bytes.Buffer
	head := struct {
		Build      string   `json:"build"`
		Read       string   `json:"read"`
		Categories []string `json:"categories"`
	}{build, read, cats}
	hb, err := enc(head)
	if err != nil {
		return nil, err
	}
	out.Write(bytes.TrimSuffix(hb, []byte("}")))
	out.WriteString(",\"recipes\":{\n")
	for i, id := range ids {
		kb, err := enc(id)
		if err != nil {
			return nil, err
		}
		vb, err := enc(recipes[id])
		if err != nil {
			return nil, err
		}
		out.Write(kb)
		out.WriteString(":")
		out.Write(vb)
		if i < len(ids)-1 {
			out.WriteString(",")
		}
		out.WriteString("\n")
	}
	out.WriteString("}}\n")
	return out.Bytes(), nil
}

// Summary says what was read and written.
func (r *Result) Summary() string {
	return fmt.Sprintf("%d recipes (%d in the research tree, %d research nodes name a recipe the table lacks); no outcome %d; outcome item in no base item table %d; in no category %d; in more than one %d; categories %s; ids two item tables list with different tags (the later table's row is used) %d: %s",
		r.Recipes, r.InTree, r.TreeNotInTable, r.NoOutcome, r.OutcomeNotInTables, r.NoCategory, r.Multiple, strings.Join(r.Categories, ", "), len(r.TagConflicts), strings.Join(r.TagConflicts, ", "))
}
