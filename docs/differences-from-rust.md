# Differences from the Rust package

Compare the Go API, rasterizer, and configuration options of `laravel-go-og-image` with its Rust twin [`laravel-rust-og-image`](https://oss.bowerbird.si/og-image/).

## API mapping

Both packages share the same `DefaultTemplate` SVG output, wrapping heuristic, XML escaping, default palettes, bundled Open Sans 1.10 Regular and Bold fonts, dimension limits (`4096 × 4096`, `16,777,216` total pixels), and HTTP response headers (`Content-Type`, `X-Content-Type-Options: nosniff`, `Cache-Control: public, max-age=3600`).

| Rust (`laravel-rust-og-image`) | Go (`laravel-go-og-image`) | Notes |
| --- | --- | --- |
| `OgCard::new(title)` | `ogimage.NewCard(title)` | Struct fields (`Title`, `Eyebrow`, `Subtitle`, `Footer`, `Width`, `Height`, `Theme`) are exported; optional strings use `""` instead of `Option<String>`. |
| `OgTheme::dark()`, `OgTheme::light()` | `ogimage.DarkTheme()`, `ogimage.LightTheme()` | Zero-value `ogimage.Theme{}` resolves to `DarkTheme()`. Setters (`WithAccent`, etc.) return `(Theme, error)`. |
| `OgTemplate` trait / closure | `ogimage.Template` interface / `ogimage.TemplateFunc` | Both packages accept struct templates and plain functions. |
| `DefaultTemplate`, `escape_xml` | `ogimage.DefaultTemplate`, `ogimage.EscapeXML` | Identical SVG markup and XML 1.0 character filtering. |
| `OgRenderer::new()`, `OgRenderer::builder()` | `ogimage.DefaultRenderer()`, `ogimage.NewRenderer(opts...)` | Functional options replace the builder; default renderers share one `sync.Once` font database. |
| `OgRendererBuilder::with_bundled_fonts(false)` | `ogimage.WithoutBundledFonts()` | Bundled Open Sans Regular and Bold are enabled by default in Go without compile-time feature flags. |
| `OgImageError::*` enum variants | `ogimage.Err*` sentinel errors | Match with `errors.Is`. |
| `laravel` Cargo feature (`OgRenderer::png_response`, `OgCard::to_png_response`) | `laravelogimage` sub-package (`PNGResponse`, `SVGResponse`, `CardPNGResponse`, `Package`) | Kept in a separate package so the core package stays free of `go.laravel.com` imports and builds cleanly on `GOARCH=386`. |

## Deliberate differences

- **Pure-Go two-pass SVG rasterizer instead of `resvg`/`tiny-skia`:** PNG rasterization uses `github.com/srwiley/oksvg` and `github.com/srwiley/rasterx` for vector shapes, gradients, and nested viewports in pass 1, followed by `golang.org/x/image/font/opentype` (`sfnt`) for TrueType/OpenType text layout and rectangular `clipPath` clipping in pass 2. Because all `<text>` and `<tspan>` nodes render after all vector shapes, a later opaque shape in a custom template does not occlude earlier text. Pixel anti-aliasing and sub-pixel glyph hinting also differ slightly from `resvg`, while `DefaultTemplate` SVG output matches byte-for-byte.
- **No compile-time feature flags:** Go does not use Cargo features. Bundled Open Sans fonts are always embedded in the core package and can be disabled per renderer with `ogimage.WithoutBundledFonts()`. Laravel for Go integration lives in the separate `laravelogimage` package so standalone Go binaries never link `go.laravel.com`.
- **Laravel `Package` service and `OG_IMAGE_*` environment variables:** `laravelogimage.New()` integrates directly with `laravel.Options.Packages` and reads optional `OG_IMAGE_CACHE_CONTROL`, `OG_IMAGE_MAX_WIDTH`, `OG_IMAGE_MAX_HEIGHT`, and `OG_IMAGE_MAX_TEXT_BYTES` variables, in addition to standalone helpers (`PNGResponse`, `SVGResponse`, `CardPNGResponse`).
- **Explicit input size and XML bounds:** Go enforces `MaxTextBytes` (default `65,536` bytes per card text field, configurable via `WithMaxTextBytes`), `MaxFontBytes` (`16 MiB` per font file or collection), `MaxFonts` (`64` faces per renderer), `MaxSVGBytes` (`1 MiB`), max XML nesting depth (`64`), max XML elements (`4,096`), single-root XML validation without duplicate attributes, and rejects XML `DOCTYPE`/`ENTITY` declarations.
- **Additional `SVGResponseWithTemplate` helper:** `laravelogimage` provides `SVGResponseWithTemplate` and `SVGWithTemplate` alongside the PNG template helpers.
