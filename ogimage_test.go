package ogimage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const testBlueSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
    <rect width="12" height="8" fill="blue"/>
</svg>`

func assertPNGDimensions(t *testing.T, data []byte, wantW, wantH int) *image.RGBA {
	t.Helper()
	if len(data) < 24 {
		t.Fatalf("PNG too short: %d bytes", len(data))
	}
	if !bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatalf("missing PNG signature")
	}
	if !bytes.Equal(data[8:16], []byte("\x00\x00\x00\rIHDR")) {
		t.Fatalf("missing IHDR chunk")
	}
	gotW := int(binary.BigEndian.Uint32(data[16:20]))
	gotH := int(binary.BigEndian.Uint32(data[20:24]))
	if gotW != wantW || gotH != wantH {
		t.Fatalf("PNG dimensions = %dx%d, want %dx%d", gotW, gotH, wantW, wantH)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.Decode failed: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != wantW || b.Dy() != wantH {
		t.Fatalf("decoded bounds = %dx%d, want %dx%d", b.Dx(), b.Dy(), wantW, wantH)
	}
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			rgba.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return rgba
}

func TestDefaultRenderersShareCachedRegularAndBoldFaces(t *testing.T) {
	first := DefaultRenderer()
	second, err := NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	if first.fonts != second.fonts {
		t.Fatalf("expected DefaultRenderer and NewRenderer() to share the same cached fontDB pointer")
	}
	if first.fonts != bundledFontDB() {
		t.Fatalf("expected DefaultRenderer to use bundledFontDB()")
	}
	if got := first.FontFaceCount(); got != 2 {
		t.Fatalf("FontFaceCount() = %d, want 2 (Regular and Bold)", got)
	}

	regular := first.fonts.resolve("sans-serif", 400)
	bold := first.fonts.resolve("sans-serif", 700)
	if regular == nil || bold == nil {
		t.Fatalf("expected both regular and bold faces to resolve")
	}
	if regular == bold {
		t.Fatalf("expected distinct Regular (400) and Bold (700) Open Sans faces")
	}

	card := NewCard("Cached text").WithDimensions(120, 63)
	p1, err := first.RenderPNG(card)
	if err != nil {
		t.Fatalf("first.RenderPNG error = %v", err)
	}
	p2, err := second.RenderPNG(card)
	if err != nil {
		t.Fatalf("second.RenderPNG error = %v", err)
	}
	if !bytes.Equal(p1, p2) {
		t.Fatalf("expected identical PNG bytes across shared renderers")
	}
}

func TestRawSVGRendersAtIntrinsicSize(t *testing.T) {
	pngBytes, err := DefaultRenderer().RasterizeSVG(testBlueSVG)
	if err != nil {
		t.Fatalf("RasterizeSVG error = %v", err)
	}
	img := assertPNGDimensions(t, pngBytes, 12, 8)
	got := img.RGBAAt(0, 0)
	if got.R != 0 || got.G != 0 || got.B != 255 || got.A != 255 {
		t.Fatalf("pixel (0,0) = %+v, want blue {0 0 255 255}", got)
	}
}

func TestBundledFontChangesPixelsWhenTitleChanges(t *testing.T) {
	first, err := NewCard("Release notes").RenderPNG()
	if err != nil {
		t.Fatalf("first RenderPNG error = %v", err)
	}
	second, err := NewCard("Documentation").RenderPNG()
	if err != nil {
		t.Fatalf("second RenderPNG error = %v", err)
	}
	empty, err := NewCard("").RenderPNG()
	if err != nil {
		t.Fatalf("empty RenderPNG error = %v", err)
	}
	img1 := assertPNGDimensions(t, first, 1200, 630)
	img2 := assertPNGDimensions(t, second, 1200, 630)
	imgEmpty := assertPNGDimensions(t, empty, 1200, 630)

	if bytes.Equal(img1.Pix, img2.Pix) {
		t.Fatalf("expected distinct pixels for different titles")
	}
	if bytes.Equal(img1.Pix, imgEmpty.Pix) {
		t.Fatalf("expected title card to differ from blank card")
	}
	if bytes.Equal(img2.Pix, imgEmpty.Pix) {
		t.Fatalf("expected second title card to differ from blank card")
	}
}

func TestOptOutAndCustomFontDataChangeTextRendering(t *testing.T) {
	card := NewCard("Typography").WithDimensions(300, 158)

	noFonts, err := NewRenderer(WithoutBundledFonts())
	if err != nil {
		t.Fatalf("NewRenderer(WithoutBundledFonts) error = %v", err)
	}
	custom, err := NewRenderer(
		WithoutBundledFonts(),
		WithFontData(openSansRegularTTF),
		WithSansSerifFamily("Open Sans"),
		WithMonospaceFamily("Open Sans"),
		WithSerifFamily("Open Sans"),
	)
	if err != nil {
		t.Fatalf("NewRenderer(custom) error = %v", err)
	}

	noText, err := noFonts.RenderPNG(card)
	if err != nil {
		t.Fatalf("noFonts.RenderPNG error = %v", err)
	}
	blank, err := noFonts.RenderPNG(NewCard("").WithDimensions(300, 158))
	if err != nil {
		t.Fatalf("noFonts blank RenderPNG error = %v", err)
	}
	customPNG, err := custom.RenderPNG(card)
	if err != nil {
		t.Fatalf("custom.RenderPNG error = %v", err)
	}

	imgNoText := assertPNGDimensions(t, noText, 300, 158)
	imgBlank := assertPNGDimensions(t, blank, 300, 158)
	imgCustom := assertPNGDimensions(t, customPNG, 300, 158)

	if !bytes.Equal(imgNoText.Pix, imgBlank.Pix) {
		t.Fatalf("expected renderer with no fonts to produce identical pixels with and without text")
	}
	if bytes.Equal(imgNoText.Pix, imgCustom.Pix) {
		t.Fatalf("expected custom font renderer to render visible text")
	}
}

func TestInvalidAndOversizedFontDataReported(t *testing.T) {
	if _, err := NewRenderer(WithFontData([]byte("invalid font"))); !errors.Is(err, ErrInvalidFontData) {
		t.Fatalf("invalid font err = %v, want ErrInvalidFontData", err)
	}
	if _, err := NewRenderer(WithFontData(nil)); !errors.Is(err, ErrInvalidFontData) {
		t.Fatalf("empty font err = %v, want ErrInvalidFontData", err)
	}
	oversized := make([]byte, MaxFontBytes+1)
	if _, err := NewRenderer(WithFontData(oversized)); !errors.Is(err, ErrFontTooLarge) {
		t.Fatalf("oversized font err = %v, want ErrFontTooLarge", err)
	}
	for _, count := range []uint32{MaxFonts + 1, 257} {
		ttc := make([]byte, 12)
		copy(ttc[0:4], "ttcf")
		binary.BigEndian.PutUint32(ttc[4:8], 0x00010000)
		binary.BigEndian.PutUint32(ttc[8:12], count)
		if _, err := NewRenderer(WithoutBundledFonts(), WithFontData(ttc)); !errors.Is(err, ErrFontTooLarge) {
			t.Fatalf("TTC with %d faces err = %v, want ErrFontTooLarge", count, err)
		}
	}
}

type solidColorTemplate struct{}

func (solidColorTemplate) RenderSVG(card Card) (string, error) {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><title>` +
		EscapeXML(card.Title) +
		`</title><rect width="100%" height="100%" fill="blue"/></svg>`, nil
}

func TestTemplateInterfaceAndTemplateFunc(t *testing.T) {
	card := NewCard("Blue & white").WithDimensions(12, 8)
	r := DefaultRenderer()

	svg, err := r.RenderSVGWithTemplate(card, solidColorTemplate{})
	if err != nil {
		t.Fatalf("RenderSVGWithTemplate error = %v", err)
	}
	if !strings.Contains(svg, "Blue &amp; white") {
		t.Fatalf("expected escaped title in SVG, got %q", svg)
	}

	png1, err := r.RenderWithTemplate(card, solidColorTemplate{})
	if err != nil {
		t.Fatalf("RenderWithTemplate error = %v", err)
	}
	assertPNGDimensions(t, png1, 12, 8)

	ref, err := r.RasterizeSVG(testBlueSVG)
	if err != nil {
		t.Fatalf("RasterizeSVG error = %v", err)
	}
	if !bytes.Equal(png1, ref) {
		t.Fatalf("expected identical PNG output for equivalent solid blue templates")
	}

	fn := TemplateFunc(func(Card) (string, error) { return testBlueSVG, nil })
	png2, err := r.RenderWithTemplate(card, fn)
	if err != nil {
		t.Fatalf("RenderWithTemplate(TemplateFunc) error = %v", err)
	}
	if !bytes.Equal(png1, png2) {
		t.Fatalf("expected TemplateFunc output to match struct template output")
	}
}

func TestSVGEscapesAllTextFieldsAndDiscardsIllegalXMLChars(t *testing.T) {
	input := "<script>&\"'\x00\x0b\x01\ufffe"
	escaped := "&lt;script&gt;&amp;&quot;&apos;"
	if got := EscapeXML(input); got != escaped {
		t.Fatalf("EscapeXML(%q) = %q, want %q", input, got, escaped)
	}
	if got := EscapeXML("A\tB\nC\rD"); got != "A\tB\nC\rD" {
		t.Fatalf("EscapeXML whitespace = %q, want %q", got, "A\tB\nC\rD")
	}

	card := NewCard(input).WithEyebrow(input).WithSubtitle(input).WithFooter(input)
	svg, err := card.RenderSVG()
	if err != nil {
		t.Fatalf("RenderSVG error = %v", err)
	}
	if got := strings.Count(svg, escaped); got != 4 {
		t.Fatalf("expected 4 escaped occurrences, got %d", got)
	}
	if strings.Contains(svg, "<script>") {
		t.Fatalf("SVG contains unescaped <script>")
	}
	for _, bad := range []string{"\x00", "\x0b", "\x01", "\ufffe"} {
		if strings.Contains(svg, bad) {
			t.Fatalf("SVG contains forbidden XML char %q", bad)
		}
	}
	if _, err := DefaultRenderer().RasterizeSVG(svg); err != nil {
		t.Fatalf("RasterizeSVG failed on escaped card SVG: %v", err)
	}
}

func TestImageHrefsIgnoreExternalFilesURLsAndDataURIs(t *testing.T) {
	dir := t.TempDir()
	localSVG := filepath.Join(dir, "blue.svg")
	if err := os.WriteFile(localSVG, []byte(testBlueSVG), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
  <image width="12" height="8" href="` + EscapeXML(localSVG) + `"/>
  <image width="12" height="8" href="https://example.invalid/image.svg"/>
  <image width="12" height="8" href="data:image/svg+xml,%3Csvg%20xmlns='http://www.w3.org/2000/svg'%20width='12'%20height='8'%3E%3Crect%20width='12'%20height='8'%20fill='blue'/%3E%3C/svg%3E"/>
</svg>`

	pngBytes, err := DefaultRenderer().RasterizeSVG(markup)
	if err != nil {
		t.Fatalf("RasterizeSVG error = %v", err)
	}
	img := assertPNGDimensions(t, pngBytes, 12, 8)
	for i, px := range img.Pix {
		if px != 0 {
			t.Fatalf("expected all-transparent pixels when only <image> tags present; byte %d = %d", i, px)
		}
	}
}

func TestPalettesValidateHexAndRenderDistinctImages(t *testing.T) {
	invalid := []string{
		"red",
		"012",
		"#12",
		"#1234",
		"#12345678",
		"#ggg",
		"#fff ",
		"#é12",
		`#"/>`,
	}
	for _, val := range invalid {
		if _, err := DarkTheme().WithAccent(val); !errors.Is(err, ErrInvalidColor) {
			t.Errorf("WithAccent(%q) err = %v, want ErrInvalidColor", val, err)
		}
	}

	light := LightTheme()
	var err error
	if light, err = light.WithBackgroundStart("#ABC"); err != nil {
		t.Fatalf("WithBackgroundStart error = %v", err)
	}
	if light, err = light.WithBackgroundEnd("#ABCDEF"); err != nil {
		t.Fatalf("WithBackgroundEnd error = %v", err)
	}
	if light, err = light.WithTitleColor("#102"); err != nil {
		t.Fatalf("WithTitleColor error = %v", err)
	}
	if light, err = light.WithMutedColor("#010203"); err != nil {
		t.Fatalf("WithMutedColor error = %v", err)
	}
	if light, err = light.WithAccent("#778"); err != nil {
		t.Fatalf("WithAccent error = %v", err)
	}

	card := NewCard("").WithDimensions(120, 63)
	r := DefaultRenderer()
	darkPNG, err := r.RenderPNG(card)
	if err != nil {
		t.Fatalf("dark RenderPNG error = %v", err)
	}
	lightPNG, err := r.RenderPNG(card.WithTheme(light))
	if err != nil {
		t.Fatalf("light RenderPNG error = %v", err)
	}
	darkImg := assertPNGDimensions(t, darkPNG, 120, 63)
	lightImg := assertPNGDimensions(t, lightPNG, 120, 63)
	if bytes.Equal(darkImg.Pix, lightImg.Pix) {
		t.Fatalf("expected dark and light palettes to render distinct images")
	}
}

func TestValidatesCardSVGAndTemplateDimensionsAndLimits(t *testing.T) {
	r := DefaultRenderer()
	card := NewCard("Title")

	if _, err := r.RenderPNG(card.WithDimensions(1200, 0)); !errors.Is(err, ErrInvalidDimensions) {
		t.Fatalf("zero height err = %v, want ErrInvalidDimensions", err)
	}
	if _, err := r.RenderPNG(card.WithDimensions(-10, 630)); !errors.Is(err, ErrInvalidDimensions) {
		t.Fatalf("negative width err = %v, want ErrInvalidDimensions", err)
	}
	if _, err := r.RenderSVG(card.WithDimensions(1000000, 1)); !errors.Is(err, ErrDimensionsTooLarge) {
		t.Fatalf("oversized width err = %v, want ErrDimensionsTooLarge", err)
	}
	if _, err := (DefaultTemplate{}).RenderSVG(card.WithDimensions(0, 1)); !errors.Is(err, ErrInvalidDimensions) {
		t.Fatalf("DefaultTemplate zero width err = %v, want ErrInvalidDimensions", err)
	}
	if _, err := r.RasterizeSVG(`<svg xmlns="http://www.w3.org/2000/svg" width="0" height="630"/>`); !errors.Is(err, ErrInvalidDimensions) {
		t.Fatalf("zero SVG width err = %v, want ErrInvalidDimensions", err)
	}
	if _, err := r.RasterizeSVG(`<svg`); !errors.Is(err, ErrSVGParse) {
		t.Fatalf("malformed SVG err = %v, want ErrSVGParse", err)
	}
	if _, err := r.RasterizeSVG(`<!DOCTYPE svg [<!ENTITY x "y">]><svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"/>`); !errors.Is(err, ErrSVGParse) {
		t.Fatalf("DOCTYPE SVG err = %v, want ErrSVGParse", err)
	}

	if _, err := NewRenderer(WithMaxDimensions(0, 100)); !errors.Is(err, ErrInvalidDimensions) {
		t.Fatalf("zero max dim err = %v, want ErrInvalidDimensions", err)
	}
	limited, err := NewRenderer(WithMaxDimensions(10, 10))
	if err != nil {
		t.Fatalf("limited NewRenderer error = %v", err)
	}
	fn := TemplateFunc(func(Card) (string, error) { return testBlueSVG, nil })
	if _, err := limited.RenderWithTemplate(card.WithDimensions(10, 10), fn); !errors.Is(err, ErrDimensionsTooLarge) {
		t.Fatalf("template output exceeding limit err = %v, want ErrDimensionsTooLarge", err)
	}

	wide, err := NewRenderer(WithMaxDimensions(50000, 50000))
	if err != nil {
		t.Fatalf("wide NewRenderer error = %v", err)
	}
	if _, err := wide.RasterizeSVG(`<svg xmlns="http://www.w3.org/2000/svg" width="50000" height="50000"/>`); !errors.Is(err, ErrDimensionsTooLarge) {
		t.Fatalf("pixel ceiling err = %v, want ErrDimensionsTooLarge", err)
	}

	// Text size limit check.
	hugeTitle := strings.Repeat("a", MaxTextBytes+1)
	if _, err := NewCard(hugeTitle).RenderSVG(); !errors.Is(err, ErrTextTooLong) {
		t.Fatalf("huge title err = %v, want ErrTextTooLong", err)
	}

	// Invalid Cache-Control check.
	if _, err := NewRenderer(WithCacheControl("private\r\ncontent-type: text/html")); !errors.Is(err, ErrInvalidCacheControl) {
		t.Fatalf("CRLF cache control err = %v, want ErrInvalidCacheControl", err)
	}

	// Overflow-safe pixel ceiling check with math.MaxInt dimensions.
	hugeLimits, err := NewRenderer(WithMaxDimensions(math.MaxInt, math.MaxInt))
	if err != nil {
		t.Fatalf("NewRenderer(MaxInt) error = %v", err)
	}
	if _, err := hugeLimits.RenderSVG(card.WithDimensions(math.MaxInt, 2)); !errors.Is(err, ErrDimensionsTooLarge) {
		t.Fatalf("MaxInt x 2 err = %v, want ErrDimensionsTooLarge", err)
	}

	// Raised WithMaxTextBytes works consistently for both DefaultTemplate and custom templates.
	raised, err := NewRenderer(WithMaxTextBytes(MaxTextBytes + 16))
	if err != nil {
		t.Fatalf("NewRenderer(raised text limit) error = %v", err)
	}
	longCard := NewCard(strings.Repeat("a", MaxTextBytes+8))
	if _, err := raised.RenderSVG(longCard); err != nil {
		t.Fatalf("raised.RenderSVG(DefaultTemplate) unexpected error = %v", err)
	}
	if _, err := raised.RenderSVGWithTemplate(longCard, DefaultTemplate{}); err != nil {
		t.Fatalf("raised.RenderSVGWithTemplate(DefaultTemplate) unexpected error = %v", err)
	}
	if _, err := raised.RenderSVG(NewCard(strings.Repeat("a", MaxTextBytes+17))); !errors.Is(err, ErrTextTooLong) {
		t.Fatalf("exceeding raised text limit err = %v, want ErrTextTooLong", err)
	}

	// Malformed XML documents: multiple root elements, trailing non-whitespace text, duplicate attributes.
	malformedCases := []struct {
		name string
		svg  string
	}{
		{"multiple roots", `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/><svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>`},
		{"trailing text", `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>trailing`},
		{"leading text", `leading<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>`},
		{"trailing nbsp", `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>` + "\u00a0"},
		{"trailing whitespace CDATA", `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/><![CDATA[ ]]>`},
		{"leading whitespace CDATA", `<![CDATA[ ]]><svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>`},
		{"duplicate attr", `<svg xmlns="http://www.w3.org/2000/svg" width="8" width="8" height="8"/>`},
	}
	for _, mc := range malformedCases {
		if _, err := r.RasterizeSVG(mc.svg); !errors.Is(err, ErrSVGParse) {
			t.Fatalf("%s: RasterizeSVG err = %v, want ErrSVGParse", mc.name, err)
		}
	}
}

func TestWrapsAndTruncatesLongTitlesAndOmitsEmptyText(t *testing.T) {
	empty, err := NewCard("  ").RenderSVG()
	if err != nil {
		t.Fatalf("empty RenderSVG error = %v", err)
	}
	if got := strings.Count(empty, "<text "); got != 0 {
		t.Fatalf("expected 0 <text> elements for blank title, got %d", got)
	}

	cases := []string{
		"A long heading with enough words to fill several lines and test how wrapping and truncation behave when this title is too long",
		strings.Repeat("界", 150),
		strings.Repeat("W", 200),
	}
	for _, title := range cases {
		svg, err := NewCard(title).RenderSVG()
		if err != nil {
			t.Fatalf("RenderSVG error = %v", err)
		}
		if got := strings.Count(svg, "<text "); got != 3 {
			t.Fatalf("expected 3 <text> elements, got %d in:\n%s", got, svg)
		}
		if !strings.Contains(svg, "…</text>") {
			t.Fatalf("expected ellipsis truncation in:\n%s", svg)
		}
		if !strings.Contains(svg, `clip-path="url(#text-area)"`) {
			t.Fatalf("expected clip-path attribute")
		}
		if len(svg) >= 1500 {
			t.Fatalf("expected bounded SVG length < 1500, got %d", len(svg))
		}
	}
}

func TestGoldenSVGMatchesRustTwinOutput(t *testing.T) {
	card := NewCard("Release notes").
		WithEyebrow("Product updates").
		WithSubtitle("See what changed this week").
		WithFooter("Documentation")
	got, err := card.RenderSVG()
	if err != nil {
		t.Fatalf("RenderSVG error = %v", err)
	}
	want := `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630">
  <defs>
    <linearGradient id="background" x2="100%" y2="100%">
      <stop offset="0" stop-color="#0f172a"/>
      <stop offset="1" stop-color="#1e293b"/>
    </linearGradient>
  </defs>
  <rect width="100%" height="100%" fill="url(#background)"/>
  <svg width="100%" height="100%" viewBox="0 0 1200 630">
    <defs>
      <clipPath id="text-area"><rect x="96" y="75" width="1008" height="500"/></clipPath>
    </defs>
    <rect x="96" y="80" width="48" height="5" rx="2.5" fill="#38bdf8"/>
    <g font-family="sans-serif" clip-path="url(#text-area)">
      <text x="96" y="132" font-size="26" font-weight="700" fill="#38bdf8">Product updates</text>
      <text x="96" y="312" font-size="52" font-weight="700" fill="#f8fafc">Release notes</text>
      <text x="96" y="370" font-size="29" font-weight="400" fill="#cbd5e1">See what changed this week</text>
      <text x="96" y="547" font-size="23" font-weight="400" fill="#cbd5e1">Documentation</text>
    </g>
  </svg>
</svg>`
	if got != want {
		t.Fatalf("SVG mismatch:\ngot:\n%s\n\nwant:\n%s", got, want)
	}

	// Resized light card with custom accent and Unicode whitespace.
	lightAccent, err := LightTheme().WithAccent("#268")
	if err != nil {
		t.Fatalf("WithAccent error = %v", err)
	}
	resized, err := NewCard("Release\u00a0notes\u2003and updates").
		WithEyebrow("Changelog").
		WithFooter("v0.1.0").
		WithDimensions(600, 315).
		WithTheme(lightAccent).
		RenderSVG()
	if err != nil {
		t.Fatalf("resized RenderSVG error = %v", err)
	}
	wantResized := `<svg xmlns="http://www.w3.org/2000/svg" width="600" height="315">
  <defs>
    <linearGradient id="background" x2="100%" y2="100%">
      <stop offset="0" stop-color="#f8fafc"/>
      <stop offset="1" stop-color="#e2e8f0"/>
    </linearGradient>
  </defs>
  <rect width="100%" height="100%" fill="url(#background)"/>
  <svg width="100%" height="100%" viewBox="0 0 1200 630">
    <defs>
      <clipPath id="text-area"><rect x="96" y="75" width="1008" height="500"/></clipPath>
    </defs>
    <rect x="96" y="80" width="48" height="5" rx="2.5" fill="#268"/>
    <g font-family="sans-serif" clip-path="url(#text-area)">
      <text x="96" y="132" font-size="26" font-weight="700" fill="#268">Changelog</text>
      <text x="96" y="312" font-size="52" font-weight="700" fill="#0f172a">Release notes and updates</text>
      <text x="96" y="547" font-size="23" font-weight="400" fill="#475569">v0.1.0</text>
    </g>
  </svg>
</svg>`
	if resized != wantResized {
		t.Fatalf("resized light SVG mismatch:\ngot:\n%s\n\nwant:\n%s", resized, wantResized)
	}
}

func TestDefaultTemplatePixelsAndClipPath(t *testing.T) {
	card := NewCard("Release notes").
		WithEyebrow("Product updates").
		WithSubtitle("See what changed this week").
		WithFooter("Documentation")

	pngBytes, err := card.RenderPNG()
	if err != nil {
		t.Fatalf("RenderPNG error = %v", err)
	}
	img := assertPNGDimensions(t, pngBytes, 1200, 630)

	// Background gradient start (#0f172a) and end (#1e293b).
	topLeft := img.RGBAAt(0, 0)
	if topLeft.R != 0x0f || topLeft.G != 0x17 || topLeft.B != 0x2a || topLeft.A != 0xff {
		t.Fatalf("top-left pixel = %+v, want #0f172a", topLeft)
	}
	bottomRight := img.RGBAAt(1199, 629)
	if bottomRight.R != 0x1e || bottomRight.G != 0x29 || bottomRight.B != 0x3b || bottomRight.A != 0xff {
		t.Fatalf("bottom-right pixel = %+v, want #1e293b", bottomRight)
	}
	// Accent bar at (96..144, 80..85) in #38bdf8.
	accent := img.RGBAAt(105, 82)
	if accent.R != 0x38 || accent.G != 0xbd || accent.B != 0xf8 || accent.A != 0xff {
		t.Fatalf("accent pixel = %+v, want #38bdf8", accent)
	}

	// Verify clip-path keeps wide text outside the clip rect (x > 1104) clipped to background.
	clippedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
  <defs><clipPath id="box"><rect x="10" y="10" width="40" height="80"/></clipPath></defs>
  <rect width="100%" height="100%" fill="#000000"/>
  <g clip-path="url(#box)">
    <text x="10" y="60" font-family="sans-serif" font-size="40" font-weight="700" fill="#ffffff">WWWWWWWWWW</text>
  </g>
</svg>`
	clippedPNG, err := DefaultRenderer().RasterizeSVG(clippedSVG)
	if err != nil {
		t.Fatalf("RasterizeSVG(clipped) error = %v", err)
	}
	cimg := assertPNGDimensions(t, clippedPNG, 200, 100)
	insideBright := 0
	outsideBright := 0
	for y := 10; y < 90; y++ {
		for x := 10; x < 50; x++ {
			if cimg.RGBAAt(x, y).R > 128 {
				insideBright++
			}
		}
		for x := 55; x < 195; x++ {
			if cimg.RGBAAt(x, y).R > 0 {
				outsideBright++
			}
		}
	}
	if insideBright == 0 {
		t.Fatalf("expected visible clipped text pixels inside clip rect")
	}
	if outsideBright != 0 {
		t.Fatalf("expected 0 bright pixels outside clip rect, got %d", outsideBright)
	}
}

func TestMultiLineTitleAndEmptyTitleSubtitlePositions(t *testing.T) {
	// Empty title with subtitle places subtitle at y=312 (matching Rust twin).
	svg, err := NewCard("").WithSubtitle("Only subtitle").RenderSVG()
	if err != nil {
		t.Fatalf("RenderSVG error = %v", err)
	}
	if !strings.Contains(svg, `<text x="96" y="312" font-size="29" font-weight="400" fill="#cbd5e1">Only subtitle</text>`) {
		t.Fatalf("unexpected subtitle position when title is empty:\n%s", svg)
	}

	// Multi-line title shifts start baseline up by 32 per extra line.
	longTitle := "Building fast and reliable Open Graph cards in pure Go"
	svg2, err := NewCard(longTitle).WithSubtitle("Subtitle below").RenderSVG()
	if err != nil {
		t.Fatalf("RenderSVG error = %v", err)
	}
	if !strings.Contains(svg2, `y="280" font-size="52"`) {
		t.Fatalf("expected 2-line title starting at y=280:\n%s", svg2)
	}
	if !strings.Contains(svg2, `y="402" font-size="29"`) {
		t.Fatalf("expected subtitle at y=402 below 2-line title:\n%s", svg2)
	}
}

func TestSystemFontsOptionBuildsCleanly(t *testing.T) {
	r, err := NewRenderer(WithoutBundledFonts(), WithSystemFonts())
	if err != nil {
		t.Fatalf("NewRenderer(WithSystemFonts) error = %v", err)
	}
	if r.FontFaceCount() > MaxFonts {
		t.Fatalf("FontFaceCount() = %d, exceeds MaxFonts (%d)", r.FontFaceCount(), MaxFonts)
	}
}

func TestConcurrentRenderingIsRaceFree(t *testing.T) {
	r := DefaultRenderer()
	card := NewCard("Concurrent render").WithEyebrow("Stress").WithSubtitle("Parallel safety").WithDimensions(240, 126)
	want, err := r.RenderPNG(card)
	if err != nil {
		t.Fatalf("baseline RenderPNG error = %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := r.RenderPNG(card)
			if err != nil {
				errs <- err
				return
			}
			if !bytes.Equal(got, want) {
				errs <- errors.New("concurrent PNG bytes differed from baseline")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}
