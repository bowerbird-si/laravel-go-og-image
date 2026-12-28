# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-og-image v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-og-image@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-og-image v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-og-image v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-og-image@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-og-image v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-14

### Added

- Core `ogimage` package (`Card`, `Theme`, `DarkTheme`, `LightTheme`, `Template`, `TemplateFunc`, `DefaultTemplate`, `EscapeXML`, `Renderer`, `NewRenderer`, `DefaultRenderer`) for pure-Go Open Graph SVG and PNG card generation without cgo.
- Process-wide cached Apache-2.0 Open Sans Regular and Bold (v1.10) font database with support for custom TrueType/OpenType font bytes and opt-in system font scanning.
- Bounded pure-Go SVG rasterizer built on `oksvg`, `rasterx`, and `golang.org/x/image` with dimension, pixel, text, font, and XML limits while ignoring `<image>` elements and external `href` references.
- `laravelogimage` adapter package for `go.laravel.com` v0.3.0 with `Package` service registration (`OG_IMAGE_*` environment variables and functional options) and HTTP response helpers (`PNG`, `PNGWithTemplate`, `SVG`, `SVGWithTemplate`, `PNGResponse`, `PNGResponseWithTemplate`, `SVGResponse`, `SVGResponseWithTemplate`, `CardPNGResponse`).
