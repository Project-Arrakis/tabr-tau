package ops

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// Duplicate this vehicle is the console's Spawn Vehicle for a single-player save (#112): a copy of one of the character's own vehicles, set down next to the
// character. The editor cannot ask the game to spawn one, so the copy is made of the rows a vehicle is made of in a save the game wrote (read from a real one):
//
//	actors                  the vehicle, with the reference's class, turn, properties and gas attributes
//	vehicles                its id
//	permission_actor        its record (type 2) and the character's permission_actor_rank (rank 1), which makes it the character's; the ranks of other players are not copied
//	actor_fgl_entities      two entities, one linked as Actor and one as VehicleInventory, and fgl_entities with their components
//	vehicle_modules         the modules (chassis, engine, hull, treads, ...), with the reference's stats
//	inventories             the cargo hold and the component holds, empty, and actor_inventories with their component hashes
//
// The cargo of the reference is not copied. The serial number and the blobs of the entities and the modules are copied as the reference has them. The game was checked once with such a copy (2026-10-27): it loaded a copy of a medium ornithopter, which flew, and an earlier copy of a light ornithopter also worked. Other kinds of vehicle were not tried. A stored vehicle (one in the vehicle backup) is refused, and the check found that refusal right.

var classNameRe = regexp.MustCompile(`^[A-Za-z0-9_]{1,120}$`)

// abandonedStamp is the time format of a vehicle's m_AbandonedTimestamp property ("2026.01.02-03.04.05", UTC).
const abandonedStamp = "2006.01.02-15.04.05"

// nextID is the id the next row of an AUTOINCREMENT table gets: above the largest id in use and above the table's sequence (a row the game deleted left its number
// behind). It is read inside the edit, and the insert names the id, so the statements an edit keeps for a put-back are the same ones whatever the file does.
func nextID(m *save.Mut, table string) (int64, error) {
	r, err := m.One(`select max(coalesce((select max(id) from `+table+`),0), coalesce((select seq from sqlite_sequence where name=?),0)) n`, table)
	if err != nil {
		return 0, err
	}
	n, ok := toInt(r["n"])
	if !ok {
		return 0, fmt.Errorf("could not read the next id of %s", table)
	}
	return n + 1, nil
}

// newEntityIDs gives a copy its own entity ids. An entity id is a 32-bit prefix and a 32-bit counter (the entities of one vehicle share the prefix and sit a few
// counts apart). Each new id keeps the prefix and the distance to the others, and starts above every counter the prefix already has, so it is not one the
// save holds. taken is every entity id in the save.
func newEntityIDs(ids []int64, taken map[int64]bool) ([]int64, error) {
	maxLow := map[uint64]uint64{}
	for id := range taken {
		u := uint64(id)
		if low := u & 0xFFFFFFFF; low >= maxLow[u>>32] {
			maxLow[u>>32] = low
		}
	}
	minLow := map[uint64]uint64{}
	for _, id := range ids {
		u := uint64(id)
		if cur, ok := minLow[u>>32]; !ok || u&0xFFFFFFFF < cur {
			minLow[u>>32] = u & 0xFFFFFFFF
		}
	}
	out := make([]int64, len(ids))
	for i, id := range ids {
		u := uint64(id)
		prefix := u >> 32
		low := maxLow[prefix] + 10 + (u&0xFFFFFFFF - minLow[prefix])
		if low > 0xFFFFFFFF {
			return nil, errors.New("this save has no room left for new entity ids next to the vehicle's own")
		}
		n := int64(prefix<<32 | low)
		if taken[n] {
			return nil, errors.New("an entity id for the copy is already in use")
		}
		out[i] = n
	}
	return out, nil
}

// DuplicateVehicle copies one of the character's own vehicles (args id) and puts the copy next to the character, as Bring vehicle does. The copy has no cargo.
func (o *Ops) DuplicateVehicle(a Args) (any, error) {
	id, err := a.Int("id")
	if err != nil {
		return nil, err
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	if p.Pawn == 0 {
		return nil, errors.New("this save has no character body to put the copy next to")
	}
	var newID int64
	var nMods, nInvs int
	var placed placement
	if _, err := o.S.Mutate(fmt.Sprintf("duplicate vehicle %d", id), func(m *save.Mut) error {
		src, err := m.One(`select class from actors where id=? and id in (`+ownedVehicleSQL+`)`, id, p.Controller)
		if err != nil {
			return err
		}
		if src == nil {
			return apierr.New(apierr.ErrNotFound, "that is not one of your vehicles")
		}
		// Polar Cap content is refused by the vehicle's own class as well as by its modules' names (#1339): a T6_Polar vehicle whose modules carry no "polar" in their names is still one.
		// The blueprint name is matched and shown, not the whole class path (#1341): the folder of a vehicle says nothing about what it is, and the path is longer than clip keeps, so
		// the name could be cut off the message ("/Game/Dune/Systems/Vehicles/Blueprints/GroundVehicles/" alone is 54 bytes).
		// A class that ends in "." has no blueprint name to match, so it is refused too (fail closed): the name is the only thing the check looks at.
		if c, _ := src["class"].(string); c != "" && blueprintClass(c) == "" {
			return apierr.New(apierr.ErrBadArgument, "This vehicle's class has no blueprint name, so the editor cannot tell whether it is Polar Cap content and cannot copy it. Nothing was changed.")
		}
		if c, _ := src["class"].(string); isPolar(blueprintClass(c)) {
			return refusePolar("the vehicle's class " + clip(blueprintClass(c)))
		}
		if err := refuseStored(m.One, id, "duplicated"); err != nil {
			return err
		}
		cls := blueprintClass(src["class"])
		here, err := readCharacterPlace(m.One, p, true) // the controller's map and dimension, the body's position; refused when the body is not where the player is (#654)
		if err != nil {
			return err
		}
		if here.Parked != nil {
			return here.Parked
		}
		if newID, err = nextID(m, "actors"); err != nil {
			return err
		}
		// next to the character: the point 10 m ahead along the facing (800 along x when the facing is unknown), 150 up, when it is clear, else the nearest clear spot (#480); an aircraft goes ahead and up (#540); the turn and everything else are the reference's
		if placed, err = choosePlace(m.Query, here.Map, here.Dim, poseOf(here.Body), sizeOfActorClass(src["class"]), 0, vehicleType(shortClass(src["class"]))); err != nil {
			return err
		}
		if _, err := m.Exec(`insert into actors(id,class,map,location_x,location_y,location_z,rotation_x,rotation_y,rotation_z,rotation_w,dimension_index,gas_attributes,properties,owner_account_id,serial,state)
			select ?,class,?,?,?,?,rotation_x,rotation_y,rotation_z,rotation_w,?,gas_attributes,properties,owner_account_id,serial,state from actors where id=?`,
			newID, here.Map, placed.X, placed.Y, placed.Z, here.Dim, id); err != nil {
			return err
		}
		// a copy that is just set down has not been abandoned since the reference was: its abandoned time is now
		if classNameRe.MatchString(cls) {
			path := `$."` + cls + `".m_AbandonedTimestamp`
			if _, err := m.Exec(`update actors set properties=jsonb_set(properties, ?, ?) where id=? and json_type(properties, ?) is not null`, path, time.Now().UTC().Format(abandonedStamp), newID, path); err != nil {
				return err
			}
		}
		if _, err := m.Exec(`insert into vehicles(id) values (?)`, newID); err != nil {
			return err
		}
		if _, err := m.Exec(`insert into permission_actor(actor_id,actor_name,actor_type,access_level,is_child,edited_by_player_id)
			select ?,actor_name,actor_type,access_level,is_child,edited_by_player_id from permission_actor where actor_id=?`, newID, id); err != nil {
			return err
		}
		// only the character's own rank: the copy is the character's, and the rank another player may hold on the original is not carried over to it (CR-10)
		if _, err := m.Exec(`insert into permission_actor_rank(permission_actor_id,player_id,rank) select ?,player_id,rank from permission_actor_rank where permission_actor_id=? and player_id=?`, newID, id, p.Controller); err != nil {
			return err
		}
		if err := duplicateEntities(m, id, newID); err != nil {
			return err
		}
		if nMods, err = duplicateModules(m, id, newID); err != nil {
			return err
		}
		if nInvs, err = duplicateInventories(m, id, newID); err != nil {
			return err
		}
		m.Desc = fmt.Sprintf("duplicated vehicle %d as vehicle %d (%d modules, %d inventories, no cargo)", id, newID, nMods, nInvs)
		return nil
	}); err != nil {
		return nil, err
	}
	dropSpawnAnswersNaming(o.S, newID) // an answer of the repeat memory of Create a vehicle that names this id is stale (#760)
	return map[string]any{"ok": true, "id": newID, "modules": nMods, "inventories": nInvs, "place": placed.Info()}, nil
}

// duplicateEntities copies the entities a vehicle is linked to, under new ids.
func duplicateEntities(m *save.Mut, from, to int64) error {
	rows, err := m.Query(`select entity_id e, slot_name s from actor_fgl_entities where actor_id=? order by slot_name`, from)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	var old []int64
	for _, r := range rows {
		e, ok := toInt(r["e"])
		if !ok {
			return errors.New("an entity of the vehicle has no usable id")
		}
		old = append(old, e)
	}
	all, err := m.Query(`select entity_id e from fgl_entities`)
	if err != nil {
		return err
	}
	taken := make(map[int64]bool, len(all))
	for _, r := range all {
		if e, ok := toInt(r["e"]); ok {
			taken[e] = true
		}
	}
	fresh, err := newEntityIDs(old, taken)
	if err != nil {
		return err
	}
	for i, r := range rows {
		if _, err := m.Exec(`insert into fgl_entities(entity_id,components) select ?,components from fgl_entities where entity_id=?`, fresh[i], old[i]); err != nil {
			return err
		}
		if _, err := m.Exec(`insert into actor_fgl_entities(actor_id,entity_id,slot_name) values (?,?,?)`, to, fresh[i], r["s"]); err != nil {
			return err
		}
	}
	return nil
}

// duplicateModules copies the vehicle's modules with their stats. It returns how many.
//
// A save of game 1.6.0.0 or later has vehicle_modules.quality_level (NOT NULL, default 0): the copy takes the reference module's value, so a module of a rolled quality is not
// copied as quality 0 (#1335). The two statements are written out whole, one for each layout, and the layout is asked inside the edit, so a put-back of the edit onto a file of the
// other layout finds the answer changed and does not apply it. A module whose template id names Polar Cap content is refused (refusePolar), as is a vehicle whose class does.
func duplicateModules(m *save.Mut, from, to int64) (int, error) {
	rows, err := m.Query(`select id, template_id from vehicle_modules where vehicle_id=? order by id`, from)
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	for _, r := range rows {
		if t, _ := r["template_id"].(string); isPolar(t) {
			return 0, refusePolar("the module " + clip(t))
		}
	}
	quality, err := moduleQualityColumn(m)
	if err != nil {
		return 0, err
	}
	next, err := nextID(m, "vehicle_modules")
	if err != nil {
		return 0, err
	}
	for i, r := range rows {
		q := `insert into vehicle_modules(id,vehicle_id,template_id,stats) select ?,?,template_id,stats from vehicle_modules where id=?`
		if quality {
			q = `insert into vehicle_modules(id,vehicle_id,template_id,stats,quality_level) select ?,?,template_id,stats,quality_level from vehicle_modules where id=?`
		}
		if _, err := m.Exec(q, next+int64(i), to, r["id"]); err != nil {
			return 0, err
		}
	}
	return len(rows), nil
}

// moduleQualityColumn asks, inside the edit m, whether vehicle_modules has the column quality_level (game 1.6.0.0 and later). The answer is read in the edit, so the edit's
// record for a put-back holds it.
func moduleQualityColumn(m *save.Mut) (bool, error) {
	r, err := m.One(`select 1 x from pragma_table_info('vehicle_modules') where name='quality_level'`)
	return r != nil, err
}

// isPolar reports whether a template, module or class name is Polar Cap content (the five T6_Polar templates and the Polar generator modules that game 1.6.0.0 added, and the PolarCap
// placeholders before it). The editor has no table for them: the vehicle catalog is of build 1.5.15.0 and the module lists of the new templates need the raw package (#1335). A
// name that contains "polar" in any case is refused, which is the safe direction: it may also refuse a name that only looks like Polar content, never write one that is.
func isPolar(name string) bool { return strings.Contains(strings.ToLower(name), "polar") }

// refusePolar is the refusal of a request for Polar Cap content, in plain words and the same on every save, whatever its game version: a verbatim copy of such a vehicle would be
// legitimate on a save of game 1.6.0.0, but the editor cannot tell what the catalog does not hold, so it refuses both copying and building. what names the culprit
// ("the template X", "the module X", "the vehicle's class X").
func refusePolar(what string) error {
	return apierr.Newf(apierr.ErrBadArgument, "This editor cannot copy or build Polar Cap vehicles yet (%s). Nothing was changed.", what)
}

// duplicateInventories gives the copy empty inventories of the same kinds and sizes, with the component hashes the game looks them up by. An inventory that hangs
// from an item or a module is not copied: where the copy's would hang from is not something the editor can know, so the whole copy is refused.
func duplicateInventories(m *save.Mut, from, to int64) (int, error) {
	rows, err := m.Query(`select id, item_id, vehicle_module_id from inventories where actor_id=? order by id`, from)
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	for _, r := range rows {
		if r["item_id"] != nil || r["vehicle_module_id"] != nil {
			return 0, errors.New("this vehicle has an inventory that hangs from an item or a module, and the editor does not know how to copy that, so nothing was copied")
		}
	}
	next, err := nextID(m, "inventories")
	if err != nil {
		return 0, err
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		id, _ := toInt(r["id"])
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, old := range ids {
		n := next + int64(i)
		if _, err := m.Exec(`insert into inventories(id,actor_id,item_id,vehicle_module_id,inventory_type,max_item_count,max_item_volume)
			select ?,?,NULL,NULL,inventory_type,max_item_count,max_item_volume from inventories where id=?`, n, to, old); err != nil {
			return 0, err
		}
		if _, err := m.Exec(`insert into actor_inventories(inventory_id,component_name_hash) select ?,component_name_hash from actor_inventories where inventory_id=?`, n, old); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}
