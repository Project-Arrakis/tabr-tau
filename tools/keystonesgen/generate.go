package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// internal/catalog/keystones.json: the specialization keystones the game's own tracks list, by specialization.
//
//	{"lines": {"<Line>": [{"id": "<keystone id>", "level": n, "name": "<the game's name>"}, ...]}}
//
// For each of the five specializations (Combat, Crafting, Exploration, Gathering, Sabotage) the track asset DA_<Line>Track lists its keystones in m_Keystones: m_UniqueIdentifier is
// the id (the name the save's specialization_keystones_map holds, always starting with "<Line>_"), m_Level the level the track lists the keystone at, and m_Keystone the keystone's
// asset. That asset's m_GUIData names the GUI asset whose m_Name is the name the game shows (its English source text). A keystone whose asset or name cannot be read is listed
// with no name (the editor then shows the id); one without a valid id or level is refused, not guessed. Within a specialization the keystones are ordered by level, then id.

// Lines are the five specializations in the order the editor has them (internal/ops SpecTracks).
var Lines = []string{"Combat", "Crafting", "Exploration", "Gathering", "Sabotage"}

// Keystone is one entry of the file.
type Keystone struct {
	ID    string `json:"id"`
	Level int    `json:"level"`
	Name  string `json:"name,omitempty"`
}

// Result is what Generate returns: the file's bytes and the counts the summary names.
type Result struct {
	JSON   []byte
	Lines  map[string][]Keystone
	NoName []string // ids listed without a name
	Total  int
}

const specPrefix = "Dune__Systems__Specialization__"

var (
	assetPath = regexp.MustCompile(`/(Keystones|GUI)/([A-Za-z0-9_]+)\.\d*$`)
	guiPath   = regexp.MustCompile(`/GUI/([A-Za-z0-9_]+)\.`)
	idRe      = regexp.MustCompile(`^[A-Za-z0-9_]{1,128}$`)
)

type object struct {
	Name       string          `json:"Name"`
	Properties json.RawMessage `json:"Properties"`
}

func readObjects(path string) ([]object, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d []object
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

// nameOf follows a keystone's asset to the name the game shows; "" when any step is missing.
func nameOf(dir, asset string) string {
	objs, err := readObjects(filepath.Join(dir, specPrefix+"Keystones__"+asset+".json"))
	if err != nil {
		return ""
	}
	var guiName string
	for _, o := range objs {
		var p struct {
			GUI *struct {
				Path string `json:"AssetPathName"`
			} `json:"m_GUIData"`
		}
		if json.Unmarshal(o.Properties, &p) == nil && p.GUI != nil {
			if m := guiPath.FindStringSubmatch(p.GUI.Path); m != nil {
				guiName = m[1]
			}
		}
	}
	if guiName == "" {
		return ""
	}
	gobjs, err := readObjects(filepath.Join(dir, specPrefix+"GUI__"+guiName+".json"))
	if err != nil {
		return ""
	}
	for _, o := range gobjs {
		var p struct {
			Name *struct {
				Source string `json:"SourceString"`
			} `json:"m_Name"`
		}
		if json.Unmarshal(o.Properties, &p) == nil && p.Name != nil && strings.TrimSpace(p.Name.Source) != "" {
			return strings.TrimSpace(p.Name.Source)
		}
	}
	return ""
}

// Generate reads the dumps in dir and builds the file.
func Generate(dir string) (*Result, error) {
	res := &Result{Lines: map[string][]Keystone{}}
	seen := map[string]bool{}
	names := map[string]string{} // by keystone asset, so an asset shared by several ids is read once
	for _, line := range Lines {
		objs, err := readObjects(filepath.Join(dir, specPrefix+"DA_"+line+"Track.json"))
		if err != nil {
			return nil, err
		}
		var track []Keystone
		for _, o := range objs {
			var p struct {
				Keystones []struct {
					ID       *string `json:"m_UniqueIdentifier"`
					Level    *int    `json:"m_Level"`
					Keystone struct {
						Path string `json:"ObjectPath"`
					} `json:"m_Keystone"`
				} `json:"m_Keystones"`
			}
			if err := json.Unmarshal(o.Properties, &p); err != nil || p.Keystones == nil {
				continue
			}
			for _, k := range p.Keystones {
				if k.ID == nil || !idRe.MatchString(*k.ID) || !strings.HasPrefix(*k.ID, line+"_") {
					return nil, fmt.Errorf("%s track: a keystone has no valid id starting with %s_", line, line)
				}
				if k.Level == nil || *k.Level < 0 {
					return nil, fmt.Errorf("%s: no valid m_Level", *k.ID)
				}
				if seen[*k.ID] {
					return nil, fmt.Errorf("%s is listed twice", *k.ID)
				}
				seen[*k.ID] = true
				ks := Keystone{ID: *k.ID, Level: *k.Level}
				if m := assetPath.FindStringSubmatch(k.Keystone.Path); m != nil && m[1] == "Keystones" {
					n, done := names[m[2]]
					if !done {
						n = nameOf(dir, m[2])
						names[m[2]] = n
					}
					ks.Name = n
				}
				if ks.Name == "" {
					res.NoName = append(res.NoName, ks.ID)
				}
				track = append(track, ks)
			}
		}
		if len(track) == 0 {
			return nil, fmt.Errorf("%s track lists no keystones", line)
		}
		sort.Slice(track, func(i, j int) bool {
			if track[i].Level != track[j].Level {
				return track[i].Level < track[j].Level
			}
			return track[i].ID < track[j].ID
		})
		res.Lines[line] = track
		res.Total += len(track)
	}
	// One entry to a line of the file, so a change shows line by line in a diff.
	var b bytes.Buffer
	b.WriteString("{\"lines\": {\n")
	for i, line := range Lines {
		fmt.Fprintf(&b, "%q: [\n", line)
		for j, k := range res.Lines[line] {
			e, err := json.Marshal(k)
			if err != nil {
				return nil, err
			}
			b.Write(e)
			if j < len(res.Lines[line])-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("]")
		if i < len(Lines)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("}}\n")
	res.JSON = b.Bytes()
	return res, nil
}

// Summary says what was read and written.
func (r *Result) Summary() string {
	parts := make([]string, 0, len(Lines))
	for _, l := range Lines {
		parts = append(parts, fmt.Sprintf("%s %d", l, len(r.Lines[l])))
	}
	return fmt.Sprintf("%d keystones (%s); without a name: %d", r.Total, strings.Join(parts, ", "), len(r.NoName))
}
