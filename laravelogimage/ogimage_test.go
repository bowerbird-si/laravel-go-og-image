package laravelogimage_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/png"
	"net/http"
	"strings"
	"testing"

	ogimage "github.com/bowerbird-si/laravel-go-og-image"
	"github.com/bowerbird-si/laravel-go-og-image/laravelogimage"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestLaravelRoutesServePNGAndSVGWithSecurityAndCacheHeaders(t *testing.T) {
	customRenderer, err := ogimage.NewRenderer(
		ogimage.WithCacheControl("private, max-age=60"),
	)
	if err != nil {
		t.Fatalf("NewRenderer error = %v", err)
	}

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelogimage.New(laravelogimage.WithCacheControl("public, max-age=7200")),
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/og.png", func(_ *web.Request) *web.Response {
					res, err := laravelogimage.PNGResponse(nil, ogimage.NewCard("Router test").WithDimensions(300, 158))
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/og.svg", func(_ *web.Request) *web.Response {
					res, err := laravelogimage.SVGResponse(customRenderer, ogimage.NewCard("SVG & routing"))
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/custom.png", func(_ *web.Request) *web.Response {
					tmpl := ogimage.TemplateFunc(func(ogimage.Card) (string, error) {
						return `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"/>`, nil
					})
					res, err := laravelogimage.PNGResponseWithTemplate(customRenderer, ogimage.NewCard("Custom"), tmpl)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/pkg.png", func(r *web.Request) *web.Response {
					res, err := laravelogimage.PNG(r, ogimage.NewCard("Package service").WithDimensions(120, 63))
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/pkg-custom.svg", func(r *web.Request) *web.Response {
					tmpl := ogimage.TemplateFunc(func(c ogimage.Card) (string, error) {
						return `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><title>` +
							ogimage.EscapeXML(c.Title) + `</title></svg>`, nil
					})
					res, err := laravelogimage.SVGWithTemplate(r, ogimage.NewCard("Template <route>"), tmpl)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/card/{title}", func(r *web.Request) *web.Response {
					return laravelogimage.CardPNGResponse(
						ogimage.NewCard(r.PathValue("title")).WithEyebrow("Documentation").WithDimensions(240, 126),
					)
				})
			},
		},
	})

	pngCases := []struct {
		path  string
		w, h  uint32
		cache string
	}{
		{"/og.png", 300, 158, "public, max-age=3600"},
		{"/custom.png", 16, 8, "private, max-age=60"},
		{"/pkg.png", 120, 63, "public, max-age=7200"},
		{"/card/hello", 240, 126, "public, max-age=3600"},
	}

	for _, tc := range pngCases {
		res := client.Get(tc.path).AssertStatus(http.StatusOK)
		if got := res.Header.Get("Content-Type"); got != "image/png" {
			t.Fatalf("%s Content-Type = %q, want image/png", tc.path, got)
		}
		if got := res.Header.Get("Cache-Control"); got != tc.cache {
			t.Fatalf("%s Cache-Control = %q, want %q", tc.path, got, tc.cache)
		}
		if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("%s X-Content-Type-Options = %q, want nosniff", tc.path, got)
		}
		body := []byte(res.Body)
		if len(body) < 24 || !bytes.Equal(body[:8], []byte("\x89PNG\r\n\x1a\n")) || !bytes.Equal(body[12:16], []byte("IHDR")) {
			t.Fatalf("%s body is not a valid PNG", tc.path)
		}
		if gotW := binary.BigEndian.Uint32(body[16:20]); gotW != tc.w {
			t.Fatalf("%s width = %d, want %d", tc.path, gotW, tc.w)
		}
		if gotH := binary.BigEndian.Uint32(body[20:24]); gotH != tc.h {
			t.Fatalf("%s height = %d, want %d", tc.path, gotH, tc.h)
		}
		if _, err := png.Decode(bytes.NewReader(body)); err != nil {
			t.Fatalf("%s png.Decode failed: %v", tc.path, err)
		}
	}

	svgRes := client.Get("/og.svg").AssertStatus(http.StatusOK)
	if got := svgRes.Header.Get("Content-Type"); got != "image/svg+xml; charset=utf-8" {
		t.Fatalf("/og.svg Content-Type = %q, want image/svg+xml; charset=utf-8", got)
	}
	if got := svgRes.Header.Get("Cache-Control"); got != "private, max-age=60" {
		t.Fatalf("/og.svg Cache-Control = %q, want private, max-age=60", got)
	}
	if got := svgRes.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("/og.svg X-Content-Type-Options = %q, want nosniff", got)
	}
	if !strings.Contains(string(svgRes.Body), "SVG &amp; routing") {
		t.Fatalf("/og.svg missing escaped text: %s", string(svgRes.Body))
	}

	customSVGRes := client.Get("/pkg-custom.svg").AssertStatus(http.StatusOK)
	if got := customSVGRes.Header.Get("Content-Type"); got != "image/svg+xml; charset=utf-8" {
		t.Fatalf("/pkg-custom.svg Content-Type = %q, want image/svg+xml; charset=utf-8", got)
	}
	if got := customSVGRes.Header.Get("Cache-Control"); got != "public, max-age=7200" {
		t.Fatalf("/pkg-custom.svg Cache-Control = %q, want public, max-age=7200", got)
	}
	if !strings.Contains(string(customSVGRes.Body), "Template &lt;route&gt;") {
		t.Fatalf("/pkg-custom.svg missing escaped title: %s", string(customSVGRes.Body))
	}
}

func TestCardPNGResponseMapsRenderErrorsTo500(t *testing.T) {
	res := laravelogimage.CardPNGResponse(ogimage.NewCard("Invalid").WithDimensions(0, 1))
	if res.Status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", res.Status)
	}
	if got := string(res.Body); got != "Failed to render Open Graph image" {
		t.Fatalf("body = %q, want generic error message", got)
	}
	if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestPackageReadsEnvAndRejectsInvalidCacheControl(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":                "testing",
			"OG_IMAGE_CACHE_CONTROL": "private\r\nX-Injected: 1",
		}),
		Packages: []laravel.Package{laravelogimage.New()},
	})
	if !errors.Is(err, ogimage.ErrInvalidCacheControl) {
		t.Fatalf("invalid env cache control err = %v, want ErrInvalidCacheControl", err)
	}

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelogimage.New()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/env.svg", func(r *web.Request) *web.Response {
					res, err := laravelogimage.SVG(r, ogimage.NewCard("Env test"))
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
			},
		},
	}, laraveltest.Env(map[string]string{
		"OG_IMAGE_CACHE_CONTROL": "public, max-age=120",
	}))

	res := client.Get("/env.svg").AssertStatus(http.StatusOK)
	if got := res.Header.Get("Cache-Control"); got != "public, max-age=120" {
		t.Fatalf("Cache-Control = %q, want public, max-age=120", got)
	}
}
