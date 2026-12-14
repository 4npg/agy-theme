package scenes

import "math"

const specialGlyphs = "v^~o|/\\@',zZ"

var glyphSets = map[string][]rune{
	"ascii":    []rune(" .:-=+*tx%S#" + specialGlyphs),
	"braille":  []rune(" ⠁⠃⠇⠏⠟⠿⡿⣿▊▉█" + specialGlyphs),
	"blocks":   []rune(" ·∙░▒▓█▀▄▌▐█" + specialGlyphs),
	"katakana": []rune(" ｡･ｰ+=*ﾅﾓﾐｼ#" + specialGlyphs),
}

// GlyphSet returns the 24-rune glyph ramp + special glyphs matching wallpaper-scenes.js.
// Unknown names fall back to "ascii".
func GlyphSet(name string) []rune {
	g, ok := glyphSets[name]
	if !ok {
		g = glyphSets["ascii"]
	}
	out := make([]rune, len(g))
	copy(out, g)
	return out
}

// Hash matches JS wallpaper-scenes.js hash(x, y) using exact 32-bit signed multiplication
// and unsigned logical right shifts.
func Hash(x, y int32) float64 {
	h := (x * 374761393) ^ (y * 668265263)
	h = (h ^ int32(uint32(h)>>13)) * 1274126177
	return float64(uint32(h^int32(uint32(h)>>16))) / 4294967296.0
}

// Noise computes smooth 2D value noise matching wallpaper-scenes.js noise(x, y).
func Noise(x, y float64) float64 {
	xi := int32(math.Floor(x))
	yi := int32(math.Floor(y))
	xf := x - float64(xi)
	yf := y - float64(yi)
	u := xf * xf * (3 - 2*xf)
	v := yf * yf * (3 - 2*yf)
	a := Hash(xi, yi)
	b := Hash(xi+1, yi)
	c := Hash(xi, yi+1)
	d := Hash(xi+1, yi+1)
	return a + (b-a)*u + (c-a)*v + (a-b-c+d)*u*v
}

// Fbm computes 3-octave fractional Brownian motion matching wallpaper-scenes.js fbm(x, y).
func Fbm(x, y float64) float64 {
	return Noise(x, y)*0.57 +
		Noise(x*2.03+17.1, y*2.03+9.7)*0.29 +
		Noise(x*4.07+3.3, y*4.07+41.9)*0.14
}

// Tri returns a triangle wave in [0, 1] matching wallpaper-scenes.js tri(x).
func Tri(x float64) float64 {
	return 1 - math.Abs(2*(x-math.Floor(x))-1)
}

// Sat clamps v into [0, 1] matching wallpaper-scenes.js sat(v).
func Sat(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Sm computes smoothstep from a to b matching wallpaper-scenes.js sm(a, b, v).
func Sm(a, b, v float64) float64 {
	v = Sat((v - a) / (b - a))
	return v * v * (3 - 2*v)
}

// Wrap wraps v into [0, m) matching JS ((v % m) + m) % m.
func Wrap(v, m float64) float64 {
	return math.Mod(math.Mod(v, m)+m, m)
}

// jsRound matches JavaScript Math.round(v) (half toward +Inf).
func jsRound(v float64) float64 {
	return math.Floor(v + 0.5)
}

// Voronoi computes jittered-grid Voronoi cell border distance and cell random id.
// Unlike JS which stores id in a module global VID, this returns (dist, id) for goroutine safety.
func Voronoi(x, y, s float64) (dist float64, id float64) {
	x /= s
	y /= s
	xi := int32(math.Floor(x))
	yi := int32(math.Floor(y))
	d1 := 9.0
	d2 := 9.0
	for a := int32(-1); a <= 1; a++ {
		for b := int32(-1); b <= 1; b++ {
			cx := xi + a
			cy := yi + b
			dx := x - float64(cx) - Hash(cx, cy)
			dy := y - float64(cy) - Hash(cy+17, cx+5)
			d := dx*dx + dy*dy
			if d < d1 {
				d2 = d1
				d1 = d
				id = Hash(cx*7+3, cy*13+1)
			} else if d < d2 {
				d2 = d
			}
		}
	}
	return (math.Sqrt(d2) - math.Sqrt(d1)) * s * 0.5, id
}

// DotFill computes a staggered Ben-Day halftone dot check matching wallpaper-scenes.js dotFill.
func DotFill(x, y, s, f float64) bool {
	gy := y / s
	row := int(math.Floor(gy))
	gx := x/s + float64(row%2)*0.5
	return math.Hypot(gx-math.Floor(gx)-0.5, gy-float64(row)-0.5) < f*0.5
}

// Stars draws twinkling background stars when y < top, matching wallpaper-scenes.js stars().
func Stars(o *CellOut, i, j int, t float64, c int, y, top float64) bool {
	h := Hash(int32(i), int32(j))
	if y < top && h > 0.987 {
		base := 0.35
		g := 1
		if h > 0.997 {
			base = 0.9
			g = 6
		}
		o.V = base * (0.6 + 0.4*math.Sin(t*1.7+h*80))
		o.C = c
		o.G = g
		return true
	}
	return false
}
