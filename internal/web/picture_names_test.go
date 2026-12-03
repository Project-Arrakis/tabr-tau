package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Neutral picture names (#1438, TAU-D02-201): the shipped item and row pictures carry no game-internal texture name. A picture file is named by the first 12 hex digits of the SHA-256 of
// its bytes; two textures that scale to the same bytes share one file. The texture names live only in docs/art (not embedded): the two manifests and item-row-picture-sources.json.

var (
	neutralPictureName = regexp.MustCompile(`^[0-9a-f]{12}\.png$`)
	neutralPictureStem = regexp.MustCompile(`^[0-9a-f]{12}$`)
	gameTextureName    = regexp.MustCompile(`T_[A-Za-z0-9]`)
)

// the file name a picture of this file hash must have
func neutralPictureFile(fileSHA256 string) string {
	if len(fileSHA256) < 12 {
		return ""
	}
	return fileSHA256[:12] + ".png"
}

const pictureSourcesPath = "../../docs/art/item-row-picture-sources.json"

type pictureSources struct {
	Rule     string              `json:"rule"`
	Item     map[string][]string `json:"item-pictures"`
	Row      map[string][]string `json:"row-pictures"`
	Version  int                 `json:"version"`
	NoteText string              `json:"note"`
}

func TestShippedPictureNamesAreNeutralAndMatchTheirContent(t *testing.T) {
	for _, dir := range []string{"item-pictures", "row-pictures"} {
		entries, err := fs.ReadDir(static, "static/"+dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) < 500 {
			t.Fatalf("%s holds only %d files", dir, len(entries))
		}
		for _, e := range entries {
			name := e.Name()
			if name == "map.json" {
				b, _ := static.ReadFile("static/" + dir + "/map.json")
				if gameTextureName.Match(b) {
					t.Errorf("%s/map.json holds a game texture name", dir)
				}
				continue
			}
			if !neutralPictureName.MatchString(name) {
				t.Errorf("%s/%s is not named by the 12 hex digits of its content hash", dir, name)
				continue
			}
			b, err := static.ReadFile("static/" + dir + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(b)
			if neutralPictureFile(hex.EncodeToString(sum[:])) != name {
				t.Errorf("%s/%s is not named by its content: %s", dir, name, neutralPictureFile(hex.EncodeToString(sum[:])))
			}
		}
	}
}

// docs/art/item-row-picture-sources.json says which game textures each shipped file stands for; it covers every file, names no file that is not shipped, and agrees with the two manifests.
func TestPictureSourcesManifestCoversEveryShippedFile(t *testing.T) {
	b, err := os.ReadFile(pictureSourcesPath)
	if err != nil {
		t.Fatal(err)
	}
	var src pictureSources
	if err := json.Unmarshal(b, &src); err != nil {
		t.Fatalf("item-row-picture-sources.json: %v", err)
	}
	if src.Version != 1 || !strings.Contains(src.Rule, "sha256") || !strings.Contains(src.NoteText, "Not shipped") {
		t.Errorf("the sources manifest must state its rule and that it is not shipped: %+v", src)
	}
	im, rm := readItemPictureManifest(t), readRowPictureManifest(t)
	wantItem, wantRow := map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, e := range im.Items {
		if e.File == "" {
			continue
		}
		if wantItem[e.File] == nil {
			wantItem[e.File] = map[string]bool{}
		}
		wantItem[e.File][e.Texture] = true
	}
	for name, f := range rm.Textures {
		if wantRow[f.File] == nil {
			wantRow[f.File] = map[string]bool{}
		}
		wantRow[f.File][name] = true
	}
	for _, c := range []struct {
		dir  string
		got  map[string][]string
		want map[string]map[string]bool
	}{{"item-pictures", src.Item, wantItem}, {"row-pictures", src.Row, wantRow}} {
		entries, err := fs.ReadDir(static, "static/"+c.dir)
		if err != nil {
			t.Fatal(err)
		}
		shipped := map[string]bool{}
		for _, e := range entries {
			if e.Name() != "map.json" {
				shipped[e.Name()] = true
			}
		}
		for f := range shipped {
			if _, ok := c.got[f]; !ok {
				t.Errorf("%s/%s is shipped but the sources manifest does not list it", c.dir, f)
			}
		}
		for f, textures := range c.got {
			if !shipped[f] {
				t.Errorf("the sources manifest lists %s/%s, which is not shipped", c.dir, f)
			}
			if !sort.StringsAreSorted(textures) || len(textures) == 0 {
				t.Errorf("%s/%s: texture list %v must be sorted and not empty", c.dir, f, textures)
			}
			for _, tx := range textures {
				if !c.want[f][tx] {
					t.Errorf("%s/%s: the sources manifest names %s, which the picture manifest does not give this file", c.dir, f, tx)
				}
			}
			if len(textures) != len(c.want[f]) {
				t.Errorf("%s/%s: the sources manifest names %d textures, the picture manifest %d", c.dir, f, len(textures), len(c.want[f]))
			}
		}
	}
}
