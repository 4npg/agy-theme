package scenes

import (
	"fmt"
	"math"

	"github.com/agy/agy-theme/internal/catalog"
)

// GradStop represents a color stop along a linear or radial gradient.
type GradStop struct {
	Pos   float64
	Color string
}

// FillKind identifies the type of FillStyle.
type FillKind int

const (
	Solid FillKind = iota
	LinearGrad
	RadialGrad
)

// FillStyle describes a solid color, linear gradient, or radial gradient fill.
type FillStyle struct {
	Kind  FillKind
	Color string
	X0    float64
	Y0    float64
	R0    float64
	X1    float64
	Y1    float64
	R1    float64
	Stops []GradStop
}

// SolidFill constructs a solid-color FillStyle.
func SolidFill(color string) FillStyle {
	return FillStyle{Kind: Solid, Color: color}
}

// BgOpKind identifies the geometric primitive of a recorded background operation.
type BgOpKind int

const (
	Rect BgOpKind = iota
	Poly
	Line
)

// Point is a 2D coordinate in pixel space.
type Point struct {
	X, Y float64
}

// BgOp is a single recorded vector operation for the static scene background layer.
type BgOp struct {
	Kind      BgOpKind
	Fill      FillStyle
	X, Y      float64
	W, H      float64
	Points    []Point
	X0, Y0    float64
	X1, Y1    float64
	Stroke    string
	LineWidth float64
	Alpha     float64
}

// BgRecorder records scene background drawing commands (gradients, glows, polygons, rects, lines).
type BgRecorder struct {
	W, H float64
	Ops  []BgOp
}

// Grad records a full-canvas vertical linear gradient matching JS grad(g, w, h, stops).
func (r *BgRecorder) Grad(stops []GradStop) {
	copied := make([]GradStop, len(stops))
	copy(copied, stops)
	r.Ops = append(r.Ops, BgOp{
		Kind: Rect,
		X:    0, Y: 0, W: r.W, H: r.H,
		Fill: FillStyle{
			Kind: LinearGrad,
			X0:   0, Y0: 0,
			X1: 0, Y1: r.H,
			Stops: copied,
		},
		Alpha: 1.0,
	})
}

// Glow records a full-canvas radial gradient glow matching JS glow(g, x, y, rad, color).
func (r *BgRecorder) Glow(x, y, rad float64, color string) {
	fade := color
	if len(color) >= 7 {
		fade = color[:7] + "00"
	}
	r.Ops = append(r.Ops, BgOp{
		Kind: Rect,
		X:    0, Y: 0, W: r.W, H: r.H,
		Fill: FillStyle{
			Kind: RadialGrad,
			X0:   x, Y0: y, R0: 0,
			X1: x, Y1: y, R1: rad,
			Stops: []GradStop{
				{Pos: 0, Color: color},
				{Pos: 1, Color: fade},
			},
		},
		Alpha: 1.0,
	})
}

// FillRect records a filled rectangle operation.
func (r *BgRecorder) FillRect(x, y, w, h float64, fill FillStyle, alpha float64) {
	r.Ops = append(r.Ops, BgOp{
		Kind: Rect,
		X:    x, Y: y, W: w, H: h,
		Fill:  fill,
		Alpha: alpha,
	})
}

// FillPoly records a filled polygon operation.
func (r *BgRecorder) FillPoly(pts []Point, fill FillStyle, alpha float64) {
	copied := make([]Point, len(pts))
	copy(copied, pts)
	r.Ops = append(r.Ops, BgOp{
		Kind:   Poly,
		Points: copied,
		Fill:   fill,
		Alpha:  alpha,
	})
}

// StrokeLine records a stroked line segment operation.
func (r *BgRecorder) StrokeLine(x0, y0, x1, y1 float64, stroke string, lineWidth, alpha float64) {
	r.Ops = append(r.Ops, BgOp{
		Kind: Line,
		X0:   x0, Y0: y0,
		X1: x1, Y1: y1,
		Stroke:    stroke,
		LineWidth: lineWidth,
		Alpha:     alpha,
	})
}

// Particles holds per-Evaluator scratch buffers populated by each scene's Pre hook
// so evaluators are completely goroutine-safe with zero package-level mutable state.
type Particles struct {
	PX   [64]float64
	PY   [64]float64
	PZ   [64]float64
	NAPN int
	NAPF [64]float64
	NAPC [64]float64
}

// CellOut is the per-cell output structure populated by a scene's F function.
type CellOut struct {
	V  float64 // brightness/density in [0, 1]
	C  int     // palette index
	T  int     // 1 = solid tile, 0 = glyph only
	G  int     // explicit glyph index (0..23), or -1 for automatic selection
	CW float64 // cell width normalized by height
	CH float64 // cell height normalized by height
	E  float64 // energy fx in [0, 1]
	P  float64 // pulse fx in [0, 1]
}

// SceneDef defines a procedural character-field scene.
type SceneDef struct {
	Pal  []string
	Ink  string
	InkA float64
	Bg   func(r *BgRecorder, w, h float64, theme catalog.Theme)
	Pre  func(t, A float64, o *CellOut, p *Particles)
	F    func(x, y, t, A float64, o *CellOut, i, j int, p *Particles)
}

// Registry holds all registered procedural scenes keyed by theme ID.
// Dark scenes are registered in scenes_dark.go; light scenes in scenes_light.go.
var Registry = map[string]*SceneDef{}

// CellState is the resolved Pass-2 visual state of a single character cell.
type CellState struct {
	GlyphIdx  int     // 0 = empty, 1..23 = index into FrameGrid.Glyphs
	ColorIdx  int     // index into FrameGrid.Pal
	Tile      bool    // true = filled tile rect + ink glyph; false = colored glyph
	Alpha     float64 // glyph alpha
	TileAlpha float64 // tile rect alpha (0 when !Tile)
	Dirty     bool    // true when cell visual key changed since previous SampleFrame
}

// FrameGrid is the complete sampled output for a single frame.
type FrameGrid struct {
	Cols   int
	Rows   int
	AW     int
	AH     int
	Gap    int
	Pal    []string
	Ink    string
	InkA   float64
	Glyphs []rune
	BgOps  []BgOp
	Cells  []CellState
}

var (
	scaleBase = map[string]float64{
		"fine":   11,
		"normal": 14,
		"chunky": 18,
	}
	pass2Alpha = [4]float64{0.45, 0.65, 0.85, 1.0}
	pass2Dim   = [4]float64{0.22, 0.5, 0.66, 1.0}
	tileGlyphs = [8]int{2, 2, 7, 7, 9, 10, 1, 8}
)

// Evaluator samples frames of a procedural scene onto a fixed character grid,
// preserving Pass-2 dirty-cell tracking across sequential frames.
type Evaluator struct {
	width  int
	height int
	theme  catalog.Theme
	sc     *SceneDef
	glyphs []rune

	aw   int
	ah   int
	cw   float64
	ch   float64
	cols int
	rows int
	gap  int
	ink  string
	inkA float64

	bgOps     []BgOp
	particles Particles

	kBuf  []int32
	vBuf  []float32
	cBuf  []uint8
	tBuf  []uint8
	gBuf  []int8
	cells []CellState
}

// NewEvaluator initializes an Evaluator for the given canvas dimensions, theme, glyph set, and scale.
func NewEvaluator(width, height int, theme catalog.Theme, glyphs, scale string) *Evaluator {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}

	sc := Registry[theme.ID]
	if sc == nil {
		sc = Registry["clouds"]
	}
	if sc == nil {
		sc = Registry["aurora"]
	}
	if sc == nil {
		sc = &SceneDef{
			Pal: []string{theme.FG},
			F:   func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {},
		}
	}

	scVal, ok := scaleBase[scale]
	if !ok {
		scVal = 14
	}
	base := scVal
	if height <= 220 {
		base = math.Max(3.5, float64(height)/24.0)
	}

	ah := int(math.Max(3, jsRound(base)))
	aw := int(math.Max(2, jsRound(base*0.66)))
	cw := float64(aw)
	ch := float64(ah)
	cols := int(math.Ceil(float64(width) / cw))
	rows := int(math.Ceil(float64(height) / ch))
	n := cols * rows
	gap := 0
	if aw >= 6 {
		gap = 1
	}

	ink := sc.Ink
	if ink == "" {
		ink = theme.Glyph
	}
	inkA := sc.InkA
	if inkA == 0 {
		inkA = 0.5
	}

	// Record static background ops matching wallpaper-scenes.js background().
	w := float64(width)
	h := float64(height)
	rec := &BgRecorder{W: w, H: h}
	if sc.Bg != nil {
		sc.Bg(rec, w, h, theme)
	} else {
		rec.Grad([]GradStop{{Pos: 0, Color: theme.Sky}, {Pos: 1, Color: theme.Floor}})
	}

	// Side light bands from wallpaper-scenes.js:1254-1255.
	beamAlpha := 0.16
	if theme.Light {
		beamAlpha = 0.3
	}
	beamHex := fmt.Sprintf("%02x", int(jsRound(beamAlpha*255)))
	addBeam := func(x, bw float64) {
		rec.FillRect(x, 0, bw, h, FillStyle{
			Kind: LinearGrad,
			X0:   x, Y0: 0,
			X1: x + bw, Y1: 0,
			Stops: []GradStop{
				{Pos: 0, Color: theme.Beam + "00"},
				{Pos: 0.4, Color: theme.Beam + beamHex},
				{Pos: 0.6, Color: theme.Beam + beamHex},
				{Pos: 1, Color: theme.Beam + "00"},
			},
		}, 1.0)
	}
	addBeam(-w*0.1, w*0.28)
	addBeam(w*0.82, w*0.28)

	// Faint character grid when ch >= 8 (wallpaper-scenes.js:1256-1260).
	if ch >= 8 {
		stroke := theme.Beam
		if theme.Light {
			stroke = "#ffffff"
		}
		for x := 0.0; x < w; x += cw {
			ratio := math.Min(1, math.Abs(x-w/2)/(w/2))
			alpha := 0.025 + 0.06*ratio*ratio
			rec.StrokeLine(x, 0, x, h, stroke, 1.0, alpha)
		}
		for y := 0.0; y < h; y += ch {
			rec.StrokeLine(0, y, w, y, stroke, 1.0, 0.022)
		}
	}

	kBuf := make([]int32, n)
	for idx := range kBuf {
		kBuf[idx] = -1
	}

	return &Evaluator{
		width:  width,
		height: height,
		theme:  theme,
		sc:     sc,
		glyphs: GlyphSet(glyphs),
		aw:     aw,
		ah:     ah,
		cw:     cw,
		ch:     ch,
		cols:   cols,
		rows:   rows,
		gap:    gap,
		ink:    ink,
		inkA:   inkA,
		bgOps:  rec.Ops,
		kBuf:   kBuf,
		vBuf:   make([]float32, n),
		cBuf:   make([]uint8, n),
		tBuf:   make([]uint8, n),
		gBuf:   make([]int8, n),
		cells:  make([]CellState, n),
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// SampleFrame runs Pass 1 (scene evaluation + finish ripple) and Pass 2
// (center-column sketch/outline conversion, titlebar dissolve, shading, dirty-key diff)
// matching wallpaper-scenes.js:1282-1342.
func (e *Evaluator) SampleFrame(seconds, energy, pulse float64) *FrameGrid {
	h := float64(e.height)
	w := float64(e.width)
	A := w / h
	half := A / 2.0
	cols := e.cols
	rows := e.rows
	cw := e.cw
	ch := e.ch
	sc := e.sc

	phase := int32(math.Floor(seconds * 2.2))
	o := CellOut{
		CW: cw / h,
		CH: ch / h,
		E:  energy,
		P:  pulse,
	}
	if sc.Pre != nil {
		sc.Pre(seconds, A, &o, &e.particles)
	}

	topH := 0.0
	if e.height > 220 {
		topH = 38.0 / h
	}
	glowUp := 1.0 + 0.35*energy
	fp := pulse
	rx := half
	ry := 0.92
	rr := (1 - fp*fp) * math.Hypot(math.Max(rx, A-rx), ry) * 1.05
	band := 0.07
	amp := 0.45 + 0.75*fp

	V := e.vBuf
	C := e.cBuf
	T := e.tBuf
	G := e.gBuf
	K := e.kBuf

	// Pass 1: sample every cell so Pass 2 can compare neighbors.
	for j, p := 0, 0; j < rows; j++ {
		y := (float64(j) + 0.5) * ch / h
		for i := 0; i < cols; i, p = i+1, p+1 {
			x := (float64(i) + 0.5) * cw / h
			o.V = 0
			o.C = 0
			o.T = 0
			o.G = -1
			sc.F(x, y, seconds, A, &o, i, j, &e.particles)
			if fp > 0 && o.T == 0 {
				d := math.Hypot(x-rx, y-ry)
				q := math.Max(1-math.Abs(d-rr)/band, 0.55*(1-math.Abs(d-rr*0.72)/band))
				if q > 0 {
					rv := q * amp
					if rv > o.V {
						if o.V < 0.06 {
							o.C = 0
						}
						o.V = rv
						o.G = -1
					}
				}
			}
			V[p] = float32(o.V)
			C[p] = uint8(o.C)
			if o.T != 0 {
				T[p] = 1
			} else {
				T[p] = 0
			}
			G[p] = int8(o.G)
		}
	}

	cls := func(q int) int {
		if T[q] != 0 {
			return int(C[q])
		}
		if float64(V[q])*glowUp > 0.3 {
			return 32 + int(C[q])
		}
		return -1
	}

	// Pass 2: normal rendering on sides; dithered line-sketch in center column.
	for j, p := 0, 0; j < rows; j++ {
		y := (float64(j) + 0.5) * ch / h
		ey := 1.0
		if topH > 0 {
			ey = Sm(0, 0.035, y-topH)
		}
		for i := 0; i < cols; i, p = i+1, p+1 {
			x := (float64(i) + 0.5) * cw / h
			ex := Sm(A*0.17, A*0.33, math.Abs(x-half))
			sketch := ex < 1 && Hash(int32(i*7+3), int32(j*11+5)) >= ex

			tile := int(T[p])
			c := int(C[p])
			g := 0
			b := 3
			dl := 3

			if sketch {
				tile = 0
				me := cls(p)
				if me >= 0 {
					up := j > 0 && cls(p-cols) != me
					dn := j < rows-1 && cls(p+cols) != me
					lf := i > 0 && cls(p-1) != me
					rt := i < cols-1 && cls(p+1) != me
					c = me & 31
					sides := boolToInt(up) + boolToInt(dn) + boolToInt(lf) + boolToInt(rt)
					if sides > 2 {
						g = 1
						dl = 1
					} else if sides > 0 {
						if (up && lf) || (dn && rt) {
							g = 17
						} else if (up && rt) || (dn && lf) {
							g = 18
						} else if up || dn {
							g = 3
						} else {
							g = 16
						}
						dl = 1
					} else if me < 32 && (i+2*j)%4 == 0 {
						g = 1
						b = 2
						dl = 0
					}
				}
				if ey < 1 && Hash(int32(i), int32(j*3)) > ey {
					g = 0
				}
			} else {
				if tile != 0 && Hash(int32(i*3+1), int32(j*5+2)) > ey*1.8 {
					tile = 0
					V[p] = 0.5
					if Hash(int32(i), int32(j)) > 0.45 {
						G[p] = 2
					} else {
						G[p] = 1
					}
				}
				if tile != 0 {
					if G[p] >= 0 {
						g = int(G[p])
					} else {
						phOff := int32(0)
						if Hash(int32(i), int32(j)+phase*31) > 0.88 {
							phOff = phase
						}
						tgIdx := int(math.Floor(Hash(int32(i)+phOff, int32(j)) * float64(len(tileGlyphs))))
						if tgIdx >= len(tileGlyphs) {
							tgIdx = len(tileGlyphs) - 1
						}
						g = tileGlyphs[tgIdx]
					}
				} else {
					v := float64(V[p]) * glowUp * ey
					if v < 0.06 {
						g = 0
					} else if G[p] >= 0 {
						if v > 0.12 {
							g = int(G[p])
						} else {
							g = 0
						}
					} else {
						g = 1 + int(math.Floor(v*11))
						if g > 11 {
							g = 11
						}
					}
					if v > 0.7 {
						b = 3
					} else if v > 0.45 {
						b = 2
					} else if v > 0.25 {
						b = 1
					} else {
						b = 0
					}
				}
			}

			if ey <= 0 {
				g = 0
				tile = 0
			}

			shade := 0
			if tile != 0 && (uint32(uint64(p)*2654435761))%3 == 0 {
				shade = 1
			}

			var kk int32
			if g != 0 {
				kk = int32(g | (c << 5) | (tile << 9) | (b << 10) | (shade << 12) | (dl << 13))
			}

			if kk == K[p] {
				e.cells[p].Dirty = false
				continue
			}
			K[p] = kk

			if g == 0 {
				e.cells[p] = CellState{Dirty: true}
				continue
			}

			if tile != 0 {
				ta := 0.94
				if shade != 0 {
					ta = 0.78
				}
				e.cells[p] = CellState{
					GlyphIdx:  g,
					ColorIdx:  c,
					Tile:      true,
					Alpha:     e.inkA,
					TileAlpha: ta,
					Dirty:     true,
				}
			} else {
				e.cells[p] = CellState{
					GlyphIdx:  g,
					ColorIdx:  c,
					Tile:      false,
					Alpha:     pass2Alpha[b] * pass2Dim[dl],
					TileAlpha: 0,
					Dirty:     true,
				}
			}
		}
	}

	cellsCopy := make([]CellState, len(e.cells))
	copy(cellsCopy, e.cells)

	return &FrameGrid{
		Cols:   cols,
		Rows:   rows,
		AW:     e.aw,
		AH:     e.ah,
		Gap:    e.gap,
		Pal:    sc.Pal,
		Ink:    e.ink,
		InkA:   e.inkA,
		Glyphs: e.glyphs,
		BgOps:  e.bgOps,
		Cells:  cellsCopy,
	}
}
