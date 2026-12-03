package ops

import (
	"math"
	"strconv"
)

// maxIntel is the cap the console applies to spendable Intel (MAX_INTEL_POINTS).
const maxIntel = 2779

// baseMaxHealth is the character's maximum health before Vitality bonuses. The save stores only the current health, so the
// maximum is shown as "at least this" and never as a value read from the game (the console also marks it estimated).
const baseMaxHealth = 150

// maxHeatExhaustion is the end of the sunstroke bar (HeatstrokeMax and HeatstrokeThreshold of the game's hydration table, #1409). The save holds the bar's value but not its
// maximum, so the page says the 100 is the game's table value and not a number read from the save.
const maxHeatExhaustion = 100

// Summary is the Player Summary header of the console's player view, read from the save: identity, level, XP, skill points,
// Intel, vitals, faction alignment, database ids and the currency balances. Read-only.
func (o *Ops) Summary() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	out := map[string]any{"name": p.Name, "guild": nil}

	if st, _ := o.S.One(`select online_status, player_state_id from player_state where id=?`, p.Controller); len(st) > 0 {
		out["status"] = "Offline"
		if n, _ := st["online_status"].(int64); n > 0 {
			out["status"] = "Online"
		}
		out["ids"] = map[string]any{"actor": p.Pawn, "account": p.Account, "controller": p.Controller, "playerState": st["player_state_id"]}
	}
	// the map is the one the player is on, the controller's, as for every action that works from the character's place (#699); "parked" says when the body is somewhere else
	if here, err := readCharacterPlace(o.S.One, p, false); err == nil && here.Map != "" {
		out["map"] = here.Map
		if here.Parked != nil {
			out["parked"] = here.Parked.Error()
		}
	} else if a, _ := o.S.One(`select map from actors where id=?`, p.Pawn); len(a) > 0 {
		out["map"] = a["map"]
	}
	if acc, _ := o.S.One(`select platform_name, platform_id, funcom_id, "user" fls_id from accounts where id=?`, p.Account); len(acc) > 0 {
		out["identity"] = map[string]any{"platform": acc["platform_name"], "platformId": acc["platform_id"], "funcomId": acc["funcom_id"], "flsId": acc["fls_id"]}
	}

	// The character's own faction row belongs to the controller, not to the pawn.
	if f, _ := o.S.One(`select f.name from player_faction pf join factions f on f.id=pf.faction_id where pf.actor_id=?`, p.Controller); len(f) > 0 {
		out["faction"] = f["name"]
	}

	// Level, XP and skill points live in the character's FLevelComponent.
	lv, _ := o.S.One(`select json_extract(f.components,'$.FLevelComponent[1].TotalXPEarned') xp,
			json_extract(f.components,'$.FLevelComponent[1].TotalSkillPoints') total,
			json_extract(f.components,'$.FLevelComponent[1].UnspentSkillPoints') unspent,
			json_extract(f.components,'$.FHealthComponent[1].m_CurrentHealth') health
		from actor_fgl_entities a join fgl_entities f on f.entity_id=a.entity_id where a.actor_id=? and a.slot_name='DuneCharacter'`, p.Pawn)
	if xp, ok := toInt(lv["xp"]); ok {
		out["xp"] = xp
		out["level"] = xpToLevel(xp)
	}
	if total, ok := toInt(lv["total"]); ok {
		unspent, _ := toInt(lv["unspent"])
		out["skillPoints"] = map[string]any{"unspent": unspent, "total": total}
	}

	if in, _ := o.S.One(`select json_extract(properties,'$.TechKnowledgePlayerComponent.m_TechKnowledgePoints') points from actors where id=?`, p.Pawn); len(in) > 0 && in["points"] != nil {
		out["intel"] = map[string]any{"points": in["points"], "max": maxIntel}
	}

	gas, _ := o.S.One(`select json_extract(gas_attributes,'$.DuneHydrationAttributeSet.CurrentHydration.CurrentValue') hydration,
		json_extract(gas_attributes,'$.DuneSpiceAddictionAttributeSet.SpiceAddictionLevel.CurrentValue') addiction,
		json_extract(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue') cold,
		json_type(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue') coldtype,
		json_extract(gas_attributes,'$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue') heat,
		json_type(gas_attributes,'$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue') heattype,
		case when json_valid(properties, 8) then json_type(properties,'$.BP_DunePlayerCharacter_C.m_bHeatstroke') end sunstroketype,
		case when json_valid(properties, 8) then json_extract(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount') end frostbite,
		case when json_valid(properties, 8) then json_type(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount') end frosttype from actors where id=?`, p.Pawn)
	out["vitals"] = map[string]any{
		"health": lv["health"], "healthMinMax": baseMaxHealth,
		"hydration": gas["hydration"], "maxHydration": maxHydration,
		"spiceAddiction": gas["addiction"], "maxSpiceAddiction": 10,
		// The cold the character has built up (game 1.6.0.0), read as it is saved; nil for a save with no cold record (made before 1.6.0.0). The save holds no maximum
		// and no protection value, so none is shown.
		"cold": coldNumber(gas["cold"], gas["coldtype"]), "frostbiteStacks": coldNumber(gas["frostbite"], gas["frosttype"]),
		// Sunstroke (#1409), read as the save holds it: the HeatExhaustion bar (a number) and the sunstroke flag (a JSON boolean). nil for no record or the wrong type: the page shows a dash, never a 0.
		"heatExhaustion": coldNumber(gas["heat"], gas["heattype"]), "maxHeatExhaustion": maxHeatExhaustion, "sunstroke": savedBool(gas["sunstroketype"]),
	}
	// An estimate of the stage the level is in (see coldStage); nil for no record and for a level under the first threshold.
	out["vitals"].(map[string]any)["coldStage"] = coldStage(out["vitals"].(map[string]any)["cold"])

	// Two different balances: the virtual currency (Solari in wallet is id 0, the secondary wallet id 1) and the Solari item
	// stacks in the backpack. Both are shown, under those names everywhere on the page.
	tiles := []map[string]any{}
	bal := map[int64]any{}
	rows, _ := o.S.Query(`select currency_id, balance from player_virtual_currency_balances where player_controller_id=? order by currency_id`, p.Controller)
	for _, r := range rows {
		if id, ok := toInt(r["currency_id"]); ok {
			bal[id] = r["balance"]
		}
	}
	labels := map[int64]string{0: "Solari in wallet", 1: "House credit in wallet"}
	for id := int64(0); id <= 1; id++ { // the two expected wallets are always shown, 0 when absent
		b, ok := bal[id]
		if !ok {
			b = int64(0)
		}
		tiles = append(tiles, map[string]any{"label": labels[id], "balance": b})
		delete(bal, id)
	}
	for id, b := range bal {
		tiles = append(tiles, map[string]any{"label": "Currency " + strconv.FormatInt(id, 10), "balance": b})
	}
	// Processed Ice is the Ice entry of the game's currency table (1.6.0.0) but not a wallet balance: it is an item, counted from the stacks the character
	// carries (every inventory of the pawn, the way Solari in backpack is counted). Always shown, 0 when there is none. Both item tiles follow the Solari wallet.
	items := []map[string]any{{"label": "Solari in backpack", "balance": o.solari(p)}, {"label": "Ice in backpack", "balance": o.processedIce(p)}}
	tiles = append(tiles[:1], append(items, tiles[1:]...)...)
	out["currency"] = tiles
	return out, nil
}

// savedBool reads a saved JSON boolean from the type SQLite found ("true" or "false"). Anything else (no record, a number, text such as "true", an object) is nil, so a
// flag the save does not hold is never shown as false.
func savedBool(kind any) any {
	switch kind {
	case "true":
		return true
	case "false":
		return false
	}
	return nil
}

// coldNumber reads a saved number the way the hydration record is read: a JSON number, or the text an older save holds ("17.468349"); kind is the JSON type
// SQLite found. Anything else (no record, a boolean, an object, text that is not a number) is nil, so the page shows a dash, never a made-up zero.
func coldNumber(v, kind any) any {
	switch kind {
	case "integer", "real":
		switch n := v.(type) {
		case float64:
			return n
		case int64:
			return float64(n)
		}
	case "text":
		if str, ok := v.(string); ok {
			if f, err := strconv.ParseFloat(str, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
				return f
			}
		}
	}
	return nil
}

// coldStage names the stage a saved cold level reaches, as an ESTIMATE: under 33 none (nil), from 33 "Cold", from 70 "Deep Cold", from 100 "Frostbite". The saved level is in
// absolute units (a character after a cold session held 10.555532); that the bar's maximum is 100 is plausible but not proven, because the save holds no ColdLevelMax.
// So the thresholds are guesses on that scale: the page says "estimate" in a tooltip and shows no percent. nil (no stage shown) for no record.
func coldStage(cold any) any {
	c, ok := cold.(float64)
	switch {
	case !ok:
		return nil
	case c >= 100:
		return "Frostbite"
	case c >= 70:
		return "Deep Cold"
	case c >= 33:
		return "Cold"
	}
	return nil
}

// processedIceTemplate is the item behind the Ice entry of the game's currency table (DT_Currencies, game 1.6.0.0); the game does not show it in the wallet.
const processedIceTemplate = "ProcessedIce"

// processedIce is the sum of every ProcessedIce stack in any inventory of the pawn (backpack, loadout and the rest: no inventory_type filter, the same query as the Solari
// item stacks, because the game spends its Ice currency from everywhere the player carries items), 0 when there is none. Another character's stacks do not count. Read only.
func (o *Ops) processedIce(p player) int64 {
	r, _ := o.S.One(`select coalesce(sum(i.stack_size),0) n from items i join inventories v on v.id=i.inventory_id
		where v.actor_id=? and i.template_id=?`, p.Pawn, processedIceTemplate)
	n, _ := r["n"].(int64)
	return n
}

func toInt(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case float64:
		return int64(n), true
	}
	return 0, false
}
