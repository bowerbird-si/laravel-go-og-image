# laravel-go-og-image

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-og-image/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-og-image/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-og-image) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-og-image/) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND Apache-2.0](https://img.shields.io/badge/licence-MIT%20AND%20Apache--2.0-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Pure-Go Open Graph SVG and PNG card generator with cached fonts and pluggable templates for Laravel for Go. Render 1200 × 630 social preview cards in memory without cgo, Node.js, or headless browsers.

## Quick start

```shellscript
go get github.com/bowerbird-si/laravel-go-og-image
```

```go
package ogimage_test

import (
	"fmt"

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
```

The same example runs in CI from [`example_test.go`](example_test.go). For Laravel for Go route responses, see [`laravelogimage/example_test.go`](laravelogimage/example_test.go).

## Installation and configuration

Import the framework-free core package (`github.com/bowerbird-si/laravel-go-og-image`) for standalone Go services, or add `github.com/bowerbird-si/laravel-go-og-image/laravelogimage` for `go.laravel.com` v0.7.0 package registration and HTTP response helpers.

Read [Getting started](https://oss.bowerbird.si/go-og-image/docs/getting-started/), the [Cookbook](https://oss.bowerbird.si/go-og-image/docs/cookbook/), and [Differences from the Rust package](https://oss.bowerbird.si/go-og-image/docs/differences-from-rust/).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-og-image` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
27 tests · 3 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-og-image`](https://github.com/bowerbird-si/laravel-rust-og-image): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Rasterizes SVG cards in pure Go with [oksvg](https://github.com/srwiley/oksvg), [rasterx](https://github.com/srwiley/rasterx), and [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) (all BSD-3-Clause). Default bundled fonts are Open Sans Regular and Bold v1.10 (Apache-2.0); see [NOTICE](NOTICE) and [LICENSES/Apache-2.0.txt](LICENSES/Apache-2.0.txt). Built for Laravel for Go.

## Status and licence

Maintenance status: active. Library code is MIT licensed (see [LICENSE](LICENSE)); bundled Open Sans fonts are licensed under Apache-2.0 (see [NOTICE](NOTICE) and [LICENSES/Apache-2.0.txt](LICENSES/Apache-2.0.txt)).

<!-- kit:licence -->
Licence: `MIT AND Apache-2.0`. See the [MIT licence](LICENSE). See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for third-party licences.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
