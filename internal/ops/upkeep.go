package ops

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/kit/schema"
)

// waterDeviceCapacity is how much water each base device stores when full (FWaterStorageComponent.m_WaterStored),
// keyed by the lower-case building_type. Same values as the Dune Docker console's refill table
// (dune-awakening-selfhost-docker, console/api/src/duneDb.js WATER_TYPES, MIT, RedBlink).
// A building with a water component that is not listed is skipped and reported.
var waterDeviceCapacity = map[string]int64{
	"watercistern_placeable":                 5000,
	"mediumwatercistern_placeable":           25000,
	"largewatercistern_placeable":            100000,
	"windtrap_placeable":                     500,
	"largewindtrap_placeable":                500,
	"bloodwaterextractor_placeable":          1000,
	"bloodwaterextractionadvanced_placeable": 1000,
}

// RefillBaseWater fills every built Water Cistern, Windtrap, Large Windtrap and Blood Purifier in the save to its capacity.
// Single-player has one world and no per-base ownership worth splitting on, so it works on the whole save.
//
// The levels are read and the fill is written in one transaction, so two overlapping calls (a double click) cannot both plan from the
// same stale levels: the second one finds everything full and does nothing (audit L2 G09). A call that finds nothing to fill changes no
// rows, so it leaves no pending edit behind.
func (o *Ops) RefillBaseWater() (any, error) {
	var r waterFill
	_, err := o.S.Mutate("refill base water", func(m *save.Mut) error {
		var err error
		if r, err = refillBaseWaterTx(m); err != nil {
			return err
		}
		m.Desc = "refill base water: " + r.summary
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "filled": r.filled, "alreadyFull": r.full, "skippedUnknown": sortedCounts(r.unknown), "summary": r.summary}, nil
}

// waterFill is what a refill of base water found and did.
type waterFill struct {
	filled, full int            // devices filled, devices already full
	unknown      map[string]int // water devices of a kind with no known capacity, left alone
	summary      string         // what was filled, by in-game name ("2 Medium Water Cisterns, 1 Windtrap")
}

// refillBaseWaterTx is RefillBaseWater inside the edit m: it reads the levels and writes the fill through m, so it can share one edit with
// other jobs (the automatic pass). It sets no description.
func refillBaseWaterTx(m *save.Mut) (waterFill, error) {
	type target struct {
		entity any
		cap    int64
		name   string
	}
	var todo []target
	full := 0
	unknown := map[string]int{}
	rows, err := m.Query(`select p.id, lower(p.building_type) kind, fe.entity_id entity,
		cast(json_extract(fe.components,'$.FWaterStorageComponent[1].m_WaterStored') as integer) stored
		from placeables p
		join actor_fgl_entities afe on afe.actor_id=p.id
		join fgl_entities fe on fe.entity_id=afe.entity_id
		where p.is_hologram=0 and json_valid(fe.components,8) and json_type(fe.components,'$.FWaterStorageComponent') is not null order by p.id`)
	if err != nil {
		return waterFill{}, err
	}
	for _, r := range rows {
		kind := fmt.Sprint(r["kind"])
		capacity, known := waterDeviceCapacity[kind]
		if !known {
			unknown[kind]++
			continue
		}
		if cur, ok := r["stored"].(int64); ok && cur >= capacity {
			full++
			continue
		}
		todo = append(todo, target{r["entity"], capacity, waterName(kind)})
	}
	counts := map[string]int{}
	for _, t := range todo {
		counts[t.name]++
		if _, err := m.Exec(`update fgl_entities set components=jsonb_set(components,'$.FWaterStorageComponent[1].m_WaterStored',?) where entity_id=?`, t.cap, t.entity); err != nil {
			return waterFill{}, err
		}
	}
	return waterFill{len(todo), full, unknown, countSummary(counts)}, nil
}

// fuelSpec is what a power device burns and how full it can be, taken from the Dune Docker console (console/api/src/duneDb.js
// GENERATOR_TYPES and refillBaseGenerators, MIT, RedBlink): topUp are the fuels a refill writes (the first stocked one, else def),
// count are the fuels that count toward the total (a windtrap's four filter tiers all take up its volume), stack is the most the game
// keeps in one row, maxStacks the most rows, and total what the device is filled to. A fuel or spice generator is one stack of 499;
// an omnidirectional wind turbine takes Low-grade lubricant and a directional one Industrial-grade, five stacks of 100 filled to 499;
// a windtrap takes one stack of 5 filters. Unlike the console, which keeps whichever filter tier a windtrap holds, a windtrap here is
// always filled with the best filter for its kind (upgrade): the Standard Filter in a Windtrap, the Advanced Particulate Filter in a
// Large Windtrap, and a lower-grade filter already inside is changed to it.
type fuelSpec struct {
	topUp, count []string
	def          string
	stack        int64
	maxStacks    int
	total        int64
	upgrade      bool
}

// powerInventorySQL is the fuel inventory of the placeable p: the first inventory of type 3, which is what the Power tab reads and what a
// refill writes (audit L2 ARCH-6: the two used to find it differently). It is an expression to embed as a subquery over `placeables p`.
const powerInventorySQL = `select v.id from inventories v where v.actor_id=p.id and v.inventory_type=3 order by v.id limit 1`

var windtrapFilters = []string{"WindTrapFilter1", "WindTrapFilter2", "WindTrapFilter3", "WindTrapFilter4"}

var generatorFuel = map[string]fuelSpec{
	"generator_placeable":                  {[]string{"Oil"}, []string{"Oil"}, "Oil", 499, 1, 499, false},
	"spicegenerator_placeable":             {[]string{"SpicedFuelCell"}, []string{"SpicedFuelCell"}, "SpicedFuelCell", 499, 1, 499, false},
	"windturbineomnidirectional_placeable": {[]string{"WindTurbineLubricant1"}, []string{"WindTurbineLubricant1"}, "WindTurbineLubricant1", 100, 5, 499, false},
	"windturbinedirectional_placeable":     {[]string{"WindTurbineLubricant2"}, []string{"WindTurbineLubricant2"}, "WindTurbineLubricant2", 100, 5, 499, false},
	"windtrap_placeable":                   {[]string{"WindTrapFilter1", "WindTrapFilter2"}, windtrapFilters, "WindTrapFilter2", 5, 1, 5, true},
	"largewindtrap_placeable":              {[]string{"WindTrapFilter3", "WindTrapFilter4"}, windtrapFilters, "WindTrapFilter4", 5, 1, 5, true},
}

// RefillGenerators tops every built power device (generators, wind turbines, windtraps; placeholders that are not built yet are left
// alone) up to full, the way the console's refill does: partial stacks are filled before new rows are added, so a device never ends
// up with more rows than the game would have made itself. Nothing is removed.
func (o *Ops) RefillGenerators() (any, error) {
	var r powerFill
	_, err := o.S.Mutate("refill generators", func(m *save.Mut) error {
		var err error
		if r, err = refillGeneratorsTx(m); err != nil {
			return err
		}
		m.Desc = "refill power: " + r.summary
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "filled": r.filled, "alreadyFull": r.full, "skipped": r.skipped, "summary": r.summary}, nil
}

// powerFill is what a refill of power devices found and did.
type powerFill struct {
	filled, full int
	skipped      []string // devices that got nothing (no free slot)
	summary      string   // what was filled, by in-game name
}

// refillGeneratorsTx is RefillGenerators inside the edit m (the stacks are read and the fill is written through m), so it can share one edit
// with other jobs. It sets no description.
func refillGeneratorsTx(m *save.Mut) (powerFill, error) {
	type stackRow struct{ id, size int64 }
	type job struct {
		actor, inv int64
		name       string
		fuel       string
		spec       fuelSpec
		have       []stackRow // stacks of the chosen fuel, in slot order
		held       int64      // everything that counts toward the total
		retemplate int64      // a lower-grade filter row to change to the best one (0: none)
	}
	filled := 0
	full := 0
	var skipped []string
	byName := map[string]int{}
	rows, err := m.Query(`select p.id actor, lower(p.building_type) kind, (` + powerInventorySQL + `) inv
		from placeables p where p.is_hologram=0 order by p.id`)
	if err != nil {
		return powerFill{}, err
	}
	var jobs []job
	for _, r := range rows {
		spec, known := generatorFuel[fmt.Sprint(r["kind"])]
		if !known || r["inv"] == nil {
			continue
		}
		actor, _ := toInt(r["actor"])
		inv, _ := toInt(r["inv"])
		stocked, err := m.Query(`select id, stack_size, template_id from items where inventory_id=? order by position_index, id`, inv)
		if err != nil {
			return powerFill{}, err
		}
		fuel := spec.def
		if !spec.upgrade { // the first stocked fuel the device accepts is the one that is topped up
			for _, s := range stocked {
				if t := fmt.Sprint(s["template_id"]); containsFold(spec.topUp, t) {
					fuel = t
					break
				}
			}
		}
		j := job{actor: actor, inv: inv, name: powerName(fmt.Sprint(r["kind"])), fuel: fuel, spec: spec}
		var lower []stackRow
		for _, s := range stocked {
			t := fmt.Sprint(s["template_id"])
			id, _ := toInt(s["id"])
			sz, _ := toInt(s["stack_size"])
			switch {
			case strings.EqualFold(t, fuel):
				j.have = append(j.have, stackRow{id, sz})
				j.held += sz
			case spec.upgrade && containsFold(spec.topUp, t): // a lower grade of the same kind of filter
				lower = append(lower, stackRow{id, sz})
			case containsFold(spec.count, t): // takes up room but is never topped up
				j.held += sz
			}
		}
		if len(j.have) == 0 && len(lower) > 0 { // change the lower-grade filter to the best one instead of adding a second row
			j.retemplate = lower[0].id
			j.have = []stackRow{lower[0]}
			j.held += lower[0].size
		}
		if j.held >= spec.total && j.retemplate == 0 {
			full++
			continue
		}
		jobs = append(jobs, j)
	}
	for _, j := range jobs {
		if j.retemplate != 0 {
			if _, err := m.Exec(`update items set template_id=? where id=?`, j.fuel, j.retemplate); err != nil {
				return powerFill{}, err
			}
		}
		need := j.spec.total - j.held
		start := need
		for _, s := range j.have { // top up what is there
			if need <= 0 {
				break
			}
			add := min(need, max(j.spec.stack-s.size, 0))
			if add == 0 {
				continue
			}
			if _, err := m.Exec(`update items set stack_size=? where id=?`, s.size+add, s.id); err != nil {
				return powerFill{}, err
			}
			need -= add
		}
		rowsNow := len(j.have)
		for need > 0 && rowsNow < j.spec.maxStacks { // then add stacks
			qty := min(need, j.spec.stack)
			if _, err := giveInTx(m, j.inv, j.fuel, qty, 0); err != nil {
				if err.Error() == "inventory is full" { // other items fill its slots: leave the rest, keep going
					skipped = append(skipped, fmt.Sprintf("%s #%v (no free slot)", j.name, j.actor))
					break
				}
				return powerFill{}, fmt.Errorf("%s #%v: %w", j.name, j.actor, err)
			}
			need -= qty
			rowsNow++
		}
		if need < start || j.retemplate != 0 { // one that got nothing (no free slot) is not counted
			filled++
			byName[j.name]++
		}
	}
	return powerFill{filled, full, skipped, countSummary(byName)}, nil
}

func containsFold(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

// A vehicle module's full durability is set by its vehicle family and the kind of part, and is the same at every tier (Mk1 to Mk6, and the
// unique variants of a part): a family has a base durability, a chassis has twice that and a hull (cabin, cockpit, tail) one and a half
// times, and the spice container of a Sandcrawler counts as a hull. The item pages of the Dune Awakening database list these (checked on
// every vehicle part in the game's item list), and the saved modules of the templates reached exactly these values and never passed them.
var vehicleFamilyBase = []struct {
	prefix string  // lower-case start of the template id
	base   float64 // durability of an engine, PSU, wing/tread, storage, boost, launcher, scanner...
}{
	{"sandbike", 1000}, {"treadwheel", 1000}, {"buggy", 1750}, {"ornithopterlight", 1750},
	{"ornithoptermedium", 2000}, {"ornithoptertransport", 3000}, {"sandcrawler", 2500},
}

// vehiclePartFactor is the part kind (the start of what follows the family in a template id) and how many times the base it lasts.
var vehiclePartFactor = []struct {
	part   string
	factor float64
}{
	{"chassis", 2}, {"hull", 1.5}, {"spicecontainer", 1.5}, {"spiceheader", 1}, {"engine", 1}, {"generator", 1}, {"locomotion", 1},
	{"inventory", 1}, {"boost", 1}, {"launcher", 1}, {"scanner", 1}, {"mining", 1}, {"seat", 1}, {"passenger", 1},
}

// templateMaxDurability is the rule above as one case-insensitive GLOB per family and part, with its durability.
var templateMaxDurability = func() []struct {
	glob string
	max  float64
} {
	var out []struct {
		glob string
		max  float64
	}
	for _, f := range vehicleFamilyBase {
		for _, p := range vehiclePartFactor {
			out = append(out, struct {
				glob string
				max  float64
			}{f.prefix + p.part + "*", f.base * p.factor})
		}
	}
	return out
}()

const (
	moduleCurrent = `json_extract(stats,'` + schema.VehicleModuleCurrentDurability + `')`
	moduleDecayed = `json_extract(stats,'` + schema.VehicleModuleDecayedMaxDurability + `')`
)

// moduleRuleSQL is a module template's full durability from the tables above, or null for a template they do not cover. The scrap tier
// (template ids ending in _0) and the Polar generators (a name that contains "polar": the PolarCap placeholders of earlier saves and any Polar module of game 1.6.0.0) are never
// taken from the rule: the first always records its own maximum, and the second has no page in the database to check. The patterns and numbers come from the tables, never from a request.
//
// Every Polar module id of the catalogs contains "polarcap", which the earlier glob already left out; the wider "polar" only matters for a name nobody has seen yet (a Polar module
// of game 1.6.0.0 that is not named PolarCap, #1339), and then it is the safe direction: no number is taken from the table for it.
func moduleRuleSQL() string {
	var b strings.Builder
	b.WriteString("case when lower(template_id) glob '*_0' or lower(template_id) glob '*polar*' then null")
	for _, t := range templateMaxDurability {
		fmt.Fprintf(&b, " when lower(template_id) glob '%s' then %.1f", t.glob, t.max) // always a decimal: the game writes durability as a float
	}
	b.WriteString(" end")
	return b.String()
}

// moduleMaxSQL is what a repair raises a module to: its template's full durability when the tables know it (a repair here makes the
// module as good as new, so the maximum a workbench repair wore down is restored too), else the maximum recorded in its row, else null.
//
// When both exist the larger one wins: a repair only raises, so a module that records a maximum above what the table says for its template
// keeps that maximum instead of being cut down to the table's (audit L2 DBA-6: SandbikeEngine_6 with 1200 recorded became 1000).
//
// Game 1.6.0.0 (#1335, #1339): when the save has vehicle_modules.quality_level (quality true), a module whose quality is not 0 has no known maximum at all. Nothing shows that a
// rolled quality leaves the module's full durability as the table says, and the maximum its own row records may already be worn down by a workbench repair, so raising it to that
// number would report a worn module as repaired and show it at 100 %. Such a module is left alone, shown without a percentage and counted as "without a known maximum" (every
// module of the saves seen has quality 0). A NULL quality counts as 0 (the column is NOT NULL, so this only guards a layout that is not known). The coalesce states that; it does not
// change the answer, because the case-when below falls to its else branch for a NULL quality anyway (NULL <> 0 is not true). The test of it is a characterization test, not a regression test.
func moduleMaxSQL(quality bool) string {
	rule := moduleRuleSQL()
	max := "max(coalesce(" + rule + ", " + moduleDecayed + "), coalesce(" + moduleDecayed + ", " + rule + "))"
	if quality {
		return "case when coalesce(quality_level,0) <> 0 then null else " + max + " end"
	}
	return max
}

// RepairVehicles makes every vehicle module as good as new: CurrentDurability goes to the module template's full durability, and a
// recorded DecayedMaxDurability (what repairs at a workbench wear down) goes back to it too. A template the tables do not cover keeps the
// maximum it records and is raised to that; a module with neither is counted and left alone rather than guessed.
func (o *Ops) RepairVehicles() (any, error) { return o.RepairVehiclesBelow(100) }

// RepairVehiclesBelow repairs the modules of the player's own vehicles whose durability is below pct percent of the full durability
// (1 to 100, the console's "Repair Below"). Modules with no known full durability are left alone.
func (o *Ops) RepairVehiclesBelow(pct int64) (any, error) { return o.RepairVehiclesWhere(pct, 0) }

// RepairVehiclesWhere is RepairVehiclesBelow limited to one vehicle (vehicleID, which must be one of the player's own); 0 means all
// of them.
func (o *Ops) RepairVehiclesWhere(pct, vehicleID int64) (any, error) {
	if pct < 1 || pct > 100 {
		return nil, apierr.New(apierr.ErrBadArgument, "the repair threshold must be between 1 and 100 percent")
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	if vehicleID != 0 {
		if own, _ := o.S.One(`select 1 x from vehicles where id=? and id in (`+ownedVehicleSQL+`)`, vehicleID, p.Controller); own == nil {
			return nil, errors.New("that vehicle is not one of yours")
		}
	}
	counted := o.S.VehicleModulesHaveQuality() // the counts below and the write use this one answer; the edit asks again and stops if it differs (repairVehiclesWith)
	max := moduleMaxSQL(counted)
	scope := repairScopeSQL
	rows, err := o.S.Query(`select count(*) total,
		coalesce(sum(case when `+max+` is not null and coalesce(`+moduleCurrent+`,0) < `+max+` * ?/100.0 then 1 else 0 end),0) repairable,
		coalesce(sum(case when `+max+` is null then 1 else 0 end),0) nomax`+scope, pct, p.Controller, vehicleID, vehicleID)
	if err != nil {
		return nil, err
	}
	noMax, err := templatesWithoutKnownMax(o.S.Query, p.Controller, vehicleID, max)
	if err != nil {
		return nil, err
	}
	var n int64
	_, err = o.S.Mutate("repair vehicles", func(m *save.Mut) error {
		var err error
		if n, err = repairVehiclesWith(m, p.Controller, pct, vehicleID, &counted); err != nil {
			return err
		}
		m.Desc = fmt.Sprintf("repair vehicles below %d%%: %d modules", pct, n)
		if vehicleID != 0 {
			m.Desc = fmt.Sprintf("repair vehicle %d below %d%%: %d modules", vehicleID, pct, n)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "modules": rows[0]["total"], "repaired": n, "withoutKnownMax": rows[0]["nomax"], "withoutKnownMaxTemplates": noMax}, nil
}

// repairScopeSQL is the from-and-where of the modules a repair looks at: those of the character's own vehicles that have a durability record (parameters: the controller id, the
// vehicle id twice; vehicle id 0 means all of them). The counts of the manual repair and the notes of the automatic one use the same scope.
const repairScopeSQL = ` from vehicle_modules where vehicle_id in (` + ownedVehicleSQL + `) and json_valid(stats,8) and json_type(stats,'` + schema.VehicleModuleDurabilityKey + `') is not null and (? = 0 or vehicle_id = ?)`

// templatesWithoutKnownMax lists the module templates in the repair's scope that have no known maximum (max is the moduleMaxSQL expression the caller counts with), the ones a repair
// leaves alone. query is the session's query, or the edit's own inside an edit.
func templatesWithoutKnownMax(query func(string, ...any) ([]save.Row, error), controller, vehicleID int64, max string) ([]string, error) {
	rows, err := query(`select distinct template_id t`+repairScopeSQL+` and `+max+` is null order by template_id`, controller, vehicleID, vehicleID)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rows {
		if t, ok := r["t"].(string); ok {
			out = append(out, t)
		}
	}
	return out, nil
}

// repairVehiclesTx is the write of RepairVehiclesWhere inside the edit m, for the character with this controller id (vehicleID 0: all of
// the character's vehicles). It returns how many modules it repaired; a module already at its full durability is not written, so a pass
// that finds everything repaired changes no rows. The threshold (1 to 100) is not checked here.
func repairVehiclesTx(m *save.Mut, controller, pct, vehicleID int64) (int64, error) {
	return repairVehiclesWith(m, controller, pct, vehicleID, nil)
}

// repairVehiclesWith is repairVehiclesTx for a caller that has already counted what the repair will do under one answer to "has vehicle_modules a quality column" (counted). The
// answer is asked again inside the edit (so a put-back onto a file of the other layout sees it change), and when it is not the one the counts used the edit stops and writes
// nothing: the numbers the person is told (repaired, without a known maximum) and the rows written must come from the same rule (#1339). A nil counted asks nothing of the caller.
func repairVehiclesWith(m *save.Mut, controller, pct, vehicleID int64, counted *bool) (int64, error) {
	quality, err := moduleQualityColumn(m)
	if err != nil {
		return 0, err
	}
	if counted != nil && *counted != quality {
		return 0, apierr.New(apierr.ErrConflict, "The save's table layout changed while the repair was being worked out, so it was not applied. Nothing was changed.")
	}
	max := moduleMaxSQL(quality)
	// current durability goes to the full value; a recorded decayed maximum goes there too when it is below it (one that is already
	// at or above the full value is never written, so a repair cannot lower it)
	res, err := m.Exec(`update vehicle_modules set stats=case
			when `+moduleDecayed+` is not null and `+moduleDecayed+` < `+max+` then
				jsonb_set(jsonb_set(stats,'`+schema.VehicleModuleCurrentDurability+`', `+max+`),'`+schema.VehicleModuleDecayedMaxDurability+`', `+max+`)
			else jsonb_set(stats,'`+schema.VehicleModuleCurrentDurability+`', `+max+`) end
		where vehicle_id in (`+ownedVehicleSQL+`) and json_valid(stats,8) and json_type(stats,'`+schema.VehicleModuleDurabilityKey+`') is not null
		and `+max+` is not null
		and coalesce(`+moduleCurrent+`,0) < `+max+` * ?/100.0 and (? = 0 or vehicle_id = ?)`, controller, pct, vehicleID, vehicleID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func sortedCounts(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k, n := range m {
		out = append(out, fmt.Sprintf("%s x%d", strings.TrimSuffix(k, "_placeable"), n))
	}
	sort.Strings(out)
	return out
}

// plural is the plural of an in-game building name ("Windtrap" -> "Windtraps").
func plural(name string) string { return name + "s" }

// countSummary lists what a refill changed by in-game name, most numerous first ("2 Medium Water Cisterns, 1 Windtrap").
func countSummary(counts map[string]int) string {
	names := make([]string, 0, len(counts))
	for n := range counts {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	parts := make([]string, 0, len(names))
	for _, n := range names {
		if counts[n] == 1 {
			parts = append(parts, "1 "+n)
		} else {
			parts = append(parts, fmt.Sprintf("%d %s", counts[n], plural(n)))
		}
	}
	return strings.Join(parts, ", ")
}

// powerName is the in-game name of a power building by its building_type (lower case).
func powerName(kind string) string {
	for _, k := range powerKinds {
		if k.Kind == kind {
			return k.Name
		}
	}
	return kind
}

// waterName is the in-game name of a water building by its building_type (lower case).
func waterName(kind string) string {
	if n, ok := waterNames[kind]; ok {
		return n
	}
	return kind
}
