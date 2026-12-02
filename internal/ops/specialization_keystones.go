package ops

import (
	"sort"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
)

// The keystones of one specialization, listed (read only, #1379).
//
// Which keystones belong to a specialization: the save's specialization_keystones_map names every keystone, and a name starts with the specialization it belongs to
// ("Crafting_CraftingKeystone_..."): the same rule the Keystones N / M figure above uses (Specs counts the map's names with that prefix, and the purchased ones among them).
// So the list is that same set: a keystone of the map is "earned" when purchased_specialization_keystones holds it for the character and "not earned" when it does not, and
// the list is as long as the total and holds as many earned entries as the owned count. Nothing is taken from anywhere else to decide membership or earned.
//
// What the game's own list (internal/catalog keystones.json, made by tools/keystonesgen from the track assets DA_<Line>Track) adds: the name the game shows for a keystone and its
// level, used to put the list in the game's order. A map name the game's list does not have shows without a name (the page then shows the id), and goes last.

// SpecKeystone is one keystone of a specialization.
type SpecKeystone struct {
	ID     string `json:"id"`             // the save's name for the keystone (specialization_keystones_map.name)
	Name   string `json:"name,omitempty"` // the name the game shows, when the game's list has the id
	Earned bool   `json:"earned"`         // the character has bought it
}

// specKeystones lists the keystones of the save's map that belong to the line, in the game's order (level, then id; ids the game's list lacks last, by id), and says how many keystones
// the game lists for the line that the save's map does not hold. A read error gives an empty list: the counts beside it come from their own queries, as before.
func (o *Ops) specKeystones(controller int64, line string) ([]SpecKeystone, int) {
	rows, err := o.S.Query(`select m.name n, p.keystone_id is not null e
		from specialization_keystones_map m
		left join purchased_specialization_keystones p on p.keystone_id=m.id and p.player_id=?
		where substr(m.name,1,?)=? order by m.name`, controller, len(line)+1, line+"_")
	list := make([]SpecKeystone, 0, len(rows))
	inSave := map[string]bool{}
	if err == nil {
		for _, r := range rows {
			id, _ := r["n"].(string)
			e, _ := toInt(r["e"])
			k := SpecKeystone{ID: id, Earned: e != 0}
			if info, ok := catalog.Keystone(id); ok {
				k.Name = info.Name
			}
			inSave[id] = true
			list = append(list, k)
		}
	}
	order := func(id string) (int, bool) {
		info, ok := catalog.Keystone(id)
		return info.Level, ok
	}
	sort.SliceStable(list, func(i, j int) bool {
		li, oi := order(list[i].ID)
		lj, oj := order(list[j].ID)
		if oi != oj {
			return oi // the game's list first
		}
		if oi && li != lj {
			return li < lj
		}
		return list[i].ID < list[j].ID
	})
	missing := 0
	for _, k := range catalog.LineKeystones(line) {
		if !inSave[k.ID] {
			missing++
		}
	}
	return list, missing
}
