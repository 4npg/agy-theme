package render

import (
	"image"
	"math"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// DefaultFontPaths returns the ordered monospace TTF candidates tried before falling back
// to the built-in bitmap glyph rasterizer.
func DefaultFontPaths() []string {
	return []string{
		`C:\Windows\Fonts\FiraCodeNerdFontMono-Regular.ttf`,
		`C:\Windows\Fonts\CascadiaMono.ttf`,
		`C:\Windows\Fonts\consola.ttf`,
		`/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf`,
		`/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf`,
		`/usr/share/fonts/TTF/DejaVuSansMono.ttf`,
		`/System/Library/Fonts/Supplemental/Courier New.ttf`,
		`/Library/Fonts/SF-Mono-Regular.otf`,
	}
}

// GlyphAtlas rasterizes and caches (aw x ah) single-channel alpha masks for runes.
// It prefers a monospace TrueType font via golang.org/x/image/font/opentype and falls back
// transparently to a built-in bitmap rasterizer when no TTF is present or a rune is missing.
type GlyphAtlas struct {
	aw       int
	ah       int
	sfntFont *opentype.Font
	face     font.Face
	cache    map[rune][]uint8
}

// NewGlyphAtlas loads the first readable TTF from fontPaths, or initializes a pure bitmap atlas
// if fontPaths is empty or none of the files can be parsed.
func NewGlyphAtlas(aw, ah int, fontPaths []string) *GlyphAtlas {
	if aw < 1 {
		aw = 1
	}
	if ah < 1 {
		ah = 1
	}
	atlas := &GlyphAtlas{
		aw:    aw,
		ah:    ah,
		cache: make(map[rune][]uint8, 32),
	}

	fontSize := math.Max(6, math.Round(float64(ah)*0.78))
	for _, fp := range fontPaths {
		if fp == "" {
			continue
		}
		data, err := os.ReadFile(fp)
		if err != nil {
			continue
		}
		f, err := opentype.Parse(data)
		if err != nil {
			continue
		}
		face, err := opentype.NewFace(f, &opentype.FaceOptions{
			Size:    fontSize,
			DPI:     72,
			Hinting: font.HintingFull,
		})
		if err != nil {
			continue
		}
		atlas.sfntFont = f
		atlas.face = face
		break
	}
	return atlas
}

// Close releases underlying font face resources, if any.
func (a *GlyphAtlas) Close() {
	if a.face != nil {
		_ = a.face.Close()
		a.face = nil
	}
}

// UsingTTF reports whether a TrueType/OpenType font face was loaded.
func (a *GlyphAtlas) UsingTTF() bool {
	return a.face != nil
}

// Rasterize returns a cached aw*ah alpha mask (0..255) for ch.
func (a *GlyphAtlas) Rasterize(ch rune) []uint8 {
	if mask, ok := a.cache[ch]; ok {
		return mask
	}
	mask := make([]uint8, a.aw*a.ah)
	if ch == ' ' || ch == 0 {
		a.cache[ch] = mask
		return mask
	}

	// Render geometric block elements and braille patterns directly for razor-sharp edges
	// if TTF lacks the glyph, or attempt TTF first when available.
	if a.face != nil && a.sfntFont != nil {
		var buf sfnt.Buffer
		if idx, err := a.sfntFont.GlyphIndex(&buf, ch); err == nil && idx != 0 {
			if ttfMask, ok := a.rasterizeTTF(ch); ok {
				a.cache[ch] = ttfMask
				return ttfMask
			}
		}
	}

	a.rasterizeBitmap(ch, mask)
	a.cache[ch] = mask
	return mask
}

func (a *GlyphAtlas) rasterizeTTF(ch rune) ([]uint8, bool) {
	alphaImg := image.NewAlpha(image.Rect(0, 0, a.aw, a.ah))
	m := a.face.Metrics()
	ascent := float64(m.Ascent) / 64.0
	descent := float64(m.Descent) / 64.0
	baselineY := float64(a.ah)*0.52 + (ascent-descent)/2.0

	bounds, adv, ok := a.face.GlyphBounds(ch)
	if !ok {
		return nil, false
	}
	advPx := float64(adv) / 64.0
	dotX := (float64(a.aw) - advPx) / 2.0
	// If ink bounds exceed cell width slightly, center by ink bounds instead.
	inkMinX := float64(bounds.Min.X) / 64.0
	inkMaxX := float64(bounds.Max.X) / 64.0
	if dotX+inkMinX < 0 || dotX+inkMaxX > float64(a.aw) {
		dotX = (float64(a.aw)-(inkMaxX-inkMinX))/2.0 - inkMinX
	}

	d := font.Drawer{
		Dst:  alphaImg,
		Src:  image.Opaque,
		Face: a.face,
		Dot: fixed.Point26_6{
			X: fixed.Int26_6(math.Round(dotX * 64)),
			Y: fixed.Int26_6(math.Round(baselineY * 64)),
		},
	}
	d.DrawString(string(ch))

	nonZero := false
	for _, v := range alphaImg.Pix {
		if v > 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		return nil, false
	}
	return alphaImg.Pix, true
}

// 5x7 crisp bitmap font covering all ASCII, special, and katakana glyphs in scenes.
// Each entry has 7 rows; bits 4..0 correspond to columns 0..4.
var bitmap5x7 = map[rune][7]uint8{
	'.':  {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00100, 0b00100},
	':':  {0b00000, 0b00100, 0b00100, 0b00000, 0b00100, 0b00100, 0b00000},
	'-':  {0b00000, 0b00000, 0b00000, 0b01110, 0b00000, 0b00000, 0b00000},
	'=':  {0b00000, 0b00000, 0b11111, 0b00000, 0b11111, 0b00000, 0b00000},
	'+':  {0b00000, 0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0b00000},
	'*':  {0b00000, 0b10101, 0b01110, 0b11111, 0b01110, 0b10101, 0b00000},
	't':  {0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0b00101, 0b00010},
	'x':  {0b00000, 0b00000, 0b10001, 0b01010, 0b00100, 0b01010, 0b10001},
	'%':  {0b11001, 0b11010, 0b00010, 0b00100, 0b01000, 0b01011, 0b10011},
	'S':  {0b01111, 0b10000, 0b10000, 0b01110, 0b00001, 0b00001, 0b11110},
	'#':  {0b01010, 0b01010, 0b11111, 0b01010, 0b11111, 0b01010, 0b01010},
	'v':  {0b00000, 0b00000, 0b10001, 0b10001, 0b01010, 0b01010, 0b00100},
	'^':  {0b00100, 0b01010, 0b10001, 0b00000, 0b00000, 0b00000, 0b00000},
	'~':  {0b00000, 0b00000, 0b01001, 0b10110, 0b00000, 0b00000, 0b00000},
	'o':  {0b00000, 0b00000, 0b01110, 0b10001, 0b10001, 0b10001, 0b01110},
	'|':  {0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100},
	'/':  {0b00001, 0b00010, 0b00010, 0b00100, 0b01000, 0b01000, 0b10000},
	'\\': {0b10000, 0b01000, 0b01000, 0b00100, 0b00010, 0b00010, 0b00001},
	'@':  {0b01110, 0b10001, 0b10111, 0b10101, 0b10111, 0b10000, 0b01110},
	'\'': {0b00100, 0b00100, 0b01000, 0b00000, 0b00000, 0b00000, 0b00000},
	',':  {0b00000, 0b00000, 0b00000, 0b00000, 0b00100, 0b00100, 0b01000},
	'z':  {0b00000, 0b00000, 0b11111, 0b00010, 0b00100, 0b01000, 0b11111},
	'Z':  {0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b10000, 0b11111},
	'·':  {0b00000, 0b00000, 0b00000, 0b00100, 0b00000, 0b00000, 0b00000},
	'∙':  {0b00000, 0b00000, 0b01100, 0b01100, 0b00000, 0b00000, 0b00000},
	'｡':  {0b00000, 0b00000, 0b00000, 0b00000, 0b01110, 0b01010, 0b01110},
	'･':  {0b00000, 0b00000, 0b00100, 0b01110, 0b00100, 0b00000, 0b00000},
	'ｰ':  {0b00000, 0b00000, 0b00000, 0b11111, 0b00000, 0b00000, 0b00000},
	'ﾅ':  {0b00100, 0b11111, 0b00100, 0b00100, 0b00100, 0b01000, 0b10000},
	'ﾓ':  {0b01110, 0b00100, 0b11111, 0b00100, 0b00100, 0b00101, 0b00011},
	'ﾐ':  {0b11100, 0b00010, 0b01110, 0b00001, 0b00000, 0b11110, 0b00001},
	'ｼ':  {0b10000, 0b01001, 0b10001, 0b00010, 0b00100, 0b01000, 0b10000},
}

var fallbackDiamond = [7]uint8{
	0b00000,
	0b00100,
	0b01110,
	0b11111,
	0b01110,
	0b00100,
	0b00000,
}

func (a *GlyphAtlas) rasterizeBitmap(ch rune, mask []uint8) {
	w, h := a.aw, a.ah

	// Unicode Braille Patterns (U+2800..U+28FF).
	if ch >= 0x2800 && ch <= 0x28FF {
		bits := uint32(ch - 0x2800)
		if bits == 0 {
			return
		}
		// Dot mapping: bit -> (col 0..1, row 0..3)
		dotCoords := [8][2]int{
			{0, 0}, {0, 1}, {0, 2}, {1, 0},
			{1, 1}, {1, 2}, {0, 3}, {1, 3},
		}
		for bit := 0; bit < 8; bit++ {
			if (bits & (1 << bit)) == 0 {
				continue
			}
			dc := dotCoords[bit][0]
			dr := dotCoords[bit][1]
			x0 := (dc*w)/2 + 1
			x1 := ((dc + 1) * w) / 2
			y0 := (dr*h)/4 + 1
			y1 := ((dr + 1) * h) / 4
			if x1 <= x0 {
				x0 = (dc * w) / 2
				x1 = x0 + 1
			}
			if y1 <= y0 {
				y0 = (dr * h) / 4
				y1 = y0 + 1
			}
			for y := y0; y < y1 && y < h; y++ {
				for x := x0; x < x1 && x < w; x++ {
					mask[y*w+x] = 255
				}
			}
		}
		return
	}

	// Unicode Block Elements & Shade characters.
	switch ch {
	case '█':
		fillMaskRect(mask, w, h, 0, 0, w, h, 255)
		return
	case '▀':
		fillMaskRect(mask, w, h, 0, 0, w, (h+1)/2, 255)
		return
	case '▄':
		fillMaskRect(mask, w, h, 0, h/2, w, h, 255)
		return
	case '▌':
		fillMaskRect(mask, w, h, 0, 0, (w+1)/2, h, 255)
		return
	case '▐':
		fillMaskRect(mask, w, h, w/2, 0, w, h, 255)
		return
	case '▊':
		fillMaskRect(mask, w, h, 0, 0, maxInt(1, (w*3)/4), h, 255)
		return
	case '▉':
		fillMaskRect(mask, w, h, 0, 0, maxInt(1, (w*7)/8), h, 255)
		return
	case '░':
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if (x+y)%2 == 0 && y%2 == 0 {
					mask[y*w+x] = 192
				}
			}
		}
		return
	case '▒':
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if (x+y)%2 == 0 {
					mask[y*w+x] = 224
				}
			}
		}
		return
	case '▓':
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if !((x+y)%2 == 1 && y%2 == 1) {
					mask[y*w+x] = 240
				}
			}
		}
		return
	}

	// 5x7 bitmap scaled cleanly into the padded inner box of (aw x ah).
	rows, ok := bitmap5x7[ch]
	if !ok {
		rows = fallbackDiamond
	}

	padX := 1
	if w <= 5 {
		padX = 0
	}
	padY := maxInt(1, h/6)
	if h <= 7 {
		padY = 0
	}
	innerW := maxInt(1, w-2*padX)
	innerH := maxInt(1, h-2*padY)

	for py := 0; py < innerH; py++ {
		sy := (py * 7) / innerH
		if sy > 6 {
			sy = 6
		}
		rowBits := rows[sy]
		if rowBits == 0 {
			continue
		}
		dy := padY + py
		for px := 0; px < innerW; px++ {
			sx := (px * 5) / innerW
			if sx > 4 {
				sx = 4
			}
			if (rowBits & (1 << (4 - sx))) != 0 {
				mask[dy*w+padX+px] = 255
			}
		}
	}
}

func fillMaskRect(mask []uint8, w, h, x0, y0, x1, y1 int, val uint8) {
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > w {
		x1 = w
	}
	if y1 > h {
		y1 = h
	}
	for y := y0; y < y1; y++ {
		row := y * w
		for x := x0; x < x1; x++ {
			mask[row+x] = val
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
