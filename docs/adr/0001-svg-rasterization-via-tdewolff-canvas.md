# SVG rasterization via tdewolff/canvas

SVG must be rasterized to PNG before being sent to the Claude vision API. We use `github.com/tdewolff/canvas` rather than a CGo binding to librsvg. librsvg is the reference SVG implementation and has better spec coverage, but its Go CGo bindings are poorly maintained and it requires the `librsvg` system library at build and runtime — making cross-compilation and distribution significantly harder. `tdewolff/canvas` is pure Go, handles the CSS styling, gradients, and text layout that matter most in practice, and produces a self-contained binary with no system dependencies.

## Considered Options

- **`oksvg` + `rasterx`** — pure Go but silently drops CSS styling, complex filters, and most gradients; rejected as too lossy for general use.
- **librsvg via CGo** — reference-quality rendering but introduces a hard system library dependency and lacks a well-maintained Go binding.
