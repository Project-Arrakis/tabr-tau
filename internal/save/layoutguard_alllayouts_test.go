package save

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/kit/savefile"
)

// The layout guard against every layout the editor knows (#615): each table the editor writes with an INSERT or REPLACE must be accepted by the guard on a save of each of the
// three known layouts, or the guard would refuse a write the editor makes on a save the game really wrote.

// productionInsertTargets are the tables the editor's write paths INSERT or REPLACE into.
var productionInsertTargets = []string{
	"actor_fgl_entities", "actor_inventories", "actors", "backup_vehicles", "base_backup_linked_actors", "base_backups", "building_blueprint_instances",
	"building_blueprint_pentashields", "building_blueprint_placeables", "building_blueprints", "building_instances", "building_progression_learned_building_sets",
	"building_progression_new_buildable_pieces", "buildings", "fgl_entities", "inventories", "items", "items_id_sequencer", "journey_story_node", "landclaim_segments",
	"landsraad_house_rewards", "landsraad_player_one_time_house_rewards", "landsraad_task_faction_contributions", "landsraad_task_player_contributions", "permission_actor",
	"permission_actor_rank", "placeables", "player_faction", "player_faction_reputation", "player_tags", "player_virtual_currency_balances", "purchased_specialization_keystones",
	"specialization_tracks", "totems", "tutorial_per_player", "vehicle_modules", "vehicles",
}

// makeSaveFromDDL writes a container of exactly ddl (makeSave always starts from KnownSchema, which is the wrong base for another layout).
func makeSaveFromDDL(t *testing.T, ddl string) string {
	t.Helper()
	plain := filepath.Join(t.TempDir(), "plain.sqlite")
	db, err := sql.Open("sqlite", plain)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`pragma synchronous=off; pragma journal_mode=off`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(plain)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := savefile.Encode(raw)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "game.db")
	if err := os.WriteFile(p, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTheGuardAcceptsEveryProductionInsertTargetOfEveryKnownLayout(t *testing.T) {
	for name, ddl := range map[string]string{"KnownSchema": KnownSchema, "KnownSchemaMapNames": KnownSchemaMapNames, "KnownSchema1600": KnownSchema1600} {
		t.Run(name, func(t *testing.T) {
			s, err := Open(makeSaveFromDDL(t, ddl))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			checked := 0
			var absent []string
			_, err = s.Mutate("guard", func(m *Mut) error {
				for _, table := range productionInsertTargets {
					r, err := m.One(`select count(*) n from sqlite_master where type='table' and name=?`, table)
					if err != nil {
						return err
					}
					if r["n"].(int64) == 0 {
						// legitimately absent in this layout (landsraad_player_one_time_house_rewards is not in the oldest layout, KnownSchema): the guard refuses a table the save does not have, and there is nothing to prove for it
						if name == "KnownSchema1600" {
							t.Errorf("%s is a target of the editor and the newest layout does not have it", table)
						}
						absent = append(absent, table)
						continue
					}
					// guardInsert is what Mut.Exec runs before every statement
					if err := m.guardInsert(`insert into ` + table + `(x) values (1)`); err != nil {
						t.Errorf("the guard refuses %s on the layout %s: %v", table, name, err)
					}
					if _, ok := m.layoutOK[table]; !ok {
						t.Errorf("the guard did not read the layout of %s", table)
					}
					checked++
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: %d of %d tables checked; absent from this layout: %s", name, checked, len(productionInsertTargets), strings.Join(absent, ", "))
			if checked < 30 {
				t.Fatalf("only %d tables were checked on %s (absent: %v)", checked, name, absent)
			}
		})
	}
}

// One edit with several INSERTs into one table reads that table's layout once, not once for each INSERT.
func TestSeveralInsertsIntoOneTableReadItsLayoutOnce(t *testing.T) {
	s := openJournaled(t, makeSave(t, ``), t.TempDir())
	_, err := s.Mutate("give", func(m *Mut) error {
		for i := 0; i < 3; i++ {
			if _, err := m.Exec(`insert into items_id_sequencer(next_id) values (?)`, 5+i); err != nil {
				return err
			}
		}
		if _, err := m.Exec(`insert into items_id_sequencer(next_id) values (9); insert into items_id_sequencer(next_id) values (10)`); err != nil {
			return err
		}
		if !m.keep {
			t.Fatal("the journal must be on for the reads to be recorded")
		}
		reads, inserts := 0, 0
		for _, st := range m.stmts {
			if st.Rd && st.Q == layoutQuery {
				reads++
			}
			if !st.Rd && strings.HasPrefix(st.Q, "insert into items_id_sequencer") {
				inserts++
			}
		}
		if inserts != 4 || reads != 1 {
			t.Fatalf("want 4 inserts and 1 layout read of the table, got %d inserts and %d reads", inserts, reads)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
