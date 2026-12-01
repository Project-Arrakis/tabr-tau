package ops

import (
	"math"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/kit/schema"
)

// vehicleType is the kind of vehicle from its blueprint name: "BP_Sandbike_CHOAM" is a "Sandbike".
func vehicleType(name string) string {
	n := strings.TrimPrefix(name, "BP_")
	if i := strings.Index(n, "_"); i > 0 {
		n = n[:i]
	}
	if n == "" {
		return name
	}
	return n
}

// vehicleDetails adds what the console's vehicle row and its expanded view show, all read from the save and never guessed:
//
//	condition  the durability of the weakest module in percent (current / full durability), nil when no module has a known full durability and nil when a module of a quality
//	           other than 0 (game 1.6.0.0) has a durability record: its full durability is not known, so the figure could read 100 % while that module is nearly broken
//	fuel       the current fuel from the vehicle component, nil when there is none; fuelMax and fuelPercent (never above 100) come from the tank of the chassis (tankOf)
//	components every module with its durability: current (0 when the record leaves it out; nil without a durability record), max (the full
//	           durability a repair raises it to, moduleMaxSQL; nil when unknown) and percent only where both are known
//	cargo      the cargo hold, the inventory with inventory_type 0 (a vehicle's other inventories are per-component holds with no
//	           capacity), with its items and its room (slots, volume, slots used, volume used, and noHold when the vehicle has no storage part: cargolimits.go); nil when the
//	           vehicle has none
func (o *Ops) vehicleDetails(v map[string]any) {
	// max is the rule a repair uses, so the figures here and a repair agree: a maximum worn down below the full durability shows as wear
	quality := o.S.VehicleModulesHaveQuality()
	gradedSQL := "0"
	if quality {
		gradedSQL = "case when coalesce(quality_level,0) <> 0 then 1 else 0 end"
	}
	mods, _ := o.S.Query(`select id, template_id,
			case when json_type(stats,'`+schema.VehicleModuleDurabilityKey+`') is not null then coalesce(`+moduleCurrent+`,0) end current,
			`+moduleMaxSQL(quality)+` max, `+gradedSQL+` graded
		from vehicle_modules where vehicle_id=? order by id`, v["id"])
	var lowest *float64
	graded := false // a module of a quality other than 0 that has a durability record: its full durability is not known (moduleMaxSQL), so it cannot take part in the weakest-part figure
	comps := make([]map[string]any, 0, len(mods))
	moduleIDs := make([]string, 0, len(mods))
	for _, m := range mods {
		if id, ok := m["template_id"].(string); ok {
			moduleIDs = append(moduleIDs, id)
		}
		c := map[string]any{"template_id": m["template_id"], "current": m["current"], "max": m["max"], "percent": nil}
		if g, _ := toFloat(m["graded"]); g != 0 && m["current"] != nil {
			graded = true
		}
		cur, ok1 := toFloat(m["current"])
		mx, ok2 := toFloat(m["max"])
		if ok1 && ok2 && mx > 0 {
			pct := cur / mx * 100
			if pct > 100 {
				pct = 100
			}
			c["percent"] = pct
			if lowest == nil || pct < *lowest {
				x := pct
				lowest = &x
			}
		}
		comps = append(comps, c)
	}
	v["components"] = comps
	v["condition"] = nil
	// A graded module drops out of the weakest-part figure (it has no known maximum), so with one present the figure could read 100 % while that module is nearly broken (#1341).
	// The vehicle-level figure is then not known (nil, which the page shows as "-"); the modules keep their own figures, and the graded one shows none.
	if lowest != nil && !graded {
		v["condition"] = *lowest
	}

	v["fuel"] = nil
	if f, _ := o.S.One(`select json_extract(f.components,'$.FVehicleComponent[1].CurrentFuel') fuel
		from actor_fgl_entities a join fgl_entities f on f.entity_id=a.entity_id
		where a.actor_id=? and json_valid(f.components,8) and json_type(f.components,'$.FVehicleComponent') is not null`, v["id"]); len(f) > 0 && f["fuel"] != nil {
		v["fuel"] = f["fuel"]
		// where the tank of this vehicle is known (its chassis's, else its class's measured one), say how big it is and how full it is; otherwise the number stands alone
		if cur, ok := toFloat(f["fuel"]); ok {
			if tank, known := tankOf(blueprintClass(v["class"]), moduleIDs); known && tank > 0 {
				v["fuelMax"] = tank
				v["fuelPercent"] = math.Min(100, cur/tank*100)
			}
		}
	}

	v["cargo"] = nil
	if hold, _ := o.S.One(`select id, max_item_count slots, max_item_volume volume from inventories where actor_id=? and inventory_type=0 order by id limit 1`, v["id"]); len(hold) > 0 {
		items, _ := o.S.Query(`select id, template_id, stack_size, quality_level, position_index from items where inventory_id=? order by position_index`, hold["id"])
		// slots: what the vehicle's parts give (cargolimits.go); nil when the hold has no recorded limit. used: the slots in use, the distinct positions of its items
		// (the count a give works with), which is not the number of rows when the file has two rows in one slot. noHold: the vehicle has no storage part, so Add item is not offered.
		slots, known := holdSlots(hold["slots"], moduleIDs)
		used := map[any]bool{}
		for _, it := range items {
			used[it["position_index"]] = true
		}
		c := map[string]any{"inventory_id": hold["id"], "slots": nil, "volume": hold["volume"], "used": int64(len(used)), "volumeUsed": nil, "volumeUnknown": int64(0), "noHold": known && slots == 0, "items": items}
		if known {
			c["slots"] = slots
		}
		// volumeUsed: what the hold holds by volume (#1231), by the count a give works with (giveupto.go); volumeUnknown: the units with no known volume, counted as none there.
		// volumeUsed stays nil when it cannot be read, so the page shows no figure rather than a wrong one.
		if id, ok := hold["id"].(int64); ok {
			if vol, unknown, err := inventoryVolumeUsedInTx(o.S, id); err == nil {
				c["volumeUsed"], c["volumeUnknown"] = vol, unknown
			}
		}
		v["cargo"] = c
	}
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int64:
		return float64(n), true
	}
	return 0, false
}
