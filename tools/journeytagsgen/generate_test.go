package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const catalog = `{
  "journey_aliases": {
    "DA_SQ_Old": "Old & Cold <1>",
    "DA_SQ_Old.A": "Node A"
  },
  "journey_children": {
    "": [
      "DA_SQ_Old"
    ],
    "DA_SQ_Old": [
      "DA_SQ_Old.A"
    ]
  },
  "journey_node_tags": {},
  "contract_tags": {
    "DA_CT_Zed_1": [
      "Contract.Tracking.Completed.Zed_1"
    ]
  },
  "contract_aliases": {
    "Zed_1": "DA_CT_Zed_1"
  },
  "contract_remove_tags": {
    "X": [
      "Y"
    ]
  }
}
`

func write(t *testing.T, dir, name string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func obj(typ, name, outer string, props map[string]any) map[string]any {
	o := map[string]any{"Type": typ, "Name": name, "Properties": props}
	if outer != "" {
		o["Outer"] = map[string]any{"ObjectName": outer}
	}
	return o
}

func nameOf(text string) map[string]any {
	return map[string]any{"m_Name": map[string]any{"SourceString": text, "LocalizedString": text}}
}

func nodeRef(path string) map[string]any {
	return map[string]any{"ObjectName": "JourneyStoryNode'" + path + "'"}
}

// card makes the dump of a journey card with a root and the nodes under it, each with a name and, when given, tags.
func card(name string, nodes [][3]any) []any { // unique name, display name, tags
	root := name + ":RootNode"
	out := []any{
		obj("JourneyStoryData", name, "", map[string]any{}),
		obj("JourneyTreeNodeGuiData", "GuiData", "JourneyStoryNode'"+root+"'", nameOf("Title of "+name)),
	}
	var rootChildren []any
	for i, n := range nodes {
		key := root + ".JourneyStoryNode_" + string(rune('0'+i))
		rootChildren = append(rootChildren, nodeRef(key))
		props := map[string]any{"m_UniqueName": n[0]}
		if tags, ok := n[2].([]string); ok && len(tags) > 0 {
			props["m_TagsToAdd"] = tags
		}
		out = append(out,
			obj("JourneyStoryNode", "JourneyStoryNode_"+string(rune('0'+i)), "JourneyStoryNode'"+root+"'", props),
			obj("JourneyTreeNodeGuiData", "GuiData", "JourneyStoryNode'"+key+"'", nameOf(n[1].(string))))
	}
	out = append(out, obj("JourneyStoryNode", "RootNode", "JourneyStoryData'"+name+"'", map[string]any{"m_UniqueName": name, "m_ChildNodes": rootChildren}))
	return out
}

func setup(t *testing.T) string {
	dir := t.TempDir()
	write(t, dir, "Dune__X__JourneyCards__SideQuests__DA_SQ_New.json", card("DA_SQ_New", [][3]any{
		{"First", "The first step", []string{"Journey.New.One", "Journey.New.Hide.Invisible"}},
		{"Second", "The second step", []string{"Journey.New.Hide.Invisible"}},
		{"Third", "", nil}, // no name: not added
	}))
	write(t, dir, "Dune__X__JourneyCards__SideQuests__DA_SQ_Old.json", card("DA_SQ_Old", [][3]any{
		{"A", "Node A, reworded", nil}, // a known node keeps its name
		{"B", "Node B", []string{"Journey.Old.B"}},
	}))
	write(t, dir, "Dune__X__JourneyCards__LandsraadContracts__DA_LDR_New.json", card("DA_LDR_New", [][3]any{{"Step", "A step", []string{"Contract.Target.Ldr"}}, {"Other", "Other", nil}}))
	contract := func(name string, flags []string) []any {
		return []any{map[string]any{"Type": "ContractDataAsset", "Name": name, "Properties": map[string]any{"m_Settings": map[string]any{"AddedFlagsOnCompletion": flags}}}}
	}
	write(t, dir, "Dune__Systems__Contracts__DA_CT_Pole_B.json", contract("DA_CT_Pole_B", []string{"Contract.Tracking.Completed.Pole_B", "Npc.Invisible"}))
	write(t, dir, "Dune__Systems__Contracts__DA_CT_Pole_A.json", contract("DA_CT_Pole_A", []string{"Contract.Tracking.Completed.Pole_A"}))
	write(t, dir, "Dune__Systems__Contracts__DA_CT_Pole_None.json", contract("DA_CT_Pole_None", nil))
	write(t, dir, "Dune__Systems__Contracts__DA_CT_Other_A.json", contract("DA_CT_Other_A", []string{"Contract.Tracking.Completed.Other_A"}))
	return dir
}

func TestNothingToAddChangesNothing(t *testing.T) {
	dir := setup(t)
	r, err := Generate(Options{Existing: []byte(catalog), Dumps: dir, ContractPrefix: "DA_CT_NoSuch_"})
	if err != nil {
		t.Fatal(err)
	}
	if string(r.JSON) != catalog {
		t.Errorf("the file was rewritten:\n%s", r.JSON)
	}
}

func TestGenerateAdds(t *testing.T) {
	dir := setup(t)
	r, err := Generate(Options{Existing: []byte(catalog), Dumps: dir, Cards: []string{"DA_SQ_New", "DA_SQ_Old", "DA_LDR_New"}, ContractPrefix: "DA_CT_Pole_"})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Aliases      map[string]string   `json:"journey_aliases"`
		Children     map[string][]string `json:"journey_children"`
		NodeTags     map[string][]string `json:"journey_node_tags"`
		ContractTags map[string][]string `json:"contract_tags"`
		CAliases     map[string]string   `json:"contract_aliases"`
		Remove       map[string][]string `json:"contract_remove_tags"`
	}
	if err := json.Unmarshal(r.JSON, &got); err != nil {
		t.Fatal(err)
	}
	if got.Aliases["DA_SQ_Old.A"] != "Node A" || got.Aliases["DA_SQ_Old"] != "Old & Cold <1>" {
		t.Errorf("an existing name changed: %v", got.Aliases)
	}
	if got.Aliases["DA_SQ_New"] != "Title of DA_SQ_New" || got.Aliases["DA_SQ_New.First"] != "The first step" || got.Aliases["DA_SQ_Old.B"] != "Node B" {
		t.Errorf("names: %v", got.Aliases)
	}
	if _, ok := got.Aliases["DA_SQ_New.Third"]; ok {
		t.Error("a node with no name in the dump was given one")
	}
	if _, ok := got.Aliases["DA_LDR_New.Step"]; ok {
		t.Error("a Landsraad journey was given names; the catalog's have tags only")
	}
	if strings.Join(got.Children[""], " ") != "DA_SQ_Old DA_SQ_New" {
		t.Errorf("roots: %v", got.Children[""])
	}
	if strings.Join(got.Children["DA_SQ_Old"], " ") != "DA_SQ_Old.A DA_SQ_Old.B" {
		t.Errorf("an existing parent did not gain its new child: %v", got.Children["DA_SQ_Old"])
	}
	if strings.Join(got.Children["DA_SQ_New"], " ") != "DA_SQ_New.First DA_SQ_New.Second DA_SQ_New.Third" {
		t.Errorf("children of the new card: %v", got.Children["DA_SQ_New"])
	}
	if strings.Join(got.NodeTags["DA_SQ_New.First"], " ") != "Journey.New.One" {
		t.Errorf("a tag that hides a character was kept: %v", got.NodeTags["DA_SQ_New.First"])
	}
	if _, ok := got.NodeTags["DA_SQ_New.Second"]; ok {
		t.Error("a node whose only tag hides a character got an entry")
	}
	if strings.Join(got.NodeTags["DA_SQ_Old.B"], " ") != "Journey.Old.B" || strings.Join(got.NodeTags["DA_LDR_New.Step"], " ") != "Contract.Target.Ldr" {
		t.Errorf("node tags: %v", got.NodeTags)
	}
	if _, ok := got.NodeTags["DA_LDR_New.Other"]; ok {
		t.Error("a node with no tags got an entry")
	}
	wantTags := map[string]string{"DA_CT_Pole_A": "Contract.Tracking.Completed.Pole_A", "DA_CT_Pole_B": "Contract.Tracking.Completed.Pole_B"}
	for id, tag := range wantTags {
		if strings.Join(got.ContractTags[id], " ") != tag || got.CAliases[strings.TrimPrefix(id, "DA_CT_")] != id {
			t.Errorf("contract %s: %v", id, got.ContractTags[id])
		}
	}
	if _, ok := got.ContractTags["DA_CT_Pole_None"]; ok {
		t.Error("a contract that sets no tag got an entry")
	}
	if _, ok := got.ContractTags["DA_CT_Other_A"]; ok {
		t.Error("a contract outside the prefix was added")
	}
	if len(got.Remove) != 1 {
		t.Error("another list was touched")
	}
	// the contracts stay in order, and the file keeps its layout: running it again adds nothing
	if i, j := strings.Index(string(r.JSON), `"DA_CT_Pole_A"`), strings.Index(string(r.JSON), `"DA_CT_Zed_1"`); i < 0 || i > j {
		t.Error("contract_tags is out of order")
	}
	again, err := Generate(Options{Existing: r.JSON, Dumps: dir, Cards: []string{"DA_SQ_New", "DA_SQ_Old", "DA_LDR_New"}, ContractPrefix: "DA_CT_Pole_"})
	if err != nil {
		t.Fatal(err)
	}
	if string(again.JSON) != string(r.JSON) {
		t.Error("a second run changed the file")
	}
	if len(r.Manifest.Aliases) != 4 || len(r.Manifest.Roots) != 1 || len(r.Manifest.ExtendedChildren) != 1 {
		t.Errorf("manifest: %+v", r.Manifest)
	}
}

func TestGenerateRefusesWhatItCannotRead(t *testing.T) {
	dir := setup(t)
	if _, err := Generate(Options{Existing: []byte(catalog), Dumps: dir, Cards: []string{"DA_SQ_Missing"}}); err == nil {
		t.Error("a card with no dump was accepted")
	}
	if _, err := Generate(Options{Existing: []byte(`{"journey_aliases": {}}`), Dumps: dir, Cards: []string{"DA_SQ_New"}}); err == nil {
		t.Error("a catalog without the lists was accepted")
	}
}
