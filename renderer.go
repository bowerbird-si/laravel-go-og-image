package ogimage

import (
	"fmt"
	"sync"
)

type dimensions struct {
	width  int
	height int
}

func defaultDimensions() dimensions {
	return dimensions{
		width:  DefaultMaxWidth,
		height: DefaultMaxHeight,
	}
}

func (d dimensions) validate(width, height int) error {
	if width <= 0 || height <= 0 {
		return ErrInvalidDimensions
	}
	if width > d.width || height > d.height || int64(width) > MaxPixels/int64(height) {
		return ErrDimensionsTooLarge
	}
	return nil
}

// Renderer renders Open Graph cards to SVG and PNG using an immutable, shared
// font database and configurable output bounds. A Renderer is safe for
// concurrent use by multiple goroutines.
type Renderer struct {
	fonts        *fontDB
	limits       dimensions
	maxTextBytes int
	cacheControl string
}

// RendererOption configures a [Renderer] constructed with [NewRenderer].
type RendererOption func(*rendererConfig) error

type rendererConfig struct {
	useBundledFonts bool
	useSystemFonts  bool
	fontData        [][]byte
	sansSerif       string
	monospace       string
	serif           string
	hasSansSerif    bool
	hasMonospace    bool
	hasSerif        bool
	limits          dimensions
	maxTextBytes    int
	cacheControl    string
}

var (
	defaultRendererOnce sync.Once
	defaultRendererVal  *Renderer
)

// DefaultRenderer returns a shared [Renderer] backed by the process-wide
// cached Open Sans Regular and Bold font database, default 4096 x 4096 axis
// limits, and Cache-Control "public, max-age=3600".
func DefaultRenderer() *Renderer {
	defaultRendererOnce.Do(func() {
		defaultRendererVal = &Renderer{
			fonts:        bundledFontDB(),
			limits:       defaultDimensions(),
			maxTextBytes: MaxTextBytes,
			cacheControl: DefaultCacheControl,
		}
	})
	return defaultRendererVal
}

// NewRenderer creates a [Renderer] with the given options. By default it shares
// the process-wide cached bundled Open Sans font database without scanning
// system fonts or touching the filesystem.
func NewRenderer(opts ...RendererOption) (*Renderer, error) {
	cfg := rendererConfig{
		useBundledFonts: true,
		limits:          defaultDimensions(),
		maxTextBytes:    MaxTextBytes,
		cacheControl:    DefaultCacheControl,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.limits.width <= 0 || cfg.limits.height <= 0 {
		return nil, ErrInvalidDimensions
	}
	if cfg.maxTextBytes <= 0 {
		return nil, fmt.Errorf("%w: max text bytes must be positive", ErrTextTooLong)
	}

	fonts, err := cfg.buildFonts()
	if err != nil {
		return nil, err
	}
	return &Renderer{
		fonts:        fonts,
		limits:       cfg.limits,
		maxTextBytes: cfg.maxTextBytes,
		cacheControl: cfg.cacheControl,
	}, nil
}

func (cfg *rendererConfig) buildFonts() (*fontDB, error) {
	if cfg.useBundledFonts &&
		!cfg.useSystemFonts &&
		len(cfg.fontData) == 0 &&
		!cfg.hasSansSerif &&
		!cfg.hasMonospace &&
		!cfg.hasSerif {
		return bundledFontDB(), nil
	}

	var db *fontDB
	if cfg.useBundledFonts {
		db = bundledFontDB().clone()
	} else {
		db = &fontDB{}
	}

	for _, data := range cfg.fontData {
		faces, err := parseFontBytes(data)
		if err != nil {
			return nil, err
		}
		if len(db.faces)+len(faces) > MaxFonts {
			return nil, fmt.Errorf("%w: exceeds %d loaded font faces", ErrFontTooLarge, MaxFonts)
		}
		db.faces = append(db.faces, faces...)
	}

	if cfg.useSystemFonts {
		loadSystemFonts(db)
	}

	fallback := db.firstFamily()
	if cfg.hasSansSerif {
		db.sansSerif = cfg.sansSerif
	} else if db.sansSerif == "" && fallback != "" {
		db.sansSerif = fallback
	}
	if cfg.hasMonospace {
		db.monospace = cfg.monospace
	} else if db.monospace == "" && fallback != "" {
		db.monospace = fallback
	}
	if cfg.hasSerif {
		db.serif = cfg.serif
	} else if db.serif == "" && fallback != "" {
		db.serif = fallback
	}
	return db, nil
}

// WithoutBundledFonts disables the embedded Open Sans Regular and Bold faces.
// An empty font database still renders SVG shapes and gradients; supply fonts
// via [WithFontData] or [WithSystemFonts] to rasterize text.
func WithoutBundledFonts() RendererOption {
	return func(cfg *rendererConfig) error {
		cfg.useBundledFonts = false
		return nil
	}
}

// WithFontData adds TrueType or OpenType font bytes to the renderer. The bytes
// are copied and validated during [NewRenderer].
func WithFontData(data []byte) RendererOption {
	return func(cfg *rendererConfig) error {
		if len(data) == 0 {
			return fmt.Errorf("%w: empty font data", ErrInvalidFontData)
		}
		if len(data) > MaxFontBytes {
			return fmt.Errorf("%w: font exceeds %d bytes", ErrFontTooLarge, MaxFontBytes)
		}
		cp := make([]byte, len(data))
		copy(cp, data)
		cfg.fontData = append(cfg.fontData, cp)
		return nil
	}
}

// WithSystemFonts opts into scanning the host's system font directories when
// constructing the renderer.
func WithSystemFonts() RendererOption {
	return func(cfg *rendererConfig) error {
		cfg.useSystemFonts = true
		return nil
	}
}

// WithSansSerifFamily sets the font family used for the SVG generic sans-serif
// family and text without an explicit font-family attribute.
func WithSansSerifFamily(family string) RendererOption {
	return func(cfg *rendererConfig) error {
		cfg.sansSerif = family
		cfg.hasSansSerif = true
		return nil
	}
}

// WithMonospaceFamily sets the font family used for the SVG generic monospace family.
func WithMonospaceFamily(family string) RendererOption {
	return func(cfg *rendererConfig) error {
		cfg.monospace = family
		cfg.hasMonospace = true
		return nil
	}
}

// WithSerifFamily sets the font family used for the SVG generic serif family.
func WithSerifFamily(family string) RendererOption {
	return func(cfg *rendererConfig) error {
		cfg.serif = family
		cfg.hasSerif = true
		return nil
	}
}

// WithMaxDimensions sets the maximum width and height in pixels. Each defaults
// to 4096, and the output also enforces a hard ceiling of 16,777,216 pixels.
func WithMaxDimensions(width, height int) RendererOption {
	return func(cfg *rendererConfig) error {
		if width <= 0 || height <= 0 {
			return ErrInvalidDimensions
		}
		cfg.limits = dimensions{width: width, height: height}
		return nil
	}
}

// WithMaxTextBytes sets the maximum UTF-8 byte length permitted for each card
// text field (title, eyebrow, subtitle, footer). Defaults to [MaxTextBytes].
func WithMaxTextBytes(limit int) RendererOption {
	return func(cfg *rendererConfig) error {
		if limit <= 0 {
			return fmt.Errorf("%w: max text bytes must be positive", ErrTextTooLong)
		}
		cfg.maxTextBytes = limit
		return nil
	}
}

// WithCacheControl sets the Cache-Control header value used by HTTP response
// helpers. Rejects control characters, line breaks, and non-ASCII bytes.
func WithCacheControl(value string) RendererOption {
	return func(cfg *rendererConfig) error {
		if !validHeaderValue(value) {
			return ErrInvalidCacheControl
		}
		cfg.cacheControl = value
		return nil
	}
}

// CacheControl returns the renderer's configured Cache-Control header value.
func (r *Renderer) CacheControl() string {
	if r == nil || r.cacheControl == "" {
		return DefaultCacheControl
	}
	return r.cacheControl
}

// FontFaceCount returns the number of loaded font faces in this renderer.
func (r *Renderer) FontFaceCount() int {
	if r == nil {
		return 0
	}
	return r.fonts.len()
}

// RenderSVG validates card bounds and generates SVG with [DefaultTemplate].
func (r *Renderer) RenderSVG(card Card) (string, error) {
	return r.RenderSVGWithTemplate(card, DefaultTemplate{})
}

// RenderSVGWithTemplate validates card bounds and generates SVG with tmpl.
func (r *Renderer) RenderSVGWithTemplate(card Card, tmpl Template) (string, error) {
	if r == nil {
		r = DefaultRenderer()
	}
	if tmpl == nil {
		return "", fmt.Errorf("%w: nil template", ErrSVGParse)
	}
	if err := r.limits.validate(card.Width, card.Height); err != nil {
		return "", err
	}
	if err := validateCardText(card, r.maxTextBytes); err != nil {
		return "", err
	}
	switch tmpl.(type) {
	case DefaultTemplate, *DefaultTemplate:
		return renderDefaultSVG(card)
	}
	return tmpl.RenderSVG(card)
}

// RenderPNG renders card to PNG bytes using [DefaultTemplate].
func (r *Renderer) RenderPNG(card Card) ([]byte, error) {
	return r.RenderWithTemplate(card, DefaultTemplate{})
}

// RenderWithTemplate renders card using tmpl and rasterizes the resulting SVG
// to PNG bytes.
func (r *Renderer) RenderWithTemplate(card Card, tmpl Template) ([]byte, error) {
	svg, err := r.RenderSVGWithTemplate(card, tmpl)
	if err != nil {
		return nil, err
	}
	return r.RasterizeSVG(svg)
}

// RasterizeSVG rasterizes SVG markup to PNG bytes using the renderer's font
// database and dimension bounds.
//
// Image elements and external file, URL, or data href references are ignored;
// internal SVG fragment references such as gradients still work.
func (r *Renderer) RasterizeSVG(svg string) ([]byte, error) {
	if r == nil {
		r = DefaultRenderer()
	}
	return r.rasterizeSVG(svg)
}

// validHeaderValue checks that s is a safe HTTP header field-value (RFC 9110
// visible ASCII plus SP/HTAB, no CR, LF, NUL, or other CTLs).
func validHeaderValue(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == '\t' || (b >= 0x20 && b <= 0x7e) {
			continue
		}
		return false
	}
	return true
}
