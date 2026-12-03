// Package augments knows which augments fit which items, and how an applied augment is stored on an item.
//
// The compatibility data (augment-compatibility.json) is the file of the same name in runtime/data of the Dune Awakening
// Docker console (https://github.com/Red-Blink/dune-awakening-selfhost-docker, MIT licence, copyright RedBlink; git blob
// 0c2bd7cf). Its own header says it was compiled from the augmentation database at method.gg; see
// internal/notices/THIRD-PARTY-NOTICES.md. The matching rules here follow the console's (console/web/src/lib/augmentEligibility.ts):
// an item's tags come from its in-game name (methodItems) or its template id (itemAliases), and an augment fits when one of
// its tags equals an item tag or is a prefix of it. Like the console, this offers augments for clothing and weapons, and, since game 1.6.0.0 (Blood and Ice, #1399),
// for the exact items of equipment-slots.json: the unique Plastanium shields and power packs (one slot each) and the Polar vehicle PSUs (two slots each).
//
// The tags each augment applies to also come from the game's own data (augment-fit-client.json, made by tools/augmentfitgen, #1360); that file adds the
// augments new in game 1.6.0.0 and, where both have an augment, its tags and stat roll count win. Which items take augments is still only what the console's file lists.
//
// It is data and rules only: it never imports the save.
package augments

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

//go:embed augment-compatibility.json
var raw []byte

// augment-fit-client.json is made from the game's own tables by tools/augmentfitgen (#1360): the tags each augment applies to, its name and its stat roll count,
// for every augment of the game build it names. It adds the augments the console's file lacks and, for the augments both have, replaces the tags and the stat
// roll count (the one tag difference is T6_Augment_Ch5_Scattergun1, which the game also applies to heavy shotguns); the console's names and effects are kept.
//
//go:embed augment-fit-client.json
var rawClient []byte

// equipment-slots.json is the `equipmentSlots` map of the console's augment-compatibility.json as of its commit 00548c36 (git blob 2203a077), copied unchanged: the exact template ids of
// the equipment that gained augment slots in game 1.6.0.0, each with its kind, its slot count and the one item tag the game's augments are matched against. It is a file of its own so the
// console's file above stays the copy it was (the rest of that commit's file is not taken here).
//
//go:embed equipment-slots.json
var rawEquipment []byte

// augment-min-grade.json is the lowest grade of the 45 augments new in game 1.6.0.0 whose data asset sets a MinQualityLevel above 1 (the game does not make them below it), as the
// release review of 2026-12-02 read them from the game's own assets. A new augment is never written below its minimum (MinGrade, Perfect).
//
//go:embed augment-min-grade.json
var rawMinGrade []byte

var minGrade map[string]int

// Profile is what the data says about one piece of equipment that takes augments: its kind (KindShield, KindPowerPack, KindVehiclePSU), how many it holds, and its item tag.
type Profile struct {
	Kind  string `json:"kind"`
	Slots int    `json:"slots"`
	Tag   string `json:"tag"`
}

type augment struct {
	Name         string              `json:"name"`
	Tags         []string            `json:"tags"`
	Rolls        int                 `json:"rolls"` // stat rolls, from the game's data (one per StatsData entry)
	GradeEffects map[string][]string `json:"gradeEffects"`
	Summary      string              `json:"effectSummary"`
}

var (
	byID        map[string]augment
	itemsByName map[string][]string // normalised in-game name -> item tags
	itemsByID   map[string][]string // normalised template id -> item tags
	equipment   map[string]Profile  // exact template id -> equipment that takes augments (game 1.6.0.0)
)

func init() {
	var d struct {
		Augments    map[string]augment  `json:"augments"`
		MethodItems map[string][]string `json:"methodItems"`
		ItemAliases map[string][]string `json:"itemAliases"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		panic("augments: augment-compatibility.json is not valid: " + err.Error())
	}
	byID = d.Augments
	itemsByName = make(map[string][]string, len(d.MethodItems))
	for k, v := range d.MethodItems {
		itemsByName[norm(k)] = v
	}
	itemsByID = make(map[string][]string, len(d.ItemAliases))
	for k, v := range d.ItemAliases {
		itemsByID[norm(k)] = v
	}
	var e struct {
		Equipment map[string]Profile `json:"equipmentSlots"`
	}
	if err := json.Unmarshal(rawEquipment, &e); err != nil {
		panic("augments: equipment-slots.json is not valid: " + err.Error())
	}
	equipment = e.Equipment
	var mg struct {
		MinGrade map[string]int `json:"minGrade"`
	}
	if err := json.Unmarshal(rawMinGrade, &mg); err != nil {
		panic("augments: augment-min-grade.json is not valid: " + err.Error())
	}
	minGrade = mg.MinGrade
	var c struct {
		Augments map[string]augment `json:"augments"`
	}
	if err := json.Unmarshal(rawClient, &c); err != nil {
		panic("augments: augment-fit-client.json is not valid: " + err.Error())
	}
	for id, g := range c.Augments {
		a, ok := byID[id]
		if !ok {
			a = augment{Name: g.Name}
		}
		a.Tags = g.Tags
		a.Rolls = g.Rolls
		byID[id] = a
	}
	fittable = map[string]bool{}
	for _, p := range equipment {
		for id, a := range byID {
			if !fittable[id] && len(a.Tags) > 0 && tagsMatch([]string{p.Tag}, a.Tags) {
				fittable[id] = true
			}
		}
	}
	for _, items := range []map[string][]string{itemsByName, itemsByID} {
		for key, tags := range items {
			if strings.HasSuffix(key, "schematic") {
				continue
			}
			for id, a := range byID {
				if !fittable[id] && len(a.Tags) > 0 && tagsMatch(tags, a.Tags) {
					fittable[id] = true
				}
			}
		}
	}
}

var fittable map[string]bool // augment ids that fit at least one item the data lists

// Fittable reports whether any item the data lists takes the augment (clothing, weapons, and the equipment of equipment-slots.json). An augment the game has that is not Fittable cannot be fitted here.
func Fittable(id string) bool { return fittable[id] }

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func norm(s string) string { return nonAlnum.ReplaceAllString(strings.ToLower(s), "") }

// Kinds of item. Clothing, weapons and the equipment of equipment-slots.json take augments.
const (
	KindClothing   = "clothing"
	KindWeapon     = "weapon"
	KindShield     = "shield"
	KindPowerPack  = "powerPack"
	KindVehiclePSU = "vehiclePsu"
	KindSchematic  = "schematic"
	KindOther      = "other"
	maxClothing    = 2
	maxWeapon      = 3
	maxShield      = 1
	maxPowerPack   = 1
	maxVehiclePSU  = 2
	maxAppliedSane = 20
)

// EquipmentOf returns the equipment profile of a template id. The match is on the exact id, as the console's is: HoltzmanShieldActiveDrain4, PowerPack_Unique_Regen_05,
// BuggyGenerator_PolarCap_6 (not Unique) and any _Schematic do not match, and no catalog name or category can make an item match.
func EquipmentOf(templateID string) (Profile, bool) { p, ok := equipment[templateID]; return p, ok }

// EquipmentTemplates lists the template ids of the equipment that takes augments, sorted.
func EquipmentTemplates() []string {
	out := make([]string, 0, len(equipment))
	for id := range equipment {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

var (
	clothingRe = regexp.MustCompile(`(?i)social|castoffs|garment|helmet|boots|gloves|stillsuit|still_suit|suit|top|bottom|shirt|pants|robe|cloak|hood|wearable|clothing|armor|chest|guard`)
	weaponRe   = regexp.MustCompile(`(?i)weapon|lasgun|lg\b|choamlg|spitdart|jabal|dmr|rifle|longrifle|logrifle|karpov|battle.?rifle|hark.?ar|unique.?ar|\bar\d*|br\d*|disruptor|smg|lmg|vulcan|atre.?lmg|drillshot|shotgun|scattergun|grda|pyrocket|fireball|flamethrower|rocket|missile|pistol|snubnose|rafiq|maula|sda|choamsda|uniquesda|melee|sword|blade|knife|dirk|rapier|kindjal|minotaur|dualblades|crysknife|dewreaper|ghola|hook`)
	schemaRe   = regexp.MustCompile(`(?i)schematic$`)
)

// KindOf classifies an item from its template id, in-game name and catalog category, as the console does (catalog category
// first, then the words in the id and name).
func KindOf(templateID, name, category string) string {
	if p, ok := equipment[templateID]; ok {
		return p.Kind
	}
	text := strings.ToLower(templateID + " " + name)
	cat := strings.ToLower(category)
	if cat == "schematics" || schemaRe.MatchString(text) {
		return KindSchematic
	}
	if cat == "clothing" || clothingRe.MatchString(text) {
		return KindClothing
	}
	if cat == "weapons" || weaponRe.MatchString(text) {
		return KindWeapon
	}
	return KindOther
}

// Tags is the item's augment tags: by in-game name first, then by template id. Empty when the item is not known to take augments.
func Tags(templateID, name string) []string {
	if p, ok := equipment[templateID]; ok {
		return []string{p.Tag}
	}
	if t := itemsByName[norm(name)]; len(t) > 0 {
		return t
	}
	return itemsByID[norm(templateID)]
}

// Limit is how many augments an item of this kind holds: 2 on clothing, 3 on a weapon, 1 on a shield or a power pack, 2 on a vehicle PSU, 0 otherwise.
func Limit(kind string) int {
	switch kind {
	case KindClothing:
		return maxClothing
	case KindWeapon:
		return maxWeapon
	case KindShield:
		return maxShield
	case KindPowerPack:
		return maxPowerPack
	case KindVehiclePSU:
		return maxVehiclePSU
	}
	return 0
}

func tagsMatch(item, aug []string) bool {
	for _, a := range aug {
		for _, i := range item {
			if i == a || strings.HasPrefix(i, a+".") {
				return true
			}
		}
	}
	return false
}

// Option is one augment that fits an item.
type Option struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Effects  []string `json:"effects"`            // at the best grade (5), as the console shows them
	MinGrade int      `json:"minGrade,omitempty"` // the lowest grade the game makes it at, when above 1 (#1399)
}

// MinGrade is the lowest grade an augment is made at: 1 for every augment but the ones augment-min-grade.json lists.
func MinGrade(id string) int {
	if g := minGrade[id]; g > 1 {
		return g
	}
	return 1
}

// Fit says what an item takes: its kind, how many augments it holds, and the augments that fit, sorted by name. An item that
// takes none has Limit 0 and no options.
type Fit struct {
	Kind    string   `json:"kind"`
	Limit   int      `json:"limit"`
	Options []Option `json:"options"`
}

// For returns what the item takes. Items whose tags are unknown get no options, never a guess.
func For(templateID, name, category string) Fit {
	kind := KindOf(templateID, name, category)
	f := Fit{Kind: kind, Options: []Option{}}
	if Limit(kind) == 0 {
		return f
	}
	tags := Tags(templateID, name)
	if len(tags) == 0 {
		return f
	}
	f.Limit = Limit(kind)
	if p, ok := equipment[templateID]; ok {
		f.Limit = p.Slots // the data's own count, which the kind's default must agree with (a test pins it)
	}
	for id, a := range byID {
		if len(a.Tags) > 0 && tagsMatch(tags, a.Tags) {
			f.Options = append(f.Options, Option{ID: id, Name: a.Name, Effects: effects(a, 5), MinGrade: MinGrade(id)})
		}
	}
	sort.Slice(f.Options, func(i, j int) bool {
		if f.Options[i].Name != f.Options[j].Name {
			return f.Options[i].Name < f.Options[j].Name
		}
		return f.Options[i].ID < f.Options[j].ID
	})
	return f
}

func effects(a augment, grade int) []string {
	if e := a.GradeEffects[fmt.Sprint(grade)]; len(e) > 0 {
		return e
	}
	if e := a.GradeEffects["5"]; len(e) > 0 {
		return e
	}
	if a.Summary != "" {
		return strings.Split(a.Summary, "; ")
	}
	return []string{}
}

// Check rejects a list of augments that does not fit the item: more than it holds, duplicates, or ones that do not fit.
func Check(templateID, name, category string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	f := For(templateID, name, category)
	if f.Limit == 0 {
		return fmt.Errorf("%s does not take augments (only the clothing, weapons, shields, power packs and vehicle PSUs known to the augment data do)", templateID)
	}
	if len(ids) > f.Limit {
		return fmt.Errorf("%s holds up to %d augments", templateID, f.Limit)
	}
	ok := make(map[string]bool, len(f.Options))
	for _, o := range f.Options {
		ok[o.ID] = true
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return fmt.Errorf("%s is listed twice", id)
		}
		seen[id] = true
		if !ok[id] {
			return fmt.Errorf("%s does not fit %s", id, templateID)
		}
	}
	return nil
}

// RollCount is how many stat rolls an augment has: one per entry of its data asset's StatsData in the game (augment-fit-client.json), so every roll is
// written, the base armor bonus entry that game 1.6.0.0 added to 13 armor augments included (operator decision, #1375). Only an augment missing from that
// file falls back to the console's rule: the most effects it lists at any grade.
func RollCount(id string) int {
	a, ok := byID[id]
	if !ok {
		return 1
	}
	if a.Rolls > 0 {
		return a.Rolls
	}
	n := 0
	for _, e := range a.GradeEffects {
		if len(e) > n {
			n = len(e)
		}
	}
	if n == 0 && a.Summary != "" {
		n = len(strings.Split(a.Summary, "; "))
	}
	if n == 0 {
		n = 1
	}
	return n
}

// Known reports whether the augment id is in the data.
func Known(id string) bool { _, ok := byID[id]; return ok }

// Name is the in-game name of an augment id.
func Name(id string) string { return byID[id].Name }

// Applied is one augment on an item as stored: its id, quality (the grade, 1 to 5) and roll data.
type Applied struct {
	ID       string
	Quality  json.RawMessage
	RollData json.RawMessage
}

// Perfect is a new augment at a grade with every stat roll at its best, as the console writes it. A grade below the augment's minimum (MinGrade) is raised to it: the game does not make the
// augment lower, so a quality below it is never stored.
func Perfect(id string, grade int) Applied {
	if m := MinGrade(id); grade < m {
		grade = m
	}
	rolls := make([]int, RollCount(id))
	for i := range rolls {
		rolls[i] = 1
	}
	rd, _ := json.Marshal(map[string]any{"AppliedEffectIndices": []int{}, "StatRolls": rolls})
	return Applied{ID: id, Quality: json.RawMessage(fmt.Sprint(grade)), RollData: rd}
}

var standaloneRe = regexp.MustCompile(`(?i)^T\d+_Augment_`)

// IsStandalone says whether a template id is an augment item itself (T6_Augment_Armor16, ...) rather than gear that takes augments:
// an id in the data, or one named like them (the console's rule).
func IsStandalone(template string) bool { return Known(template) || standaloneRe.MatchString(template) }

// StandaloneStats returns the item stats JSON of an augment item with every stat roll at its best (1), as the console gives one. The
// stats given are kept otherwise, including the effect indices of a roll already there.
func StandaloneStats(stats, template string) (string, error) {
	doc := map[string]json.RawMessage{}
	if strings.TrimSpace(stats) != "" {
		if err := json.Unmarshal([]byte(stats), &doc); err != nil {
			return "", fmt.Errorf("the item's stats are not readable: %w", err)
		}
	}
	indices := json.RawMessage("[]")
	var old []json.RawMessage
	if json.Unmarshal(doc["FAugmentItemStats"], &old) == nil && len(old) == 2 {
		var d struct {
			Indices json.RawMessage `json:"AppliedEffectIndices"`
		}
		if json.Unmarshal(old[1], &d) == nil && len(d.Indices) > 0 && d.Indices[0] == '[' {
			indices = d.Indices
		}
	}
	rolls := make([]int, RollCount(template))
	for i := range rolls {
		rolls[i] = 1
	}
	inner, err := json.Marshal(map[string]any{"AppliedEffectIndices": indices, "StatRolls": rolls})
	if err != nil {
		return "", err
	}
	doc["FAugmentItemStats"] = json.RawMessage("[[]," + string(inner) + "]")
	out, err := json.Marshal(doc)
	return string(out), err
}

// Stats returns the item stats JSON with its FAugmentedItemStats set to exactly the given augments (removed when none), every
// other part of the stats left as it was, and what the game keeps beside the three applied-augment lists inside FAugmentedItemStats (its first element and any other
// field of its second) kept too, as the console now does (#1399). The keys come out in the game's own (alphabetical) order.
func Stats(stats string, applied []Applied) (string, error) {
	if len(applied) > maxAppliedSane {
		return "", fmt.Errorf("at most %d augments", maxAppliedSane)
	}
	doc := map[string]json.RawMessage{}
	if strings.TrimSpace(stats) != "" {
		if err := json.Unmarshal([]byte(stats), &doc); err != nil {
			return "", fmt.Errorf("the item's stats are not readable: %w", err)
		}
	}
	// what the item already holds in FAugmentedItemStats besides the applied lists: kept as it is
	native0 := json.RawMessage("[]")
	native1 := map[string]json.RawMessage{}
	var old []json.RawMessage
	if json.Unmarshal(doc["FAugmentedItemStats"], &old) == nil && len(old) == 2 {
		if len(old[0]) > 0 && old[0][0] == '[' {
			native0 = old[0]
		}
		var m map[string]json.RawMessage
		if json.Unmarshal(old[1], &m) == nil {
			native1 = m
		}
	}
	delete(native1, "AppliedAugments")
	delete(native1, "AppliedAugmentQualities")
	delete(native1, "AppliedAugmentRollData")
	if len(applied) == 0 {
		if len(native1) == 0 && string(native0) == "[]" {
			delete(doc, "FAugmentedItemStats")
		} else {
			inner, err := json.Marshal(native1)
			if err != nil {
				return "", err
			}
			doc["FAugmentedItemStats"] = json.RawMessage("[" + string(native0) + "," + string(inner) + "]")
		}
	} else {
		names := make([]map[string]string, len(applied))
		quals := make([]json.RawMessage, len(applied))
		rolls := make([]json.RawMessage, len(applied))
		for i, a := range applied {
			names[i] = map[string]string{"Name": a.ID}
			quals[i] = a.Quality
			rolls[i] = a.RollData
		}
		nj, err := json.Marshal(names)
		if err != nil {
			return "", err
		}
		qj, err := json.Marshal(quals)
		if err != nil {
			return "", err
		}
		rj, err := json.Marshal(rolls)
		if err != nil {
			return "", err
		}
		native1["AppliedAugments"], native1["AppliedAugmentQualities"], native1["AppliedAugmentRollData"] = nj, qj, rj
		inner, err := json.Marshal(native1)
		if err != nil {
			return "", err
		}
		doc["FAugmentedItemStats"] = json.RawMessage("[" + string(native0) + "," + string(inner) + "]")
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// ReadApplied reads the augments already on an item.
func ReadApplied(stats string) []Applied {
	var doc map[string][]json.RawMessage
	if json.Unmarshal([]byte(stats), &doc) != nil {
		return nil
	}
	pair := doc["FAugmentedItemStats"]
	if len(pair) < 2 {
		return nil
	}
	var d struct {
		Names []struct {
			Name string `json:"Name"`
		} `json:"AppliedAugments"`
		Quals []json.RawMessage `json:"AppliedAugmentQualities"`
		Rolls []json.RawMessage `json:"AppliedAugmentRollData"`
	}
	if json.Unmarshal(pair[1], &d) != nil {
		return nil
	}
	out := make([]Applied, 0, len(d.Names))
	for i, n := range d.Names {
		a := Applied{ID: n.Name, Quality: json.RawMessage("1"), RollData: json.RawMessage(`{"AppliedEffectIndices":[],"StatRolls":[1]}`)}
		if i < len(d.Quals) {
			a.Quality = d.Quals[i]
		}
		if i < len(d.Rolls) {
			a.RollData = d.Rolls[i]
		}
		out = append(out, a)
	}
	return out
}
