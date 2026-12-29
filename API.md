# ofam.dev/ochazuke-v3 — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `ofam.dev/ochazuke-v3` (`package ochazuke`)

Package ochazuke is the o-family modal TUI aggregator combining ofam.dev/o-edit (headless Vim modal editor, format-preserving structdoc splicer, and textedit buffer) with ofam.d...

### Functions
- `func ApplySplices(ed *Editor, splices []Splice)` — ApplySplices applies non-overlapping structdoc splices to a modal.Editor as one atomic undoable edit step while preserving untouched text and formatting.
- `func EditorLines(ed *Editor, height, margin int) []string` — EditorLines settles ed's viewport for height rows and returns the visible lines.

### Types
#### `type Buffer`
Core editing type aliases from ofam.dev/o-edit.
```go
type Buffer = textedit.Buffer
```
- `func NewBuffer(initial string) *Buffer` — NewBuffer creates an encapsulated Readline + Vim single/multi-line input buffer.

#### `type CanvasFunc`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type CanvasFunc = views.CanvasFunc
```

#### `type CanvasOps`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type CanvasOps = views.CanvasOps
```

#### `type CellGrid`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type CellGrid = value.CellGrid
```

#### `type CollectionPresenter`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type CollectionPresenter = presenter.CollectionPresenter
```

#### `type Edit`
Core editing type aliases from ofam.dev/o-edit.
```go
type Edit = modal.Edit
```

#### `type Editor`
Core editing type aliases from ofam.dev/o-edit.
```go
type Editor = modal.Editor
```
- `func NewEditor(text string, opts EditorOptions) *Editor` — NewEditor creates a headless Vim modal editor initialized with text.

#### `type EditorOptions`
Core editing type aliases from ofam.dev/o-edit.
```go
type EditorOptions = modal.Options
```

#### `type InputModel`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type InputModel = views.InputModel
```
- `func BufferInput(buf *Buffer, placeholder string, secret bool) InputModel` — BufferInput projects an encapsulated textedit.Buffer into a declarative views.InputModel.

#### `type ItemPresenter`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type ItemPresenter = presenter.ItemPresenter
```

#### `type JSON`
Core editing type aliases from ofam.dev/o-edit.
```go
type JSON = structdoc.JSON
```
- `func ParseJSON(text string, lines bool) (*JSON, error)` — ParseJSON parses a JSON or JSONL document for format-preserving splice edits.

#### `type Key`
Core editing type aliases from ofam.dev/o-edit.
```go
type Key = modal.Key
```

#### `type Layout`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type Layout = views.Layout
```

#### `type LayoutTree`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type LayoutTree = renderer.LayoutTree
```

#### `type Mode`
Core editing type aliases from ofam.dev/o-edit.
```go
type Mode = modal.Mode
```

#### `type NodeID`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type NodeID = value.NodeID
```

#### `type NodeKind`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type NodeKind = views.NodeKind
```

#### `type Outcome`
Core editing type aliases from ofam.dev/o-edit.
```go
type Outcome = modal.Outcome
```

#### `type Outline`
Core editing type aliases from ofam.dev/o-edit.
```go
type Outline = structdoc.Outline
```
- `func ParseOutline(text string) *Outline` — ParseOutline parses Markdown headings for format-preserving splice edits.

#### `type Pos`
Core editing type aliases from ofam.dev/o-edit.
```go
type Pos = modal.Pos
```

#### `type Rect`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type Rect = value.Rect
```

#### `type Renderer`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type Renderer = renderer.Renderer
```
- `func NewRenderer() Renderer` — NewRenderer returns a stateless 2-pass TUI layout and cell renderer.

#### `type Size`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type Size = value.Size
```

#### `type Splice`
Core editing type aliases from ofam.dev/o-edit.
```go
type Splice = structdoc.Splice
```

#### `type Style`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type Style = value.Style
```

#### `type Table`
Core editing type aliases from ofam.dev/o-edit.
```go
type Table = structdoc.Table
```
- `func ParseTable(text string, comma byte) (*Table, error)` — ParseTable parses a CSV/TSV/PSV document for format-preserving splice edits.

#### `type TextRun`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type TextRun = views.TextRun
```

#### `type TextRuns`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type TextRuns = views.TextRuns
```

#### `type Theme`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type Theme = value.Theme
```

#### `type Track`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type Track = views.Track
```

#### `type ViewNode`
Core declarative TUI type aliases from ofam.dev/o-tui.
```go
type ViewNode = views.ViewNode
```

