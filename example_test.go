package ogimage_test

import (
	"fmt"
	"strings"

	ogimage "github.com/bowerbird-si/laravel-go-og-image"
)

func ExampleNewCard() {
	card := ogimage.NewCard("Release notes").
		WithEyebrow("Product updates").
		WithSubtitle("See what changed this week").
		WithFooter("Documentation")
	png, err := ogimage.DefaultRenderer().RenderPNG(card)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d x %d pixels, PNG=%v\n", card.Width, card.Height, len(png) > 0 && string(png[:4]) == "\x89PNG")
	// Output:
	// 1200 x 630 pixels, PNG=true
}

func ExampleNewRenderer() {
	renderer, err := ogimage.NewRenderer(
		ogimage.WithMaxDimensions(1600, 900),
		ogimage.WithMaxTextBytes(1024),
		ogimage.WithCacheControl("public, max-age=7200"),
	)
	if err != nil {
		panic(err)
	}
	svg, err := renderer.RenderSVG(ogimage.NewCard("Custom bounds").WithDimensions(800, 420))
	if err != nil {
		panic(err)
	}
	fmt.Println(renderer.CacheControl(), strings.Contains(svg, `width="800" height="420"`))
	// Output:
	// public, max-age=7200 true
}

func ExampleEscapeXML() {
	fmt.Println(ogimage.EscapeXML(`<a> & "b"` + "\x00"))
	// Output:
	// &lt;a&gt; &amp; &quot;b&quot;
}

func ExampleTemplateFunc() {
	tmpl := ogimage.TemplateFunc(func(c ogimage.Card) (string, error) {
		return fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><rect width="100%%" height="100%%" fill="#111827"/><text x="40" y="100" fill="#f9fafb" font-size="32">%s</text></svg>`,
			c.Width, c.Height, ogimage.EscapeXML(c.Title),
		), nil
	})
	svg, err := ogimage.DefaultRenderer().RenderSVGWithTemplate(
		ogimage.NewCard("News & updates").WithDimensions(400, 200),
		tmpl,
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(svg, "News &amp; updates"))
	// Output:
	// true
}
