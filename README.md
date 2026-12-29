# ochazuke-v3

The complete, zero-BubbleTea o-family modal TUI aggregator combining [`ofam.dev/o-edit`](https://ofam.dev/o-edit) (`modal`, `structdoc`, `textedit`) and [`ofam.dev/o-tui`](https://ofam.dev/o-tui) (`key`, `value`, `presenter`, `views`, `renderer`, `screen`, `fb`).

- **Use packages individually** via `ofam.dev/o-edit/*` and `ofam.dev/o-tui/*`, or
- **Use the combined umbrella** via `ofam.dev/ochazuke-v3` for a turnkey terminal runtime (`DecodeKeys` -> `ToModalKey` -> `NewEditor` / `ApplySplices` -> `ViewNode` / `Canvas` -> `RenderToFramebuffer` -> synchronized ANSI `Flush`).

See [API.md](API.md) for the stripped-down agent-readable API reference.
