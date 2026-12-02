package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The file this tool writes (internal/augments/augment-fit-client.json):
//
//	augments  {"<augment id>": {"name", "tags", "rolls"}}   every DT_BaseItems_Augments row that is not deprecated and whose data asset (found through
//	                                                         DT_ItemTable_Augments) has an ApplicableItems query. tags are that query's tags (an item
//	                                                         fits when one of its tags equals one of these or sits below it); rolls is how many stat rolls an
//	                                                         augment has: the entries of the data asset's StatsData, not counting the base armor bonus
//	                                                         (a multiply by a CV_Global_BaseArmorBonus curve) unless it is the only entry
// Only the augment side is made. The game's tables also give every clothing and weapon row its ItemTags, but nothing in them says which items have
// augment slots, so the item tags stay the console's (internal/augments/augment-compatibility.json) and nothing is offered on an item that file does not list.
//
// The game writes the tag query as ANY(a, b) or ALL(a). Only a query that is a plain list of tags with no NOT, nested group or second operator is read;
// anything else stops the tool rather than being guessed.

// Options are the inputs of Generate.
type Options struct {
	Tables  string // folder of the table dumps
	Assets  string // folder of the DA_AUGMENT_* dumps
	Build   string
	Compare []byte // the console's augment-compatibility.json, optional
}

// Result is what Generate returns: the file's bytes and what it found.
type Result struct {
	JSON       []byte
	Augments   int
	Deprecated []string // augment rows left out because the game marks them deprecated
	Compared   string   // what the comparison with the console's file found, empty when none was asked for
}

type fileOut struct {
	Source    string                `json:"source"`
	Build     string                `json:"build"`
	MatchRule string                `json:"matchRule"`
	Augments  map[string]augmentOut `json:"augments"`
}

type augmentOut struct {
	Name  string   `json:"name"`
	Tags  []string `json:"tags"`
	Rolls int      `json:"rolls"`
}

type dump []struct {
	Name       string                     `json:"Name"`
	Properties json.RawMessage            `json:"Properties"`
	Rows       map[string]json.RawMessage `json:"Rows"`
}

func readDump(path string) (*dump, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d dump
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(d) != 1 {
		return nil, fmt.Errorf("%s: expected a one-element array, got %d elements", path, len(d))
	}
	return &d, nil
}

// table reads the one dump in dir whose file name ends in "__<name>.json" (or is <name>.json).
func table(dir, name string) (map[string]json.RawMessage, error) {
	var found []string
	for _, pat := range []string{"*__" + name + ".json", name + ".json"} {
		m, err := filepath.Glob(filepath.Join(dir, pat))
		if err != nil {
			return nil, err
		}
		found = append(found, m...)
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("%s: expected one dump of %s, found %d", dir, name, len(found))
	}
	d, err := readDump(found[0])
	if err != nil {
		return nil, err
	}
	if (*d)[0].Rows == nil {
		return nil, fmt.Errorf("%s has no Rows", found[0])
	}
	return (*d)[0].Rows, nil
}

type baseRow struct {
	StaticData struct {
		Name struct {
			SourceString string `json:"SourceString"`
		} `json:"Name"`
		ItemTags []string `json:"ItemTags"`
	} `json:"StaticData"`
	Deprecated bool `json:"bIsDeprecated"`
}

type objRef struct {
	ObjectName string `json:"ObjectName"`
}

type itemTableRow struct {
	Static struct {
		Data *objRef `json:"AugmentData"`
	} `json:"AugmentStaticStats"`
}

type assetProps struct {
	Applicable *struct {
		Tags []struct {
			TagName string `json:"TagName"`
		} `json:"TagDictionary"`
		Auto string `json:"AutoDescription"`
	} `json:"ApplicableItems"`
	StatsData []struct {
		Curve *objRef `json:"RangeCurve"`
	} `json:"StatsData"`
}

// assetName returns the asset name inside Class'Name' (the part between the quotes).
func assetName(o *objRef) string {
	if o == nil {
		return ""
	}
	a := strings.Index(o.ObjectName, "'")
	b := strings.LastIndex(o.ObjectName, "'")
	if a < 0 || b <= a {
		return ""
	}
	return o.ObjectName[a+1 : b]
}

// plainQuery says whether the ApplicableItems query is one ANY(list), or one ALL of a single tag (which is the same thing), over exactly the dictionary's
// tags and nothing else. The binary QueryTokenStream is not decoded: the query is read from the AutoDescription, the game's own wording of it, and refused
// when that has a NOT, a nested group, a second operator or a different tag list than the dictionary.
func plainQuery(tags []string, auto string) error {
	a := strings.TrimSpace(auto)
	var body string
	switch {
	case strings.HasPrefix(a, "ANY(") && strings.HasSuffix(a, ")"):
		body = a[len("ANY(") : len(a)-1]
	case strings.HasPrefix(a, "ALL(") && strings.HasSuffix(a, ")") && len(tags) == 1:
		body = a[len("ALL(") : len(a)-1]
	default:
		return fmt.Errorf("query %q is not a plain ANY(list) or a one-tag ALL", a)
	}
	if strings.ContainsAny(body, "()") || strings.Contains(body, "NOT") {
		return fmt.Errorf("query %q is nested", a)
	}
	var want []string
	for _, p := range strings.Split(body, ",") {
		want = append(want, strings.TrimSpace(p))
	}
	if strings.Join(want, ",") != strings.Join(tags, ",") {
		return fmt.Errorf("query %q does not list the dictionary's tags %v", a, tags)
	}
	return nil
}

// Generate reads the dumps and builds the file.
func Generate(o Options) (*Result, error) {
	aug, err := table(o.Tables, "DT_BaseItems_Augments")
	if err != nil {
		return nil, err
	}
	link, err := table(o.Tables, "DT_ItemTable_Augments")
	if err != nil {
		return nil, err
	}
	assets := map[string]assetProps{}
	files, err := filepath.Glob(filepath.Join(o.Assets, "*DA_AUGMENT_*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	for _, f := range files {
		d, err := readDump(f)
		if err != nil {
			return nil, err
		}
		var p assetProps
		if err := json.Unmarshal((*d)[0].Properties, &p); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		assets[(*d)[0].Name] = p
	}
	if len(assets) == 0 {
		return nil, fmt.Errorf("no DA_AUGMENT_* dumps in %s", o.Assets)
	}
	res := &Result{}
	out := fileOut{
		Source:    "The game's own data: DT_BaseItems_Augments, DT_ItemTable_Augments, the DA_AUGMENT_* data assets (ApplicableItems), read with PakRead from the installed client; made by tools/augmentfitgen (#1360)",
		Build:     o.Build,
		MatchRule: "An augment is compatible when any item tag equals an augment tag or sits below it.",
		Augments:  map[string]augmentOut{},
	}
	ids := make([]string, 0, len(aug))
	for id := range aug {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		var r baseRow
		if err := json.Unmarshal(aug[id], &r); err != nil {
			return nil, fmt.Errorf("DT_BaseItems_Augments row %s: %w", id, err)
		}
		if r.Deprecated {
			res.Deprecated = append(res.Deprecated, id)
			continue
		}
		raw, ok := link[id]
		if !ok {
			return nil, fmt.Errorf("augment %s has no row in DT_ItemTable_Augments", id)
		}
		var lr itemTableRow
		if err := json.Unmarshal(raw, &lr); err != nil {
			return nil, fmt.Errorf("DT_ItemTable_Augments row %s: %w", id, err)
		}
		an := assetName(lr.Static.Data)
		p, ok := assets[an]
		if !ok {
			return nil, fmt.Errorf("augment %s: its data asset %q is not in the dumps", id, an)
		}
		if p.Applicable == nil || len(p.Applicable.Tags) == 0 {
			return nil, fmt.Errorf("augment %s: %s has no ApplicableItems tags", id, an)
		}
		var tags []string
		for _, t := range p.Applicable.Tags {
			tags = append(tags, t.TagName)
		}
		if err := plainQuery(tags, p.Applicable.Auto); err != nil {
			return nil, fmt.Errorf("augment %s (%s): %w", id, an, err)
		}
		if r.StaticData.Name.SourceString == "" {
			return nil, fmt.Errorf("augment %s has no name", id)
		}
		if len(p.StatsData) == 0 {
			return nil, fmt.Errorf("augment %s (%s) has no StatsData", id, an)
		}
		rolls := 0
		for _, s := range p.StatsData {
			if s.Curve != nil && strings.Contains(s.Curve.ObjectName, "BaseArmorBonus") {
				continue
			}
			rolls++
		}
		if rolls == 0 {
			rolls = len(p.StatsData)
		}
		out.Augments[id] = augmentOut{Name: r.StaticData.Name.SourceString, Tags: tags, Rolls: rolls}
	}
	res.Augments = len(out.Augments)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		return nil, err
	}
	res.JSON = buf.Bytes()
	if len(o.Compare) > 0 {
		c, err := compare(out, o.Compare)
		if err != nil {
			return nil, err
		}
		res.Compared = c
	}
	return res, nil
}

// compare reports how far the game's data agrees with the console's file: augment tags, roll counts (the most effects at any grade) and item tags.
func compare(f fileOut, old []byte) (string, error) {
	var c struct {
		Augments map[string]struct {
			Tags         []string            `json:"tags"`
			GradeEffects map[string][]string `json:"gradeEffects"`
		} `json:"augments"`
		ItemAliases map[string][]string `json:"itemAliases"`
	}
	if err := json.Unmarshal(old, &c); err != nil {
		return "", fmt.Errorf("the comparison file: %w", err)
	}
	var sb strings.Builder
	var both, tagSame, rollSame int
	var tagDiff, rollDiff, gone []string
	for id, a := range c.Augments {
		g, ok := f.Augments[id]
		if !ok {
			gone = append(gone, id)
			continue
		}
		both++
		if strings.Join(sorted(a.Tags), ",") == strings.Join(sorted(g.Tags), ",") {
			tagSame++
		} else {
			tagDiff = append(tagDiff, id)
		}
		n := 0
		for _, e := range a.GradeEffects {
			if len(e) > n {
				n = len(e)
			}
		}
		if n == g.Rolls {
			rollSame++
		} else {
			rollDiff = append(rollDiff, fmt.Sprintf("%s(console %d, game %d)", id, n, g.Rolls))
		}
	}
	sort.Strings(tagDiff)
	sort.Strings(rollDiff)
	sort.Strings(gone)
	fmt.Fprintf(&sb, "against the console's file: %d augments in both; same tags %d; same roll count %d\n", both, tagSame, rollSame)
	if len(tagDiff) > 0 {
		fmt.Fprintf(&sb, "  tags differ (the game's are written): %s\n", strings.Join(tagDiff, ", "))
	}
	if len(rollDiff) > 0 {
		fmt.Fprintf(&sb, "  roll counts differ: %s\n", strings.Join(rollDiff, ", "))
	}
	if len(gone) > 0 {
		fmt.Fprintf(&sb, "  in the console's file, not in the game's data: %s\n", strings.Join(gone, ", "))
	}
	return sb.String(), nil
}

func sorted(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}

// Summary describes the result for the tool's output.
func (r *Result) Summary() string {
	s := fmt.Sprintf("%d augments; left out as deprecated: %v\n", r.Augments, r.Deprecated)
	return s + r.Compared
}
