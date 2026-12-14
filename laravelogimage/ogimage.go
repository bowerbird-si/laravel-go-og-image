package laravelogimage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	ogimage "github.com/bowerbird-si/laravel-go-og-image"
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

// Option configures a [Package]. Options run after OG_IMAGE_* environment
// variables are read and override them.
type Option func(*packageConfig) error

type packageConfig struct {
	rendererOpts []ogimage.RendererOption
	maxWidth     int
	maxHeight    int
	maxTextBytes int
	cacheControl string
}

// WithRendererOptions appends core [ogimage.RendererOption] values (such as
// [ogimage.WithFontData] or [ogimage.WithoutBundledFonts]) when building the
// application's shared renderer.
func WithRendererOptions(opts ...ogimage.RendererOption) Option {
	return func(cfg *packageConfig) error {
		cfg.rendererOpts = append(cfg.rendererOpts, opts...)
		return nil
	}
}

// WithCacheControl overrides OG_IMAGE_CACHE_CONTROL for responses served by
// the application's shared renderer.
func WithCacheControl(value string) Option {
	return func(cfg *packageConfig) error {
		cfg.cacheControl = value
		return nil
	}
}

// WithMaxDimensions overrides OG_IMAGE_MAX_WIDTH and OG_IMAGE_MAX_HEIGHT for
// the application's shared renderer.
func WithMaxDimensions(width, height int) Option {
	return func(cfg *packageConfig) error {
		cfg.maxWidth = width
		cfg.maxHeight = height
		return nil
	}
}

// WithMaxTextBytes overrides OG_IMAGE_MAX_TEXT_BYTES for the application's
// shared renderer.
func WithMaxTextBytes(limit int) Option {
	return func(cfg *packageConfig) error {
		cfg.maxTextBytes = limit
		return nil
	}
}

// Package installs a shared [*ogimage.Renderer] into a Laravel for Go
// application. Its zero value uses the bundled Open Sans renderer with default
// bounds and reads optional OG_IMAGE_* environment variables.
type Package struct {
	opts []Option
}

// New returns a [*Package] configured with opts.
func New(opts ...Option) *Package {
	return &Package{opts: slices.Clone(opts)}
}

type service struct {
	renderer *ogimage.Renderer
}

// Register builds and registers the application's shared [*ogimage.Renderer].
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelogimage: package is nil; construct it with New")
	}
	env := app.Env()
	cfg := packageConfig{
		maxWidth:     env.Int("OG_IMAGE_MAX_WIDTH", ogimage.DefaultMaxWidth),
		maxHeight:    env.Int("OG_IMAGE_MAX_HEIGHT", ogimage.DefaultMaxHeight),
		maxTextBytes: env.Int("OG_IMAGE_MAX_TEXT_BYTES", ogimage.MaxTextBytes),
		cacheControl: env.String("OG_IMAGE_CACHE_CONTROL", ogimage.DefaultCacheControl),
	}
	if err := env.Err(); err != nil {
		return fmt.Errorf("laravelogimage: %w", err)
	}
	for _, opt := range p.opts {
		if opt == nil {
			continue
		}
		if err := opt(&cfg); err != nil {
			return fmt.Errorf("laravelogimage: %w", err)
		}
	}

	opts := []ogimage.RendererOption{
		ogimage.WithMaxDimensions(cfg.maxWidth, cfg.maxHeight),
		ogimage.WithMaxTextBytes(cfg.maxTextBytes),
		ogimage.WithCacheControl(cfg.cacheControl),
	}
	opts = append(opts, cfg.rendererOpts...)

	renderer, err := ogimage.NewRenderer(opts...)
	if err != nil {
		return fmt.Errorf("laravelogimage: %w", err)
	}
	app.Services(&service{renderer: renderer})
	return nil
}

// From returns the [*ogimage.Renderer] installed in ctx by [Package]. Like
// [laravel.ServicesOf], it panics when ctx carries no application or the
// package is not registered.
func From(ctx context.Context) *ogimage.Renderer {
	return laravel.ServicesOf[*service](ctx).renderer
}

// PNG renders card using the application's registered renderer from ctx and
// returns a 200 OK image/png response.
func PNG(ctx context.Context, card ogimage.Card) (*web.Response, error) {
	return PNGResponse(From(ctx), card)
}

// PNGWithTemplate renders card with tmpl using the application's registered
// renderer from ctx and returns a 200 OK image/png response.
func PNGWithTemplate(ctx context.Context, card ogimage.Card, tmpl ogimage.Template) (*web.Response, error) {
	return PNGResponseWithTemplate(From(ctx), card, tmpl)
}

// SVG renders card using the application's registered renderer from ctx and
// returns a 200 OK image/svg+xml response.
func SVG(ctx context.Context, card ogimage.Card) (*web.Response, error) {
	return SVGResponse(From(ctx), card)
}

// SVGWithTemplate renders card with tmpl using the application's registered
// renderer from ctx and returns a 200 OK image/svg+xml response.
func SVGWithTemplate(ctx context.Context, card ogimage.Card, tmpl ogimage.Template) (*web.Response, error) {
	return SVGResponseWithTemplate(From(ctx), card, tmpl)
}

// PNGResponse renders card with r (or [ogimage.DefaultRenderer] when r is nil)
// and returns a 200 OK PNG response with Content-Type, X-Content-Type-Options,
// and Cache-Control headers.
func PNGResponse(r *ogimage.Renderer, card ogimage.Card) (*web.Response, error) {
	if r == nil {
		r = ogimage.DefaultRenderer()
	}
	body, err := r.RenderPNG(card)
	if err != nil {
		return nil, err
	}
	return imageResponse("image/png", r.CacheControl(), body), nil
}

// PNGResponseWithTemplate renders card with tmpl and r (or
// [ogimage.DefaultRenderer] when r is nil) and returns a 200 OK PNG response.
func PNGResponseWithTemplate(r *ogimage.Renderer, card ogimage.Card, tmpl ogimage.Template) (*web.Response, error) {
	if r == nil {
		r = ogimage.DefaultRenderer()
	}
	body, err := r.RenderWithTemplate(card, tmpl)
	if err != nil {
		return nil, err
	}
	return imageResponse("image/png", r.CacheControl(), body), nil
}

// SVGResponse renders card with r (or [ogimage.DefaultRenderer] when r is nil)
// and returns a 200 OK SVG response.
func SVGResponse(r *ogimage.Renderer, card ogimage.Card) (*web.Response, error) {
	if r == nil {
		r = ogimage.DefaultRenderer()
	}
	body, err := r.RenderSVG(card)
	if err != nil {
		return nil, err
	}
	return imageResponse("image/svg+xml; charset=utf-8", r.CacheControl(), []byte(body)), nil
}

// SVGResponseWithTemplate renders card with tmpl and r (or
// [ogimage.DefaultRenderer] when r is nil) and returns a 200 OK SVG response.
func SVGResponseWithTemplate(r *ogimage.Renderer, card ogimage.Card, tmpl ogimage.Template) (*web.Response, error) {
	if r == nil {
		r = ogimage.DefaultRenderer()
	}
	body, err := r.RenderSVGWithTemplate(card, tmpl)
	if err != nil {
		return nil, err
	}
	return imageResponse("image/svg+xml; charset=utf-8", r.CacheControl(), []byte(body)), nil
}

// CardPNGResponse renders card with [ogimage.DefaultRenderer] and returns a
// 200 OK PNG response, or a generic 500 Internal Server Error response without
// leaking internal error details if rendering fails.
func CardPNGResponse(card ogimage.Card) *web.Response {
	res, err := PNGResponse(ogimage.DefaultRenderer(), card)
	if err != nil {
		header := http.Header{}
		header.Set("Content-Type", "text/plain; charset=utf-8")
		header.Set("X-Content-Type-Options", "nosniff")
		return &web.Response{
			Status: http.StatusInternalServerError,
			Header: header,
			Body:   []byte("Failed to render Open Graph image"),
		}
	}
	return res
}

func imageResponse(contentType, cacheControl string, body []byte) *web.Response {
	header := http.Header{}
	header.Set("Content-Type", contentType)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", cacheControl)
	return &web.Response{
		Status: http.StatusOK,
		Header: header,
		Body:   body,
	}
}
