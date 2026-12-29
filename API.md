# ofam.dev/ochazuke-v3 — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `ofam.dev/ochazuke-v3` (`package ochazuke`)

Package ochazuke is the o-family modal TUI aggregator combining ofam.dev/o-edit (headless Vim modal editor, format-preserving structdoc splicer, and textedit buffer) with ofam.d...

### Functions
- `func ApplySplices(ed *Editor, splices []Splice)` — ApplySplices applies non-overlapping structdoc splices to a modal.Editor as one atomic undoable edit step while preserving untouched text and formatting.
- `func EditorLines(ed *Editor, height, margin int) []string` — EditorLines settles ed's viewport for height rows and returns the visible lines.
- `func RunStandalone(ctx context.Context, app App, opts RunOptions) error` — RunStandalone runs app interactively in a standalone terminal (raw mode, alternate screen, CSI-u/Kitty keyboard protocol, bracketed paste, SIGWINCH resize) and cleanly restores ...
- `func ServeBright(ctx context.Context, app App, in io.Reader, out io.Writer) error` — ServeBright serves app over newline-delimited JSON-RPC (stdio or o-hostkit/rpcpipe) implementing Bright's Wave 4 pure-data extension page contract: - page.spec -> PageSpec - pag...

### Types
#### `type ActionRequest`
ActionRequest is dispatched to App.Do when a binding matches (or via `page.do`).
```go
type ActionRequest struct {
	Action	string		`json:"action"`
	Args	map[string]any	`json:"args,omitempty"`
	RowID	string		`json:"rowId,omitempty"`
	Key	TermKey		`json:"-"`
}
```

#### `type ActionResult`
ActionResult reports the outcome of App.Do or App.HandleKey.
```go
type ActionResult struct {
	Quit	bool	`json:"quit,omitempty"`
	Dirty	bool	`json:"dirty,omitempty"`
	Status	string	`json:"status,omitempty"`
}
```

#### `type App`
App is the dual-host Ochazuke application contract.
```go
type App interface {
	Spec() PageSpec
	Facts() Facts
	Read(params ReadParams) ReadResult
	Do(req ActionRequest) ActionResult
	HandleKey(k TermKey) ActionResult
}
```

#### `type Binding`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type Binding = keymap.Binding
```

#### `type BindingOverride`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type BindingOverride = keymap.Override
```

#### `type Buffer`
Core editing type aliases from ofam.dev/o-edit.
```go
type Buffer = textedit.Buffer
```
- `func NewBuffer(initial string) *Buffer` — NewBuffer creates an encapsulated Readline + Vim single/multi-line input buffer.

#### `type CanvasFunc`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type CanvasFunc = views.CanvasFunc
```

#### `type CanvasOps`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type CanvasOps = views.CanvasOps
```

#### `type CellGrid`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type CellGrid = value.CellGrid
```

#### `type CollectionPresenter`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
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

#### `type Facts`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type Facts = keymap.Facts
```

#### `type Framebuffer`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Framebuffer = fb.Framebuffer
```
- `func FramebufferOn(s *Screen) Framebuffer` — FramebufferOn wraps an existing Screen in a layer-aware Framebuffer.
- `func NewFramebuffer(w, h int) Framebuffer` — NewFramebuffer allocates a layer-aware Framebuffer backed by its own Screen.

#### `type GapOptions`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type GapOptions = keymap.GapOptions
```

#### `type GapReport`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type GapReport = keymap.GapReport
```
- `func AnalyzeGaps(bindings []Binding, opts GapOptions) GapReport` — AnalyzeGaps analyzes keyspace reservations, open keys, encroachments, and prefix occlusions.

#### `type HitZone`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type HitZone = screen.HitZone
```

#### `type HostSyncMessage`
HostSyncMessage carries host-side overrides (remapped keys, theme tokens) sent via `host.sync`.
```go
type HostSyncMessage struct {
	Bindings map[string]string `json:"bindings,omitempty"`
}
```

#### `type InputModel`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type InputModel = views.InputModel
```
- `func BufferInput(buf *Buffer, placeholder string, secret bool) InputModel` — BufferInput projects an encapsulated textedit.Buffer into a declarative views.InputModel.

#### `type ItemPresenter`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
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
- `func ToModalKey(k TermKey) Key` — ToModalKey converts a decoded terminal TermKey into a modal.Key for Editor.Press.

#### `type KeyDecoder`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type KeyDecoder = key.Decoder
```

#### `type KeyResolver`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type KeyResolver = keymap.Resolver
```
- `func NewResolver(defaults []Binding, overrides []BindingOverride) *KeyResolver` — NewResolver builds a modal keymap resolver from default bindings and overrides.

#### `type Layout`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Layout = views.Layout
```

#### `type LayoutTree`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type LayoutTree = renderer.LayoutTree
```
- `func RenderToFramebuffer(r Renderer, fbuf Framebuffer, root ViewNode, theme Theme, focus NodeID) LayoutTree` — RenderToFramebuffer lays out root for fbuf's viewport, paints every layer onto fbuf, updates the hardware cursor specification, and returns the resulting LayoutTree.

#### `type MinorEncroachment`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type MinorEncroachment = keymap.MinorEncroachment
```

#### `type Mode`
Core editing type aliases from ofam.dev/o-edit.
```go
type Mode = modal.Mode
```

#### `type NodeID`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type NodeID = value.NodeID
```

#### `type NodeKind`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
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

#### `type PageSpec`
PageSpec is the static pure-data declaration of an Ochazuke tool/page, shared by both RunStandalone and Wave 4's ServeBright (`page.spec`).
```go
type PageSpec struct {
	ID		string		`json:"id,omitempty"`
	Title		string		`json:"title"`
	View		string		`json:"view,omitempty"`
	Arrange		string		`json:"arrange,omitempty"`
	Bindings	[]Binding	`json:"bindings,omitempty"`
	ShellGlobals	[]string	`json:"shellGlobals,omitempty"`
	Canvases	[]string	`json:"canvases,omitempty"`
}
```

#### `type Palette`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Palette = screen.Palette
```
- `func DefaultPalette() Palette` — DefaultPalette returns the default terminal color palette.

#### `type Pos`
Core editing type aliases from ofam.dev/o-edit.
```go
type Pos = modal.Pos
```

#### `type PrefixOcclusion`
Keymap type aliases from ofam.dev/o-tui/keymap.
```go
type PrefixOcclusion = keymap.PrefixOcclusion
```

#### `type RPCRequest`
RPCRequest is one JSON-line request in Wave 4's Bright Extension Page protocol.
```go
type RPCRequest struct {
	ID	uint64		`json:"id,omitempty"`
	Method	string		`json:"method"`
	Params	json.RawMessage	`json:"params,omitempty"`
}
```

#### `type RPCResponse`
RPCResponse is one JSON-line response emitted by ServeBright.
```go
type RPCResponse struct {
	ID	uint64	`json:"id,omitempty"`
	Data	any	`json:"data,omitempty"`
	Error	string	`json:"error,omitempty"`
}
```

#### `type ReadParams`
ReadParams configures optional filtering or windowing on `page.read`.
```go
type ReadParams struct {
	Viewport	Size	`json:"viewport,omitempty"`
	Offset		int	`json:"offset,omitempty"`
	Limit		int	`json:"limit,omitempty"`
	Search		string	`json:"search,omitempty"`
	Sort		string	`json:"sort,omitempty"`
}
```

#### `type ReadResult`
ReadResult is the pure-data frame snapshot returned by App.Read. When Root is nil, Ochazuke synthesizes a clean default layout from Rows, Status, and Mode.
```go
type ReadResult struct {
	Rows		[]Row			`json:"rows,omitempty"`
	FocusedID	string			`json:"focusedId,omitempty"`
	Total		int			`json:"total,omitempty"`
	Offset		int			`json:"offset,omitempty"`
	Canvases	map[string]CanvasOps	`json:"canvases,omitempty"`
	Status		string			`json:"status,omitempty"`
	Mode		string			`json:"mode,omitempty"`
	Header		string			`json:"header,omitempty"`
	Footer		string			`json:"footer,omitempty"`
	Focus		NodeID			`json:"focus,omitempty"`
	Root		*ViewNode		`json:"-"`
	CustomDraw	func(s *Screen)		`json:"-"`
}
```
- `func Drive(app App, size Size, keys ...TermKey) (ReadResult, bool, string)` — Drive runs a deterministic headless session over app (zero PTY) for tests and previews. Returns the final ReadResult, whether the app requested quit, and the flushed ANSI output.

#### `type Rect`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Rect = value.Rect
```

#### `type Renderer`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Renderer = renderer.Renderer
```
- `func NewRenderer() Renderer` — NewRenderer returns a stateless 2-pass TUI layout and cell renderer.

#### `type Row`
Row is one pure-data item in a list, table, or outline dataset (`page.read`).
```go
type Row struct {
	ID		string		`json:"id"`
	ParentID	string		`json:"parentId,omitempty"`
	Kind		string		`json:"kind,omitempty"`
	Title		string		`json:"title"`
	Props		map[string]any	`json:"props,omitempty"`
	Badges		[]string	`json:"badges,omitempty"`
}
```

#### `type RunOptions`
RunOptions configures RunStandalone terminal I/O. Zero values use os.Stdin and os.Stdout.
```go
type RunOptions struct {
	In		*os.File
	Out		io.Writer
	AltScreen	*bool
	Mouse		bool
	ReadPeriod	time.Duration
}
```

#### `type Screen`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Screen = screen.Screen
```
- `func NewScreen(w, h int) *Screen` — NewScreen allocates a double-buffered diffing terminal Screen of dimensions w x h.

#### `type Size`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Size = value.Size
```

#### `type Splice`
Core editing type aliases from ofam.dev/o-edit.
```go
type Splice = structdoc.Splice
```

#### `type Style`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Style = value.Style
```

#### `type Table`
Core editing type aliases from ofam.dev/o-edit.
```go
type Table = structdoc.Table
```
- `func ParseTable(text string, comma byte) (*Table, error)` — ParseTable parses a CSV/TSV/PSV document for format-preserving splice edits.

#### `type TermKey`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type TermKey = key.Key
```
- `func DecodeKeys(buf []byte) []TermKey` — DecodeKeys decodes a raw terminal read buffer into zero or more TermKey events.

#### `type TextRun`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type TextRun = views.TextRun
```

#### `type TextRuns`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type TextRuns = views.TextRuns
```

#### `type Theme`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Theme = value.Theme
```

#### `type Track`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type Track = views.Track
```

#### `type ViewNode`
Core declarative TUI, input, and framebuffer type aliases from ofam.dev/o-tui.
```go
type ViewNode = views.ViewNode
```

