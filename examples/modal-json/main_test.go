package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	ochazuke "ofam.dev/ochazuke-v3"
)

func TestModalJSONStandaloneAndBrightAPI(t *testing.T) {
	// 1. Standalone Drive: navigate to $.wave, edit 3 -> 4, undo back to 3, switch to Vim view.
	app := newJSONApp("", sampleJSON, false)
	snap, quit, ansi := ochazuke.Drive(app, ochazuke.Size{W: 70, H: 16},
		ochazuke.TermKey{Name: "j"},
		ochazuke.TermKey{Name: "j"}, // $.wave
		ochazuke.TermKey{Name: "e"}, // enter inline edit
		ochazuke.TermKey{Name: "backspace"},
		ochazuke.TermKey{Name: "4", Rune: '4'},
		ochazuke.TermKey{Name: "enter"},
	)
	if quit {
		t.Fatal("unexpected quit")
	}
	if !strings.Contains(app.ed.Text(), `"wave": 4`) {
		t.Fatalf("expected wave=4 after splice edit, got:\n%s", app.ed.Text())
	}
	if !strings.Contains(ansi, "wave: 4") || snap.FocusedID != "wave" {
		t.Fatalf("expected focused $.wave=4, got focused=%q ansi=%q", snap.FocusedID, ansi)
	}

	// Undo via outline key `u` restores exact original formatting.
	ochazuke.Drive(app, ochazuke.Size{W: 70, H: 16}, ochazuke.TermKey{Name: "u"})
	if app.ed.Text() != sampleJSON {
		t.Fatalf("undo did not restore original JSON:\n%s", app.ed.Text())
	}

	// 2. Wave 4 ServeBright JSON-RPC: page.spec -> page.do (json.set) -> page.read
	app2 := newJSONApp("", sampleJSON, false)
	in := strings.NewReader(strings.Join([]string{
		`{"id":1,"method":"page.spec"}`,
		`{"id":2,"method":"page.do","params":{"action":"json.set","rowId":"wave","args":{"value":"99"}}}`,
		`{"id":3,"method":"page.read","params":{"viewport":{"W":80,"H":24}}}`,
		`{"id":4,"method":"page.do","params":{"action":"json.quit"}}`,
	}, "\n") + "\n")
	var out bytes.Buffer
	if err := ochazuke.ServeBright(context.Background(), app2, in, &out); err != nil {
		t.Fatalf("ServeBright: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 RPC responses, got %d:\n%s", len(lines), out.String())
	}
	var readResp struct {
		Data ochazuke.ReadResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &readResp); err != nil {
		t.Fatalf("unmarshal readResp: %v", err)
	}
	found99 := false
	for _, row := range readResp.Data.Rows {
		if row.ID == "wave" && row.Props["value"] == "99" {
			found99 = true
		}
	}
	if !found99 {
		t.Fatalf("expected $.wave=99 in Bright API rows, got %+v", readResp.Data.Rows)
	}
}
