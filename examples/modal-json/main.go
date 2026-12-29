// Command modal-json is the Wave 3 dual-host Modal JSON Editor proof-of-concept built
// on ofam.dev/ochazuke-v3 (modal + structdoc + o-tui + keymap).
//
// Usage:
//
//	modal-json [file.json]               # standalone terminal UI (ochazuke.RunStandalone)
//	modal-json --bright-api [file.json]  # Wave 4 Bright Extension Page JSON-RPC (ochazuke.ServeBright)
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"ofam.dev/o-edit/structdoc"
	ochazuke "ofam.dev/ochazuke-v3"
)

const sampleJSON = `{
  "app": "ochazuke-v3",
  "wave": 3,
  "features": [
    "modal-vim",
    "format-preserving-splices",
    "dual-host-bright-api"
  ],
  "config": {
    "collapseMainNav": false,
    "fastTests": true
  }
}
`

type viewMode int

const (
	viewOutline viewMode = iota
	viewText
)

// jsonApp is strictly encapsulated (zero exported fields) and implements ochazuke.App.
type jsonApp struct {
	path      string
	jsonl     bool
	ed        *ochazuke.Editor
	doc       *ochazuke.JSON
	parseErr  string
	view      viewMode
	collapsed map[string]bool
	cursor    int
	editing   bool
	editBuf   *ochazuke.Buffer
	editPath  string
	status    string
}

func newJSONApp(path, text string, jsonl bool) *jsonApp {
	a := &jsonApp{
		path:      path,
		jsonl:     jsonl,
		ed:        ochazuke.NewEditor(text, ochazuke.EditorOptions{KeepIndent: true}),
		collapsed: map[string]bool{},
		status:    "Tab: outline/vim · j/k: move · h/l: fold · e: edit · u: undo · ctrl+s: save · q: quit",
	}
	a.reparse()
	return a
}

func (a *jsonApp) reparse() {
	doc, err := ochazuke.ParseJSON(a.ed.Text(), a.jsonl)
	if err != nil {
		a.parseErr = err.Error()
		a.doc = nil
		return
	}
	a.doc = doc
	a.parseErr = ""
}

func (a *jsonApp) visibleNodes() []*structdoc.Node {
	if a.doc == nil || a.doc.Root() == nil {
		return nil
	}
	var out []*structdoc.Node
	var walk func(n *structdoc.Node)
	walk = func(n *structdoc.Node) {
		out = append(out, n)
		if a.collapsed[n.Path()] {
			return
		}
		for _, ch := range n.Children() {
			walk(ch)
		}
	}
	walk(a.doc.Root())
	return out
}

func (a *jsonApp) Spec() ochazuke.PageSpec {
	return ochazuke.PageSpec{
		ID:      "o-json",
		Title:   "o-json · " + a.displayName(),
		Arrange: "outline",
		Bindings: []ochazuke.Binding{
			{ID: "json.toggle_view", Key: "tab", Mode: "normal", Action: "json.toggle_view", Label: "Switch outline/vim"},
			{ID: "json.save", Key: "ctrl+s", Mode: "global", Action: "json.save", Label: "Save file"},
			{ID: "json.down", Key: "j", Mode: "minor.tool.json", When: "outline", Action: "json.down", Label: "Next node"},
			{ID: "json.up", Key: "k", Mode: "minor.tool.json", When: "outline", Action: "json.up", Label: "Prev node"},
			{ID: "json.fold", Key: "h", Mode: "minor.tool.json", When: "outline", Action: "json.fold", Label: "Collapse node"},
			{ID: "json.unfold", Key: "l", Mode: "minor.tool.json", When: "outline", Action: "json.unfold", Label: "Expand node"},
			{ID: "json.edit", Key: "e", Mode: "minor.tool.json", When: "outline", Action: "json.edit", Label: "Edit value"},
			{ID: "json.undo", Key: "u", Mode: "minor.tool.json", When: "outline", Action: "json.undo", Label: "Undo"},
			{ID: "json.redo", Key: "ctrl+r", Mode: "minor.tool.json", When: "outline", Action: "json.redo", Label: "Redo"},
			{ID: "json.quit", Key: "q", Mode: "minor.tool.json", When: "outline", Action: "json.quit", Label: "Quit"},
		},
	}
}

func (a *jsonApp) Facts() ochazuke.Facts {
	major := "normal"
	if a.editing || (a.view == viewText && string(a.ed.Mode()) == "insert") {
		major = "insert"
	}
	return ochazuke.Facts{
		MajorMode:  major,
		MinorModes: []string{"minor.tool.json"},
		Page:       "o-json",
		Flags: map[string]bool{
			"outline": a.view == viewOutline && !a.editing,
			"text":    a.view == viewText,
			"editing": a.editing,
		},
	}
}

func (a *jsonApp) displayName() string {
	if a.path == "" {
		return "(sample.json)"
	}
	return a.path
}

func (a *jsonApp) Read(params ochazuke.ReadParams) ochazuke.ReadResult {
	h := params.Viewport.H
	if h <= 0 {
		h = 24
	}
	if a.view == viewText {
		lines := ochazuke.EditorLines(a.ed, max(1, h-2), 2)
		rows := make([]ochazuke.Row, len(lines))
		cur := a.ed.Cursor()
		top := a.ed.Top()
		focusedID := ""
		for i, ln := range lines {
			lineNo := top + i
			id := fmt.Sprintf("L%d", lineNo+1)
			if lineNo == cur.Line {
				focusedID = id
			}
			rows[i] = ochazuke.Row{
				ID:    id,
				Kind:  "line",
				Title: fmt.Sprintf("%3d │ %s", lineNo+1, ln),
			}
		}
		return ochazuke.ReadResult{
			Rows:      rows,
			FocusedID: focusedID,
			Total:     a.ed.Lines(),
			Mode:      "vim:" + string(a.ed.Mode()),
			Header:    "o-json [VIM] · " + a.displayName(),
			Status:    a.status,
		}
	}

	nodes := a.visibleNodes()
	if len(nodes) > 0 {
		a.cursor = max(0, min(a.cursor, len(nodes)-1))
	} else {
		a.cursor = 0
	}

	rows := make([]ochazuke.Row, 0, len(nodes))
	text := a.ed.Text()
	focusedID := ""
	for i, n := range nodes {
		p := n.Path()
		parentID := ""
		if n.Parent() != nil {
			parentID = n.Parent().Path()
		}
		depth := nodeDepth(n)
		indent := strings.Repeat("  ", depth)
		marker := "· "
		if n.Holds() {
			if a.collapsed[p] {
				marker = "▸ "
			} else {
				marker = "▾ "
			}
		}
		label := n.Key()
		if label == "" {
			if n.Parent() == nil {
				label = "$"
			} else {
				label = fmt.Sprintf("[%d]", n.Index())
			}
		}
		sp := n.Span()
		valPreview := ""
		if !n.Holds() && sp.Start >= 0 && sp.End <= len(text) {
			valPreview = text[sp.Start:sp.End]
		} else {
			valPreview = fmt.Sprintf("%s(%d)", string(n.Kind()), len(n.Children()))
		}
		title := fmt.Sprintf("%s%s%s: %s", indent, marker, label, valPreview)
		if a.editing && p == a.editPath {
			title = fmt.Sprintf("%s%s%s: [%s▏]", indent, marker, label, a.editBuf.String())
		}
		if i == a.cursor {
			focusedID = p
		}
		rows = append(rows, ochazuke.Row{
			ID:       p,
			ParentID: parentID,
			Kind:     "json_" + strings.ToLower(string(n.Kind())),
			Title:    title,
			Props: map[string]any{
				"path":  p,
				"kind":  string(n.Kind()),
				"value": valPreview,
			},
		})
	}
	mode := "outline"
	if a.editing {
		mode = "edit"
	}
	status := a.status
	if a.parseErr != "" {
		status = "JSON parse error: " + a.parseErr
	}
	return ochazuke.ReadResult{
		Rows:      rows,
		FocusedID: focusedID,
		Total:     len(rows),
		Mode:      mode,
		Header:    "o-json [OUTLINE] · " + a.displayName(),
		Status:    status,
	}
}

func (a *jsonApp) Do(req ochazuke.ActionRequest) ochazuke.ActionResult {
	switch req.Action {
	case "json.quit":
		return ochazuke.ActionResult{Quit: true}
	case "json.toggle_view":
		a.editing = false
		if a.view == viewOutline {
			a.view = viewText
			a.status = "Vim text view · Tab: back to outline · :w/:q or ctrl+s"
		} else {
			a.reparse()
			a.view = viewOutline
			a.status = "Outline view · j/k: move · h/l: fold · e: edit · u: undo"
		}
		return ochazuke.ActionResult{Dirty: true}
	case "json.save":
		if a.path == "" {
			a.status = "No file path set (in-memory sample)"
			return ochazuke.ActionResult{Status: a.status}
		}
		if err := os.WriteFile(a.path, []byte(a.ed.Text()), 0o644); err != nil {
			a.status = "Save failed: " + err.Error()
			return ochazuke.ActionResult{Status: a.status}
		}
		a.status = "Saved " + a.path
		return ochazuke.ActionResult{Status: a.status}
	case "json.down":
		nodes := a.visibleNodes()
		if a.cursor < len(nodes)-1 {
			a.cursor++
		}
		return ochazuke.ActionResult{Dirty: true}
	case "json.up":
		if a.cursor > 0 {
			a.cursor--
		}
		return ochazuke.ActionResult{Dirty: true}
	case "json.fold":
		nodes := a.visibleNodes()
		if a.cursor < len(nodes) {
			n := nodes[a.cursor]
			if n.Holds() {
				a.collapsed[n.Path()] = true
			}
		}
		return ochazuke.ActionResult{Dirty: true}
	case "json.unfold":
		nodes := a.visibleNodes()
		if a.cursor < len(nodes) {
			delete(a.collapsed, nodes[a.cursor].Path())
		}
		return ochazuke.ActionResult{Dirty: true}
	case "json.edit":
		nodes := a.visibleNodes()
		if a.cursor >= len(nodes) {
			return ochazuke.ActionResult{}
		}
		n := nodes[a.cursor]
		if n.Holds() {
			a.status = "Switch to Vim view (Tab) to edit container nodes"
			return ochazuke.ActionResult{Status: a.status}
		}
		sp := n.Span()
		a.editing = true
		a.editPath = n.Path()
		a.editBuf = ochazuke.NewBuffer(a.ed.Text()[sp.Start:sp.End])
		a.status = "Editing " + n.Path() + " (Enter: apply JSON literal · Esc: cancel)"
		return ochazuke.ActionResult{Dirty: true}
	case "json.set":
		// Programmatic action for Wave 4 Bright API (`page.do`)!
		pathStr, _ := req.Args["path"].(string)
		if pathStr == "" {
			pathStr = req.RowID
		}
		rawVal, _ := req.Args["value"].(string)
		return a.applyNodeSet(pathStr, rawVal)
	case "json.undo":
		a.ed.Press(ochazuke.Key{Name: "u"})
		a.reparse()
		a.status = "Undone"
		return ochazuke.ActionResult{Dirty: true}
	case "json.redo":
		a.ed.Press(ochazuke.Key{Name: "ctrl+r"})
		a.reparse()
		a.status = "Redone"
		return ochazuke.ActionResult{Dirty: true}
	}
	return ochazuke.ActionResult{}
}

func (a *jsonApp) applyNodeSet(pathStr, rawVal string) ochazuke.ActionResult {
	if a.doc == nil {
		return ochazuke.ActionResult{Status: "invalid JSON"}
	}
	nodes := a.visibleNodes()
	idx := slices.IndexFunc(nodes, func(n *structdoc.Node) bool { return n.Path() == pathStr })
	if idx < 0 {
		return ochazuke.ActionResult{Status: "node not found: " + pathStr}
	}
	splices, err := a.doc.Set(nodes[idx], rawVal)
	if err != nil {
		a.status = "Invalid JSON value: " + err.Error()
		return ochazuke.ActionResult{Status: a.status}
	}
	ochazuke.ApplySplices(a.ed, splices)
	a.reparse()
	a.status = "Updated " + pathStr
	return ochazuke.ActionResult{Dirty: true, Status: a.status}
}

func (a *jsonApp) HandleKey(k ochazuke.TermKey) ochazuke.ActionResult {
	if a.editing {
		switch k.Name {
		case "esc":
			a.editing = false
			a.status = "Edit cancelled"
			return ochazuke.ActionResult{Dirty: true}
		case "enter":
			res := a.applyNodeSet(a.editPath, a.editBuf.String())
			a.editing = false
			return res
		default:
			if !a.editBuf.HandleReadline(k) && k.Rune != 0 {
				a.editBuf.TypeRune(k.Rune)
			}
			return ochazuke.ActionResult{Dirty: true}
		}
	}
	if a.view == viewText {
		out := a.ed.Press(ochazuke.ToModalKey(k))
		a.reparse()
		for _, ev := range out.Events {
			if string(ev.Kind) == "quit" {
				return ochazuke.ActionResult{Quit: true}
			}
			if ev.Text != "" {
				a.status = ev.Text
			}
		}
		return ochazuke.ActionResult{Dirty: true}
	}
	return ochazuke.ActionResult{}
}

func nodeDepth(n *structdoc.Node) int {
	d := 0
	for p := n.Parent(); p != nil; p = p.Parent() {
		d++
	}
	return d
}

func main() {
	brightAPI := flag.Bool("bright-api", false, "serve Wave 4 Bright Extension Page JSON-RPC over stdio")
	jsonl := flag.Bool("jsonl", false, "parse input as JSON Lines")
	flag.Parse()

	path := ""
	text := sampleJSON
	if flag.NArg() > 0 {
		path = flag.Arg(0)
		raw, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "modal-json: %v\n", err)
			os.Exit(1)
		}
		text = string(raw)
		if strings.HasSuffix(strings.ToLower(path), ".jsonl") {
			*jsonl = true
		}
	}

	app := newJSONApp(path, text, *jsonl)
	ctx := context.Background()
	var err error
	if *brightAPI {
		err = ochazuke.ServeBright(ctx, app, os.Stdin, os.Stdout)
	} else {
		err = ochazuke.RunStandalone(ctx, app, ochazuke.RunOptions{})
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "modal-json: %v\n", err)
		os.Exit(1)
	}
}
