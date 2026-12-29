// Package ochazuke is the o-family modal TUI aggregator combining ofam.dev/o-edit
// (headless Vim modal editor, format-preserving structdoc splicer, and textedit buffer)
// with ofam.dev/o-tui (immutable values, pure presenters, 10-primitive ViewNode trees,
// and the stateless 2-pass layout/cell renderer).
//
// Consumers can import individual subpackages directly from o-edit and o-tui or use
// ochazuke as a unified umbrella with ready-made bridges between modal editing,
// structured document splicing, and declarative ViewNode rendering.
package ochazuke

import (
	"slices"

	"ofam.dev/o-edit/modal"
	"ofam.dev/o-edit/structdoc"
	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-tui/presenter"
	"ofam.dev/o-tui/renderer"
	"ofam.dev/o-tui/value"
	"ofam.dev/o-tui/views"
)

// Core editing type aliases from ofam.dev/o-edit.
type (
	Editor        = modal.Editor
	EditorOptions = modal.Options
	Key           = modal.Key
	Mode          = modal.Mode
	Outcome       = modal.Outcome
	Edit          = modal.Edit
	Pos           = modal.Pos

	Buffer = textedit.Buffer

	Splice  = structdoc.Splice
	JSON    = structdoc.JSON
	Table   = structdoc.Table
	Outline = structdoc.Outline
)

// Core declarative TUI type aliases from ofam.dev/o-tui.
type (
	ViewNode   = views.ViewNode
	NodeKind   = views.NodeKind
	Layout     = views.Layout
	Track      = views.Track
	InputModel = views.InputModel
	CanvasOps  = views.CanvasOps
	CanvasFunc = views.CanvasFunc
	TextRun    = views.TextRun
	TextRuns   = views.TextRuns

	Renderer   = renderer.Renderer
	LayoutTree = renderer.LayoutTree

	CellGrid = value.CellGrid
	Rect     = value.Rect
	Size     = value.Size
	Style    = value.Style
	Theme    = value.Theme
	NodeID   = value.NodeID

	CollectionPresenter = presenter.CollectionPresenter
	ItemPresenter       = presenter.ItemPresenter
)

// NewEditor creates a headless Vim modal editor initialized with text.
func NewEditor(text string, opts EditorOptions) *Editor {
	return modal.New(text, opts)
}

// NewBuffer creates an encapsulated Readline + Vim single/multi-line input buffer.
func NewBuffer(initial string) *Buffer {
	return textedit.New(initial)
}

// NewRenderer returns a stateless 2-pass TUI layout and cell renderer.
func NewRenderer() Renderer {
	return renderer.New()
}

// ParseJSON parses a JSON or JSONL document for format-preserving splice edits.
func ParseJSON(text string, lines bool) (*JSON, error) {
	return structdoc.ParseJSON(text, lines)
}

// ParseTable parses a CSV/TSV/PSV document for format-preserving splice edits.
func ParseTable(text string, comma byte) (*Table, error) {
	return structdoc.ParseTable(text, comma)
}

// ParseOutline parses Markdown headings for format-preserving splice edits.
func ParseOutline(text string) *Outline {
	return structdoc.ParseOutline(text)
}

// ApplySplices applies non-overlapping structdoc splices to a modal.Editor as one
// atomic undoable edit step while preserving untouched text and formatting.
func ApplySplices(ed *Editor, splices []Splice) {
	if ed == nil || len(splices) == 0 {
		return
	}
	edits := make([]modal.Edit, len(splices))
	for i, s := range splices {
		edits[i] = modal.Edit{Start: s.Start, End: s.End, Text: s.Text}
	}
	slices.SortFunc(edits, func(a, b modal.Edit) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		return a.End - b.End
	})
	ed.Edit(edits...)
}

// BufferInput projects an encapsulated textedit.Buffer into a declarative views.InputModel.
func BufferInput(buf *Buffer, placeholder string, secret bool) InputModel {
	if buf == nil {
		return InputModel{Placeholder: placeholder, Secret: secret}
	}
	return InputModel{
		Text:        buf.String(),
		Cursor:      buf.Cursor(),
		Placeholder: placeholder,
		Secret:      secret,
	}
}

// EditorLines settles ed's viewport for height rows and returns the visible lines.
func EditorLines(ed *Editor, height, margin int) []string {
	if ed == nil || height <= 0 {
		return nil
	}
	ed.Settle(height, margin, nil)
	top := ed.Top()
	total := ed.Lines()
	end := min(top+height, total)
	if top >= end {
		return nil
	}
	out := make([]string, 0, end-top)
	for i := top; i < end; i++ {
		out = append(out, ed.Line(i))
	}
	return out
}
