# Cookbook

Switch palettes, plug in custom SVG templates, load custom fonts into a shared `Renderer`, and configure Laravel for Go routes and cache headers.

## Use light or custom themes

Start from `ogimage.LightTheme()` or `ogimage.DarkTheme()` and override any `#RGB` or `#RRGGBB` hex color. Every color setter validates hex syntax and returns `ogimage.ErrInvalidColor` on rejection:

```go
theme, err := ogimage.LightTheme().WithAccent("#0ea5e9")
if err != nil {
	return err
}
theme, err = theme.WithTitleColor("#0f172a")
if err != nil {
	return err
}
card := ogimage.NewCard("Changelog").
	WithSubtitle("Highlights from this release").
	WithTheme(theme)
```

## Plug in a custom SVG template

Implement `ogimage.Template` or wrap a function with `ogimage.TemplateFunc` and pass it to `Renderer.RenderWithTemplate` or `laravelogimage.PNGResponseWithTemplate`. Always escape dynamic text with `ogimage.EscapeXML`:

```go
tmpl := ogimage.TemplateFunc(func(c ogimage.Card) (string, error) {
	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><rect width="100%%" height="100%%" fill="#111827"/><text x="40" y="100" fill="#f9fafb" font-size="32">%s</text></svg>`,
		c.Width, c.Height, ogimage.EscapeXML(c.Title),
	), nil
})
png, err := ogimage.DefaultRenderer().RenderWithTemplate(
	ogimage.NewCard("News & updates").WithDimensions(400, 200),
	tmpl,
)
```

External file, URL, and data-URI `<image>` elements inside SVG markup are stripped during rasterization; draw shapes inline as SVG vector primitives.

## Load custom fonts and configure limits

Construct one `*ogimage.Renderer` at startup and share it across goroutines and routes. Pass `ogimage.WithoutBundledFonts()` if you want to omit the embedded Open Sans faces, and `ogimage.WithFontData(ttfBytes)` to register TrueType or OpenType fonts:

```go
renderer, err := ogimage.NewRenderer(
	ogimage.WithoutBundledFonts(),
	ogimage.WithFontData(brandRegularTTF),
	ogimage.WithFontData(brandBoldTTF),
	ogimage.WithSansSerifFamily("Brand Sans"),
	ogimage.WithMaxDimensions(2400, 1260),
	ogimage.WithCacheControl("public, max-age=86400, immutable"),
)
```

System font scanning is off by default so rendering does not depend on host OS fonts. Call `ogimage.WithSystemFonts()` to opt in.

## Configure the Laravel for Go package

Register `laravelogimage.New(...)` in `laravel.Options.Packages` and call `laravelogimage.PNG(r, card)` or `laravelogimage.SVG(r, card)` inside route handlers:

```go
laravel.Options{
	Packages: []laravel.Package{
		laravelogimage.New(
			laravelogimage.WithCacheControl("public, max-age=7200"),
			laravelogimage.WithMaxDimensions(2400, 1260),
		),
	},
	Routes: laravel.Routes{
		Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/og/post", func(r *web.Request) *web.Response {
				res, err := laravelogimage.PNG(r, ogimage.NewCard("Release notes"))
				if err != nil {
					return web.Fail(err)
				}
				return res
			})
		},
	},
}
```

When options are omitted, `laravelogimage.Package` reads optional environment variables:

| Environment variable | Default |
| --- | --- |
| `OG_IMAGE_CACHE_CONTROL` | `public, max-age=3600` |
| `OG_IMAGE_MAX_WIDTH` | `4096` |
| `OG_IMAGE_MAX_HEIGHT` | `4096` |
| `OG_IMAGE_MAX_TEXT_BYTES` | `65536` |

Explicit `laravelogimage.Option` arguments override valid environment variable values. Malformed numeric environment values (such as a non-integer `OG_IMAGE_MAX_WIDTH`) fail at `Package.Register` startup before options are applied.
