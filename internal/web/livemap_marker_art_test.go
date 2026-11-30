package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The marker pictures added to the Saved map from the game's own interface textures (#1307, #1314): every one is listed in the art manifest (markerIcons, and hubMarkerIcons for the hub maps)
// with its source texture, size and hash, the embedded file is exactly that file, the notice names it, and the page maps each marker type to it. A type the game has no usable picture for is
// listed with its reason, so the gap is written down and not silent. (The older console icons in the same folder are described in the notice only.)

type markerIconFile struct {
	File        string   `json:"file"`
	MarkerTypes []string `json:"markerTypes"`
	Bytes       int      `json:"bytes"`
	SHA256      string   `json:"sha256"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	GameTexture string   `json:"gameTexture"`
	GameFolder  string   `json:"gameFolder"`
	Source      string   `json:"source"`
}

type markerIconSection struct {
	RuntimeRoot string           `json:"runtimeRoot"`
	Files       []markerIconFile `json:"files"`
	Without     []struct {
		MarkerType string `json:"markerType"`
		Reason     string `json:"reason"`
	} `json:"withoutGamePicture"`
}

func TestMarkerIconsMatchTheArtManifestAndTheNotice(t *testing.T) {
	b, err := os.ReadFile(lccManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("art-manifest.json: %v", err)
	}
	noticeBytes, err := os.ReadFile("../../docs/art-notice.md")
	if err != nil {
		t.Fatal(err)
	}
	notice := string(noticeBytes)
	page, err := os.ReadFile("static/livemap.js")
	if err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	seen := map[string]bool{}
	for _, key := range []string{"markerIcons", "hubMarkerIcons"} {
		raw, ok := m[key]
		if !ok {
			continue
		}
		var sec markerIconSection
		if err := json.Unmarshal(raw, &sec); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if sec.RuntimeRoot != "internal/web/static/maps/icons/" || len(sec.Files) == 0 {
			t.Fatalf("%s: root %q, %d files", key, sec.RuntimeRoot, len(sec.Files))
		}
		for _, f := range sec.Files {
			total++
			if f.File == "" || strings.Contains(f.File, "/") || seen[f.File] || len(f.MarkerTypes) == 0 || f.GameTexture == "" || !strings.HasPrefix(f.GameFolder, "Dune/GUI/Textures/") || f.Source == "" {
				t.Errorf("%s entry %+v: needs a file name in the folder (once), the marker types, the game texture and its folder in the game's content, and a source", key, f)
				continue
			}
			seen[f.File] = true
			embedded, err := static.ReadFile("static/maps/icons/" + f.File)
			if err != nil {
				t.Errorf("%s is in the manifest but not embedded: %v", f.File, err)
				continue
			}
			sum := sha256.Sum256(embedded)
			if len(embedded) != f.Bytes || hex.EncodeToString(sum[:]) != f.SHA256 {
				t.Errorf("%s: %d bytes / hash %s, manifest says %d / %s", f.File, len(embedded), hex.EncodeToString(sum[:])[:12], f.Bytes, f.SHA256[:12])
			}
			w, h, ok := webpSize(embedded)
			if !ok || w != f.Width || h != f.Height {
				t.Errorf("%s is %dx%d, manifest says %dx%d", f.File, w, h, f.Width, f.Height)
			}
			if !strings.Contains(notice, f.File) {
				t.Errorf("docs/art-notice.md does not name %s", f.File)
			}
			for _, ty := range f.MarkerTypes {
				lower := strings.ToLower(ty)
				if !strings.Contains(string(page), "    "+lower+": '"+f.File+"'") {
					t.Errorf("livemap.js has no LM_ICONS entry %s -> %s", lower, f.File)
				}
			}
			if !strings.Contains(string(css), ".lm-i-"+strings.TrimSuffix(f.File, ".webp")+"{") {
				t.Errorf("app.css has no rule .lm-i-%s for the table row", strings.TrimSuffix(f.File, ".webp"))
			}
		}
		for _, w := range sec.Without {
			if w.MarkerType == "" || len(w.Reason) < 20 {
				t.Errorf("%s withoutGamePicture entry %+v needs the type and a reason", key, w)
			}
		}
	}
	if total == 0 {
		t.Fatal("the manifest lists no marker pictures (markerIcons or hubMarkerIcons)")
	}
	for _, must := range []string{"belongs to Funcom", "not covered by this repository's MIT licence", "removed on request"} {
		if !strings.Contains(notice, must) {
			t.Errorf("docs/art-notice.md does not say %q about the marker pictures", must)
		}
	}
}

// Every picture the page names in LM_ICONS is a file in the embedded folder and has its table rule in app.css, so no marker type is left pointing at a missing file.
func TestEveryLiveMapIconNamedByThePageIsEmbeddedAndStyled(t *testing.T) {
	page, err := os.ReadFile("static/livemap.js")
	if err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)const LM_ICONS = \{(.*?)\r?\n  \};`).FindStringSubmatch(string(page))
	if block == nil {
		t.Fatal("LM_ICONS not found in livemap.js")
	}
	entries := regexp.MustCompile(`(?m)^\s+([a-z0-9_]+): '([^']+)',\r?$`).FindAllStringSubmatch(block[1], -1)
	if len(entries) < 60 {
		t.Fatalf("only %d LM_ICONS entries read", len(entries))
	}
	for _, e := range entries {
		if _, err := static.ReadFile("static/maps/icons/" + e[2]); err != nil {
			t.Errorf("LM_ICONS %s names %s, which is not embedded", e[1], e[2])
		}
		name := regexp.MustCompile(`\.[a-z]+$`).ReplaceAllString(strings.ToLower(e[2]), "")
		if !strings.Contains(string(css), ".lm-i-"+name+"{") {
			t.Errorf("LM_ICONS %s: app.css has no rule .lm-i-%s", e[1], name)
		}
	}
}
