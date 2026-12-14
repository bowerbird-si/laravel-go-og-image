# Getting started

Install the module, generate a 1200 × 630 Open Graph PNG in memory with cached bundled fonts, and serve cards from a Laravel for Go route.

## Install

Use Go 1.27 or later with `go.laravel.com` v0.3.0.

```shellscript
go get github.com/bowerbird-si/laravel-go-og-image
```

The module splits into two packages:

- `github.com/bowerbird-si/laravel-go-og-image` (`ogimage`): framework-free card, theme, template, and pure-Go SVG/PNG renderer.
- `github.com/bowerbird-si/laravel-go-og-image/laravelogimage`: `go.laravel.com` v0.3.0 package registration and HTTP response helpers.

## Render a PNG card

Create a `Card` with `ogimage.NewCard` and render PNG bytes with `ogimage.DefaultRenderer().RenderPNG(card)`. `DefaultRenderer()` shares one process-wide cached Open Sans font database so repeated renders never rescan fonts from disk:

```go
card := ogimage.NewCard("Release notes").
	WithEyebrow("Product updates").
	WithSubtitle("See what changed this week").
	WithFooter("Documentation")
png, err := ogimage.DefaultRenderer().RenderPNG(card)
```

See the runnable example in [`example_test.go`](../example_test.go).

| Default setting | Value |
| --- | --- |
| Dimensions | `1200 × 630` pixels |
| Theme | `ogimage.DarkTheme()` (slate `#0f172a` to `#1e293b`, `#38bdf8` accent) |
| Bundled fonts | Open Sans Regular and Bold, v1.10 (Apache-2.0) |
| Max raster dimensions | `4096 × 4096` per axis, `16,777,216` total pixels |
| Max card text field length | `65,536` UTF-8 bytes (`ogimage.MaxTextBytes`) |
| Laravel `Cache-Control` | `public, max-age=3600` |

## Serve cards from Laravel for Go

Register `laravelogimage.New()` in `laravel.Options.Packages` to share one configured renderer across routes via `laravelogimage.PNG(r, card)` or `laravelogimage.SVG(r, card)`:

```go
laravel.Options{
	Packages: []laravel.Package{laravelogimage.New()},
	Routes: laravel.Routes{
		Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/og/{title}", func(r *web.Request) *web.Response {
				card := ogimage.NewCard(r.PathValue("title")).WithEyebrow("Documentation")
				res, err := laravelogimage.PNG(r, card)
				if err != nil {
					return web.Fail(err)
				}
				return res
			})
		},
	},
}
```

For quick standalone routes without registering `laravelogimage.Package`, call `laravelogimage.CardPNGResponse(card)` directly (which always uses `ogimage.DefaultRenderer()` and returns a generic `500` on render error). Successful responses send `200 OK`, the matching `Content-Type` (`image/png` or `image/svg+xml; charset=utf-8`), `X-Content-Type-Options: nosniff`, and `Cache-Control`. See [`laravelogimage/example_test.go`](../laravelogimage/example_test.go) for the compiled route examples.

## Dependencies

This module requires no cgo. Direct dependencies and bundled data:

- `golang.org/x/image` (BSD-3-Clause): TrueType/OpenType parsing (`sfnt` / `opentype`) and glyph rendering.
- `github.com/srwiley/oksvg` and `github.com/srwiley/rasterx` (BSD-3-Clause): pure-Go SVG vector, gradient, and viewport rasterization.
- `go.laravel.com` v0.3.0 (MIT): used only by the `laravelogimage` adapter package.
- Bundled Open Sans Regular and Bold v1.10 fonts (Apache-2.0): see [`NOTICE`](../NOTICE) and [`LICENSES/Apache-2.0.txt`](../LICENSES/Apache-2.0.txt).

## Next

- Read the [Cookbook](cookbook.md) for light and custom themes, pluggable SVG templates, custom fonts, and environment configuration.
- Review [Differences from the Rust package](differences-from-rust.md) and [Security](security.md) before accepting untrusted card inputs.
