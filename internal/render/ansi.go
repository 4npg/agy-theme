package render

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/scenes"
)

// BannerOptions configures TrueColor ANSI banner rendering.
type BannerOptions struct {
	ThemeID  string
	Width    int
	Rows     int
	Glyphs   string
	Animated bool
	BannerBg string  // "scene" (default) or "transparent"
	Energy   float64 // defaults to 0.2 when Animated is true and Energy <= 0
	NowMs    int64   // Unix timestamp in ms; 0 uses time.Now().UnixMilli()
}

type rgba8 [4]uint8

type gradStopRGBA struct {
	pos float64
	col rgba8
}

func hexNibble(b byte) (uint8, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

func hexByte(hi, lo byte) (uint8, bool) {
	h, ok1 := hexNibble(hi)
	l, ok2 := hexNibble(lo)
	if !ok1 || !ok2 {
		return 0, false
	}
	return (h << 4) | l, true
}

func parseHexRGBA(s string) rgba8 {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "#") {
		return rgba8{0, 0, 0, 255}
	}
	h := s[1:]
	switch len(h) {
	case 3:
		r, ok1 := hexNibble(h[0])
		g, ok2 := hexNibble(h[1])
		b, ok3 := hexNibble(h[2])
		if !ok1 || !ok2 || !ok3 {
			return rgba8{0, 0, 0, 255}
		}
		return rgba8{r * 17, g * 17, b * 17, 255}
	case 6:
		r, ok1 := hexByte(h[0], h[1])
		g, ok2 := hexByte(h[2], h[3])
		b, ok3 := hexByte(h[4], h[5])
		if !ok1 || !ok2 || !ok3 {
			return rgba8{0, 0, 0, 255}
		}
		return rgba8{r, g, b, 255}
	case 8:
		r, ok1 := hexByte(h[0], h[1])
		g, ok2 := hexByte(h[2], h[3])
		b, ok3 := hexByte(h[4], h[5])
		a, ok4 := hexByte(h[6], h[7])
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return rgba8{0, 0, 0, 255}
		}
		return rgba8{r, g, b, a}
	default:
		return rgba8{0, 0, 0, 255}
	}
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Floor(v + 0.5))
}

func blendOverOpaque(dst rgba8, src rgba8, alphaMul float64) rgba8 {
	a := (float64(src[3]) / 255.0) * alphaMul
	if a <= 0 {
		return dst
	}
	if a >= 1 {
		return rgba8{src[0], src[1], src[2], 255}
	}
	inv := 1.0 - a
	return rgba8{
		clampByte(float64(dst[0])*inv + float64(src[0])*a),
		clampByte(float64(dst[1])*inv + float64(src[1])*a),
		clampByte(float64(dst[2])*inv + float64(src[2])*a),
		255,
	}
}

func parseGradStops(stops []scenes.GradStop) []gradStopRGBA {
	if len(stops) == 0 {
		return nil
	}
	out := make([]gradStopRGBA, len(stops))
	sorted := true
	for i, s := range stops {
		out[i] = gradStopRGBA{pos: s.Pos, col: parseHexRGBA(s.Color)}
		if i > 0 && out[i].pos < out[i-1].pos {
			sorted = false
		}
	}
	if !sorted {
		sort.SliceStable(out, func(i, j int) bool { return out[i].pos < out[j].pos })
	}
	return out
}

func lerpStopsRGBA(stops []gradStopRGBA, t float64) rgba8 {
	if len(stops) == 0 {
		return rgba8{0, 0, 0, 255}
	}
	if t <= stops[0].pos {
		return stops[0].col
	}
	last := stops[len(stops)-1]
	if t >= last.pos {
		return last.col
	}
	for i := 0; i < len(stops)-1; i++ {
		s0 := stops[i]
		s1 := stops[i+1]
		if t >= s0.pos && t <= s1.pos {
			span := s1.pos - s0.pos
			if span < 1e-6 {
				span = 1e-6
			}
			u := (t - s0.pos) / span
			return rgba8{
				clampByte(float64(s0.col[0]) + float64(int(s1.col[0])-int(s0.col[0]))*u),
				clampByte(float64(s0.col[1]) + float64(int(s1.col[1])-int(s0.col[1]))*u),
				clampByte(float64(s0.col[2]) + float64(int(s1.col[2])-int(s0.col[2]))*u),
				clampByte(float64(s0.col[3]) + float64(int(s1.col[3])-int(s0.col[3]))*u),
			}
		}
	}
	return last.col
}

func evalFillStyle(style scenes.FillStyle, stops []gradStopRGBA, px, py float64) rgba8 {
	switch style.Kind {
	case scenes.Solid:
		return parseHexRGBA(style.Color)
	case scenes.LinearGrad:
		dx := style.X1 - style.X0
		dy := style.Y1 - style.Y0
		len2 := dx*dx + dy*dy
		var t float64
		if len2 > 1e-6 {
			t = ((px-style.X0)*dx + (py-style.Y0)*dy) / len2
		}
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		return lerpStopsRGBA(stops, t)
	case scenes.RadialGrad:
		dist := math.Hypot(px-style.X1, py-style.Y1)
		span := style.R1 - style.R0
		if span < 1e-6 {
			span = 1e-6
		}
		t := (dist - style.R0) / span
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		return lerpStopsRGBA(stops, t)
	default:
		return rgba8{0, 0, 0, 255}
	}
}

func pointInPolygon(poly []scenes.Point, x, y float64) bool {
	inside := false
	n := len(poly)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		xi, yi := poly[i].X, poly[i].Y
		xj, yj := poly[j].X, poly[j].Y
		if (yi > y) != (yj > y) {
			dy := yj - yi
			if dy == 0 {
				dy = 1e-9
			}
			if x < ((xj-xi)*(y-yi))/dy+xi {
				inside = !inside
			}
		}
	}
	return inside
}

func pickSampleRows(fullRows, targetRows int) []int {
	if targetRows <= 0 {
		return nil
	}
	if targetRows >= fullRows {
		out := make([]int, fullRows)
		for i := range out {
			out[i] = i
		}
		return out
	}
	if targetRows == 1 {
		return []int{int(math.Floor(float64(fullRows) * 0.55))}
	}
	start := math.Floor(float64(fullRows) * 0.16)
	end := math.Floor(float64(fullRows) * 0.86)
	out := make([]int, targetRows)
	for i := 0; i < targetRows; i++ {
		r := int(math.Floor(start+((end-start)*float64(i))/float64(targetRows-1)+0.5))
		if r < 0 {
			r = 0
		} else if r >= fullRows {
			r = fullRows - 1
		}
		out[i] = r
	}
	return out
}

// RenderAsciiBanner renders a TrueColor ANSI banner matching engine/ascii-ansi.mjs.
func RenderAsciiBanner(opts BannerOptions) []string {
	targetRows := opts.Rows
	if targetRows <= 0 {
		return []string{}
	}
	if targetRows > 8 {
		targetRows = 8
	}

	cols := opts.Width
	if cols <= 0 {
		cols = 100
	}
	if cols < 16 {
		cols = 16
	} else if cols > 240 {
		cols = 240
	}

	themePtr := catalog.GetTheme(opts.ThemeID)
	if themePtr == nil {
		themePtr = catalog.GetTheme("jelly")
	}
	var theme catalog.Theme
	if themePtr != nil {
		theme = *themePtr
	}

	glyphs := opts.Glyphs
	if glyphs == "" {
		glyphs = "ascii"
	}
	bannerBg := opts.BannerBg
	if bannerBg == "" {
		bannerBg = "scene"
	}

	fullRows := targetRows * 4
	if fullRows < 18 {
		fullRows = 18
	}
	const (
		aw = 9
		ah = 14
	)
	virtualW := cols * aw
	virtualH := fullRows * ah

	seconds := 4.0
	effEnergy := 0.0
	if opts.Animated {
		nowMs := opts.NowMs
		if nowMs == 0 {
			nowMs = time.Now().UnixMilli()
		}
		seconds = scenes.Wrap(float64(nowMs)/1000.0, 120.0)
		effEnergy = opts.Energy
		if effEnergy <= 0 {
			effEnergy = 0.2
		}
	}

	eval := scenes.NewEvaluator(virtualW, virtualH, theme, glyphs, "normal")
	grid := eval.SampleFrame(seconds, effEnergy, 0)

	skyHex := theme.Sky
	if skyHex == "" {
		skyHex = "#061220"
	}
	skyRGBA := parseHexRGBA(skyHex)
	skyRGBA[3] = 255

	bgGrid := make([]rgba8, cols*fullRows)
	for i := range bgGrid {
		bgGrid[i] = skyRGBA
	}

	// Evaluate BgOps onto cell-center bgGrid matching ascii-ansi.mjs.
	for _, op := range grid.BgOps {
		if op.Alpha <= 0 || op.Kind == scenes.Line {
			continue
		}
		var stops []gradStopRGBA
		if op.Fill.Kind != scenes.Solid {
			stops = parseGradStops(op.Fill.Stops)
		}
		switch op.Kind {
		case scenes.Rect:
			c0 := int(math.Floor(op.X / float64(aw)))
			c1 := int(math.Floor((op.X + op.W - 0.01) / float64(aw)))
			r0 := int(math.Floor(op.Y / float64(ah)))
			r1 := int(math.Floor((op.Y + op.H - 0.01) / float64(ah)))
			if c0 < 0 {
				c0 = 0
			}
			if c1 >= cols {
				c1 = cols - 1
			}
			if r0 < 0 {
				r0 = 0
			}
			if r1 >= fullRows {
				r1 = fullRows - 1
			}
			for r := r0; r <= r1; r++ {
				py := (float64(r) + 0.5) * float64(ah)
				rowOff := r * cols
				for c := c0; c <= c1; c++ {
					px := (float64(c) + 0.5) * float64(aw)
					src := evalFillStyle(op.Fill, stops, px, py)
					bgGrid[rowOff+c] = blendOverOpaque(bgGrid[rowOff+c], src, op.Alpha)
				}
			}
		case scenes.Poly:
			if len(op.Points) < 3 {
				continue
			}
			minX, maxX := math.Inf(1), math.Inf(-1)
			minY, maxY := math.Inf(1), math.Inf(-1)
			for _, pt := range op.Points {
				if pt.X < minX {
					minX = pt.X
				}
				if pt.X > maxX {
					maxX = pt.X
				}
				if pt.Y < minY {
					minY = pt.Y
				}
				if pt.Y > maxY {
					maxY = pt.Y
				}
			}
			c0 := int(math.Floor(minX / float64(aw)))
			c1 := int(math.Floor(maxX / float64(aw)))
			r0 := int(math.Floor(minY / float64(ah)))
			r1 := int(math.Floor(maxY / float64(ah)))
			if c0 < 0 {
				c0 = 0
			}
			if c1 >= cols {
				c1 = cols - 1
			}
			if r0 < 0 {
				r0 = 0
			}
			if r1 >= fullRows {
				r1 = fullRows - 1
			}
			for r := r0; r <= r1; r++ {
				py := (float64(r) + 0.5) * float64(ah)
				rowOff := r * cols
				for c := c0; c <= c1; c++ {
					px := (float64(c) + 0.5) * float64(aw)
					if pointInPolygon(op.Points, px, py) {
						src := evalFillStyle(op.Fill, stops, px, py)
						bgGrid[rowOff+c] = blendOverOpaque(bgGrid[rowOff+c], src, op.Alpha)
					}
				}
			}
		}
	}

	defaultFG := theme.FG
	if defaultFG == "" {
		defaultFG = "#e9f4f2"
	}
	defaultFGRGBA := parseHexRGBA(defaultFG)
	inkRGBA := parseHexRGBA(grid.Ink)
	palRGBA := make([]rgba8, len(grid.Pal))
	for i, hex := range grid.Pal {
		palRGBA[i] = parseHexRGBA(hex)
	}

	sampledRows := pickSampleRows(fullRows, targetRows)
	lines := make([]string, 0, len(sampledRows))
	var sb strings.Builder

	for _, r := range sampledRows {
		sb.Reset()
		sb.Grow(cols * 16)
		lastBg := ""
		lastFg := ""

		for c := 0; c < cols; c++ {
			idx := r*cols + c
			cellBg := bgGrid[idx]
			cell := grid.Cells[idx]

			var bgSeq string
			if cell.GlyphIdx > 0 && cell.Tile {
				tileCol := defaultFGRGBA
				if cell.ColorIdx >= 0 && cell.ColorIdx < len(palRGBA) {
					tileCol = palRGBA[cell.ColorIdx]
				} else if len(palRGBA) > 0 {
					tileCol = palRGBA[0]
				}
				comp := blendOverOpaque(cellBg, tileCol, cell.TileAlpha)
				bgSeq = fmt.Sprintf("\x1b[48;2;%d;%d;%dm", comp[0], comp[1], comp[2])
				cellBg = comp
			} else if bannerBg == "transparent" {
				bgSeq = "\x1b[49m"
			} else {
				bgSeq = fmt.Sprintf("\x1b[48;2;%d;%d;%dm", cellBg[0], cellBg[1], cellBg[2])
			}

			ch := ' '
			var fgSeq string
			if cell.GlyphIdx > 0 && cell.GlyphIdx < len(grid.Glyphs) && grid.Glyphs[cell.GlyphIdx] != ' ' {
				ch = grid.Glyphs[cell.GlyphIdx]
				var glyphCol rgba8
				if cell.Tile {
					glyphCol = inkRGBA
				} else if cell.ColorIdx >= 0 && cell.ColorIdx < len(palRGBA) {
					glyphCol = palRGBA[cell.ColorIdx]
				} else {
					glyphCol = defaultFGRGBA
				}
				fgRgb := blendOverOpaque(cellBg, glyphCol, cell.Alpha)
				fgSeq = fmt.Sprintf("\x1b[38;2;%d;%d;%dm", fgRgb[0], fgRgb[1], fgRgb[2])
			} else {
				fgSeq = fmt.Sprintf("\x1b[38;2;%d;%d;%dm", defaultFGRGBA[0], defaultFGRGBA[1], defaultFGRGBA[2])
			}

			if bgSeq != lastBg {
				sb.WriteString(bgSeq)
				lastBg = bgSeq
			}
			if fgSeq != lastFg {
				sb.WriteString(fgSeq)
				lastFg = fgSeq
			}
			sb.WriteRune(ch)
		}
		sb.WriteString("\x1b[0m")
		lines = append(lines, sb.String())
	}

	return lines
}
