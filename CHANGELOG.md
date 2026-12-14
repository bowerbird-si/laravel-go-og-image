# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-14

### Added

- Core `ogimage` package (`Card`, `Theme`, `DarkTheme`, `LightTheme`, `Template`, `TemplateFunc`, `DefaultTemplate`, `EscapeXML`, `Renderer`, `NewRenderer`, `DefaultRenderer`) for pure-Go Open Graph SVG and PNG card generation without cgo.
- Process-wide cached Apache-2.0 Open Sans Regular and Bold (v1.10) font database with support for custom TrueType/OpenType font bytes and opt-in system font scanning.
- Bounded pure-Go SVG rasterizer built on `oksvg`, `rasterx`, and `golang.org/x/image` with dimension, pixel, text, font, and XML limits while ignoring `<image>` elements and external `href` references.
- `laravelogimage` adapter package for `go.laravel.com` v0.3.0 with `Package` service registration (`OG_IMAGE_*` environment variables and functional options) and HTTP response helpers (`PNG`, `PNGWithTemplate`, `SVG`, `SVGWithTemplate`, `PNGResponse`, `PNGResponseWithTemplate`, `SVGResponse`, `SVGResponseWithTemplate`, `CardPNGResponse`).
