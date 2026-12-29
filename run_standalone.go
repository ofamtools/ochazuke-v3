package ochazuke

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"time"

	"golang.org/x/term"
	"ofam.dev/o-tui/key"
)

// RunOptions configures RunStandalone terminal I/O. Zero values use os.Stdin and os.Stdout.
type RunOptions struct {
	In         *os.File
	Out        io.Writer
	AltScreen  *bool // defaults to true
	Mouse      bool
	ReadPeriod time.Duration
}

const (
	enterAltScreen = "\x1b[?1049h\x1b[?2004h\x1b[?25l"
	leaveAltScreen = "\x1b[?25h\x1b[?2004l\x1b[?1049l"
	enableMouse    = "\x1b[?1000h\x1b[?1006h"
	disableMouse   = "\x1b[?1006l\x1b[?1000l"
)

// RunStandalone runs app interactively in a standalone terminal (raw mode, alternate
// screen, CSI-u/Kitty keyboard protocol, bracketed paste, SIGWINCH resize) and cleanly
// restores terminal state on exit.
func RunStandalone(ctx context.Context, app App, opts RunOptions) error {
	if app == nil {
		return errors.New("ochazuke: nil App")
	}
	in := opts.In
	if in == nil {
		in = os.Stdin
	}
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}
	alt := true
	if opts.AltScreen != nil {
		alt = *opts.AltScreen
	}

	fd := int(in.Fd())
	isTTY := term.IsTerminal(fd)
	if isTTY {
		oldState, err := term.MakeRaw(fd)
		if err != nil {
			return err
		}
		defer func() { _ = term.Restore(fd, oldState) }()
	}

	if alt {
		_, _ = io.WriteString(out, enterAltScreen+key.KeyboardProtocolEnable)
		if opts.Mouse {
			_, _ = io.WriteString(out, enableMouse)
		}
		defer func() {
			if opts.Mouse {
				_, _ = io.WriteString(out, disableMouse)
			}
			_, _ = io.WriteString(out, key.KeyboardProtocolDisable+leaveAltScreen)
		}()
	}

	sizeOf := func() Size {
		if isTTY {
			if w, h, err := term.GetSize(fd); err == nil && w > 0 && h > 0 {
				return Size{W: w, H: h}
			}
		}
		return Size{W: 80, H: 24}
	}

	spec := app.Spec()
	resolver := NewResolver(spec.Bindings, nil)
	r := NewRenderer()
	sz := sizeOf()
	fbuf := NewFramebuffer(sz.W, sz.H)

	paint := func() error {
		cur := sizeOf()
		if cur != sz {
			sz = cur
			fbuf.Resize(sz)
		}
		snap := app.Read(ReadParams{Viewport: sz})
		var buf bytes.Buffer
		renderSnapshot(r, fbuf, spec, snap, &buf)
		if buf.Len() > 0 {
			_, err := out.Write(buf.Bytes())
			return err
		}
		return nil
	}

	if err := paint(); err != nil {
		return err
	}

	type readEv struct {
		data []byte
		err  error
	}
	reads := make(chan readEv, 8)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := in.Read(buf)
			if n > 0 {
				cp := make([]byte, n)
				copy(cp, buf[:n])
				reads <- readEv{data: cp}
			}
			if err != nil {
				reads <- readEv{err: err}
				return
			}
		}
	}()

	resizeCh := watchResize()
	var dec KeyDecoder
	lastRead := time.Now()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-resizeCh:
			if err := paint(); err != nil {
				return err
			}
		case ev := <-reads:
			if ev.err != nil {
				if errors.Is(ev.err, io.EOF) {
					return nil
				}
				return ev.err
			}
			now := time.Now()
			keys := dec.Decode(ev.data, now.Sub(lastRead))
			lastRead = now
			for _, k := range keys {
				res := dispatchKey(app, resolver, k)
				if res.Quit {
					return nil
				}
			}
			if err := paint(); err != nil {
				return err
			}
		}
	}
}
