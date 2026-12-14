package render

import (
	"bufio"
	"fmt"
	"image"
	"image/gif"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/scenes"
	"github.com/agy/agy-theme/internal/state"
)

// GifOptions configures pure-Go wallpaper GIF generation and caching.
type GifOptions struct {
	Theme         catalog.Theme
	Glyphs        string
	Animated      bool
	WallpapersDir string
	Env           state.Env
	Width         int
	Height        int
}

func resolveGifTarget(opts GifOptions) (catalog.Theme, string, string, string) {
	theme := opts.Theme
	if theme.ID == "" {
		if fallback := catalog.GetTheme("jelly"); fallback != nil {
			theme = *fallback
		}
	}
	glyphs := opts.Glyphs
	if glyphs == "" {
		glyphs = "ascii"
	}
	wallpapersDir := opts.WallpapersDir
	if wallpapersDir == "" {
		wallpapersDir = state.GetConfigPaths(opts.Env).WallpapersDir
	}
	staticSuffix := ""
	if !opts.Animated {
		staticSuffix = "-static"
	}
	filename := fmt.Sprintf("%s-%s%s.gif", theme.ID, glyphs, staticSuffix)
	return theme, glyphs, wallpapersDir, filepath.Join(wallpapersDir, filename)
}

// CachedWallpaperGif returns (gifPath, true) if a valid cached wallpaper GIF (> 1000 bytes)
// already exists for opts without rendering anything.
func CachedWallpaperGif(opts GifOptions) (string, bool) {
	_, _, _, gifPath := resolveGifTarget(opts)
	if info, err := os.Stat(gifPath); err == nil && info.Size() > 1000 {
		return gifPath, true
	}
	return "", false
}

// EnsureWallpaperGif ensures a cached animated (30-frame) or static (1-frame) GIF89a wallpaper
// exists for opts, returning (gifPath, cached, err).
func EnsureWallpaperGif(opts GifOptions) (string, bool, error) {
	theme, glyphs, wallpapersDir, gifPath := resolveGifTarget(opts)
	w := opts.Width
	if w <= 0 {
		w = 1280
	}
	h := opts.Height
	if h <= 0 {
		h = 720
	}

	if info, statErr := os.Stat(gifPath); statErr == nil && info.Size() > 1000 {
		return gifPath, true, nil
	}

	if opts.Env.Get("AGY_SKIP_GIF_RENDER") == "1" {
		return "", false, nil
	}

	if err := os.MkdirAll(wallpapersDir, 0o755); err != nil {
		return "", false, err
	}

	outGif := renderWallpaperGif(w, h, theme, glyphs, opts.Animated)
	if err := writeGifAtomic(gifPath, outGif); err != nil {
		return "", false, err
	}
	return gifPath, false, nil
}

func renderWallpaperGif(w, h int, theme catalog.Theme, glyphs string, animated bool) *gif.GIF {
	numFrames := 1
	delayCs := 100
	t0 := 4.0
	if animated {
		numFrames = 30
		delayCs = 12
		t0 = 0.0
	}

	eval := scenes.NewEvaluator(w, h, theme, glyphs, "normal")
	grid0 := eval.SampleFrame(t0, 0.25, 0)

	bg := renderBackground(w, h, grid0.BgOps, theme)
	atlas := NewGlyphAtlas(grid0.AW, grid0.AH, DefaultFontPaths())
	defer atlas.Close()

	glyphMasks := make([][]uint8, len(grid0.Glyphs))
	for i, ch := range grid0.Glyphs {
		glyphMasks[i] = atlas.Rasterize(ch)
	}

	palRGBA := make([]rgba8, len(grid0.Pal))
	for i, hex := range grid0.Pal {
		palRGBA[i] = parseHexRGBA(hex)
	}
	inkRGBA := parseHexRGBA(grid0.Ink)
	fallbackFG := parseHexRGBA(theme.FG)

	frame := cloneRGBA(bg)
	aw, ah, gap := grid0.AW, grid0.AH, grid0.Gap
	cols, rows := grid0.Cols, grid0.Rows

	// Composite frame 0 onto frame buffer.
	for j, p := 0, 0; j < rows; j++ {
		cy := j * ah
		for i := 0; i < cols; i, p = i+1, p+1 {
			cell := grid0.Cells[p]
			if cell.GlyphIdx > 0 {
				compositeCell(frame, i*aw, cy, aw, ah, gap, cell, palRGBA, inkRGBA, fallbackFG, glyphMasks)
			}
		}
	}

	// Build shared 256-color palette from frame 0 plus seeded scene palette/ink tones
	// so colors that enter in later animated frames quantize cleanly without drift.
	hist := NewHistogram()
	if animated {
		hist.AddRGBA(frame, 2)
	} else {
		hist.AddRGBA(frame, 1)
	}
	skyCol := parseHexRGBA(theme.Sky)
	floorCol := parseHexRGBA(theme.Floor)
	seedColor := func(c rgba8) {
		hist.AddRGB(c[0], c[1], c[2], 64)
		for _, a := range [3]float64{0.35, 0.65, 0.85} {
			b1 := blendOverOpaque(skyCol, c, a)
			b2 := blendOverOpaque(floorCol, c, a)
			hist.AddRGB(b1[0], b1[1], b1[2], 24)
			hist.AddRGB(b2[0], b2[1], b2[2], 24)
		}
	}
	for _, c := range palRGBA {
		seedColor(c)
	}
	seedColor(inkRGBA)

	quant := hist.BuildQuantizer(256)

	images := make([]*image.Paletted, numFrames)
	delays := make([]int, numFrames)
	disposals := make([]byte, numFrames)

	pal0 := quant.QuantizeRGBA(frame)
	images[0] = pal0
	delays[0] = delayCs
	disposals[0] = gif.DisposalNone
	prevPix := pal0.Pix

	for f := 1; f < numFrames; f++ {
		grid := eval.SampleFrame(float64(f)*0.12, 0.25, 0)
		nextPix := make([]uint8, w*h)
		copy(nextPix, prevPix)

		for j, p := 0, 0; j < rows; j++ {
			cy := j * ah
			if cy >= h {
				break
			}
			yEnd := cy + ah
			if yEnd > h {
				yEnd = h
			}
			for i := 0; i < cols; i, p = i+1, p+1 {
				cell := grid.Cells[p]
				if !cell.Dirty {
					continue
				}
				cx := i * aw
				if cx >= w {
					continue
				}
				xEnd := cx + aw
				if xEnd > w {
					xEnd = w
				}
				restoreRect(frame, bg, cx, cy, xEnd, yEnd)
				if cell.GlyphIdx > 0 {
					compositeCell(frame, cx, cy, aw, ah, gap, cell, palRGBA, inkRGBA, fallbackFG, glyphMasks)
				}
				quantizeRectInto(nextPix, w, frame, quant, cx, cy, xEnd, yEnd)
			}
		}

		images[f] = &image.Paletted{
			Pix:     nextPix,
			Stride:  w,
			Rect:    image.Rect(0, 0, w, h),
			Palette: quant.Palette,
		}
		delays[f] = delayCs
		disposals[f] = gif.DisposalNone
		prevPix = nextPix
	}

	return &gif.GIF{
		Image:     images,
		Delay:     delays,
		Disposal:  disposals,
		LoopCount: 0,
		Config: image.Config{
			ColorModel: quant.Palette,
			Width:      w,
			Height:     h,
		},
	}
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Rect)
	copy(dst.Pix, src.Pix)
	return dst
}

func restoreRect(dst, bg *image.RGBA, x0, y0, x1, y1 int) {
	spanBytes := (x1 - x0) * 4
	for y := y0; y < y1; y++ {
		off := y*dst.Stride + x0*4
		copy(dst.Pix[off:off+spanBytes], bg.Pix[off:off+spanBytes])
	}
}

func quantizeRectInto(dstPix []uint8, dstStride int, src *image.RGBA, quant *Quantizer, x0, y0, x1, y1 int) {
	sPix := src.Pix
	sStride := src.Stride
	for y := y0; y < y1; y++ {
		sOff := y*sStride + x0*4
		dOff := y*dstStride + x0
		for x := x0; x < x1; x++ {
			dstPix[dOff] = quant.Index(sPix[sOff], sPix[sOff+1], sPix[sOff+2])
			sOff += 4
			dOff++
		}
	}
}

func blendPixelOpaque(pix []uint8, off int, sr, sg, sb, sa uint32) {
	if sa == 0 {
		return
	}
	if sa >= 255 {
		pix[off] = uint8(sr)
		pix[off+1] = uint8(sg)
		pix[off+2] = uint8(sb)
		pix[off+3] = 255
		return
	}
	inv := 255 - sa
	pix[off] = uint8((uint32(pix[off])*inv + sr*sa + 127) / 255)
	pix[off+1] = uint8((uint32(pix[off+1])*inv + sg*sa + 127) / 255)
	pix[off+2] = uint8((uint32(pix[off+2])*inv + sb*sa + 127) / 255)
	pix[off+3] = 255
}

func compositeCell(
	frame *image.RGBA,
	cx, cy, aw, ah, gap int,
	cell scenes.CellState,
	palRGBA []rgba8,
	inkRGBA, fallbackFG rgba8,
	glyphMasks [][]uint8,
) {
	w := frame.Rect.Dx()
	h := frame.Rect.Dy()
	pix := frame.Pix
	stride := frame.Stride

	palCol := fallbackFG
	if cell.ColorIdx >= 0 && cell.ColorIdx < len(palRGBA) {
		palCol = palRGBA[cell.ColorIdx]
	} else if len(palRGBA) > 0 {
		palCol = palRGBA[0]
	}

	var glyphCol rgba8
	if cell.Tile {
		ta := clampByte((float64(palCol[3]) / 255.0) * cell.TileAlpha * 255.0)
		if ta > 0 {
			tx0 := cx + gap
			ty0 := cy + gap
			tx1 := cx + aw
			ty1 := cy + ah
			if tx0 < 0 {
				tx0 = 0
			}
			if ty0 < 0 {
				ty0 = 0
			}
			if tx1 > w {
				tx1 = w
			}
			if ty1 > h {
				ty1 = h
			}
			sr, sg, sb, sa := uint32(palCol[0]), uint32(palCol[1]), uint32(palCol[2]), uint32(ta)
			for y := ty0; y < ty1; y++ {
				off := y*stride + tx0*4
				for x := tx0; x < tx1; x++ {
					blendPixelOpaque(pix, off, sr, sg, sb, sa)
					off += 4
				}
			}
		}
		glyphCol = inkRGBA
	} else {
		glyphCol = palCol
	}

	if cell.GlyphIdx <= 0 || cell.GlyphIdx >= len(glyphMasks) {
		return
	}
	mask := glyphMasks[cell.GlyphIdx]
	if len(mask) != aw*ah {
		return
	}
	ga := clampByte((float64(glyphCol[3]) / 255.0) * cell.Alpha * 255.0)
	if ga == 0 {
		return
	}

	gx0, gy0 := cx, cy
	gx1, gy1 := cx+aw, cy+ah
	if gx1 > w {
		gx1 = w
	}
	if gy1 > h {
		gy1 = h
	}
	sr, sg, sb := uint32(glyphCol[0]), uint32(glyphCol[1]), uint32(glyphCol[2])
	ga32 := uint32(ga)
	for y := gy0; y < gy1; y++ {
		if y < 0 {
			continue
		}
		mRow := (y - cy) * aw
		pOff := y*stride + gx0*4
		for x := gx0; x < gx1; x++ {
			if x >= 0 {
				ma := uint32(mask[mRow+(x-cx)])
				if ma > 0 {
					effA := (ma*ga32 + 127) / 255
					if effA > 0 {
						blendPixelOpaque(pix, pOff, sr, sg, sb, effA)
					}
				}
			}
			pOff += 4
		}
	}
}

// renderBackground rasterizes all static scene BgOps (solid/linear/radial Rect, Poly, Line)
// into an opaque RGBA canvas.
func renderBackground(w, h int, bgOps []scenes.BgOp, theme catalog.Theme) *image.RGBA {
	bg := image.NewRGBA(image.Rect(0, 0, w, h))
	skyHex := theme.Sky
	if skyHex == "" {
		skyHex = "#061220"
	}
	sky := parseHexRGBA(skyHex)
	pix := bg.Pix
	for i := 0; i < len(pix); i += 4 {
		pix[i] = sky[0]
		pix[i+1] = sky[1]
		pix[i+2] = sky[2]
		pix[i+3] = 255
	}

	for _, op := range bgOps {
		if op.Alpha <= 0 {
			continue
		}
		switch op.Kind {
		case scenes.Rect:
			drawBgRect(bg, w, h, op)
		case scenes.Poly:
			drawBgPoly(bg, w, h, op)
		case scenes.Line:
			drawBgLine(bg, w, h, op)
		}
	}
	return bg
}

func drawBgRect(bg *image.RGBA, w, h int, op scenes.BgOp) {
	x0 := int(math.Round(op.X))
	y0 := int(math.Round(op.Y))
	x1 := int(math.Round(op.X + op.W))
	y1 := int(math.Round(op.Y + op.H))
	if op.W > 0 && x1 == x0 {
		x1 = x0 + 1
	}
	if op.H > 0 && y1 == y0 {
		y1 = y0 + 1
	}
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
	if x0 >= x1 || y0 >= y1 {
		return
	}

	pix := bg.Pix
	stride := bg.Stride

	switch op.Fill.Kind {
	case scenes.Solid:
		c := parseHexRGBA(op.Fill.Color)
		sa := uint32(clampByte(float64(c[3]) * op.Alpha))
		if sa == 0 {
			return
		}
		sr, sg, sb := uint32(c[0]), uint32(c[1]), uint32(c[2])
		for y := y0; y < y1; y++ {
			off := y*stride + x0*4
			for x := x0; x < x1; x++ {
				blendPixelOpaque(pix, off, sr, sg, sb, sa)
				off += 4
			}
		}

	case scenes.LinearGrad:
		stops := parseGradStops(op.Fill.Stops)
		if len(stops) == 0 {
			return
		}
		dx := op.Fill.X1 - op.Fill.X0
		dy := op.Fill.Y1 - op.Fill.Y0
		if math.Abs(dx) < 1e-6 {
			// Fast path: vertical linear gradient.
			denom := dy
			if math.Abs(denom) < 1e-6 {
				denom = 1.0
			}
			for y := y0; y < y1; y++ {
				t := (float64(y) + 0.5 - op.Fill.Y0) / denom
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				c := lerpStopsRGBA(stops, t)
				sa := uint32(clampByte(float64(c[3]) * op.Alpha))
				if sa == 0 {
					continue
				}
				sr, sg, sb := uint32(c[0]), uint32(c[1]), uint32(c[2])
				off := y*stride + x0*4
				for x := x0; x < x1; x++ {
					blendPixelOpaque(pix, off, sr, sg, sb, sa)
					off += 4
				}
			}
		} else if math.Abs(dy) < 1e-6 {
			// Fast path: horizontal linear gradient (e.g., side light beams).
			denom := dx
			if math.Abs(denom) < 1e-6 {
				denom = 1.0
			}
			rowCols := make([]rgba8, x1-x0)
			for x := x0; x < x1; x++ {
				t := (float64(x) + 0.5 - op.Fill.X0) / denom
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				c := lerpStopsRGBA(stops, t)
				c[3] = clampByte(float64(c[3]) * op.Alpha)
				rowCols[x-x0] = c
			}
			for y := y0; y < y1; y++ {
				off := y*stride + x0*4
				for i, c := range rowCols {
					if c[3] > 0 {
						blendPixelOpaque(pix, off+i*4, uint32(c[0]), uint32(c[1]), uint32(c[2]), uint32(c[3]))
					}
				}
			}
		} else {
			len2 := dx*dx + dy*dy
			for y := y0; y < y1; y++ {
				py := float64(y) + 0.5 - op.Fill.Y0
				off := y*stride + x0*4
				for x := x0; x < x1; x++ {
					px := float64(x) + 0.5 - op.Fill.X0
					t := (px*dx + py*dy) / len2
					if t < 0 {
						t = 0
					} else if t > 1 {
						t = 1
					}
					c := lerpStopsRGBA(stops, t)
					sa := uint32(clampByte(float64(c[3]) * op.Alpha))
					if sa > 0 {
						blendPixelOpaque(pix, off, uint32(c[0]), uint32(c[1]), uint32(c[2]), sa)
					}
					off += 4
				}
			}
		}

	case scenes.RadialGrad:
		stops := parseGradStops(op.Fill.Stops)
		if len(stops) == 0 || op.Fill.R1 <= 1 {
			return
		}
		cx, cy := op.Fill.X1, op.Fill.Y1
		r0, r1 := op.Fill.R0, op.Fill.R1
		r1Sq := r1 * r1
		span := r1 - r0
		if span < 1e-6 {
			span = 1e-6
		}
		outerTransparent := stops[len(stops)-1].col[3] == 0
		rx0, ry0, rx1, ry1 := x0, y0, x1, y1
		if outerTransparent {
			if v := int(math.Floor(cx - r1)); v > rx0 {
				rx0 = v
			}
			if v := int(math.Ceil(cx + r1)); v < rx1 {
				rx1 = v
			}
			if v := int(math.Floor(cy - r1)); v > ry0 {
				ry0 = v
			}
			if v := int(math.Ceil(cy + r1)); v < ry1 {
				ry1 = v
			}
		}
		for y := ry0; y < ry1; y++ {
			dy := float64(y) + 0.5 - cy
			dy2 := dy * dy
			off := y*stride + rx0*4
			for x := rx0; x < rx1; x++ {
				dx := float64(x) + 0.5 - cx
				d2 := dx*dx + dy2
				if outerTransparent && d2 >= r1Sq {
					off += 4
					continue
				}
				t := (math.Sqrt(d2) - r0) / span
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				c := lerpStopsRGBA(stops, t)
				sa := uint32(clampByte(float64(c[3]) * op.Alpha))
				if sa > 0 {
					blendPixelOpaque(pix, off, uint32(c[0]), uint32(c[1]), uint32(c[2]), sa)
				}
				off += 4
			}
		}
	}
}

func drawBgPoly(bg *image.RGBA, w, h int, op scenes.BgOp) {
	pts := op.Points
	n := len(pts)
	if n < 3 {
		return
	}
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, pt := range pts {
		if pt.Y < minY {
			minY = pt.Y
		}
		if pt.Y > maxY {
			maxY = pt.Y
		}
	}
	yStart := int(math.Floor(minY))
	yEnd := int(math.Ceil(maxY))
	if yStart < 0 {
		yStart = 0
	}
	if yEnd > h {
		yEnd = h
	}
	if yStart >= yEnd {
		return
	}

	var stops []gradStopRGBA
	if op.Fill.Kind != scenes.Solid {
		stops = parseGradStops(op.Fill.Stops)
	}
	solidCol := rgba8{}
	solidAlpha := uint32(0)
	if op.Fill.Kind == scenes.Solid {
		solidCol = parseHexRGBA(op.Fill.Color)
		solidAlpha = uint32(clampByte(float64(solidCol[3]) * op.Alpha))
		if solidAlpha == 0 {
			return
		}
	}
	verticalGrad := op.Fill.Kind == scenes.LinearGrad && math.Abs(op.Fill.X1-op.Fill.X0) < 1e-6

	pix := bg.Pix
	stride := bg.Stride
	xs := make([]float64, 0, 16)

	for y := yStart; y < yEnd; y++ {
		sy := float64(y) + 0.5
		xs = xs[:0]
		for i, j := 0, n-1; i < n; j, i = i, i+1 {
			y1, y2 := pts[j].Y, pts[i].Y
			if (y1 <= sy && y2 > sy) || (y2 <= sy && y1 > sy) {
				x := pts[j].X + (sy-y1)*(pts[i].X-pts[j].X)/(y2-y1)
				xs = append(xs, x)
			}
		}
		if len(xs) < 2 {
			continue
		}
		// Insertion sort intersections (typically 2-6 elements).
		for i := 1; i < len(xs); i++ {
			v := xs[i]
			k := i - 1
			for k >= 0 && xs[k] > v {
				xs[k+1] = xs[k]
				k--
			}
			xs[k+1] = v
		}

		var rowCol rgba8
		var rowAlpha uint32
		if op.Fill.Kind == scenes.Solid {
			rowCol = solidCol
			rowAlpha = solidAlpha
		} else if verticalGrad {
			denom := op.Fill.Y1 - op.Fill.Y0
			if math.Abs(denom) < 1e-6 {
				denom = 1.0
			}
			t := (sy - op.Fill.Y0) / denom
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			rowCol = lerpStopsRGBA(stops, t)
			rowAlpha = uint32(clampByte(float64(rowCol[3]) * op.Alpha))
			if rowAlpha == 0 {
				continue
			}
		}

		for p := 0; p+1 < len(xs); p += 2 {
			x0 := int(math.Ceil(xs[p] - 0.5))
			x1 := int(math.Ceil(xs[p+1] - 0.5))
			if x0 < 0 {
				x0 = 0
			}
			if x1 > w {
				x1 = w
			}
			if x0 >= x1 {
				continue
			}
			off := y*stride + x0*4
			if op.Fill.Kind == scenes.Solid || verticalGrad {
				sr, sg, sb := uint32(rowCol[0]), uint32(rowCol[1]), uint32(rowCol[2])
				for x := x0; x < x1; x++ {
					blendPixelOpaque(pix, off, sr, sg, sb, rowAlpha)
					off += 4
				}
			} else {
				for x := x0; x < x1; x++ {
					c := evalFillStyle(op.Fill, stops, float64(x)+0.5, sy)
					sa := uint32(clampByte(float64(c[3]) * op.Alpha))
					if sa > 0 {
						blendPixelOpaque(pix, off, uint32(c[0]), uint32(c[1]), uint32(c[2]), sa)
					}
					off += 4
				}
			}
		}
	}
}

func drawBgLine(bg *image.RGBA, w, h int, op scenes.BgOp) {
	c := parseHexRGBA(op.Stroke)
	sa := uint32(clampByte(float64(c[3]) * op.Alpha))
	if sa == 0 {
		return
	}
	sr, sg, sb := uint32(c[0]), uint32(c[1]), uint32(c[2])
	pix := bg.Pix
	stride := bg.Stride

	// Fast path for axis-aligned grid strokes.
	if math.Abs(op.X1-op.X0) < 1e-6 {
		x := int(math.Round(op.X0))
		if x < 0 || x >= w {
			return
		}
		y0 := int(math.Round(math.Min(op.Y0, op.Y1)))
		y1 := int(math.Round(math.Max(op.Y0, op.Y1)))
		if y0 < 0 {
			y0 = 0
		}
		if y1 > h {
			y1 = h
		}
		for y := y0; y < y1; y++ {
			blendPixelOpaque(pix, y*stride+x*4, sr, sg, sb, sa)
		}
		return
	}
	if math.Abs(op.Y1-op.Y0) < 1e-6 {
		y := int(math.Round(op.Y0))
		if y < 0 || y >= h {
			return
		}
		x0 := int(math.Round(math.Min(op.X0, op.X1)))
		x1 := int(math.Round(math.Max(op.X0, op.X1)))
		if x0 < 0 {
			x0 = 0
		}
		if x1 > w {
			x1 = w
		}
		off := y*stride + x0*4
		for x := x0; x < x1; x++ {
			blendPixelOpaque(pix, off, sr, sg, sb, sa)
			off += 4
		}
		return
	}

	// General Bresenham line fallback.
	x0, y0 := int(math.Round(op.X0)), int(math.Round(op.Y0))
	x1, y1 := int(math.Round(op.X1)), int(math.Round(op.Y1))
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	errVal := dx - dy
	for {
		if x0 >= 0 && x0 < w && y0 >= 0 && y0 < h {
			blendPixelOpaque(pix, y0*stride+x0*4, sr, sg, sb, sa)
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * errVal
		if e2 > -dy {
			errVal -= dy
			x0 += sx
		}
		if e2 < dx {
			errVal += dx
			y0 += sy
		}
	}
}

func writeGifAtomic(dstPath string, g *gif.GIF) error {
	dir := filepath.Dir(dstPath)
	tmpFile, err := os.CreateTemp(dir, ".tmp-*-"+filepath.Base(dstPath))
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := func() {
		_ = os.Remove(tmpPath)
	}

	bw := bufio.NewWriterSize(tmpFile, 64*1024)
	if err := gif.EncodeAll(bw, g); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return err
	}
	if err := bw.Flush(); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		cleanup()
		return err
	}

	attempts := 1
	if runtime.GOOS == "windows" {
		attempts = 3
	}
	var renameErr error
	for i := 0; i < attempts; i++ {
		renameErr = os.Rename(tmpPath, dstPath)
		if renameErr == nil {
			return nil
		}
		if i+1 < attempts {
			time.Sleep(10 * time.Millisecond)
		}
	}
	cleanup()
	return renameErr
}
