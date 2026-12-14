package ogimage

import "errors"

// Default card dimensions, bounds, and HTTP cache settings.
const (
	// DefaultWidth is the standard Open Graph card width in pixels.
	DefaultWidth = 1200
	// DefaultHeight is the standard Open Graph card height in pixels.
	DefaultHeight = 630

	// DefaultMaxWidth is the default maximum width in pixels.
	DefaultMaxWidth = 4096
	// DefaultMaxHeight is the default maximum height in pixels.
	DefaultMaxHeight = 4096
	// MaxPixels is the hard ceiling on width * height (4096 * 4096).
	MaxPixels = 4096 * 4096

	// MaxTextBytes is the default maximum UTF-8 byte length per card text field.
	MaxTextBytes = 64 * 1024
	// MaxFontBytes is the maximum byte length of a single custom or system font file (16 MiB).
	MaxFontBytes = 16 * 1024 * 1024
	// MaxFonts is the maximum number of font faces loaded into a single Renderer.
	MaxFonts = 64
	// MaxSVGBytes is the maximum byte length accepted by RasterizeSVG (1 MiB).
	MaxSVGBytes = 1024 * 1024

	// DefaultCacheControl is the default Cache-Control header value for HTTP responses.
	DefaultCacheControl = "public, max-age=3600"
)

// Sentinel errors returned by this package. Use [errors.Is] to match them.
var (
	// ErrInvalidDimensions reports a non-positive dimension, dimension limit,
	// or an SVG with no valid positive size.
	ErrInvalidDimensions = errors.New("ogimage: image dimensions and dimension limits must be positive")

	// ErrDimensionsTooLarge reports dimensions exceeding a configured axis limit
	// or the 16,777,216-pixel ceiling.
	ErrDimensionsTooLarge = errors.New("ogimage: image exceeds the configured dimensions or the 16,777,216-pixel limit")

	// ErrInvalidColor reports a color outside the supported #RGB and #RRGGBB hex formats.
	ErrInvalidColor = errors.New("ogimage: expected a #RGB or #RRGGBB hex color")

	// ErrInvalidFontData reports empty or unreadable TrueType/OpenType font bytes.
	ErrInvalidFontData = errors.New("ogimage: font data contains no readable faces")

	// ErrFontTooLarge reports font data exceeding MaxFontBytes or more than MaxFonts faces.
	ErrFontTooLarge = errors.New("ogimage: font data exceeds size or count limit")

	// ErrTextTooLong reports a card text field exceeding the configured byte limit.
	ErrTextTooLong = errors.New("ogimage: card text exceeds maximum length")

	// ErrInvalidCacheControl reports a Cache-Control value containing invalid HTTP header bytes.
	ErrInvalidCacheControl = errors.New("ogimage: invalid Cache-Control header value")

	// ErrSVGParse reports malformed XML, unsupported root elements, or SVG exceeding structural bounds.
	ErrSVGParse = errors.New("ogimage: could not parse SVG")

	// ErrPixmapAllocation reports failure to allocate the output raster buffer.
	ErrPixmapAllocation = errors.New("ogimage: could not allocate the output pixmap")

	// ErrPNGEncode reports a PNG encoding failure.
	ErrPNGEncode = errors.New("ogimage: could not encode PNG")
)
