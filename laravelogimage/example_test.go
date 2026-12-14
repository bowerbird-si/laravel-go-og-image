package laravelogimage_test

import (
	ogimage "github.com/bowerbird-si/laravel-go-og-image"
	"github.com/bowerbird-si/laravel-go-og-image/laravelogimage"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func ExampleCardPNGResponse() {
	_ = laravel.Options{
		Packages: []laravel.Package{laravelogimage.New()},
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
