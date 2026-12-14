package ogimage

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image/png"
)

const (
	maxXMLElements   = 4096
	maxXMLDepth      = 64
	maxRenderedRunes = 8192
	maxFontSizePx    = 2048.0
)

type svgClipRect struct {
	x, y, w, h float64
	hasRect    bool
}

type svgTextStyle struct {
	fontFamily  string
	fontSize    float64
	fontWeight  int
	fill        color.NRGBA
	hasFill     bool
	fillOpacity float64
	opacity     float64
	textAnchor  string
	clipPathID  string
	transform   rasterx.Matrix2D
	viewW       float64
	viewH       float64
}

type svgTextNode struct {
	x, y       float64
	text       string
	style      svgTextStyle
	clipPathID string
}

type parsedSVG struct {
	width       int
	height      int
	sanitized   []byte
	clipPaths   map[string]svgClipRect
	textNodes   []svgTextNode
	rootViewBox [4]float64
	hasViewBox  bool
}

func (r *Renderer) rasterizeSVG(svg string) ([]byte, error) {
	if len(svg) == 0 {
		return nil, fmt.Errorf("%w: empty SVG input", ErrSVGParse)
	}
	if len(svg) > MaxSVGBytes {
		return nil, fmt.Errorf("%w: SVG exceeds %d bytes", ErrSVGParse, MaxSVGBytes)
	}

	parsed, err := parseAndSanitizeSVG(svg, r.limits)
	if err != nil {
		return nil, err
	}

	rgba, err := allocRGBA(parsed.width, parsed.height)
	if err != nil {
		return nil, err
	}

	// Render vector primitives, gradients, and nested viewports via oksvg + rasterx.
	cursor := oksvg.NewIconCursor()
	icon, err := cursor.ReadIconStream(bytes.NewReader(parsed.sanitized), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSVGParse, err)
	}
	if icon.ViewBox.W > 0 && icon.ViewBox.H > 0 {
		icon.SetTarget(0, 0, float64(parsed.width), float64(parsed.height))
		scanner := rasterx.NewScannerGV(parsed.width, parsed.height, rgba, rgba.Bounds())
		dasher := rasterx.NewDasher(parsed.width, parsed.height, scanner)
		icon.Draw(dasher, 1.0)
	}

	// Render text elements using the Renderer's cached sfnt font database.
	if r.fonts.len() > 0 && len(parsed.textNodes) > 0 {
		drawTextNodes(rgba, r.fonts, parsed.textNodes, parsed.clipPaths)
	}

	var out bytes.Buffer
	if err := png.Encode(&out, rgba); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPNGEncode, err)
	}
	return out.Bytes(), nil
}

func allocRGBA(w, h int) (*image.RGBA, error) {
	pixels := int64(w) * int64(h)
	if w <= 0 || h <= 0 || pixels <= 0 || pixels > MaxPixels {
		return nil, ErrPixmapAllocation
	}
	return image.NewRGBA(image.Rect(0, 0, w, h)), nil
}

// parseAndSanitizeSVG validates XML well-formedness, enforces structural limits
// and output dimension limits, strips <image> and <text> elements from the
// vector-only SVG passed to oksvg, and collects clip paths and text runs with
// their effective transforms and styles.
func parseAndSanitizeSVG(svg string, limits dimensions) (*parsedSVG, error) {
	dec := xml.NewDecoder(strings.NewReader(svg))
	dec.Strict = true

	var cleanBuf bytes.Buffer
	cleanBuf.Grow(len(svg))
	enc := xml.NewEncoder(&cleanBuf)

	result := &parsedSVG{
		clipPaths: make(map[string]svgClipRect),
	}

	type frame struct {
		name        string
		style       svgTextStyle
		inDefs      bool
		inClipPath  bool
		clipID      string
		inText      bool
		textBuf     strings.Builder
		textX       float64
		textY       float64
		skipSubtree bool
	}

	var stack []frame
	elementCount := 0
	rootSeen := false
	rootClosed := false
	totalRunes := 0

	defaultStyle := svgTextStyle{
		fontFamily:  "sans-serif",
		fontSize:    16,
		fontWeight:  400,
		fill:        color.NRGBA{0, 0, 0, 255},
		hasFill:     true,
		fillOpacity: 1,
		opacity:     1,
		textAnchor:  "start",
		transform:   rasterx.Identity,
	}

	for {
		prevOff := dec.InputOffset()
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrSVGParse, err)
		}
		currOff := dec.InputOffset()

		switch t := tok.(type) {
		case xml.Directive:
			upper := strings.ToUpper(string(t))
			if strings.Contains(upper, "DOCTYPE") || strings.Contains(upper, "ENTITY") {
				return nil, fmt.Errorf("%w: XML DTD and entity declarations are not allowed", ErrSVGParse)
			}

		case xml.StartElement:
			elementCount++
			if elementCount > maxXMLElements {
				return nil, fmt.Errorf("%w: element count exceeds %d", ErrSVGParse, maxXMLElements)
			}
			if len(stack) >= maxXMLDepth {
				return nil, fmt.Errorf("%w: nesting depth exceeds %d", ErrSVGParse, maxXMLDepth)
			}

			if rootClosed {
				return nil, fmt.Errorf("%w: multiple root elements are not allowed", ErrSVGParse)
			}
			if err := checkDuplicateAttrs(t.Attr); err != nil {
				return nil, err
			}

			local := t.Name.Local
			var parent frame
			hasParent := len(stack) > 0
			if hasParent {
				parent = stack[len(stack)-1]
			}

			if !rootSeen {
				if local != "svg" {
					return nil, fmt.Errorf("%w: root element must be <svg>, got <%s>", ErrSVGParse, local)
				}
				rootSeen = true
				w, h, vb, hasVB, err := parseRootSVGDimensions(t.Attr)
				if err != nil {
					return nil, err
				}
				if err := limits.validate(w, h); err != nil {
					return nil, err
				}
				result.width = w
				result.height = h
				result.rootViewBox = vb
				result.hasViewBox = hasVB

				st := defaultStyle
				st.viewW = float64(w)
				st.viewH = float64(h)
				if hasVB && vb[2] > 0 && vb[3] > 0 {
					// Match oksvg.SetTarget(0, 0, w, h) which maps ViewBox to (0,0,w,h).
					sx := float64(w) / vb[2]
					sy := float64(h) / vb[3]
					st.transform = rasterx.Identity.Scale(sx, sy).Translate(-vb[0], -vb[1])
					st.viewW = vb[2]
					st.viewH = vb[3]
				}
				applyPresentationAttrs(&st, t.Attr, st.viewW, st.viewH)

				f := frame{
					name:  local,
					style: st,
				}
				stack = append(stack, f)
				if err := enc.EncodeToken(stripHrefAttrs(t)); err != nil {
					return nil, fmt.Errorf("%w: %v", ErrSVGParse, err)
				}
				continue
			}

			// Nested element inside root <svg>.
			f := frame{
				name:        local,
				style:       parent.style,
				inDefs:      parent.inDefs || local == "defs",
				inClipPath:  parent.inClipPath || local == "clipPath",
				clipID:      parent.clipID,
				inText:      parent.inText,
				skipSubtree: parent.skipSubtree || local == "image" || local == "text" || local == "tspan",
			}

			if local == "svg" {
				// Nested <svg> establishes a new viewport and viewBox transform.
				parentW, parentH := parent.style.viewW, parent.style.viewH
				x, y, vw, vh, vb, hasVB := parseNestedSVGViewport(t.Attr, parentW, parentH)
				m := f.style.transform
				if hasVB && vb[2] > 0 && vb[3] > 0 && vw > 0 && vh > 0 {
					s := math.Min(vw/vb[2], vh/vb[3])
					m = m.Translate(x+(vw-vb[2]*s)/2-vb[0]*s, y+(vh-vb[3]*s)/2-vb[1]*s).Scale(s, s)
					f.style.viewW = vb[2]
					f.style.viewH = vb[3]
				} else {
					m = m.Translate(x, y)
					f.style.viewW = vw
					f.style.viewH = vh
				}
				f.style.transform = m
			}

			applyPresentationAttrs(&f.style, t.Attr, f.style.viewW, f.style.viewH)

			if local == "clipPath" {
				if id := attrValue(t.Attr, "id"); id != "" {
					f.clipID = id
				}
			} else if parent.inClipPath && local == "rect" && f.clipID != "" {
				rect := parseClipRect(t.Attr, f.style.viewW, f.style.viewH, f.style.transform)
				if rect.hasRect {
					result.clipPaths[f.clipID] = rect
				}
			}

			if (local == "text" || local == "tspan") && !f.inDefs && !f.inClipPath {
				f.inText = true
				f.textX = parent.textX
				f.textY = parent.textY
				if xStr := attrValue(t.Attr, "x"); xStr != "" {
					if v, ok := parseSVGLength(xStr, f.style.viewW); ok {
						f.textX = v
					}
				}
				if yStr := attrValue(t.Attr, "y"); yStr != "" {
					if v, ok := parseSVGLength(yStr, f.style.viewH); ok {
						f.textY = v
					}
				}
				if dxStr := attrValue(t.Attr, "dx"); dxStr != "" {
					if v, ok := parseSVGLength(dxStr, f.style.viewW); ok {
						f.textX += v
					}
				}
				if dyStr := attrValue(t.Attr, "dy"); dyStr != "" {
					if v, ok := parseSVGLength(dyStr, f.style.viewH); ok {
						f.textY += v
					}
				}
			}

			stack = append(stack, f)

			if !f.skipSubtree {
				if err := enc.EncodeToken(stripHrefAttrs(t)); err != nil {
					return nil, fmt.Errorf("%w: %v", ErrSVGParse, err)
				}
			}

		case xml.CharData:
			if len(stack) == 0 {
				if !isXMLWhitespaceOnly(t) || (prevOff >= 0 && currOff > prevOff && int(currOff) <= len(svg) && strings.Contains(svg[prevOff:currOff], "<![CDATA[")) {
					return nil, fmt.Errorf("%w: unexpected character data outside root element", ErrSVGParse)
				}
				continue
			}
			top := &stack[len(stack)-1]
			if top.inText && !top.inDefs && !top.inClipPath {
				s := string(t)
				for _, r := range s {
					if totalRunes >= maxRenderedRunes {
						break
					}
					top.textBuf.WriteRune(r)
					totalRunes++
				}
			} else if !top.skipSubtree {
				if err := enc.EncodeToken(t.Copy()); err != nil {
					return nil, fmt.Errorf("%w: %v", ErrSVGParse, err)
				}
			}

		case xml.EndElement:
			if len(stack) == 0 {
				return nil, fmt.Errorf("%w: unexpected closing tag </%s>", ErrSVGParse, t.Name.Local)
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				rootClosed = true
			}

			if top.inText && (top.name == "text" || top.name == "tspan") && !top.inDefs && !top.inClipPath {
				content := top.textBuf.String()
				if content != "" {
					result.textNodes = append(result.textNodes, svgTextNode{
						x:          top.textX,
						y:          top.textY,
						text:       content,
						style:      top.style,
						clipPathID: top.style.clipPathID,
					})
				}
			}

			if !top.skipSubtree {
				if err := enc.EncodeToken(t); err != nil {
					return nil, fmt.Errorf("%w: %v", ErrSVGParse, err)
				}
			}
		}
	}

	if !rootSeen {
		return nil, fmt.Errorf("%w: no root <svg> element found", ErrSVGParse)
	}
	if err := enc.Flush(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSVGParse, err)
	}
	result.sanitized = cleanBuf.Bytes()
	return result, nil
}

func isXMLWhitespaceOnly(data []byte) bool {
	for _, b := range data {
		if b != ' ' && b != '\t' && b != '\r' && b != '\n' {
			return false
		}
	}
	return true
}

func checkDuplicateAttrs(attrs []xml.Attr) error {
	if len(attrs) < 2 {
		return nil
	}
	seen := make(map[string]struct{}, len(attrs))
	for _, a := range attrs {
		key := a.Name.Space + "\x00" + a.Name.Local
		if _, dup := seen[key]; dup {
			return fmt.Errorf("%w: duplicate attribute %q", ErrSVGParse, a.Name.Local)
		}
		seen[key] = struct{}{}
	}
	return nil
}

// stripHrefAttrs removes external href / xlink:href attributes on elements
// that could reference external resources while preserving internal #fragment
// references (e.g. <use href="#id"> or <linearGradient href="#grad">).
func stripHrefAttrs(se xml.StartElement) xml.StartElement {
	if len(se.Attr) == 0 {
		return se
	}
	out := make([]xml.Attr, 0, len(se.Attr))
	for _, a := range se.Attr {
		if strings.EqualFold(a.Name.Local, "href") {
			val := strings.TrimSpace(a.Value)
			if !strings.HasPrefix(val, "#") {
				continue
			}
		}
		out = append(out, a)
	}
	se.Attr = out
	return se
}

func parseRootSVGDimensions(attrs []xml.Attr) (int, int, [4]float64, bool, error) {
	var vb [4]float64
	hasVB := false
	var wVal, hVal float64
	hasW, hasH := false, false

	for _, a := range attrs {
		switch a.Name.Local {
		case "viewBox":
			vals := parseFloatList(a.Value)
			if len(vals) != 4 {
				return 0, 0, vb, false, fmt.Errorf("%w: invalid viewBox %q", ErrSVGParse, a.Value)
			}
			copy(vb[:], vals)
			hasVB = true
		case "width":
			v, ok := parseAbsoluteSVGLength(a.Value)
			if !ok {
				return 0, 0, vb, false, ErrInvalidDimensions
			}
			wVal = v
			hasW = true
		case "height":
			v, ok := parseAbsoluteSVGLength(a.Value)
			if !ok {
				return 0, 0, vb, false, ErrInvalidDimensions
			}
			hVal = v
			hasH = true
		}
	}

	if hasW && wVal <= 0 {
		return 0, 0, vb, hasVB, ErrInvalidDimensions
	}
	if hasH && hVal <= 0 {
		return 0, 0, vb, hasVB, ErrInvalidDimensions
	}
	if hasVB && (vb[2] <= 0 || vb[3] <= 0) {
		return 0, 0, vb, hasVB, ErrInvalidDimensions
	}

	var fw, fh float64
	switch {
	case hasW && hasH:
		fw, fh = wVal, hVal
	case hasVB:
		fw, fh = vb[2], vb[3]
	default:
		return 0, 0, vb, hasVB, ErrInvalidDimensions
	}

	if math.IsNaN(fw) || math.IsInf(fw, 0) || math.IsNaN(fh) || math.IsInf(fh, 0) || fw <= 0 || fh <= 0 {
		return 0, 0, vb, hasVB, ErrInvalidDimensions
	}
	// Guard against int overflow before converting float64 to int.
	if fw > float64(math.MaxInt32) || fh > float64(math.MaxInt32) {
		return 0, 0, vb, hasVB, ErrDimensionsTooLarge
	}
	iw := int(math.Ceil(fw))
	ih := int(math.Ceil(fh))
	if iw <= 0 || ih <= 0 {
		return 0, 0, vb, hasVB, ErrInvalidDimensions
	}
	return iw, ih, vb, hasVB, nil
}

func parseNestedSVGViewport(attrs []xml.Attr, parentW, parentH float64) (x, y, vw, vh float64, vb [4]float64, hasVB bool) {
	vw, vh = parentW, parentH
	for _, a := range attrs {
		switch a.Name.Local {
		case "x":
			if v, ok := parseSVGLength(a.Value, parentW); ok {
				x = v
			}
		case "y":
			if v, ok := parseSVGLength(a.Value, parentH); ok {
				y = v
			}
		case "width":
			if v, ok := parseSVGLength(a.Value, parentW); ok {
				vw = v
			}
		case "height":
			if v, ok := parseSVGLength(a.Value, parentH); ok {
				vh = v
			}
		case "viewBox":
			vals := parseFloatList(a.Value)
			if len(vals) == 4 {
				copy(vb[:], vals)
				hasVB = true
			}
		}
	}
	return
}

func parseClipRect(attrs []xml.Attr, viewW, viewH float64, m rasterx.Matrix2D) svgClipRect {
	var x, y, w, h float64
	for _, a := range attrs {
		switch a.Name.Local {
		case "x":
			x, _ = parseSVGLength(a.Value, viewW)
		case "y":
			y, _ = parseSVGLength(a.Value, viewH)
		case "width":
			w, _ = parseSVGLength(a.Value, viewW)
		case "height":
			h, _ = parseSVGLength(a.Value, viewH)
		}
	}
	if w <= 0 || h <= 0 {
		return svgClipRect{}
	}
	x0, y0 := m.Transform(x, y)
	x1, y1 := m.Transform(x+w, y+h)
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	if y1 < y0 {
		y0, y1 = y1, y0
	}
	return svgClipRect{x: x0, y: y0, w: x1 - x0, h: y1 - y0, hasRect: true}
}

func applyPresentationAttrs(st *svgTextStyle, attrs []xml.Attr, viewW, viewH float64) {
	applyKV := func(k, v string) {
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		switch k {
		case "font-family":
			if v != "" {
				st.fontFamily = v
			}
		case "font-size":
			if sz, ok := parseSVGLength(v, viewH); ok && sz > 0 {
				st.fontSize = sz
			}
		case "font-weight":
			if w, ok := parseFontWeight(v); ok {
				st.fontWeight = w
			}
		case "fill":
			if strings.EqualFold(v, "none") {
				st.hasFill = false
			} else if c, err := oksvg.ParseSVGColor(v); err == nil && c != nil {
				st.fill = color.NRGBAModel.Convert(c).(color.NRGBA)
				st.hasFill = true
			}
		case "fill-opacity":
			if op, err := strconv.ParseFloat(v, 64); err == nil && !math.IsNaN(op) {
				st.fillOpacity = clamp01(op)
			}
		case "opacity":
			if op, err := strconv.ParseFloat(v, 64); err == nil && !math.IsNaN(op) {
				st.opacity *= clamp01(op)
			}
		case "text-anchor":
			switch strings.ToLower(v) {
			case "start", "middle", "end":
				st.textAnchor = strings.ToLower(v)
			}
		case "clip-path":
			if id := parseURLFragment(v); id != "" {
				st.clipPathID = id
			}
		case "transform":
			if tm, ok := parseSVGTransform(v); ok {
				st.transform = st.transform.Mult(tm)
			}
		}
	}

	// Apply presentation attributes first, then inline style="..." (higher specificity).
	var styleAttr string
	for _, a := range attrs {
		if strings.EqualFold(a.Name.Local, "style") {
			styleAttr = a.Value
			continue
		}
		applyKV(a.Name.Local, a.Value)
	}
	if styleAttr != "" {
		for _, decl := range strings.Split(styleAttr, ";") {
			idx := strings.IndexByte(decl, ':')
			if idx <= 0 {
				continue
			}
			applyKV(decl[:idx], decl[idx+1:])
		}
	}
}

func drawTextNodes(dst *image.RGBA, db *fontDB, nodes []svgTextNode, clips map[string]svgClipRect) {
	fullBounds := dst.Bounds()

	for _, node := range nodes {
		if !node.style.hasFill || node.text == "" {
			continue
		}
		sfntFont := db.resolve(node.style.fontFamily, node.style.fontWeight)
		if sfntFont == nil {
			continue
		}

		// Compute effective scale from the active transform matrix.
		_, _, sx, sy := transformScale(node.style.transform)
		scale := (sx + sy) / 2
		if scale <= 0 {
			continue
		}
		pxSize := node.style.fontSize * scale
		if pxSize <= 0 || math.IsNaN(pxSize) || math.IsInf(pxSize, 0) {
			continue
		}
		if pxSize > maxFontSizePx {
			pxSize = maxFontSizePx
		}

		face, err := opentype.NewFace(sfntFont, &opentype.FaceOptions{
			Size:    pxSize,
			DPI:     72,
			Hinting: font.HintingNone,
		})
		if err != nil {
			continue
		}

		px, py := node.style.transform.Transform(node.x, node.y)

		target := dst
		if node.clipPathID != "" {
			if clip, ok := clips[node.clipPathID]; ok && clip.hasRect {
				cr := image.Rect(
					int(math.Floor(clip.x)),
					int(math.Floor(clip.y)),
					int(math.Ceil(clip.x+clip.w)),
					int(math.Ceil(clip.y+clip.h)),
				).Intersect(fullBounds)
				if cr.Empty() {
					_ = face.Close()
					continue
				}
				target = dst.SubImage(cr).(*image.RGBA)
			}
		}

		fillColor := node.style.fill
		alpha := float64(fillColor.A) * clamp01(node.style.opacity*node.style.fillOpacity)
		fillColor.A = uint8(math.Round(alpha))
		if fillColor.A == 0 {
			_ = face.Close()
			continue
		}

		drawer := &font.Drawer{
			Dst:  target,
			Src:  image.NewUniform(fillColor),
			Face: face,
		}

		adv := drawer.MeasureString(node.text)
		dotX := fixed.Int26_6(math.Round(px * 64))
		dotY := fixed.Int26_6(math.Round(py * 64))
		switch node.style.textAnchor {
		case "middle":
			dotX -= adv / 2
		case "end":
			dotX -= adv
		}
		drawer.Dot = fixed.Point26_6{X: dotX, Y: dotY}
		drawer.DrawString(node.text)
		_ = face.Close()
	}
}

func transformScale(m rasterx.Matrix2D) (tx, ty, sx, sy float64) {
	x0, y0 := m.Transform(0, 0)
	x1, y1 := m.Transform(1, 0)
	x2, y2 := m.Transform(0, 1)
	return x0, y0, math.Hypot(x1-x0, y1-y0), math.Hypot(x2-x0, y2-y0)
}

func attrValue(attrs []xml.Attr, name string) string {
	for _, a := range attrs {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func parseAbsoluteSVGLength(raw string) (float64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasSuffix(s, "%") {
		return 0, false
	}
	s = strings.TrimSuffix(s, "px")
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func parseSVGLength(raw string, ref float64) (float64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	if strings.HasSuffix(s, "%") {
		v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return ref * v / 100.0, true
	}
	s = strings.TrimSuffix(s, "px")
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func parseFloatList(raw string) []float64 {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	out := make([]float64, 0, len(fields))
	for _, f := range fields {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil
		}
		out = append(out, v)
	}
	return out
}

func parseFontWeight(raw string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "normal":
		return 400, true
	case "bold":
		return 700, true
	case "lighter":
		return 300, true
	case "bolder":
		return 700, true
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 1 || v > 1000 {
		return 0, false
	}
	return v, true
}

func parseURLFragment(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "url(") || !strings.HasSuffix(s, ")") {
		return ""
	}
	inner := strings.TrimSpace(s[4 : len(s)-1])
	inner = strings.Trim(inner, `"'`)
	if !strings.HasPrefix(inner, "#") {
		return ""
	}
	return inner[1:]
}

func parseSVGTransform(raw string) (rasterx.Matrix2D, bool) {
	m := rasterx.Identity
	s := strings.TrimSpace(raw)
	applied := false
	for len(s) > 0 {
		open := strings.IndexByte(s, '(')
		if open <= 0 {
			break
		}
		closeIdx := strings.IndexByte(s[open+1:], ')')
		if closeIdx < 0 {
			break
		}
		fn := strings.ToLower(strings.TrimSpace(s[:open]))
		args := parseFloatList(s[open+1 : open+1+closeIdx])
		s = strings.TrimSpace(s[open+1+closeIdx+1:])
		s = strings.TrimLeft(s, ", ")

		switch fn {
		case "translate":
			if len(args) == 1 {
				m = m.Translate(args[0], 0)
				applied = true
			} else if len(args) >= 2 {
				m = m.Translate(args[0], args[1])
				applied = true
			}
		case "scale":
			if len(args) == 1 {
				m = m.Scale(args[0], args[0])
				applied = true
			} else if len(args) >= 2 {
				m = m.Scale(args[0], args[1])
				applied = true
			}
		case "matrix":
			if len(args) == 6 {
				m = m.Mult(rasterx.Matrix2D{
					A: args[0], B: args[1],
					C: args[2], D: args[3],
					E: args[4], F: args[5],
				})
				applied = true
			}
		}
	}
	return m, applied
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
