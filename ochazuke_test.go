package ochazuke_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"ofam.dev/o-archtest"
	"ofam.dev/o-tui/value"
	"ofam.dev/o-tui/views"
	ochazuke "ofam.dev/ochazuke-v3"
)

func TestEncapsulation(t *testing.T) {
	v1, err := archtest.CheckStatefulStructs(".", nil)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := archtest.CheckPrivateAccess(".", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range append(v1, v2...) {
		t.Errorf("%s:%d [%s] %s", v.File, v.Line, v.Rule, v.Message)
	}
}

func TestFullTerminalLoopStructdocModalTUIFramebuffer(t *testing.T) {
	raw := "{\n  \"name\": \"bright\",\n  \"count\": 1\n}\n"
	ed := ochazuke.NewEditor(raw, ochazuke.EditorOptions{})
	doc, err := ochazuke.ParseJSON(ed.Text(), false)
	if err != nil {
		t.Fatalf("ParseJSON: %v", err)
	}
	countNode := doc.Root().Child("count")
	if countNode == nil {
		t.Fatal("missing count node")
	}
	splices, err := doc.Set(countNode, "2")
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	ochazuke.ApplySplices(ed, splices)
	if !strings.Contains(ed.Text(), `"count": 2`) {
		t.Fatalf("expected updated count, got %q", ed.Text())
	}

	keys := ochazuke.DecodeKeys([]byte("u"))
	if len(keys) != 1 {
		t.Fatalf("expected 1 decoded key, got %d", len(keys))
	}
	ed.Press(ochazuke.ToModalKey(keys[0]))
	if ed.Text() != raw {
		t.Fatalf("undo did not restore original JSON: got %q", ed.Text())
	}

	lines := ochazuke.EditorLines(ed, 4, 0)
	if len(lines) < 3 {
		t.Fatalf("expected >= 3 lines, got %d", len(lines))
	}
	buf := ochazuke.NewBuffer("filter")
	node := views.ViewNode{
		ID:   "root",
		Kind: views.Stack,
		Children: []views.ViewNode{
			{ID: "inp", Kind: views.Input, Content: ochazuke.BufferInput(buf, "search", false)},
			{ID: "txt", Kind: views.Runs, Content: views.TextRuns{Runs: []views.TextRun{{Text: lines[1]}}}},
		},
	}
	r := ochazuke.NewRenderer()
	fbuf := ochazuke.NewFramebuffer(40, 6)
	ochazuke.RenderToFramebuffer(r, fbuf, node, value.Theme{}, "inp")

	var ansi bytes.Buffer
	n, err := fbuf.Flush(&ansi)
	if err != nil || n == 0 || !strings.Contains(ansi.String(), "filter") {
		t.Fatalf("Flush failed: n=%d err=%v out=%q", n, err, ansi.String())
	}
}

type sampleApp struct {
	idx int
}

func (a *sampleApp) Spec() ochazuke.PageSpec {
	return ochazuke.PageSpec{
		ID:      "sample",
		Title:   "Sample Tool",
		Arrange: "list",
		Bindings: []ochazuke.Binding{
			{ID: "down", Key: "j", Mode: "normal", Action: "nav.down"},
			{ID: "quit", Key: "q", Mode: "normal", Action: "app.quit"},
		},
	}
}

func (a *sampleApp) Facts() ochazuke.Facts {
	return ochazuke.Facts{MajorMode: "normal", Page: "sample"}
}

func (a *sampleApp) Read(_ ochazuke.ReadParams) ochazuke.ReadResult {
	rows := []ochazuke.Row{
		{ID: "r0", Title: "Alpha", Badges: []string{"ok"}},
		{ID: "r1", Title: "Beta", Badges: []string{"next"}},
	}
	return ochazuke.ReadResult{
		Rows:      rows,
		FocusedID: rows[a.idx].ID,
		Total:     len(rows),
		Mode:      "normal",
		Status:    "ready",
	}
}

func (a *sampleApp) Do(req ochazuke.ActionRequest) ochazuke.ActionResult {
	switch req.Action {
	case "nav.down":
		if a.idx < 1 {
			a.idx++
		}
		return ochazuke.ActionResult{Dirty: true}
	case "app.quit":
		return ochazuke.ActionResult{Quit: true}
	}
	return ochazuke.ActionResult{}
}

func (a *sampleApp) HandleKey(_ ochazuke.TermKey) ochazuke.ActionResult {
	return ochazuke.ActionResult{}
}

func TestDriveAndServeBrightDualHost(t *testing.T) {
	// 1. Standalone headless Drive
	app := &sampleApp{}
	snap, quit, ansi := ochazuke.Drive(app, ochazuke.Size{W: 40, H: 8}, ochazuke.TermKey{Name: "j"})
	if quit || snap.FocusedID != "r1" {
		t.Fatalf("Drive failed: quit=%v focused=%q", quit, snap.FocusedID)
	}
	if !strings.Contains(ansi, "▸ Beta") {
		t.Fatalf("expected focused Beta in ANSI output, got %q", ansi)
	}

	// 2. Wave 4 ServeBright JSON-RPC over stdio pipes
	app2 := &sampleApp{}
	in := strings.NewReader(strings.Join([]string{
		`{"id":1,"method":"page.spec"}`,
		`{"id":2,"method":"page.do","params":{"action":"nav.down"}}`,
		`{"id":3,"method":"page.read","params":{"viewport":{"W":80,"H":24}}}`,
		`{"id":4,"method":"host.sync","params":{"bindings":{"nav.down":"down"}}}`,
		`{"id":5,"method":"page.do","params":{"action":"app.quit"}}`,
	}, "\n") + "\n")
	var out bytes.Buffer
	if err := ochazuke.ServeBright(context.Background(), app2, in, &out); err != nil {
		t.Fatalf("ServeBright: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 RPC responses, got %d:\n%s", len(lines), out.String())
	}
	var r3 struct {
		ID   uint64              `json:"id"`
		Data ochazuke.ReadResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &r3); err != nil {
		t.Fatalf("unmarshal r3: %v", err)
	}
	if r3.Data.FocusedID != "r1" || len(r3.Data.Rows) != 2 {
		t.Fatalf("unexpected page.read response: %+v", r3.Data)
	}
}
