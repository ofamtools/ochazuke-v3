package ochazuke

import (
	"bytes"
	"strings"

	"ofam.dev/o-tui/keymap"
	"ofam.dev/o-tui/value"
	"ofam.dev/o-tui/views"
)

// Keymap type aliases from ofam.dev/o-tui/keymap.
type (
	Binding           = keymap.Binding
	BindingOverride   = keymap.Override
	Facts             = keymap.Facts
	KeyResolver       = keymap.Resolver
	GapReport         = keymap.GapReport
	GapOptions        = keymap.GapOptions
	MinorEncroachment = keymap.MinorEncroachment
	PrefixOcclusion   = keymap.PrefixOcclusion
)

// NewResolver builds a modal keymap resolver from default bindings and overrides.
func NewResolver(defaults []Binding, overrides []BindingOverride) *KeyResolver {
	return keymap.NewResolver(defaults, overrides)
}

// AnalyzeGaps analyzes keyspace reservations, open keys, encroachments, and prefix occlusions.
func AnalyzeGaps(bindings []Binding, opts GapOptions) GapReport {
	return keymap.AnalyzeGaps(bindings, opts)
}

// PageSpec is the static pure-data declaration of an Ochazuke tool/page, shared by
// both RunStandalone and Wave 4's ServeBright (`page.spec`).
type PageSpec struct {
	ID           string    `json:"id,omitempty"`
	Title        string    `json:"title"`
	View         string    `json:"view,omitempty"`
	Arrange      string    `json:"arrange,omitempty"` // "list", "table", "outline", "custom"
	Bindings     []Binding `json:"bindings,omitempty"`
	ShellGlobals []string  `json:"shellGlobals,omitempty"`
	Canvases     []string  `json:"canvases,omitempty"`
}

// Row is one pure-data item in a list, table, or outline dataset (`page.read`).
type Row struct {
	ID       string         `json:"id"`
	ParentID string         `json:"parentId,omitempty"`
	Kind     string         `json:"kind,omitempty"`
	Title    string         `json:"title"`
	Props    map[string]any `json:"props,omitempty"`
	Badges   []string       `json:"badges,omitempty"`
}

// ReadParams configures optional filtering or windowing on `page.read`.
type ReadParams struct {
	Viewport Size   `json:"viewport,omitempty"`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Search   string `json:"search,omitempty"`
	Sort     string `json:"sort,omitempty"`
}

// ReadResult is the pure-data frame snapshot returned by App.Read.
// When Root is nil, Ochazuke synthesizes a clean default layout from Rows, Status, and Mode.
type ReadResult struct {
	Rows       []Row                `json:"rows,omitempty"`
	FocusedID  string               `json:"focusedId,omitempty"`
	Total      int                  `json:"total,omitempty"`
	Offset     int                  `json:"offset,omitempty"`
	Canvases   map[string]CanvasOps `json:"canvases,omitempty"`
	Status     string               `json:"status,omitempty"`
	Mode       string               `json:"mode,omitempty"`
	Header     string               `json:"header,omitempty"`
	Footer     string               `json:"footer,omitempty"`
	Focus      NodeID               `json:"focus,omitempty"`
	Root       *ViewNode            `json:"-"` // optional custom ViewNode tree for RunStandalone
	CustomDraw func(s *Screen)      `json:"-"` // optional direct screen painter for RunStandalone
}

// ActionRequest is dispatched to App.Do when a binding matches (or via `page.do`).
type ActionRequest struct {
	Action string         `json:"action"`
	Args   map[string]any `json:"args,omitempty"`
	RowID  string         `json:"rowId,omitempty"`
	Key    TermKey        `json:"-"`
}

// ActionResult reports the outcome of App.Do or App.HandleKey.
type ActionResult struct {
	Quit   bool   `json:"quit,omitempty"`
	Dirty  bool   `json:"dirty,omitempty"`
	Status string `json:"status,omitempty"`
}

// App is the dual-host Ochazuke application contract. Implementing this pure-data
// boundary lets any tool run both standalone (RunStandalone) and natively inside
// Bright (ServeBright) with zero duplicated UI logic.
type App interface {
	Spec() PageSpec
	Facts() Facts
	Read(params ReadParams) ReadResult
	Do(req ActionRequest) ActionResult
	HandleKey(k TermKey) ActionResult
}

// Drive runs a deterministic headless session over app (zero PTY) for tests and previews.
// Returns the final ReadResult, whether the app requested quit, and the flushed ANSI output.
func Drive(app App, size Size, keys ...TermKey) (ReadResult, bool, string) {
	if size.W <= 0 {
		size.W = 80
	}
	if size.H <= 0 {
		size.H = 24
	}
	spec := app.Spec()
	resolver := NewResolver(spec.Bindings, nil)
	quit := false
	for _, k := range keys {
		res := dispatchKey(app, resolver, k)
		if res.Quit {
			quit = true
			break
		}
	}
	snap := app.Read(ReadParams{Viewport: size})
	var ansi bytes.Buffer
	renderSnapshot(NewRenderer(), NewFramebuffer(size.W, size.H), spec, snap, &ansi)
	return snap, quit, ansi.String()
}

func dispatchKey(app App, resolver *KeyResolver, k TermKey) ActionResult {
	facts := app.Facts()
	m := resolver.Match(k, facts)
	if m.Pending || m.Cancelled {
		return ActionResult{}
	}
	if m.Matched {
		return app.Do(ActionRequest{
			Action: m.Binding.Action,
			Args:   m.Binding.Args,
			Key:    k,
		})
	}
	return app.HandleKey(k)
}

func renderSnapshot(r Renderer, fbuf Framebuffer, spec PageSpec, snap ReadResult, out *bytes.Buffer) {
	sz := fbuf.Size()
	if snap.CustomDraw != nil {
		s := NewScreen(sz.W, sz.H)
		snap.CustomDraw(s)
		_, _, _ = s.Flush(out)
		return
	}
	root := defaultViewNode(spec, snap, sz)
	if snap.Root != nil {
		root = *snap.Root
	}
	RenderToFramebuffer(r, fbuf, root, value.Theme{}, snap.Focus)
	_, _ = fbuf.Flush(out)
}

func defaultViewNode(spec PageSpec, snap ReadResult, sz Size) ViewNode {
	header := snap.Header
	if header == "" {
		header = spec.Title
	}
	if snap.Mode != "" {
		header = "[" + strings.ToUpper(snap.Mode) + "] " + header
	}
	var rowNodes []ViewNode
	maxRows := max(1, sz.H-2)
	for i, row := range snap.Rows {
		if i >= maxRows {
			break
		}
		prefix := "  "
		if row.ID != "" && row.ID == snap.FocusedID {
			prefix = "▸ "
		}
		line := prefix + row.Title
		if len(row.Badges) > 0 {
			line += "  [" + strings.Join(row.Badges, " · ") + "]"
		}
		rowNodes = append(rowNodes, ViewNode{
			ID:      NodeID("row-" + row.ID),
			Kind:    views.Runs,
			Content: views.TextRuns{Runs: []views.TextRun{{Text: line}}},
		})
	}
	footer := snap.Footer
	if footer == "" {
		footer = snap.Status
	}
	return ViewNode{
		ID:   "root",
		Kind: views.Stack,
		Children: []ViewNode{
			{ID: "header", Kind: views.Runs, Content: views.TextRuns{Runs: []views.TextRun{{Text: header}}}},
			{ID: "body", Kind: views.Stack, Children: rowNodes},
			{ID: "footer", Kind: views.Runs, Content: views.TextRuns{Runs: []views.TextRun{{Text: footer}}}},
		},
	}
}
