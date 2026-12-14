package laravelogimage_test

import (
	"fmt"

	ogimage "github.com/bowerbird-si/laravel-go-og-image"
	"github.com/bowerbird-si/laravel-go-og-image/laravelogimage"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func ExamplePNG() {
	_ = laravel.Options{
		Packages: []laravel.Package{
			laravelogimage.New(laravelogimage.WithCacheControl("public, max-age=7200")),
		},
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
}

func ExampleCardPNGResponse() {
	_ = laravel.Options{
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/og/{title}", func(r *web.Request) *web.Response {
					card := ogimage.NewCard(r.PathValue("title")).WithEyebrow("Documentation")
					return laravelogimage.CardPNGResponse(card)
				})
			},
		},
	}
}

func ExampleSVGResponseWithTemplate() {
	tmpl := ogimage.TemplateFunc(func(c ogimage.Card) (string, error) {
		return fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><title>%s</title></svg>`,
			c.Width, c.Height, ogimage.EscapeXML(c.Title),
		), nil
	})
	res, err := laravelogimage.SVGResponseWithTemplate(nil, ogimage.NewCard("Release notes"), tmpl)
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Status, res.Header.Get("Content-Type"))
	// Output:
	// 200 image/svg+xml; charset=utf-8
}
