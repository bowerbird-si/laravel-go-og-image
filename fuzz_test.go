package ogimage

import "testing"

func FuzzEscapeXML(f *testing.F) {
	f.Add("")
	f.Add("<script>&\"'\x00\x0b\ufffe")
	f.Add("Release notes — v0.1.0")
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}
		out := EscapeXML(input)
		for _, r := range out {
			if !isXMLChar(r) {
				t.Fatalf("EscapeXML produced forbidden XML char U+%04X", r)
			}
		}
	})
}

func FuzzRasterizeSVG(f *testing.F) {
	f.Add(testBlueSVG)
	f.Add(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16"><text x="4" y="12">Hi</text></svg>`)
	f.Add(`<svg`)
	f.Add(`<!DOCTYPE svg><svg width="1" height="1"/>`)
	r, err := NewRenderer(WithMaxDimensions(128, 128))
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, svg string) {
		if len(svg) > 8192 {
			return
		}
		_, _ = r.RasterizeSVG(svg)
	})
}

func FuzzWithFontData(f *testing.F) {
	f.Add([]byte("not a font"))
	f.Add([]byte("ttcf\x00\x01\x00\x00\x00\x00\x00\x01"))
	f.Add(openSansRegularTTF)
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 512*1024 {
			return
		}
		_, _ = NewRenderer(WithoutBundledFonts(), WithFontData(data))
	})
}
