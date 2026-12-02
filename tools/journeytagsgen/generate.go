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

// omap is a JSON object that keeps the order of its keys, so a regenerated file differs from the old one only where it gained entries.
type omap[V any] struct {
	keys []string
	m    map[string]V
}

func newOmap[V any]() *omap[V] { return &omap[V]{m: map[string]V{}} }

func (o *omap[V]) set(k string, v V) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
}

func (o *omap[V]) has(k string) bool { _, ok := o.m[k]; return ok }

func (o *omap[V]) UnmarshalJSON(b []byte) error {
	o.keys, o.m = nil, map[string]V{}
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return fmt.Errorf("not an object")
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		k, _ := t.(string)
		var v V
		if err := dec.Decode(&v); err != nil {
			return err
		}
		o.set(k, v)
	}
	return nil
}

func (o omap[V]) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		kb, err := encode(k)
		if err != nil {
			return nil, err
		}
		vb, err := encode(o.m[k])
		if err != nil {
			return nil, err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// encode is json.Marshal without the escaping of <, > and &, which the catalog keeps as they are.
func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// Options says what to add to the catalog. Nothing already in the catalog is changed.
type Options struct {
	Existing       []byte   // the current internal/journey/journey-tags.json
	Dumps          string   // the folder of PakRead dumpassets output of the client's DA_* assets
	Cards          []string // journey cards to add (or to extend, when the catalog already has them): DA_SQ_*, DA_MQ_*, DA_FQ_*, DA_DLC_* and DA_LDR_*
	ContractPrefix string   // contracts whose id starts with this and that the catalog lacks are added, e.g. DA_CT_PolarCap_
}

// Result is the new file and what was done.
type Result struct {
	JSON []byte
	// Added lists every id the run added, per list, in the order they were added.
	Added map[string][]string
	// Notes are things the run left as they were, and why.
	Notes []string
	// Manifest is the same list in the form a test can take the additions out again with.
	Manifest Manifest
}

// Manifest names everything a run added to the catalog, so a test can take it out again and show that the rest is as it was.
type Manifest struct {
	Aliases          []string            `json:"journey_aliases"`
	NodeTags         []string            `json:"journey_node_tags"`
	NewParents       []string            `json:"journey_children_new_parents"`
	ExtendedChildren map[string][]string `json:"journey_children_extended"` // an existing parent: the children it gained
	Roots            []string            `json:"journey_children_roots"`
	Contracts        []string            `json:"contract_tags"`
	ContractAliases  []string            `json:"contract_aliases"`
}

// the lists of the catalog the generator touches
const (
	listAliases   = "journey_aliases"
	listChildren  = "journey_children"
	listNodeTags  = "journey_node_tags"
	listContracts = "contract_tags"
	listCAliases  = "contract_aliases"
)

type object struct {
	Type       string `json:"Type"`
	Name       string `json:"Name"`
	Outer      *ref   `json:"Outer"`
	Properties map[string]json.RawMessage
}

type text struct {
	SourceString    string
	LocalizedString string
}

type ref struct{ ObjectName string }

func readDump(path string) ([]object, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var objs []object
	if err := json.Unmarshal(b, &objs); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return objs, nil
}

// inner is the name between the quotes of an object reference: JourneyStoryNode'A:RootNode.B' gives A:RootNode.B.
func inner(s string) string {
	i := strings.IndexByte(s, '\'')
	j := strings.LastIndexByte(s, '\'')
	if i < 0 || j <= i {
		return ""
	}
	return s[i+1 : j]
}

type idList struct {
	id    string
	items []string
}

type walked struct {
	aliases  [][2]string // id, name, in tree order
	children []idList    // parent, its children
	tags     []idList    // node, the tags it sets
	dropped  []string    // node and tag of every tag left out by keepTags
}

// keepTags drops a tag that only hides a character (its name says "invisible"): the catalog's own entries leave such a tag out (the four Planetologist
// trainer contracts do not set Derek Chinara's InvisibleInCamp), because marking something complete must not make a character vanish. A tag that shows
// a character is kept, as the catalog's entries keep them.
func keepTags(tags []string) (keep, dropped []string) {
	for _, t := range tags {
		if strings.Contains(strings.ToLower(t), "invisible") {
			dropped = append(dropped, t)
			continue
		}
		keep = append(keep, t)
	}
	return keep, dropped
}

// walkCard reads one journey card dump into node ids: the unique names of the nodes joined by dots, the way the catalog keys them.
func walkCard(dumps, card string) (*walked, error) {
	matches, _ := filepath.Glob(filepath.Join(dumps, "*JourneyCards__*__"+card+".json"))
	if len(matches) != 1 {
		return nil, fmt.Errorf("%s: want one journey card dump, found %d", card, len(matches))
	}
	objs, err := readDump(matches[0])
	if err != nil {
		return nil, err
	}
	nodes := map[string]object{}
	guis := map[string]object{}
	for _, o := range objs {
		if o.Outer == nil {
			continue
		}
		switch o.Type {
		case "JourneyStoryNode":
			key := inner(o.Outer.ObjectName) + "." + o.Name
			if o.Name == "RootNode" {
				key = card + ":RootNode"
			}
			nodes[key] = o
		case "JourneyTreeNodeGuiData":
			guis[inner(o.Outer.ObjectName)] = o
		}
	}
	root, ok := nodes[card+":RootNode"]
	if !ok {
		return nil, fmt.Errorf("%s: no root node", card)
	}
	w := &walked{}
	var walk func(key string, n object, id string) error
	walk = func(key string, n object, id string) error {
		if g, ok := guis[key]; ok {
			var t text
			if raw, ok := g.Properties["m_Name"]; ok && json.Unmarshal(raw, &t) == nil {
				name := t.SourceString
				if name == "" {
					name = t.LocalizedString
				}
				if name != "" {
					w.aliases = append(w.aliases, [2]string{id, name})
				}
			}
		}
		var tags []string
		if raw, ok := n.Properties["m_TagsToAdd"]; ok {
			if err := json.Unmarshal(raw, &tags); err != nil {
				return fmt.Errorf("%s: m_TagsToAdd: %w", id, err)
			}
		}
		tags, dropped := keepTags(tags)
		for _, d := range dropped {
			w.dropped = append(w.dropped, id+" "+d)
		}
		if len(tags) > 0 {
			w.tags = append(w.tags, idList{id, tags})
		}
		var kids []ref
		if raw, ok := n.Properties["m_ChildNodes"]; ok {
			if err := json.Unmarshal(raw, &kids); err != nil {
				return fmt.Errorf("%s: m_ChildNodes: %w", id, err)
			}
		}
		var ids []string
		for _, k := range kids {
			ck := inner(k.ObjectName)
			cn, ok := nodes[ck]
			if !ok {
				return fmt.Errorf("%s: child %s is not in the dump", id, ck)
			}
			var u string
			if raw, ok := cn.Properties["m_UniqueName"]; ok {
				_ = json.Unmarshal(raw, &u)
			}
			if u == "" {
				return fmt.Errorf("%s: a child node has no m_UniqueName", id)
			}
			ids = append(ids, id+"."+u)
		}
		if len(ids) > 0 {
			w.children = append(w.children, idList{id, ids})
		}
		for i, k := range kids {
			ck := inner(k.ObjectName)
			if err := walk(ck, nodes[ck], ids[i]); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(card+":RootNode", root, card); err != nil {
		return nil, err
	}
	return w, nil
}

func isSubsequence(old, cur []string) bool {
	i := 0
	for _, c := range cur {
		if i < len(old) && old[i] == c {
			i++
		}
	}
	return i == len(old)
}

// contractTags are the tags the game sets when a contract completes (AddedFlagsOnCompletion), less the ones keepTags drops.
func contractTags(dumps, prefix string) (map[string][]string, []string, error) {
	files, _ := filepath.Glob(filepath.Join(dumps, "*DA_CT_*.json"))
	sort.Strings(files)
	out := map[string][]string{}
	var dropped []string
	for _, f := range files {
		base := filepath.Base(f)
		if i := strings.LastIndex(base, "__"); i >= 0 {
			base = base[i+2:]
		}
		if !strings.HasPrefix(base, prefix) {
			continue
		}
		objs, err := readDump(f)
		if err != nil {
			return nil, nil, err
		}
		for _, o := range objs {
			if o.Type != "ContractDataAsset" || !strings.HasPrefix(o.Name, prefix) {
				continue
			}
			var s struct{ AddedFlagsOnCompletion []string }
			if raw, ok := o.Properties["m_Settings"]; ok {
				if err := json.Unmarshal(raw, &s); err != nil {
					return nil, nil, fmt.Errorf("%s: %w", o.Name, err)
				}
			}
			keep, drop := keepTags(s.AddedFlagsOnCompletion)
			for _, d := range drop {
				dropped = append(dropped, o.Name+" "+d)
			}
			if len(keep) > 0 {
				out[o.Name] = keep
			}
		}
	}
	return out, dropped, nil
}

// Generate adds the named cards and contracts to the catalog.
func Generate(opt Options) (*Result, error) {
	var top omap[json.RawMessage]
	if err := json.Unmarshal(opt.Existing, &top); err != nil {
		return nil, fmt.Errorf("the catalog: %w", err)
	}
	aliases, children, nodeTags := newOmap[string](), newOmap[[]string](), newOmap[[]string]()
	cTags, cAliases := newOmap[[]string](), newOmap[string]()
	for name, dst := range map[string]any{listAliases: aliases, listChildren: children, listNodeTags: nodeTags, listContracts: cTags, listCAliases: cAliases} {
		raw, ok := top.m[name]
		if !ok {
			return nil, fmt.Errorf("the catalog has no %s", name)
		}
		if err := json.Unmarshal(raw, dst); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	res := &Result{Added: map[string][]string{}}
	res.Manifest.ExtendedChildren = map[string][]string{}
	note := func(f string, a ...any) { res.Notes = append(res.Notes, fmt.Sprintf(f, a...)) }

	for _, card := range opt.Cards {
		w, err := walkCard(opt.Dumps, card)
		if err != nil {
			return nil, err
		}
		for _, d := range w.dropped {
			note("%s: tag left out because it only hides a character", d)
		}
		story := !strings.HasPrefix(card, "DA_LDR_") // as in the catalog, a Landsraad journey has tags only
		if story {
			if roots := children.m[""]; !contains(roots, card) {
				children.set("", append(roots, card))
				res.Added[listChildren] = append(res.Added[listChildren], "(root) "+card)
				res.Manifest.Roots = append(res.Manifest.Roots, card)
			}
			for _, a := range w.aliases {
				switch old, ok := aliases.m[a[0]]; {
				case !ok:
					aliases.set(a[0], a[1])
					res.Added[listAliases] = append(res.Added[listAliases], a[0])
					res.Manifest.Aliases = append(res.Manifest.Aliases, a[0])
				case old != a[1]:
					note("%s: name kept as it was (the game's text has changed)", a[0])
				}
			}
			for _, c := range w.children {
				switch old, ok := children.m[c.id]; {
				case !ok:
					children.set(c.id, c.items)
					res.Added[listChildren] = append(res.Added[listChildren], c.id)
					res.Manifest.NewParents = append(res.Manifest.NewParents, c.id)
				case !equal(old, c.items):
					if isSubsequence(old, c.items) {
						for _, k := range c.items {
							if !contains(old, k) {
								res.Manifest.ExtendedChildren[c.id] = append(res.Manifest.ExtendedChildren[c.id], k)
							}
						}
						children.set(c.id, c.items)
						res.Added[listChildren] = append(res.Added[listChildren], c.id+" (new children)")
					} else {
						note("%s: child list kept as it was (the game's differs in more than additions)", c.id)
					}
				}
			}
		}
		for _, t := range w.tags {
			switch old, ok := nodeTags.m[t.id]; {
			case !ok:
				nodeTags.set(t.id, t.items)
				res.Added[listNodeTags] = append(res.Added[listNodeTags], t.id)
				res.Manifest.NodeTags = append(res.Manifest.NodeTags, t.id)
			case !equal(old, t.items):
				note("%s: tags kept as they were", t.id)
			}
		}
	}

	if opt.ContractPrefix != "" {
		found, dropped, err := contractTags(opt.Dumps, opt.ContractPrefix)
		if err != nil {
			return nil, err
		}
		for _, d := range dropped {
			note("contract %s: tag left out because it only hides a character", d)
		}
		ids := make([]string, 0, len(found))
		for id := range found {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			if cTags.has(id) {
				continue
			}
			cTags.set(id, found[id])
			cAliases.set(strings.TrimPrefix(id, "DA_CT_"), id)
			res.Added[listContracts] = append(res.Added[listContracts], id)
			res.Added[listCAliases] = append(res.Added[listCAliases], strings.TrimPrefix(id, "DA_CT_"))
			res.Manifest.Contracts = append(res.Manifest.Contracts, id)
			res.Manifest.ContractAliases = append(res.Manifest.ContractAliases, strings.TrimPrefix(id, "DA_CT_"))
		}
		// the catalog lists its contracts in order, and keeps doing so
		sort.Strings(cTags.keys)
		sort.Strings(cAliases.keys)
	}

	for name, v := range map[string]any{listAliases: aliases, listChildren: children, listNodeTags: nodeTags, listContracts: cTags, listCAliases: cAliases} {
		b, err := encode(v)
		if err != nil {
			return nil, err
		}
		top.m[name] = b
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(top); err != nil {
		return nil, err
	}
	res.JSON = out.Bytes()
	return res, nil
}

func contains(l []string, s string) bool {
	for _, v := range l {
		if v == s {
			return true
		}
	}
	return false
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Summary is the counts, one line per list, and the notes.
func (r *Result) Summary() string {
	var names []string
	for k := range r.Added {
		names = append(names, k)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, k := range names {
		fmt.Fprintf(&b, "%s: %d added\n", k, len(r.Added[k]))
	}
	for _, n := range r.Notes {
		b.WriteString("note: " + n + "\n")
	}
	return b.String()
}
