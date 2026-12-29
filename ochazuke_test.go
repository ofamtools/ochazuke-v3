package ochazuke_test

import (
	"bytes"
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

	// Decode raw terminal byte 'u' via o-tui/key and undo in modal.Editor.
	keys := ochazuke.DecodeKeys([]byte("u"))
	if len(keys) != 1 {
		t.Fatalf("expected 1 decoded key, got %d", len(keys))
	}
	ed.Press(ochazuke.ToModalKey(keys[0]))
	if ed.Text() != raw {
		t.Fatalf("undo did not restore original JSON: got %q", ed.Text())
	}

	// Render visible lines + input buffer into a real diffing Framebuffer and flush ANSI bytes.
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
