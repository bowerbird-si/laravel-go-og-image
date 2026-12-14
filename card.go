package ogimage

import "fmt"

// Card holds the content, palette, and output dimensions of an Open Graph card.
type Card struct {
	// Title is the main heading.
	Title string
	// Eyebrow is an optional short label rendered above the heading.
	Eyebrow string
	// Subtitle is optional supporting copy rendered below the heading.
	Subtitle string
	// Footer is an optional short line rendered near the bottom of the card.
	Footer string
	// Width is the output width in pixels.
	Width int
	// Height is the output height in pixels.
	Height int
	// Theme is the five-color palette available to SVG templates.
	Theme Theme
}

// NewCard creates a 1200 x 630 card using [DarkTheme] and no optional text.
func NewCard(title string) Card {
	return Card{
		Title:  title,
		Width:  DefaultWidth,
		Height: DefaultHeight,
		Theme:  DarkTheme(),
	}
}

// WithEyebrow returns a copy of the card with the eyebrow label set.
func (c Card) WithEyebrow(value string) Card {
	c.Eyebrow = value
	return c
}

// WithSubtitle returns a copy of the card with the subtitle text set.
func (c Card) WithSubtitle(value string) Card {
	c.Subtitle = value
	return c
}

// WithFooter returns a copy of the card with the footer text set.
func (c Card) WithFooter(value string) Card {
	c.Footer = value
	return c
}

// WithDimensions returns a copy of the card with the given pixel dimensions.
// Dimensions are validated when rendering.
func (c Card) WithDimensions(width, height int) Card {
	c.Width = width
	c.Height = height
	return c
}

// WithTheme returns a copy of the card with the given palette.
func (c Card) WithTheme(theme Theme) Card {
	c.Theme = theme
	return c
}

// RenderSVG validates the card against the default dimension and text limits
// and renders SVG with [DefaultTemplate].
func (c Card) RenderSVG() (string, error) {
	if err := (dimensions{width: DefaultMaxWidth, height: DefaultMaxHeight}).validate(c.Width, c.Height); err != nil {
		return "", err
	}
	if err := validateCardText(c, MaxTextBytes); err != nil {
		return "", err
	}
	return DefaultTemplate{}.RenderSVG(c)
}

// RenderPNG renders the card to PNG bytes using [DefaultRenderer] and [DefaultTemplate].
func (c Card) RenderPNG() ([]byte, error) {
	return DefaultRenderer().RenderPNG(c)
}

func validateCardText(card Card, limit int) error {
	if limit <= 0 {
		limit = MaxTextBytes
	}
	if len(card.Title) > limit || len(card.Eyebrow) > limit || len(card.Subtitle) > limit || len(card.Footer) > limit {
		return fmt.Errorf("%w: field exceeds %d bytes", ErrTextTooLong, limit)
	}
	return nil
}

// Theme is a five-color palette for [DefaultTemplate] and custom templates.
// The zero value resolves to [DarkTheme].
type Theme struct {
	backgroundStart string
	backgroundEnd   string
	title           string
	muted           string
	accent          string
}

// DarkTheme returns a slate gradient palette with light text and a sky-blue accent.
func DarkTheme() Theme {
	return Theme{
		backgroundStart: "#0f172a",
		backgroundEnd:   "#1e293b",
		title:           "#f8fafc",
		muted:           "#cbd5e1",
		accent:          "#38bdf8",
	}
}

// LightTheme returns a pale slate gradient palette with dark text and an indigo accent.
func LightTheme() Theme {
	return Theme{
		backgroundStart: "#f8fafc",
		backgroundEnd:   "#e2e8f0",
		title:           "#0f172a",
		muted:           "#475569",
		accent:          "#4338ca",
	}
}

func (t Theme) resolved() Theme {
	d := DarkTheme()
	if t.backgroundStart == "" {
		t.backgroundStart = d.backgroundStart
	}
	if t.backgroundEnd == "" {
		t.backgroundEnd = d.backgroundEnd
	}
	if t.title == "" {
		t.title = d.title
	}
	if t.muted == "" {
		t.muted = d.muted
	}
	if t.accent == "" {
		t.accent = d.accent
	}
	return t
}

// WithBackgroundStart returns a copy with the starting gradient color set to a
// validated #RGB or #RRGGBB hex string.
func (t Theme) WithBackgroundStart(hex string) (Theme, error) {
	v, err := validateHex(hex)
	if err != nil {
		return Theme{}, err
	}
	t = t.resolved()
	t.backgroundStart = v
	return t, nil
}

// WithBackgroundEnd returns a copy with the ending gradient color set to a
// validated #RGB or #RRGGBB hex string.
func (t Theme) WithBackgroundEnd(hex string) (Theme, error) {
	v, err := validateHex(hex)
	if err != nil {
		return Theme{}, err
	}
	t = t.resolved()
	t.backgroundEnd = v
	return t, nil
}

// WithTitleColor returns a copy with the heading color set to a validated #RGB
// or #RRGGBB hex string.
func (t Theme) WithTitleColor(hex string) (Theme, error) {
	v, err := validateHex(hex)
	if err != nil {
		return Theme{}, err
	}
	t = t.resolved()
	t.title = v
	return t, nil
}

// WithMutedColor returns a copy with the subtitle and footer color set to a
// validated #RGB or #RRGGBB hex string.
func (t Theme) WithMutedColor(hex string) (Theme, error) {
	v, err := validateHex(hex)
	if err != nil {
		return Theme{}, err
	}
	t = t.resolved()
	t.muted = v
	return t, nil
}

// WithAccent returns a copy with the accent color set to a validated #RGB or
// #RRGGBB hex string.
func (t Theme) WithAccent(hex string) (Theme, error) {
	v, err := validateHex(hex)
	if err != nil {
		return Theme{}, err
	}
	t = t.resolved()
	t.accent = v
	return t, nil
}

// BackgroundStart returns the starting background gradient hex color.
func (t Theme) BackgroundStart() string { return t.resolved().backgroundStart }

// BackgroundEnd returns the ending background gradient hex color.
func (t Theme) BackgroundEnd() string { return t.resolved().backgroundEnd }

// TitleColor returns the heading hex color.
func (t Theme) TitleColor() string { return t.resolved().title }

// MutedColor returns the secondary text hex color.
func (t Theme) MutedColor() string { return t.resolved().muted }

// Accent returns the accent hex color.
func (t Theme) Accent() string { return t.resolved().accent }

func validateHex(hex string) (string, error) {
	if len(hex) != 4 && len(hex) != 7 {
		return "", fmt.Errorf("%w: %q", ErrInvalidColor, hex)
	}
	if hex[0] != '#' {
		return "", fmt.Errorf("%w: %q", ErrInvalidColor, hex)
	}
	for i := 1; i < len(hex); i++ {
		b := hex[i]
		if !((b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')) {
			return "", fmt.Errorf("%w: %q", ErrInvalidColor, hex)
		}
	}
	return hex, nil
}
