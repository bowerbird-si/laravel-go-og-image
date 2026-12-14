# laravel-go-og-image: specification

The authority on what `laravel-go-og-image` does. Change it in the same pull request as the behaviour.

## Purpose

Render Open Graph social preview cards (`1200 × 630` by default) to SVG and PNG in pure Go without cgo, Node.js, or headless browsers. Includes a framework-free core package (`github.com/bowerbird-si/laravel-go-og-image`) and a Laravel for Go 0.3 adapter (`github.com/bowerbird-si/laravel-go-og-image/laravelogimage`).

## Public API

### Core package (`ogimage`)

- **`Card`**: holds `Title`, optional `Eyebrow`, `Subtitle`, `Footer`, `Width` (default `1200`), `Height` (default `630`), and `Theme` (default `DarkTheme()`). Constructed with `NewCard(title)` and copied with `WithEyebrow`, `WithSubtitle`, `WithFooter`, `WithDimensions`, and `WithTheme`. Convenience methods `RenderSVG()` and `RenderPNG()` render with `DefaultTemplate` and `DefaultRenderer()`.
- **`Theme`**: immutable five-color palette (`DarkTheme()`, `LightTheme()`). Setters (`WithBackgroundStart`, `WithBackgroundEnd`, `WithTitleColor`, `WithMutedColor`, `WithAccent`) validate `#RGB` and `#RRGGBB` hex colors and return `ErrInvalidColor` on rejection. Getters return the hex string (resolving a zero-value `Theme{}` to `DarkTheme()`).
- **`Template` / `TemplateFunc` / `DefaultTemplate`**: pluggable SVG template interface (`RenderSVG(Card) (string, error)`). `DefaultTemplate` generates a gradient-backed 1200 × 630 scaled SVG with `clipPath`, wrapping titles up to 3 lines, subtitles up to 2 lines, and eyebrow/footer up to 1 line with ellipsis truncation and XML escaping via `EscapeXML`.
- **`EscapeXML(input string) string`**: escapes `&`, `<`, `>`, `"`, and `'` and strips characters forbidden by XML 1.0.
- **`Renderer` / `NewRenderer(opts ...RendererOption)` / `DefaultRenderer()`**: goroutine-safe SVG and PNG renderer. `DefaultRenderer()` and `NewRenderer()` (with default font settings) share one process-wide `sync.Once` cached Open Sans Regular and Bold font database. Methods: `RenderSVG`, `RenderSVGWithTemplate`, `RenderPNG`, `RenderWithTemplate`, `RasterizeSVG`, `CacheControl`, `FontFaceCount`.

### Laravel for Go adapter (`laravelogimage`)

- **`Package` / `New(opts ...Option)`**: implements `laravel.Package` for `go.laravel.com v0.3.0`, building a shared `*ogimage.Renderer` from `OG_IMAGE_*` environment variables and functional options (`WithCacheControl`, `WithMaxDimensions`, `WithMaxTextBytes`, `WithRendererOptions`).
- **`From(ctx)`**: retrieves the application's registered `*ogimage.Renderer`.
- **Response helpers**: `PNG(ctx, card)`, `PNGWithTemplate(ctx, card, tmpl)`, `SVG(ctx, card)`, `SVGWithTemplate(ctx, card, tmpl)`, `PNGResponse(r, card)`, `PNGResponseWithTemplate(r, card, tmpl)`, `SVGResponse(r, card)`, `SVGResponseWithTemplate(r, card, tmpl)`, and `CardPNGResponse(card)`. Successful responses return `200 OK`, the matching `Content-Type` (`image/png` or `image/svg+xml; charset=utf-8`), `X-Content-Type-Options: nosniff`, and `Cache-Control`. `CardPNGResponse` maps render failures to a generic `500 Internal Server Error` (`"Failed to render Open Graph image"`) without leaking internal details.

## Configuration

| Option / Environment variable | Type | Default |
| --- | --- | --- |
| `WithMaxDimensions` / `OG_IMAGE_MAX_WIDTH`, `OG_IMAGE_MAX_HEIGHT` | `int` | `4096 × 4096` (hard ceiling `16,777,216` pixels) |
| `WithMaxTextBytes` / `OG_IMAGE_MAX_TEXT_BYTES` | `int` | `65536` bytes per card text field |
| `WithCacheControl` / `OG_IMAGE_CACHE_CONTROL` | `string` | `"public, max-age=3600"` |
| `WithoutBundledFonts()` | option | Bundled Open Sans Regular & Bold enabled |
| `WithFontData(data []byte)` | option | None (max `16 MiB` per font file or collection, `64` faces total) |
| `WithSystemFonts()` | option | Opt-in disabled |
| `WithSansSerifFamily` / `WithSerifFamily` / `WithMonospaceFamily` | `string` | `"Open Sans"` when bundled, else first loaded family |

## Behaviour at the edges

- Dimensions `<= 0` return `ErrInvalidDimensions`; dimensions above axis limits or `MaxPixels` (`16,777,216`) return `ErrDimensionsTooLarge`.
- Text fields above `MaxTextBytes` return `ErrTextTooLong`.
- Empty/corrupt font bytes return `ErrInvalidFontData`; font files or collections above `MaxFontBytes` (`16 MiB`) or exceeding `MaxFonts` (`64` faces total) return `ErrFontTooLarge`.
- `RasterizeSVG` rejects empty input, input above `MaxSVGBytes` (`1 MiB`), XML DTD/entity declarations, multiple root elements, non-whitespace character data outside the root element, duplicate attributes, nesting deeper than 64, more than 4096 elements, and malformed XML with `ErrSVGParse`.
- `RasterizeSVG` renders vector shapes and gradients before text elements in a two-pass pipeline; custom templates should not rely on opaque shapes occluding earlier `<text>` elements.
- `RasterizeSVG` and custom templates are intended for developer-authored (trusted) SVG templates; card text fields (`Title`, `Eyebrow`, `Subtitle`, `Footer`) are treated as untrusted text and escaped with `EscapeXML`.
- `<image>` elements and non-fragment `href`/`xlink:href` attributes are stripped before rasterization; no network or filesystem fetches occur during rendering.
- `Renderer` is immutable after construction and safe for concurrent goroutines (each text draw instantiates a short-lived `opentype.Face` over the shared read-only `*sfnt.Font`).

## Out of scope

- HTTP response caching (CDN, reverse proxy, or disk cache), rate limiting, and authorization of dynamic card parameters belong in the application layer.
- Full browser SVG 2 layout (filters, CSS stylesheets, external fonts/images, arbitrary SVG `<textPath>`).

## Borrowed behaviour

Follows the public contract of [`bowerbird-si/laravel-rust-og-image`](https://github.com/bowerbird-si/laravel-rust-og-image) `v0.1.0`: identical `DefaultTemplate` SVG markup, text wrapping heuristic, XML escaping, default palettes, dimension limits, bundled Open Sans 1.10 Regular/Bold fonts, and HTTP response headers.
