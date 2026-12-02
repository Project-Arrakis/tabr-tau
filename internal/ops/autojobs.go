package ops

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// The automatic pass: when the editor opens (and the master switch autoRefillOnOpen is on) it runs the jobs below that are switched on, all
// in ONE edit: one transaction, one backup, one write-log line. A job that fails rolls the whole pass back, so the others are never half
// applied, and a pass in which nothing needed doing changes no rows (no backup, no log line, no save). Everything acts on what the
// character owns or carries: their own vehicles, inventories, worn gear, loadout, and the bases of the save they play (single player).

// AutoJob is one thing the automatic pass can do. The page lists them with a switch each (the settings key says where the switch is kept).
type AutoJob struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Desc    string `json:"desc"`    // one line for the page
	Key     string `json:"key"`     // the settings.json key of its switch (settings.JobKeys)
	Default bool   `json:"default"` // its switch when the file does not say
	Ready   bool   `json:"ready"`
	Reason  string `json:"reason,omitempty"` // why it is not ready (it is then listed, greyed, and never runs)

	noun    string // what the job looks after, for "were already full"
	repairs bool   // it repairs rather than fills, for "already full or in good repair"
	// run does the job inside the shared edit m for the character c. did says what it changed in a few words ("" when nothing needed doing); note is a
	// fact worth showing that is not a change ("this save has no hydration record").
	run func(m *save.Mut, c player) (did, note string, err error)
	// after, when set, runs once the pass's edit has been made, for a job that ran, and returns a note ("" for none). It reads the working copy outside the edit, so what it reads is
	// not part of the edit's record: a note about what the job left alone must not make the put-back of the whole pass depend on that set staying the same (#1343).
	after func(o *Ops, c player) (note string, err error)
	// noChar is true for a job that needs no character (base water and power belong to the save, not to the person).
	noChar bool
}

func many(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}

// AutoJobs is the registry, in the order the page lists them. Every switch defaults to on: the operator asked for all of them, repairs
// included. The master switch (autoRefillOnOpen) still defaults to off.
func AutoJobs() []AutoJob {
	return []AutoJob{
		{ID: "water", Label: "Base water", Key: "autoRefillWater", Default: true, Ready: true, noChar: true, noun: "water storage",
			Desc: "Fills Water Cisterns, Windtraps and Blood Purifiers to capacity.",
			run: func(m *save.Mut, _ player) (string, string, error) {
				r, err := refillBaseWaterTx(m)
				if err != nil || r.filled == 0 {
					return "", "", err
				}
				return r.summary, "", nil
			}},
		{ID: "power", Label: "Base power", Key: "autoRefillPower", Default: true, Ready: true, noChar: true, noun: "generators, wind turbines and windtraps",
			Desc: "Tops up generators, wind turbines and windtraps (fuel, lubricant, filters).",
			run: func(m *save.Mut, _ player) (string, string, error) {
				r, err := refillGeneratorsTx(m)
				if err != nil || r.filled == 0 {
					return "", "", err
				}
				return r.summary, "", nil
			}},
		{ID: "repair-vehicles", Label: "Repair vehicles", Key: "autoRepairVehicles", Default: true, Ready: true, noun: "vehicles", repairs: true,
			Desc: "Repairs every part of your own vehicles to full durability. A part whose full durability is not known is left alone, and the pass says so.",
			run: func(m *save.Mut, c player) (string, string, error) {
				n, err := repairVehiclesTx(m, c.Controller, 100, 0)
				if err != nil {
					return "", "", err
				}
				if n == 0 {
					return "", "", nil
				}
				return many(int(n), "vehicle part repaired", "vehicle parts repaired"), "", nil
			},
			// the parts a repair leaves alone are said, as the manual repair says them (withoutKnownMax): a graded module of game 1.6.0.0 has no known full durability (#1341)
			after: func(o *Ops, c player) (string, error) {
				return repairSkippedNote(o.S.Query, c.Controller, o.S.VehicleModulesHaveQuality())
			}},
		{ID: "repair-gear", Label: "Repair worn equipment, loadout and backpack", Key: "autoRepairGear", Default: true, Ready: true, noun: "worn equipment, loadout and backpack", repairs: true,
			Desc: "Repairs what you wear, your loadout and the items in your backpack.",
			run: func(m *save.Mut, c player) (string, string, error) {
				g, err := repairGearTx(m, c.Pawn)
				if err != nil {
					return "", "", err
				}
				return g.summary(), "", nil
			}},
		{ID: "fill-containers", Label: "Fill water containers", Key: "autoFillContainers", Default: true, Ready: true, noun: "water containers",
			Desc: "Fills the Literjons and other water containers you carry.",
			run: func(m *save.Mut, c player) (string, string, error) {
				st, err := refillContainersTx(m, c.Pawn)
				if err != nil || len(st.todo) == 0 {
					return "", "", err
				}
				return many(len(st.todo), "water container filled", "water containers filled"), "", nil
			}},
		{ID: "fill-hydration", Label: "Fill your water", Key: "autoFillHydration", Default: true, Ready: true, noun: "your water",
			Desc: "Fills the character's own water to the maximum.",
			run: func(m *save.Mut, c player) (string, string, error) {
				w, err := fillHydrationTx(m, c.Pawn, true)
				if errors.Is(err, errNoHydration) {
					return "", "your water was not filled: this save has no hydration record for the character", nil
				}
				if err != nil || w.Before >= maxHydration {
					return "", "", err
				}
				return "your water filled (" + w.describe() + ")", "", nil
			}},
		{ID: "fill-blood", Label: "Fill blood sacks", Key: "autoFillBloodSacks", Default: true, Ready: true, noun: "blood sacks",
			Desc: "Fills the blood sacks you carry. Not yet checked in the game.",
			run: func(m *save.Mut, c player) (string, string, error) {
				st, err := fillBloodSacksTx(m, c.Pawn)
				if err != nil || len(st.todo) == 0 {
					return "", "", err
				}
				return many(len(st.todo), "blood sack filled", "blood sacks filled"), "", nil
			}},
		{ID: "refuel", Label: "Refuel vehicles", Key: "autoRefuelVehicles", Default: true, Ready: true, noun: "vehicle tanks",
			Desc: "Fills the fuel tank of your own vehicles.",
			run: func(m *save.Mut, c player) (string, string, error) {
				st, err := refuelVehiclesTx(m, c.Controller)
				if err != nil || len(st.todo) == 0 {
					return "", "", err
				}
				return many(len(st.todo), "vehicle refuelled", "vehicles refuelled"), "", nil
			}},
	}
}

// repairSkippedNote is the sentence for the vehicle parts the repair job leaves alone because their full durability is not known (a graded module, a scrap-tier one, a template the
// tables do not cover): the same count and template names as withoutKnownMax and withoutKnownMaxTemplates of the manual repair. query is the session's own query, called after the
// pass's edit has been made and not inside it: what an edit reads is recorded in it and compared when it is put back, so a note read inside the edit could hold the whole pass
// (water, power, gear and repair) because the set of parts left alone had changed (#1343). quality is whether the save has vehicle_modules.quality_level. It is empty when there are
// none. The pass shows it after "Not done:".
func repairSkippedNote(query func(string, ...any) ([]save.Row, error), controller int64, quality bool) (string, error) {
	max := moduleMaxSQL(quality)
	rows, err := query(`select count(*) c`+repairScopeSQL+` and `+max+` is null`, controller, 0, 0)
	if err != nil || len(rows) == 0 {
		return "", err
	}
	n, _ := toFloat(rows[0]["c"])
	if n == 0 {
		return "", nil
	}
	templates, err := templatesWithoutKnownMax(query, controller, 0, max)
	if err != nil {
		return "", err
	}
	text := "1 vehicle part has no known maximum and was left alone"
	if n != 1 {
		text = fmt.Sprintf("%d vehicle parts have no known maximum and were left alone", int(n))
	}
	if len(templates) > 0 {
		text += " (" + strings.Join(templates, ", ") + ")"
	}
	return text, nil
}

// AutoJobError is a job of the pass that failed. The whole pass was rolled back: no job changed anything.
type AutoJobError struct {
	ID, Label string
	Err       error
}

func (e *AutoJobError) Error() string { return fmt.Sprintf("%s: %v", e.Label, e.Err) }
func (e *AutoJobError) Unwrap() error { return e.Err }

// AutoDone is what one job of a pass did.
type AutoDone struct {
	ID, Label, Text string
}

// AutoPass is the outcome of RunAutoPass.
type AutoPass struct {
	Ran     []string   // the jobs that were run, in order
	Done    []AutoDone // the ones that changed something
	Notes   []string   // facts worth showing that are not changes (a job that was skipped and why)
	Changed bool       // the pass changed rows (and so is waiting to be written)
	nouns   []string
	repairs bool
}

// Summary lists what the pass did, job after job ("1 Water Cistern; 11 vehicle parts repaired"). It is empty when nothing was done.
func (p AutoPass) Summary() string {
	parts := make([]string, 0, len(p.Done))
	for _, d := range p.Done {
		parts = append(parts, d.Text)
	}
	return strings.Join(parts, "; ")
}

// NothingNeeded is the sentence for a pass that found nothing to do, naming what it looked at.
func (p AutoPass) NothingNeeded() string {
	state := "already full"
	if p.repairs {
		state = "already full or in good repair"
	}
	return "Automatic refill: " + strings.Join(p.nouns, ", ") + " were " + state + "."
}

// RunAutoPass runs every job that is ready and that on says yes to, as one edit named "automatic pass: ...". A job that cannot run (the
// save has no character for one that needs the character) is skipped with a note. A job that fails stops the pass, rolls everything back and
// is returned as an *AutoJobError.
func (o *Ops) RunAutoPass(on func(AutoJob) bool) (AutoPass, error) {
	return o.runAutoJobs(save.AutoPassDesc, AutoJobs(), on)
}

// RunAutoPassByHand is RunAutoPass for a pass a person asked for ("Run the automatic pass now") that runs at once: only the name of the edit differs (save.PassByHandDesc
// instead of save.AutoPassDesc), so the queue and the write log tell the two apart. The write rules are the same for both (#499).
func (o *Ops) RunAutoPassByHand(on func(AutoJob) bool) (AutoPass, error) {
	return o.runAutoJobs(save.PassByHandDesc, AutoJobs(), on)
}

func (o *Ops) runAutoJobs(desc string, jobs []AutoJob, on func(AutoJob) bool) (AutoPass, error) {
	var todo []AutoJob
	needChar := false
	for _, j := range jobs {
		if j.Ready && j.run != nil && on(j) {
			todo = append(todo, j)
			needChar = needChar || !j.noChar
		}
	}
	if len(todo) == 0 {
		return AutoPass{}, nil
	}
	var c player
	var charErr error
	if needChar {
		c, charErr = o.player()
	}
	var out AutoPass
	n, err := o.S.Mutate(desc, func(m *save.Mut) error {
		out = AutoPass{} // the function may be run again by a caller that retries: start from nothing
		for _, j := range todo {
			if !j.noChar && charErr != nil {
				out.Notes = append(out.Notes, strings.ToLower(j.Label[:1])+j.Label[1:]+" skipped: "+charErr.Error())
				continue
			}
			did, note, err := j.run(m, c)
			if err != nil {
				return &AutoJobError{ID: j.ID, Label: j.Label, Err: err}
			}
			out.Ran = append(out.Ran, j.ID)
			out.nouns = append(out.nouns, j.noun)
			out.repairs = out.repairs || j.repairs
			if note != "" {
				out.Notes = append(out.Notes, note)
			}
			if did != "" {
				out.Done = append(out.Done, AutoDone{j.ID, j.Label, did})
			}
		}
		m.Desc = desc + ": " + out.Summary()
		return nil
	})
	if err != nil {
		return AutoPass{}, err
	}
	// notes that are read after the edit, outside it (a job's `after`): they are advice, so a read that fails leaves the note out rather than calling an applied pass a failure
	ran := map[string]bool{}
	for _, id := range out.Ran {
		ran[id] = true
	}
	for _, j := range todo {
		if j.after == nil || !ran[j.ID] {
			continue
		}
		if note, err := j.after(o, c); err == nil && note != "" {
			out.Notes = append(out.Notes, note)
		}
	}
	out.Changed = n > 0
	if !out.Changed { // no row changed: whatever a job said, nothing was done
		out.Done = nil
	}
	return out, nil
}
