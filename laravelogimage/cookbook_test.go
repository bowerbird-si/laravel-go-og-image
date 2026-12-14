package laravelogimage_test

import (
	"fmt"
	"net/http"
	"testing"

	ogimage "github.com/bowerbird-si/laravel-go-og-image"
	"github.com/bowerbird-si/laravel-go-og-image/laravelogimage"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// TestCookbookSnippets verifies the Go recipes in docs/cookbook.md and docs/home.toml.
func TestCookbookSnippets(t *testing.T) {
	theme, err := ogimage.LightTheme().WithAccent("#0ea5e9")
	if err != nil {
		t.Fatalf("WithAccent error = %v", err)
	}
	theme, err = theme.WithTitleColor("#0f172a")
	if err != nil {
		t.Fatalf("WithTitleColor error = %v", err)
	}
	card := ogimage.NewCard("Changelog").
		WithSubtitle("Highlights from this release").
		WithTheme(theme).
		WithDimensions(240, 126)
	if _, err := ogimage.DefaultRenderer().RenderPNG(card); err != nil {
		t.Fatalf("RenderPNG error = %v", err)
	}

	tmpl := ogimage.TemplateFunc(func(c ogimage.Card) (string, error) {
		return fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><rect width="100%%" height="100%%" fill="#111827"/><text x="40" y="100" fill="#f9fafb" font-size="32">%s</text></svg>`,
			c.Width, c.Height, ogimage.EscapeXML(c.Title),
		), nil
	})
	if _, err := ogimage.DefaultRenderer().RenderWithTemplate(
		ogimage.NewCard("News & updates").WithDimensions(400, 200),
		tmpl,
	); err != nil {
		t.Fatalf("RenderWithTemplate error = %v", err)
	}

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelogimage.New(
				laravelogimage.WithCacheControl("public, max-age=7200"),
				laravelogimage.WithMaxDimensions(2400, 1260),
			),
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/og/post", func(r *web.Request) *web.Response {
					res, err := laravelogimage.PNG(r, ogimage.NewCard("Release notes").WithDimensions(240, 126))
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
			},
		},
	})
	res := client.Get("/og/post").AssertStatus(http.StatusOK)
	if got := res.Header.Get("Cache-Control"); got != "public, max-age=7200" {
		t.Fatalf("Cache-Control = %q, want public, max-age=7200", got)
	}
}
