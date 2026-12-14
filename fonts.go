package ogimage

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/image/font/sfnt"
)

const bundledFamily = "Open Sans"

//go:embed assets/fonts/OpenSans-Regular.ttf
var openSansRegularTTF []byte

//go:embed assets/fonts/OpenSans-Bold.ttf
var openSansBoldTTF []byte

type fontFace struct {
	family      string
	familyLower string
	weight      int
	italic      bool
	font        *sfnt.Font
}

type fontDB struct {
	faces     []fontFace
	sansSerif string
	serif     string
	monospace string
}

var (
	bundledFontsOnce sync.Once
	bundledFontsDB   *fontDB
)

func bundledFontDB() *fontDB {
	bundledFontsOnce.Do(func() {
		db := &fontDB{
			sansSerif: bundledFamily,
			serif:     bundledFamily,
			monospace: bundledFamily,
		}
		for _, raw := range [][]byte{openSansRegularTTF, openSansBoldTTF} {
			faces, err := parseFontBytes(raw)
			if err != nil {
				panic("ogimage: failed to parse bundled Open Sans font: " + err.Error())
			}
			db.faces = append(db.faces, faces...)
		}
		bundledFontsDB = db
	})
	return bundledFontsDB
}

func (db *fontDB) clone() *fontDB {
	if db == nil {
		return &fontDB{}
	}
	faces := make([]fontFace, len(db.faces))
	copy(faces, db.faces)
	return &fontDB{
		faces:     faces,
		sansSerif: db.sansSerif,
		serif:     db.serif,
		monospace: db.monospace,
	}
}

func (db *fontDB) len() int {
	if db == nil {
		return 0
	}
	return len(db.faces)
}

func (db *fontDB) firstFamily() string {
	if db == nil {
		return ""
	}
	for _, f := range db.faces {
		if f.family != "" {
			return f.family
		}
	}
	return ""
}

// resolve selects the best matching parsed *sfnt.Font for an SVG font-family
// list and CSS numeric weight (100..900). Returns nil if no fonts are loaded.
func (db *fontDB) resolve(familyList string, weight int) *sfnt.Font {
	if db == nil || len(db.faces) == 0 {
		return nil
	}
	if weight <= 0 {
		weight = 400
	}

	candidates := parseFontFamilyList(familyList)
	if len(candidates) == 0 {
		candidates = []string{"sans-serif"}
	}

	for _, name := range candidates {
		lower := strings.ToLower(name)
		switch lower {
		case "sans-serif":
			lower = strings.ToLower(db.sansSerif)
		case "serif":
			lower = strings.ToLower(db.serif)
		case "monospace":
			lower = strings.ToLower(db.monospace)
		}
		if lower == "" {
			continue
		}
		if f := db.matchFamily(lower, weight); f != nil {
			return f
		}
	}

	// Fall back to the configured sans-serif family, then any loaded face.
	if db.sansSerif != "" {
		if f := db.matchFamily(strings.ToLower(db.sansSerif), weight); f != nil {
			return f
		}
	}
	return db.bestWeight(db.faces, weight)
}

func (db *fontDB) matchFamily(lowerFamily string, weight int) *sfnt.Font {
	var matched []fontFace
	for _, f := range db.faces {
		if f.familyLower == lowerFamily {
			matched = append(matched, f)
		}
	}
	if len(matched) == 0 {
		return nil
	}
	return db.bestWeight(matched, weight)
}

func (db *fontDB) bestWeight(faces []fontFace, targetWeight int) *sfnt.Font {
	if len(faces) == 0 {
		return nil
	}
	best := faces[0]
	bestScore := weightScore(best, targetWeight)
	for _, f := range faces[1:] {
		if sc := weightScore(f, targetWeight); sc < bestScore {
			best = f
			bestScore = sc
		}
	}
	return best.font
}

func weightScore(f fontFace, target int) int {
	diff := f.weight - target
	if diff < 0 {
		diff = -diff
	}
	// Prefer non-italic faces when weight distance ties.
	score := diff * 2
	if f.italic {
		score++
	}
	return score
}

func parseFontFamilyList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, `"'`)
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseFontBytes(data []byte) ([]fontFace, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty font data", ErrInvalidFontData)
	}
	if len(data) > MaxFontBytes {
		return nil, fmt.Errorf("%w: font exceeds %d bytes", ErrFontTooLarge, MaxFontBytes)
	}
	// Copy data because sfnt.Parse retains references to its input slice.
	owned := make([]byte, len(data))
	copy(owned, data)

	if f, err := sfnt.Parse(owned); err == nil {
		face := buildFontFace(f, owned, 0)
		return []fontFace{face}, nil
	}

	// Check TTC header face count before sfnt.ParseCollection, which rejects
	// collections with >256 faces with a generic format error.
	if len(owned) >= 12 && string(owned[0:4]) == "ttcf" {
		if numFonts := binary.BigEndian.Uint32(owned[8:12]); numFonts > MaxFonts {
			return nil, fmt.Errorf("%w: font collection contains %d faces, limit is %d", ErrFontTooLarge, numFonts, MaxFonts)
		}
	}

	col, err := sfnt.ParseCollection(owned)
	if err != nil || col.NumFonts() == 0 {
		return nil, fmt.Errorf("%w: invalid TrueType/OpenType font", ErrInvalidFontData)
	}
	n := col.NumFonts()
	if n > MaxFonts {
		return nil, fmt.Errorf("%w: font collection contains %d faces, limit is %d", ErrFontTooLarge, n, MaxFonts)
	}
	faces := make([]fontFace, 0, n)
	for i := range n {
		f, err := col.Font(i)
		if err != nil {
			continue
		}
		faces = append(faces, buildFontFace(f, owned, i))
	}
	if len(faces) == 0 {
		return nil, fmt.Errorf("%w: collection contains no readable faces", ErrInvalidFontData)
	}
	return faces, nil
}

func buildFontFace(f *sfnt.Font, raw []byte, faceIndex int) fontFace {
	var buf sfnt.Buffer
	family, _ := f.Name(&buf, sfnt.NameIDFamily)
	if family == "" {
		family, _ = f.Name(&buf, sfnt.NameIDTypographicFamily)
	}
	if family == "" {
		family, _ = f.Name(&buf, sfnt.NameIDFull)
	}
	subfamily, _ := f.Name(&buf, sfnt.NameIDSubfamily)
	weight, italic := extractWeightAndItalic(raw, faceIndex, subfamily)
	return fontFace{
		family:      family,
		familyLower: strings.ToLower(family),
		weight:      weight,
		italic:      italic,
		font:        f,
	}
}

// extractWeightAndItalic reads usWeightClass and fsSelection from the font's
// OS/2 table when present, falling back to subfamily name heuristics.
func extractWeightAndItalic(raw []byte, faceIndex int, subfamily string) (int, bool) {
	if w, it, ok := parseOS2Weight(raw, faceIndex); ok {
		return w, it
	}
	lower := strings.ToLower(subfamily)
	italic := strings.Contains(lower, "italic") || strings.Contains(lower, "oblique")
	switch {
	case strings.Contains(lower, "thin") || strings.Contains(lower, "hairline"):
		return 100, italic
	case strings.Contains(lower, "extralight") || strings.Contains(lower, "ultralight"):
		return 200, italic
	case strings.Contains(lower, "light"):
		return 300, italic
	case strings.Contains(lower, "medium"):
		return 500, italic
	case strings.Contains(lower, "semibold") || strings.Contains(lower, "demibold"):
		return 600, italic
	case strings.Contains(lower, "extrabold") || strings.Contains(lower, "ultrabold"):
		return 800, italic
	case strings.Contains(lower, "black") || strings.Contains(lower, "heavy"):
		return 900, italic
	case strings.Contains(lower, "bold"):
		return 700, italic
	default:
		return 400, italic
	}
}

func parseOS2Weight(raw []byte, faceIndex int) (int, bool, bool) {
	offset := 0
	if len(raw) >= 12 && string(raw[0:4]) == "ttcf" {
		numFonts := int(binary.BigEndian.Uint32(raw[8:12]))
		if faceIndex < 0 || faceIndex >= numFonts || len(raw) < 12+4*(faceIndex+1) {
			return 0, false, false
		}
		offset = int(binary.BigEndian.Uint32(raw[12+4*faceIndex : 16+4*faceIndex]))
	}
	if offset < 0 || offset+12 > len(raw) {
		return 0, false, false
	}
	numTables := int(binary.BigEndian.Uint16(raw[offset+4 : offset+6]))
	tableDirEnd := offset + 12 + numTables*16
	if numTables <= 0 || tableDirEnd > len(raw) {
		return 0, false, false
	}
	for i := range numTables {
		rec := offset + 12 + i*16
		if string(raw[rec:rec+4]) != "OS/2" {
			continue
		}
		tOff := int(binary.BigEndian.Uint32(raw[rec+8 : rec+12]))
		tLen := int(binary.BigEndian.Uint32(raw[rec+12 : rec+16]))
		if tLen < 64 || tOff < 0 || tOff+64 > len(raw) {
			return 0, false, false
		}
		weight := int(binary.BigEndian.Uint16(raw[tOff+4 : tOff+6]))
		fsSelection := binary.BigEndian.Uint16(raw[tOff+62 : tOff+64])
		if weight < 1 || weight > 1000 {
			return 0, false, false
		}
		italic := (fsSelection & 0x0001) != 0
		return weight, italic, true
	}
	return 0, false, false
}

func loadSystemFonts(db *fontDB) {
	dirs := systemFontDirs()
	for _, dir := range dirs {
		if len(db.faces) >= MaxFonts {
			return
		}
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if len(db.faces) >= MaxFonts {
				return fs.SkipAll
			}
			if d.IsDir() || d.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(d.Name()))
			if ext != ".ttf" && ext != ".otf" {
				return nil
			}
			data, err := readBoundedFontFile(path)
			if err != nil {
				return nil
			}
			faces, err := parseFontBytes(data)
			if err != nil {
				return nil
			}
			for _, f := range faces {
				if len(db.faces) >= MaxFonts {
					return fs.SkipAll
				}
				db.faces = append(db.faces, f)
			}
			return nil
		})
	}
}

func readBoundedFontFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFontBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > MaxFontBytes {
		return nil, ErrFontTooLarge
	}
	return data, nil
}

func systemFontDirs() []string {
	switch runtime.GOOS {
	case "darwin":
		dirs := []string{"/System/Library/Fonts", "/Library/Fonts"}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			dirs = append(dirs, filepath.Join(home, "Library", "Fonts"))
		}
		return dirs
	case "windows":
		windir := os.Getenv("WINDIR")
		if windir == "" {
			windir = `C:\Windows`
		}
		return []string{filepath.Join(windir, "Fonts")}
	default:
		dirs := []string{"/usr/share/fonts", "/usr/local/share/fonts"}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			dirs = append(dirs, filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts"))
		}
		return dirs
	}
}
