# 0001. Process-wide font cache and pure-Go SVG rasterizer

## Decision

- Embed Apache-2.0 Open Sans Regular and Bold (Version 1.10, Google Fonts commit `90abd17b4f97671435798b6147b698aa9087612f`) via `//go:embed` and share one `sync.Once` parsed font database across `DefaultRenderer()` and default `NewRenderer()` calls.
- Keep system font scanning opt-in via `WithSystemFonts()` and cap loaded font sizes (`16 MiB`) and face counts (`64`).
- Rasterize SVG in pure Go without cgo by combining `github.com/srwiley/oksvg` and `github.com/srwiley/rasterx` (BSD-3-Clause) for vector shapes, gradients, and nested viewports with `golang.org/x/image/font/opentype` (`sfnt`, BSD-3-Clause) for TrueType/OpenType text layout and rectangular `clipPath` clipping.
- Validate XML strictly, reject DTD/entity declarations, enforce element/depth/size bounds, and strip `<image>` elements and external `href` attributes so rasterization never reads local files or makes network requests.
- Keep the core package (`ogimage`) free of `go.laravel.com` imports so standalone Go binaries avoid framework dependencies and `GOARCH=386` builds cleanly without pulling in `go.laravel.com/pagination`.

## Consequences

- PNG rendering works identically in minimal containers and CI runners without system fonts or native C libraries.
- `DefaultTemplate` generates byte-for-byte identical SVG to `laravel-rust-og-image v0.1.0`; PNG raster output differs slightly at the pixel level due to pure-Go rasterizer and font-hinting differences compared to `resvg`/`tiny-skia`.
- The module ships `LICENSE` (MIT for Go code), `NOTICE`, and `LICENSES/Apache-2.0.txt` (verbatim Apache-2.0 text for the bundled Open Sans fonts).
