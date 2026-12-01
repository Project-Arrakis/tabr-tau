package web

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/ops"
)

// The notes of an export travel in a header the page reads with decodeURIComponent, which does not turn "+" back into a space. A note with spaces must come
// through whole (#662, G-041).
func TestTheNotesHeaderOfAnExportKeepsItsSpaces(t *testing.T) {
	notes := []string{"The file was written by a server on game build 123", "a+b and c%d"}
	w := httptest.NewRecorder()
	sendBaseFile(w, &ops.BaseExport{FileName: "x.json", Data: []byte("{}"), Notes: notes}, nil)
	h := w.Header().Get("X-Base-Notes")
	for _, c := range h {
		if c == '+' || c == ' ' {
			t.Fatalf("the header %q holds %q: decodeURIComponent would not read it back as the note", h, c)
		}
	}
	got, err := url.PathUnescape(h) // PathUnescape leaves "+" alone, as decodeURIComponent does
	if err != nil {
		t.Fatal(err)
	}
	want := `["The file was written by a server on game build 123","a+b and c%d"]`
	if got != want {
		t.Fatalf("decoded header %q, want %q", got, want)
	}
}
