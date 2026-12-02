package catalog

import (
	_ "embed"
	"encoding/json"
)

// keystones.json holds the specialization keystones of each of the game's five specializations as the game's own tracks list them (DA_<Line>Track, m_Keystones): the id (the
// name the save's specialization_keystones_map holds), the level the track lists it at and the name the game shows. tools/keystonesgen makes it. The editor reads it for the
// names of the keystones it lists and for their order; which keystones a save has is the save's own map.
//
//go:embed keystones.json
var rawKeystones []byte

// KeystoneInfo is one keystone of the game's list.
type KeystoneInfo struct {
	ID    string `json:"id"`
	Level int    `json:"level"`
	Name  string `json:"name,omitempty"`
}

var (
	keystoneLines map[string][]KeystoneInfo
	keystoneByID  map[string]KeystoneInfo
)

func init() {
	var f struct {
		Lines map[string][]KeystoneInfo `json:"lines"`
	}
	if err := json.Unmarshal(rawKeystones, &f); err != nil {
		panic("catalog: keystones.json is not valid: " + err.Error())
	}
	keystoneLines = f.Lines
	keystoneByID = map[string]KeystoneInfo{}
	for _, ks := range f.Lines {
		for _, k := range ks {
			keystoneByID[k.ID] = k
		}
	}
}

// Keystone returns the game's entry for a keystone id and whether the game's list has it.
func Keystone(id string) (KeystoneInfo, bool) {
	k, ok := keystoneByID[id]
	return k, ok
}

// LineKeystones returns the keystones the game lists for a specialization ("Combat", "Crafting", ...), ordered by level then id. The slice must not be changed.
func LineKeystones(line string) []KeystoneInfo { return keystoneLines[line] }
