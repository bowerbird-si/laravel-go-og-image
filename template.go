package ogimage

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Template turns a [Card] into SVG markup. Escape any interpolated user text
// with [EscapeXML].
type Template interface {
	RenderSVG(card Card) (string, error)
}

// TemplateFunc adapts a plain function to implement [Template].
type TemplateFunc func(card Card) (string, error)

// RenderSVG calls f(card).
func (f TemplateFunc) RenderSVG(card Card) (string, error) {
	if f == nil {
		return "", fmt.Errorf("%w: nil template function", ErrSVGParse)
	}
	return f(card)
}

// DefaultTemplate renders a gradient-backed Open Graph card with a wrapped
// title and optional eyebrow, subtitle, and footer.
//
// The layout scales proportionally to the card's width and height via a nested
// 1200 x 630 viewBox. Text uses the generic sans-serif family, mapped to Open
// Sans in the default bundled renderer. The title occupies up to three lines,
// the subtitle up to two, and the eyebrow and footer up to one each. Overflow
// is truncated with an ellipsis.
type DefaultTemplate struct{}

// RenderSVG generates SVG markup matching the default layout contract.
// Direct calls enforce [MaxTextBytes]; calls through [Renderer] enforce the
// renderer's configured [WithMaxTextBytes] limit.
func (DefaultTemplate) RenderSVG(card Card) (string, error) {
	if card.Width <= 0 || card.Height <= 0 {
		return "", ErrInvalidDimensions
	}
	if err := validateCardText(card, MaxTextBytes); err != nil {
		return "", err
	}
	return renderDefaultSVG(card)
}

func renderDefaultSVG(card Card) (string, error) {
	if card.Width <= 0 || card.Height <= 0 {
		return "", ErrInvalidDimensions
	}
	theme := card.Theme.resolved()
	start := theme.BackgroundStart()
	end := theme.BackgroundEnd()
	accent := theme.Accent()

	var b strings.Builder
	b.Grow(1024)
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d">
  <defs>
    <linearGradient id="background" x2="100%%" y2="100%%">
      <stop offset="0" stop-color="%s"/>
      <stop offset="1" stop-color="%s"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="url(#background)"/>
  <svg width="100%%" height="100%%" viewBox="0 0 1200 630">
    <defs>
      <clipPath id="text-area"><rect x="96" y="75" width="1008" height="500"/></clipPath>
    </defs>
    <rect x="96" y="80" width="48" height="5" rx="2.5" fill="%s"/>
    <g font-family="sans-serif" clip-path="url(#text-area)">
`, card.Width, card.Height, start, end, accent)

	eyebrow := wrapText(card.Eyebrow, 370, 1)
	title := wrapText(card.Title, 190, 3)
	subtitle := wrapText(card.Subtitle, 340, 2)
	footer := wrapText(card.Footer, 430, 1)

	pushText(&b, eyebrow, 132, 26, 34, 700, accent)

	titleStart := 312
	if len(title) > 1 {
		titleStart = 312 - (len(title)-1)*32
	}
	pushText(&b, title, titleStart, 52, 64, 700, theme.TitleColor())

	subtitleStart := 312
	if len(title) > 0 {
		subtitleStart = titleStart + (len(title)-1)*64 + 58
	}
	pushText(&b, subtitle, subtitleStart, 29, 38, 400, theme.MutedColor())
	pushText(&b, footer, 547, 23, 30, 400, theme.MutedColor())

	b.WriteString("    </g>\n  </svg>\n</svg>")
	return b.String(), nil
}

func pushText(b *strings.Builder, lines []string, y, fontSize, lineHeight, weight int, color string) {
	for i, line := range lines {
		baseline := y + i*lineHeight
		fmt.Fprintf(b, "      <text x=\"96\" y=\"%d\" font-size=\"%d\" font-weight=\"%d\" fill=\"%s\">%s</text>\n",
			baseline, fontSize, weight, color, EscapeXML(line))
	}
}

// advanceUnits approximates advance widths in tenths of an em, matching the
// Rust twin's wrapping heuristic. The SVG clip path keeps wider glyphs inside
// the text area.
func advanceUnits(r rune) int {
	switch r {
	case ' ', 'i', 'j', 'l', 'I', '.', ',', ':', ';', '!', '\'', '|':
		return 4
	case 'm', 'w', 'M', 'W', '@', '…':
		return 11
	}
	if r >= 'A' && r <= 'Z' {
		return 8
	}
	if r <= 0x7f {
		return 7
	}
	return 12
}

func isUnicodeWhiteSpace(r rune) bool {
	return unicode.Is(unicode.White_Space, r)
}

func wrapText(text string, budget, maxLines int) []string {
	var lines []string
	var line strings.Builder
	used := 0

	// Split on XML-legal Unicode whitespace, matching Rust's
	// text.split(|ch| ch.is_whitespace() && is_xml_char(ch)).
	start := 0
	for i := 0; i <= len(text); {
		var r rune
		var size int
		isSep := false
		if i == len(text) {
			isSep = true
			size = 1
		} else {
			r, size = utf8.DecodeRuneInString(text[i:])
			if isUnicodeWhiteSpace(r) && isXMLChar(r) {
				isSep = true
			}
		}
		if !isSep {
			i += size
			continue
		}

		word := text[start:i]
		start = i + size
		i += size

		// Compute word units across XML-legal characters, capped at budget runes.
		wordUnits := 0
		count := 0
		for _, ch := range word {
			if !isXMLChar(ch) {
				continue
			}
			if count < budget {
				wordUnits += advanceUnits(ch)
				count++
			}
		}
		if wordUnits == 0 {
			continue
		}

		if line.Len() > 0 && used+advanceUnits(' ')+wordUnits <= budget {
			line.WriteByte(' ')
			used += advanceUnits(' ')
		} else if line.Len() > 0 {
			if len(lines)+1 == maxLines {
				lines = append(lines, withEllipsis(line.String(), used, budget))
				return lines
			}
			lines = append(lines, line.String())
			line.Reset()
			used = 0
		}

		for _, ch := range word {
			if !isXMLChar(ch) {
				continue
			}
			adv := advanceUnits(ch)
			if used+adv > budget {
				if len(lines)+1 == maxLines {
					lines = append(lines, withEllipsis(line.String(), used, budget))
					return lines
				}
				lines = append(lines, line.String())
				line.Reset()
				used = 0
			}
			line.WriteRune(ch)
			used += adv
		}
	}

	if line.Len() > 0 {
		lines = append(lines, line.String())
	}
	return lines
}

func withEllipsis(line string, used, budget int) string {
	for used+advanceUnits('…') > budget {
		r, size := utf8.DecodeLastRuneInString(line)
		if size == 0 {
			break
		}
		line = line[:len(line)-size]
		used -= advanceUnits(r)
	}
	line = strings.TrimRightFunc(line, isUnicodeWhiteSpace)
	return line + "…"
}

func isXMLChar(r rune) bool {
	return r == '\t' || r == '\n' || r == '\r' ||
		(r >= 0x20 && r <= 0xd7ff) ||
		(r >= 0xe000 && r <= 0xfffd) ||
		(r >= 0x10000 && r <= 0x10ffff)
}

// EscapeXML escapes XML text or attribute values and discards characters
// forbidden by XML 1.0 (such as NUL and other C0 control characters).
func EscapeXML(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		if !isXMLChar(r) {
			continue
		}
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&apos;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
