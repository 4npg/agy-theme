package scenes

import (
	"math"

	"github.com/agy/agy-theme/internal/catalog"
)

type alpLayer struct {
	base, height, freq, phase float64
	color                     string
}

var (
	cloudsList = [10][4]float64{
		{0.04, 0.16, 0.15, 0.02},
		{0.3, 0.1, 0.09, 0.03},
		{0.62, 0.2, 0.1, 0.025},
		{0.9, 0.14, 0.17, 0.018},
		{0.16, 0.45, 0.12, 0.022},
		{0.82, 0.48, 0.13, 0.02},
		{0.47, 0.36, 0.07, 0.035},
		{0.06, 0.78, 0.13, 0.02},
		{0.93, 0.82, 0.15, 0.017},
		{0.62, 0.7, 0.08, 0.03},
	}
	cloudBumps = [4][3]float64{
		{-0.55, -0.18, 0.34},
		{-0.15, -0.4, 0.44},
		{0.3, -0.32, 0.38},
		{0.66, -0.14, 0.26},
	}
	boatsList = [5][5]float64{
		{0.08, 0.2, 0.24, 0.008, -0.5},
		{0.88, 0.16, 0.2, 0.006, 0.4},
		{0.82, 0.64, 0.23, 0.007, -0.3},
		{0.1, 0.7, 0.26, 0.009, 0.55},
		{0.45, 0.4, 0.14, 0.005, 0.15},
	}
	pinesList = [5][3]float64{
		{0.06, 0.95, 0.5},
		{0.33, 0.97, 0.26},
		{-0.07, 0.94, 0.56},
		{-0.22, 0.98, 0.36},
		{-0.01, 0.9, 0.28},
	}
	stalksList = [10][3]float64{
		{0.05, 1, 0.022},
		{-0.06, 1, 0.024},
		{0.2, 0.85, 0.018},
		{-0.21, 0.9, 0.019},
		{0.12, 0.62, 0.014},
		{-0.13, 0.7, 0.016},
		{0.3, 0.42, 0.01},
		{-0.31, 0.45, 0.011},
		{0.4, 0.28, 0.008},
		{-0.42, 0.3, 0.008},
	}
	maplesList = [3][3]float64{
		{0.14, 0.5, 0.26},
		{-0.13, 0.46, 0.29},
		{0.36, 0.66, 0.1},
	}
	alpsLayers = [4]alpLayer{
		{0.62, 0.2, 2.1, 0.3, "#e3d6ee"},
		{0.7, 0.22, 1.5, 0.8, "#cdbfe4"},
		{0.8, 0.2, 1.1, 0.1, "#b3a5d6"},
		{0.9, 0.14, 0.8, 0.55, "#9a8dc8"},
	}
	reefCorals = [6][4]float64{
		{0.06, 0.3, 0.07, 1},
		{0.18, 0.18, 0.06, 2},
		{0.3, 0.12, 0.05, 3},
		{-0.07, 0.34, 0.08, 3},
		{-0.2, 0.2, 0.06, 1},
		{-0.32, 0.14, 0.05, 2},
	}
	oasisPalms = [3][5]float64{
		{0.06, 0.84, 0.34, 0.25, 0},
		{0.3, 0.83, 0.26, -0.3, 1},
		{0.18, 0.8, 0.2, 0.15, 2},
	}
	windmillTowers = [3][4]float64{
		{0.17, 0.74, 0.28, 0.5},
		{-0.15, 0.72, 0.22, -0.4},
		{-0.34, 0.7, 0.12, 0.6},
	}
	tulipBands   = [6]int{4, 7, 5, 8, 6, 7}
	islandPalmsL = [2][4]float64{
		{-0.06, 0.3, 0.25, 0},
		{0.06, 0.22, -0.3, 1},
	}
	islandPalmsR = [1][4]float64{
		{0, 0.22, -0.2, 2},
	}
	zenStones = [5][3]float64{
		{0.16, 0.32, 0.1},
		{0.32, 0.74, 0.07},
		{-0.17, 0.52, 0.12},
		{-0.33, 0.2, 0.06},
		{0.07, 0.86, 0.05},
	}
	palmFronds       = [6]float64{-2.9, -2.35, -1.85, -1.3, -0.8, -0.25}
	balloonXs        = [6]float64{0.08, 0.22, 0.34, -0.08, -0.22, -0.34}
	balloonColors    = [6][2]int{{0, 1}, {2, 4}, {3, 1}, {6, 4}, {0, 4}, {2, 1}}
	bambooLeafGlyphs = [4]int{17, 3, 18, 16}
	zenPetalGlyphs   = [4]int{20, 21, 17, 18}

	// Precomputed read-only flower clusters for sakura branches (initialized once in init).
	branchFlowersR [][5]float64
	branchFlowersL [][5]float64
)

func cumulus(u, v float64, k int) bool {
	if v > 0 {
		return false
	}
	if u*u+(v/0.3)*(v/0.3) < 1 {
		return true
	}
	for b := 0; b < 4; b++ {
		B := cloudBumps[b]
		r := B[2] * (0.8 + 0.4*Hash(int32(k), int32(b)))
		du := u - B[0]
		dv := v - B[1]*(0.85+0.3*Hash(int32(b), int32(k)))
		if du*du+dv*dv < r*r {
			return true
		}
	}
	return false
}

func meadowY(x float64, L int) float64 {
	if L != 0 {
		return 0.76 - 0.06*math.Sin(x*2.6+1) - 0.03*Noise(x*3, 7)
	}
	return 0.88 - 0.06*math.Sin(x*1.6-0.4) - 0.02*Noise(x*4, 3)
}

func alpY(x float64, L int) float64 {
	D := alpsLayers[L]
	return D.base - D.height*(math.Pow(Tri(x*D.freq+D.phase), 1.8)*0.75+0.25*Tri(x*D.freq*2.7+D.phase*3)) - 0.015*Fbm(x*9, float64(L))
}

func branchY(b, span float64, right bool) float64 {
	mult := 0.22
	if right {
		mult = 0.3
	}
	return 0.02 + mult*math.Pow(math.Max(0, b)/span, 1.5)
}

func buildBranchFlowers(right bool) [][5]float64 {
	span := 0.55
	if right {
		span = 0.85
	}
	out := make([][5]float64, 0, 26)
	for k := 0; k < 26; k++ {
		bs := span * (0.04 + 0.037*float64(k))
		if bs > span {
			break
		}
		seed := k
		if !right {
			seed = k + 40
		}
		r := 0.026 + 0.016*Hash(int32(seed), 9)
		out = append(out, [5]float64{
			bs + (Hash(int32(seed), 8)-0.5)*0.05,
			branchY(bs, span, right) + (Hash(int32(seed), 7)-0.5)*0.11,
			r,
			float64(seed),
			float64(k),
		})
	}
	return out
}

func branch(x, y, t, A float64, o *CellOut, right bool) bool {
	s := x
	span := 0.55
	maxY := 0.36
	flowers := branchFlowersL
	if right {
		s = A - x
		span = 0.85
		maxY = 0.44
		flowers = branchFlowersR
	}
	if s < -0.04 || s > span+0.06 || y > maxY {
		return false
	}
	sway := 0.006 * math.Sin(t*0.6+s*3)
	for k := 0; k < len(flowers); k++ {
		fl := flowers[k]
		r := fl[2]
		ds := s - fl[0]
		dy := y - fl[1] - sway
		if ds > r || ds < -r || dy > r || dy < -r {
			continue
		}
		d := math.Hypot(ds, dy)
		if d > r {
			continue
		}
		a := math.Atan2(dy, ds) + fl[3] + math.Sin(t*0.4+fl[4])*0.2
		petal := r * (0.62 + 0.38*math.Abs(math.Cos(a*2.5)))
		if d < petal {
			o.T = 1
			if d < r*0.24 {
				o.C = 2
			} else if d > petal*0.75 {
				o.C = 1
			} else {
				o.C = 0
			}
			return true
		}
	}
	if s >= 0 && s <= span && math.Abs(y-branchY(s, span, right)-sway) < 0.02*(1-s/span)+0.005 {
		o.T = 1
		o.C = 3
		return true
	}
	if s > span*0.3 && s < span*0.62 {
		q := (s - span*0.3) / (span * 0.32)
		if math.Abs(y-branchY(span*0.3, span, right)-q*0.12-sway) < 0.008+0.006*(1-q) {
			o.T = 1
			o.C = 3
			return true
		}
	}
	return false
}

func palm(x, y, cx, base, h, lean, t, k float64) int {
	s := (base - y) / h
	if s > 0 && s < 1 && math.Abs(x-cx-lean*s*s*h) < h*(0.045-0.02*s) {
		return 1
	}
	dx := x - cx - lean*h
	dy := y - base + h
	r := math.Hypot(dx, dy)
	L := h * 0.55
	if r > L {
		return 0
	}
	ang := math.Atan2(dy, dx)
	q := r / L
	for f := 0; f < 6; f++ {
		dir := 1.0
		if palmFronds[f] < -math.Pi/2 {
			dir = -1.0
		}
		th := palmFronds[f] + 0.06*math.Sin(t*0.8+float64(f)+k*2) + dir*q*q*1.1
		d := math.Atan2(math.Sin(ang-th), math.Cos(ang-th))
		if math.Abs(d) < 0.03+0.14*(1-q)*math.Min(1, q*4) {
			if d > 0 {
				return 3
			}
			return 2
		}
	}
	return 0
}

func onBlade(dx, dy, a float64, n int, L, w float64) bool {
	r := math.Hypot(dx, dy)
	if r > L {
		return false
	}
	ang := math.Atan2(dy, dx)
	for b := 0; b < n; b++ {
		diff := ang - a - float64(b)*2*math.Pi/float64(n)
		if math.Cos(diff) > 0 && math.Abs(math.Sin(diff))*r < w*(0.4+0.6*r/L) {
			return true
		}
	}
	return false
}

func init() {
	branchFlowersR = buildBranchFlowers(true)
	branchFlowersL = buildBranchFlowers(false)

	// 1. clouds
	Registry["clouds"] = &SceneDef{
		Pal:  []string{"#ffffff", "#f4f9fd", "#cfe1ee", "#ffffff", "#4b7592", "#ecf8ff"},
		Ink:  "#8aa8bd",
		InkA: 0.42,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#5aaee6"}, {0.6, "#a6d6f3"}, {1, "#d3eefb"}})
			g.Glow(w*0.86, h*0.04, h*0.8, "#fff6dcd0")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for b := 0; b < 6; b++ {
				p.PX[b] = Wrap(t*0.035+float64(b)*0.045+float64(b%2)*0.02, A+0.6) - 0.3
				p.PY[b] = 0.3 + 0.025*math.Sin(float64(b)*2.3) + 0.006*math.Sin(t*2+float64(b))
				if math.Sin(t*6+float64(b)*1.7) > 0 {
					p.PZ[b] = 12
				} else {
					p.PZ[b] = 13
				}
			}
			for k := 0; k < len(cloudsList); k++ {
				C := cloudsList[k]
				p.PX[10+k] = Wrap(A*C[0]+t*C[3], A+0.8) - 0.4
				p.PY[10+k] = C[1] + 0.006*math.Sin(t*0.3+float64(k))
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for b := 0; b < 6; b++ {
				if math.Abs(x-p.PX[b]) < o.CW*0.5 && math.Abs(y-p.PY[b]) < o.CH*0.5 {
					o.G = int(p.PZ[b])
					o.C = 4
					o.V = 1
					return
				}
			}
			for k := 0; k < len(cloudsList); k++ {
				s := cloudsList[k][2]
				u := (x - p.PX[10+k]) / s
				v := (y - p.PY[10+k]) / s
				if u < -1.15 || u > 1.15 || v < -1 || v > 0.05 {
					continue
				}
				if cumulus(u, v, k) {
					o.T = 1
					if v > -0.12 {
						o.C = 2
					} else if !cumulus(u, v-0.1, k) {
						o.C = 0
					} else {
						o.C = 1
					}
					return
				}
				if cumulus(u*0.94, v*0.9-0.02, k) && Hash(int32(i), int32(j)) > 0.55 {
					o.V = 0.55
					o.C = 3
					o.G = 1
					return
				}
			}
			h := Hash(int32(i), int32(j))
			if h > 0.986 {
				o.V = 0.3 + 0.15*math.Sin(t*1.5+h*40)
				o.C = 5
				o.G = 1
			}
		},
	}

	// 2. boats
	Registry["boats"] = &SceneDef{
		Pal:  []string{"#ffffff", "#e3eeeb", "#5f9c94", "#ffffff", "#7fb0a8", "#e8a85a", "#bcd6d0"},
		Ink:  "#86a49c",
		InkA: 0.36,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#8fc9c1"}, {0.5, "#b0dbd3"}, {1, "#cfe9e1"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 5; k++ {
				B := boatsList[k]
				s := B[2] * 1.15
				cx := Wrap(A*B[0]+t*B[3], A+0.6) - 0.3
				cy := B[1] + 0.01*math.Sin(t*0.9+float64(k)*2)
				dx := x - cx
				dy := y - cy
				if dx < -s*0.75 || dx > s*0.75 || dy < -s*0.65 || dy > s*0.6 {
					continue
				}
				tilt := 0.06 * math.Sin(t*0.8+float64(k)*1.3)
				u := (dx - dy*tilt) / s
				v := (dy + dx*tilt) / s
				au := math.Abs(u)
				if v >= 0 && v < 0.2 && au < 0.62-v*1.15 {
					o.T = 1
					if v < 0.07 {
						o.C = 0
					} else if au > 0.5-v*1.15 {
						o.C = 6
					} else {
						o.C = 1
					}
					return
				}
				if v < 0 && v > -0.55 && au < 0.3*(1+v/0.55) {
					o.T = 1
					if u < 0 {
						o.C = 0
					} else {
						o.C = 6
					}
					return
				}
				if v > 0.24 && v < 0.5 {
					m := 0.5 - (v-0.24)*0.8
					if au < m && Hash(int32(i), int32(j)+int32(math.Floor(t*3))) > 0.45 {
						o.G = 14
						o.C = 4
						o.V = 0.75 - (v-0.24)*1.6
						return
					}
				}
			}
			wn := Noise(x*3.2+t*0.05, y*7-t*0.03)*8 + Noise(x*9-t*0.04, y*16)*0.8
			wl := math.Abs(wn - jsRound(wn))
			if wl < 0.06 && Hash(int32(i>>1), int32(j)) > 0.3 {
				o.G = 14
				o.C = 2
				o.V = 0.7
				return
			}
			h := Hash(int32(i), int32(j))
			if h > 0.988 {
				o.V = 0.45 * (0.5 + 0.5*math.Sin(t*2+h*70))
				o.C = 3
				o.G = 1
			}
		},
	}

	// 3. sakura
	Registry["sakura"] = &SceneDef{
		Pal:  []string{"#f59cbc", "#fdd3e2", "#c9446f", "#5a3a40", "#ec8fb0", "#f4d4df", "#ffffff", "#ecbccd"},
		Ink:  "#a65a74",
		InkA: 0.34,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f7c9d8"}, {0.6, "#fbe3eb"}, {1, "#fdf1f5"}})
			g.Glow(w*0.5, h*0.78, h*0.5, "#fff4e6c0")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 44; k++ {
				p.PX[k] = Wrap(Hash(int32(k), 1)*(A+0.4)+t*0.035*(0.6+Hash(int32(k), 2)), A+0.4) - 0.2 + 0.02*math.Sin(t*1.2+float64(k))
				p.PY[k] = Wrap(Hash(int32(k), 3)*1.1+t*0.045*(0.6+Hash(int32(k), 4)), 1.1) - 0.05
				if Hash(int32(k), 5) > 0.55 {
					p.PZ[k] = -1
				} else if math.Sin(t*3+float64(k)) > 0 {
					p.PZ[k] = 6
				} else {
					p.PZ[k] = 15
				}
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 44; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.5 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					if p.PZ[k] < 0 {
						o.T = 1
						o.C = 1
					} else {
						o.G = int(p.PZ[k])
						o.C = 4
						o.V = 1
					}
					return
				}
			}
			if branch(x, y, t, A, o, true) || branch(x, y, t, A, o, false) {
				return
			}
			near := 0.87 + 0.04*math.Sin(x*3.4+2) + 0.02*Noise(x*6, 4)
			far := 0.78 + 0.06*math.Sin(x*2.1+1) + 0.04*Noise(x*4, 3)
			if y > near {
				o.T = 1
				o.C = 7
				return
			}
			if y > far {
				o.T = 1
				o.C = 5
				return
			}
			if Hash(int32(i), int32(j)) > 0.992 {
				o.V = 0.4
				o.C = 6
				o.G = 1
			}
		},
	}

	// 4. snow
	Registry["snow"] = &SceneDef{
		Pal:  []string{"#ffffff", "#20443a", "#2e5e4d", "#f7fbff", "#ffffff", "#dbe7f0", "#b3c8da", "#6b4b36", "#ffd27a", "#f4f8fc"},
		Ink:  "#6f8ba1",
		InkA: 0.36,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#9fbbd6"}, {0.55, "#c4d7e8"}, {1, "#e9f1f8"}})
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 64; k++ {
				z := Hash(int32(k), 9)
				p.PX[k] = Hash(int32(k), 1)*A + 0.03*math.Sin(t*(0.5+z)+float64(k))
				p.PY[k] = Wrap(Hash(int32(k), 2)+t*(0.025+0.05*z), 1.1) - 0.05
				p.PZ[k] = z
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 64; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.55 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					z := p.PZ[k]
					if z > 0.62 {
						o.T = 1
						o.C = 0
					} else {
						if z > 0.4 {
							o.G = 6
						} else {
							o.G = 1
						}
						o.C = 0
						o.V = 1
					}
					return
				}
			}
			for k := 0; k < len(pinesList); k++ {
				P := pinesList[k]
				h := P[2]
				q := (y - P[1] + h) / h
				if q < 0 || q > 1 {
					continue
				}
				px := P[0]
				if px < 0 {
					px = A + px
				}
				dx := x - px
				if q > 0.86 {
					if math.Abs(dx) < h*0.045 {
						o.T = 1
						o.C = 7
						return
					}
					continue
				}
				tier := math.Mod(q*4.2, 1.0)
				hw := h * 0.36 * (q*0.75 + 0.25) * (0.62 + 0.38*tier)
				if math.Abs(dx) < hw {
					o.T = 1
					if tier < 0.2 || (math.Abs(dx) > hw-0.01 && tier < 0.4) {
						o.C = 3
					} else if dx < 0 {
						o.C = 2
					} else {
						o.C = 1
					}
					return
				}
			}
			{
				cx := 0.21
				dx := x - cx
				base := 0.935
				if math.Abs(dx) < 0.07 && y < base && y > base-0.1 {
					ry := base - 0.065 - (0.07-math.Abs(dx))*0.5
					if y < ry {
						if y > ry-0.03 {
							o.T = 1
							o.C = 3
							return
						}
					} else {
						o.T = 1
						if math.Abs(dx-0.025) < 0.012 && y > base-0.055 && y < base-0.025 {
							o.C = 8
						} else {
							o.C = 7
						}
						return
					}
				}
			}
			if y > 0.93+0.015*math.Sin(x*3) {
				o.T = 1
				if Noise(x*20, y*20) > 0.6 {
					o.C = 5
				} else {
					o.C = 4
				}
				return
			}
			m := 0.7 - 0.2*Tri(x*1.1+0.35) - 0.08*Tri(x*2.9+0.1) - 0.02*Fbm(x*8, 1)
			if y > m {
				o.T = 1
				if y < m+0.05+0.03*Noise(x*20, 3) {
					o.C = 9
				} else {
					o.C = 6
				}
				return
			}
		},
	}

	// 5. meadow
	Registry["meadow"] = &SceneDef{
		Pal:  []string{"#ffffff", "#8cbc6a", "#4f8a3e", "#7cb653", "#f2c94c", "#e8698a", "#f08a3c", "#5a7fd8", "#3f7a3a", "#74b04e", "#6b4a2e"},
		Ink:  "#2f5a2a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#a9d6f0"}, {0.55, "#def0f2"}, {1, "#e9f4e2"}})
			g.Glow(w*0.2, h*0.1, h*0.5, "#fff8d880")
			for L := 1; L >= 0; L-- {
				col := "#9ccb7c"
				if L != 0 {
					col = "#b7d79c"
				}
				pts := make([]Point, 0, int(w/4)+4)
				pts = append(pts, Point{0, h})
				for px := 0.0; px <= w+4; px += 4 {
					pts = append(pts, Point{px, meadowY(px/h, L) * h})
				}
				pts = append(pts, Point{w, h})
				g.FillPoly(pts, SolidFill(col), 1.0)
			}
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 6; k++ {
				p.PX[k] = Wrap(Hash(int32(k), 1)*A+t*0.015+0.05*math.Sin(t*0.6+float64(k)), A+0.2) - 0.1
				p.PY[k] = 0.5 + 0.25*Hash(int32(k), 2) + 0.04*math.Sin(t*1.1+float64(k)*2)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 6; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.6 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					if math.Sin(t*14+float64(k)) > 0 {
						o.G = 8
					} else {
						o.G = 16
					}
					if k%2 != 0 {
						o.C = 7
					} else {
						o.C = 6
					}
					o.V = 1
					return
				}
			}
			n := meadowY(x, 0)
			f := meadowY(x, 1)
			dx := x - (A - 0.3)
			if math.Abs(dx) < 0.2 && y < f+0.01 {
				if math.Abs(dx) < 0.012+math.Max(0, y-0.6)*0.06 && y > 0.5 {
					o.T = 1
					o.C = 10
					return
				}
				ex := dx / 0.19
				ey := (y - 0.44) / 0.17
				e := ex*ex + ey*ey
				if e < 1 && Fbm(x*9, y*9+0.3*math.Sin(t*0.8)) > 0.28+e*0.3 {
					o.T = 1
					if Fbm(x*5+3, y*5)-(y-0.44)*1.5 > 0.5 {
						o.C = 9
					} else {
						o.C = 8
					}
					return
				}
			}
			gust := math.Sin(t*1.4 - x*4 + Noise(x*2, t*0.2)*2)
			blade := 16
			if gust > 0.3 {
				blade = 17
			} else if gust < -0.5 {
				blade = 18
			}
			if y > n {
				d := y - n
				h := Hash(int32(i), int32(j))
				if d < 0.05 {
					if h < 0.3 {
						return
					}
					o.G = blade
					if gust > 0.3 {
						o.C = 3
					} else {
						o.C = 2
					}
					o.V = 0.85
					return
				}
				if h > 0.965 {
					o.G = 6
					if h > 0.983 {
						o.C = 4
					} else {
						o.C = 5
					}
					o.V = 1
					return
				}
				if h > 0.55 {
					if gust > 0.3 {
						o.G = 20
					} else {
						o.G = 21
					}
					o.C = 2
					o.V = 0.55
				}
				return
			}
			if y > f {
				h := Hash(int32(i), int32(j))
				if y-f < 0.03 && h > 0.4 {
					o.G = blade
					o.C = 1
					o.V = 0.6
					return
				}
				if h > 0.97 {
					o.G = 6
					o.C = 4
					o.V = 0.6
				}
				return
			}
		},
	}

	// 6. bamboo
	Registry["bamboo"] = &SceneDef{
		Pal:  []string{"#4f8a3c", "#8cc66a", "#b4d3a8", "#5d9c45", "#c9d46a", "#ffffff", "#7a9a5a", "#2f5a26", "#9fc28e"},
		Ink:  "#2c4f24",
		InkA: 0.28,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#d8ead6"}, {0.6, "#eef5e6"}, {1, "#d4e4c8"}})
			g.Glow(w*0.5, h*0.2, h*0.8, "#ffffffa0")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 14; k++ {
				p.PX[k] = Wrap(Hash(int32(k), 1)*A-t*0.02+0.04*math.Sin(t*0.8+float64(k)), A+0.1) - 0.05
				p.PY[k] = Wrap(Hash(int32(k), 2)+t*(0.03+0.03*Hash(int32(k), 3)), 1.1) - 0.05
				p.PZ[k] = float64(int(math.Floor(t*3+float64(k))) % 4)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 14; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.55 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					idx := int(p.PZ[k])
					if idx < 0 {
						idx += 4
					}
					o.G = bambooLeafGlyphs[idx]
					if k%3 != 0 {
						o.C = 3
					} else {
						o.C = 4
					}
					o.V = 1
					return
				}
			}
			for s := 0; s < len(stalksList); s++ {
				S := stalksList[s]
				z := S[1]
				w := S[2]
				sx := S[0]
				if sx < 0 {
					sx = A + sx
				}
				omy := 1 - y
				dx := x - sx - 0.02*z*omy*omy*math.Sin(t*0.5+float64(s)*1.7)
				if math.Abs(dx) < w && y < 0.95 {
					o.T = 1
					if z < 0.5 {
						o.C = 2
					} else if Wrap(y+Hash(int32(s), 1), 0.14) < 0.012 {
						o.C = 7
					} else if dx < -w*0.3 {
						o.C = 1
					} else {
						o.C = 0
					}
					return
				}
				for l := 0; l < 3; l++ {
					side := -1.0
					if Hash(int32(s), int32(l+7)) > 0.5 {
						side = 1.0
					}
					L := 0.05 + 0.07*z
					u := (dx*side - w) / L
					if u < 0 || u > 1 {
						continue
					}
					py := 0.1 + 0.55*Hash(int32(s), int32(l+3)) + 0.05*u*u + 0.006*math.Sin(t*1.3+float64(s)+float64(l))
					t2u := 2*u - 1
					th := (0.004+0.01*z)*(1-t2u*t2u) + o.CH*0.3
					if math.Abs(y-py) < th {
						if side > 0 {
							o.G = 18
						} else {
							o.G = 17
						}
						if z < 0.5 {
							o.C = 8
						} else {
							o.C = 3
						}
						o.V = 1
						return
					}
				}
			}
			if y > 0.93 {
				h := Hash(int32(i), int32(j))
				if h > 0.4 {
					if h > 0.8 {
						o.G = 20
					} else {
						o.G = 21
					}
					o.C = 6
					o.V = 0.7
				}
				return
			}
			if y > 0.55 {
				m := Noise(x*2+t*0.02, y*4)
				if m > 0.62 {
					o.V = (m - 0.62) * 2.5
					o.C = 5
					o.G = 3
				}
			}
		},
	}

	// 7. tide
	Registry["tide"] = &SceneDef{
		Pal:  []string{"#fff3c4", "#ffc58a", "#ffffff", "#ffffff", "#f2dcb6", "#dcc092", "#4a5a6e", "#fffaf2", "#5aa4b8", "#ffe2a8"},
		Ink:  "#a88a60",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f9d6c4"}, {0.47, "#ffe7cf"}, {0.48, "#bfe0e6"}, {0.75, "#9ccfdb"}, {1, "#86c2d0"}})
			g.Glow(w-h*0.45, h*0.46, h*0.5, "#fff3c890")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			H := 0.48
			sx := A - 0.3
			for b := 0; b < 3; b++ {
				bx := Wrap(t*0.02+float64(b)*0.09+0.3, A+0.3) - 0.15
				by := 0.18 + 0.05*float64(b) + 0.01*math.Sin(t*0.7+float64(b))
				if math.Abs(x-bx) < o.CW*0.5 && math.Abs(y-by) < o.CH*0.5 {
					if math.Sin(t*4+float64(b)*2) > 0 {
						o.G = 12
					} else {
						o.G = 13
					}
					o.C = 6
					o.V = 0.9
					return
				}
			}
			if y < H {
				d := math.Hypot(x-sx, y-H)
				if d < 0.1 {
					o.T = 1
					if d < 0.075 {
						o.C = 0
					} else {
						o.C = 1
					}
					return
				}
				if d < 0.16 && Hash(int32(i), int32(j)) > 0.4 {
					o.V = (1 - (d-0.1)/0.06) * 0.6
					o.C = 9
					o.G = 1
					return
				}
				if y < 0.4 && Noise(x*1.4-t*0.006, y*14) > 0.7 {
					o.V = 0.55
					o.C = 7
					o.G = 3
				}
				return
			}
			shore := 0.9 + 0.025*math.Sin(t*0.5) + 0.015*math.Sin(x*3.1+t*0.3)
			if y > shore {
				o.T = 1
				if y < shore+0.012 {
					o.C = 3
				} else if y < shore+0.04 {
					o.C = 5
				} else {
					o.C = 4
				}
				return
			}
			z := (y - H) / (1 - H)
			if math.Abs(x-sx) < 0.03+z*0.25 && Hash(int32(i), int32(j)+int32(math.Floor(t*4))) > 0.6-z*0.2 {
				o.G = 3
				o.C = 9
				o.V = 0.8 - z*0.5
				return
			}
			band := Wrap(1.2/(z+0.08)+t*0.18+0.15*math.Sin(x*3+z*4), 1)
			if band < 0.1+z*0.1 {
				o.G = 14
				if band < 0.04 {
					o.C = 2
				} else {
					o.C = 8
				}
				o.V = 0.4 + 0.5*z
			}
		},
	}

	// 8. autumn
	Registry["autumn"] = &SceneDef{
		Pal:  []string{"#d9482f", "#ee8a2e", "#f4c04a", "#b8532a", "#a8361f", "#6a4530", "#d9a066"},
		Ink:  "#7a3a1a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f7e2c4"}, {0.7, "#f4dcbc"}, {1, "#ecc8a0"}})
			g.Glow(w*0.5, h*0.35, h*0.7, "#fff2d880")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 40; k++ {
				z := Hash(int32(k), 9)
				p.PX[k] = Wrap(Hash(int32(k), 1)*A+t*(0.015+0.02*z)+0.05*math.Sin(t*(0.6+z)+float64(k)), A+0.1) - 0.05
				p.PY[k] = Wrap(Hash(int32(k), 2)+t*(0.025+0.035*z), 1.1) - 0.05
				p.PZ[k] = z
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 40; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.55 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					z := p.PZ[k]
					if z > 0.8 {
						o.T = 1
						o.C = k % 3
					} else {
						idx := int(math.Floor(t*(2+3*z)+float64(k))) % 4
						if idx < 0 {
							idx += 4
						}
						o.G = bambooLeafGlyphs[idx]
						o.C = k % 4
						o.V = 1
					}
					return
				}
			}
			for k := 0; k < len(maplesList); k++ {
				T := maplesList[k]
				r := T[2]
				tx := T[0]
				if tx < 0 {
					tx = A + tx
				}
				dx := x - tx
				if math.Abs(dx) > r*1.15 {
					continue
				}
				if y > T[1]+r*0.5 && y < 0.92 && math.Abs(dx) < r*0.09+math.Max(0, y-0.82)*0.15 {
					o.T = 1
					o.C = 5
					return
				}
				ex := dx / r
				ey := (y - T[1]) / (r * 0.8)
				e := ex*ex + ey*ey
				if e < 1 && Fbm(x*7+float64(k)*3, y*7+0.2*math.Sin(t*0.7)) > 0.3+e*0.28 {
					n := Fbm(x*4+9, y*4)
					o.T = 1
					if e > 0.75 && y > T[1] {
						o.C = 4
					} else if n > 0.58 {
						o.C = 0
					} else if n > 0.44 {
						o.C = 1
					} else {
						o.C = 2
					}
					return
				}
			}
			if y > 0.92+0.01*math.Sin(x*4) {
				h := Hash(int32(i), int32(j))
				o.T = 1
				if h > 0.8 {
					o.C = 1
				} else if h > 0.6 {
					o.C = 0
				} else if h > 0.4 {
					o.C = 2
				} else {
					o.C = 6
				}
			}
		},
	}

	// 9. alpine
	Registry["alpine"] = &SceneDef{
		Pal:  []string{"#ffffff", "#fff7f4", "#fff6e0", "#4a4670", "#6e6aa0", "#efe6f6", "#c9bce2", "#ffbf8a", "#857ab8"},
		Ink:  "#8a80b4",
		InkA: 0.34,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#c7c3ea"}, {0.35, "#efd2dc"}, {0.6, "#ffe2c8"}, {1, "#f6dccb"}})
			g.Glow(w-h*0.6, h*0.5, h*0.5, "#fff1d0a0")
			for L := 0; L < 4; L++ {
				pts := make([]Point, 0, int(w/4)+4)
				pts = append(pts, Point{0, h})
				for px := 0.0; px <= w+4; px += 4 {
					pts = append(pts, Point{px, alpY(px/h, L) * h})
				}
				pts = append(pts, Point{w, h})
				g.FillPoly(pts, SolidFill(alpsLayers[L].color), 1.0)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for b := 0; b < 5; b++ {
				s := float64(b - 2)
				bx := Wrap(t*0.018, A+0.5) - 0.25 - math.Abs(s)*0.03
				by := 0.22 + s*0.018 + 0.005*math.Sin(t*2+float64(b))
				if math.Abs(x-bx) < o.CW*0.5 && math.Abs(y-by) < o.CH*0.5 {
					if math.Sin(t*5+float64(b)) > 0 {
						o.G = 12
					} else {
						o.G = 13
					}
					o.C = 3
					o.V = 0.9
					return
				}
			}
			for L := 3; L >= 0; L-- {
				top := alpY(x, L)
				if y < top {
					continue
				}
				d := y - top
				lit := alpY(x+0.01, L) > top
				if L >= 1 && d < 0.07 && y < 0.56+0.02*Noise(x*12, float64(L)) {
					o.T = 1
					if d < o.CH {
						o.C = 0
					} else {
						o.C = 5
					}
					return
				}
				if d < o.CH*0.8 {
					o.G = 3
					if lit {
						o.C = 1
					} else {
						o.C = 6
					}
					o.V = 0.6 + 0.1*float64(L)
					return
				}
				if L < 3 {
					m := Fbm(x*1.6-t*0.012, y*6+float64(L)) - 0.55
					if m > 0 && d > 0.02 {
						o.V = math.Min(0.7, m*4)
						o.C = 1
						if m > 0.08 {
							o.G = 4
						} else {
							o.G = 3
						}
						return
					}
				}
				litSign := -1.0
				if lit {
					litSign = 1.0
				}
				if L < 3 && Hash(int32(i), int32(j)) > 0.7+0.08*float64(L) && math.Sin((x*30+d*60)*litSign) > 0.4 {
					if lit {
						o.G = 18
						o.C = 5
					} else {
						o.G = 17
						o.C = 8
					}
					o.V = 0.3 + 0.1*float64(L)
				}
				return
			}
			d := math.Hypot(x-(A-0.32), y-0.36)
			if d < 0.07 {
				o.T = 1
				o.C = 2
				return
			}
			if d < 0.15 && Hash(int32(i), int32(j)) > 0.3 {
				o.V = (1 - (d-0.07)/0.08) * 0.9
				o.C = 7
				if d < 0.1 {
					o.G = 2
				} else {
					o.G = 1
				}
			}
		},
	}

	// 10. inkwash
	Registry["inkwash"] = &SceneDef{
		Pal:  []string{"#141414", "#383838", "#626262", "#8e8e8e", "#b8b6b0", "#c4302a", "#f6f2e8"},
		Ink:  "#f6f2e8",
		InkA: 0.25,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f3eee2"}, {1, "#e9e2d2"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			if math.Abs(x-(A-0.07)) < 0.025 && math.Abs(y-0.88) < 0.03 {
				o.T = 1
				if math.Abs(x-(A-0.07)) < 0.012 && math.Abs(y-0.88) < 0.015 && Hash(int32(i), int32(j)) > 0.5 {
					o.C = 6
				} else {
					o.C = 5
				}
				return
			}
			for k := 0; k < 3; k++ {
				bx := Wrap(t*0.012+float64(k)*0.05, A+0.4) - 0.2
				by := 0.18 + float64(k)*0.025 + 0.01*math.Sin(t+float64(k))
				if math.Abs(x-bx) < o.CW*0.5 && math.Abs(y-by) < o.CH*0.5 {
					if math.Sin(t*4+float64(k)) > 0 {
						o.G = 12
					} else {
						o.G = 13
					}
					o.C = 1
					o.V = 1
					return
				}
			}
			{
				q := x / 0.45
				by := 0.05 + 0.12*q*q
				if q < 1 && math.Abs(y-by) < 0.008+0.006*(1-q) {
					o.T = 1
					o.C = 0
					return
				}
				if q < 1 && q > 0.2 && math.Abs(y-by) < 0.05 && Hash(int32(i), int32(j)) > 0.35 {
					if y < by {
						o.G = 18
					} else {
						o.G = 17
					}
					o.C = 1
					o.V = 0.9
					return
				}
			}
			for L := 0; L < 4; L++ {
				peak := 0.0
				for pk := 0; pk < 5; pk++ {
					s := 0.05 + 0.06*Hash(int32(pk), int32(L+5))
					u := (x - Hash(int32(pk), int32(L+1))*A) / s
					peak = math.Max(peak, math.Exp(-(u*u))*(0.12+0.18*Hash(int32(pk), int32(L+9))))
				}
				if peak < 0.03 {
					continue
				}
				top := 0.5 + float64(L)*0.12 - peak - 0.02*Fbm(x*6, float64(L))
				depth := 0.08 + peak*0.9
				if y > top && y < top+depth {
					q := (y - top) / depth
					v := math.Pow(1-q, 1.5) * (0.6 + 0.4*Fbm(x*12, y*12+float64(L)))
					if q < 0.06 || v > 0.62 {
						o.T = 1
						if q < 0.06 {
							c := 3 - L
							if c < 0 {
								c = 0
							}
							o.C = c
						} else {
							o.C = 4 - L
						}
						return
					}
					if v > 0.12 {
						o.V = v + 0.15
						o.C = 4 - L
						return
					}
				}
			}
			{
				dx := x - A*0.2
				sy := 0.86
				if math.Abs(dx) < 0.07 && y > sy && y < sy+0.02-math.Abs(dx)*0.15 {
					o.T = 1
					o.C = 0
					return
				}
				if math.Abs(dx-0.01) < 0.008 && y > sy-0.035 && y <= sy {
					o.T = 1
					o.C = 0
					return
				}
				if math.Abs(dx-0.01) < 0.02 && math.Abs(y-sy+0.04) < 0.006 {
					o.G = 13
					o.C = 0
					o.V = 1
					return
				}
				if y > sy+0.03 && y < sy+0.05 && math.Abs(dx) < 0.1 && math.Sin(x*60+t*0.5) > 0.6 {
					o.G = 14
					o.C = 3
					o.V = 0.6
				}
			}
		},
	}

	// 11. glacier
	Registry["glacier"] = &SceneDef{
		Pal:  []string{"#ffffff", "#dcf4ff", "#aee0f6", "#78c4ea", "#3a92c8", "#1e6496", "#f4fbff", "#8ad0e6"},
		Ink:  "#5a8aa8",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#d8ecf8"}, {0.55, "#f4fafe"}, {0.7, "#e6f2f8"}, {1, "#cfe6f0"}})
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 20; k++ {
				p.PX[k] = A*(0.3+0.4*Hash(int32(k), 1)) + 0.02*math.Sin(t*0.5+float64(k))
				p.PY[k] = Wrap(Hash(int32(k), 2)+t*(0.015+0.015*Hash(int32(k), 3)), 1)
			}
			for k := 20; k < 30; k++ {
				p.PX[k] = A * (0.17 + 0.66*Hash(int32(k), 1))
				p.PZ[k] = Wrap(t*0.3+Hash(int32(k), 4)*4, 1.6)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			ex := (x - A/2) / (A * 0.36)
			ey := (y - 0.5) / 0.46
			e := ex*ex + ey*ey
			if e > 1 || y < 0.08 {
				edge, vid := Voronoi(x, y, 0.09)
				topExtra := 0.0
				if y < 0.08 {
					topExtra = 0.5
				}
				depth := math.Min(1, (math.Sqrt(e)-1)*2.2+topExtra)
				o.T = 1
				if edge < 0.006 {
					if depth > 0.6 {
						o.C = 3
					} else {
						o.C = 0
					}
				} else {
					c := 1 + int(math.Floor(depth*3+vid*2))
					if c > 5 {
						c = 5
					}
					o.C = c
				}
				return
			}
			for k := 20; k < 30; k++ {
				ix := p.PX[k]
				q := (ix - A/2) / (A * 0.36)
				lip := 0.5 - 0.46*math.Sqrt(math.Max(0, 1-q*q))
				ln := 0.04 + 0.08*Hash(int32(k), 6)
				if y > lip && y < lip+ln && math.Abs(x-ix) < 0.012*(1-(y-lip)/ln)+o.CW*0.3 {
					o.T = 1
					o.C = 2
					return
				}
				if p.PZ[k] < 1 && math.Abs(x-ix) < o.CW*0.5 && math.Abs(y-lip-ln-p.PZ[k]*0.5) < o.CH*0.5 {
					o.G = 16
					o.C = 4
					o.V = 0.9
					return
				}
			}
			for k := 0; k < 20; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.5 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					o.G = 6
					o.C = 3
					o.V = 0.9
					return
				}
			}
			if y > 0.8 {
				if math.Sin(x*40+y*200-t) > 0.7 {
					o.V = 0.5
					o.C = 7
					o.G = 14
				} else {
					o.T = 1
					o.C = 1
				}
				return
			}
			m := 0.7 - 0.12*Tri(x*2.2+0.3) - 0.04*Noise(x*8, 2)
			if y > m {
				o.T = 1
				if y < m+0.02 {
					o.C = 0
				} else {
					o.C = 2
				}
				return
			}
			if Wrap(x*0.8-y*0.6+t*0.02, 0.25) < 0.05 {
				o.V = 0.3
				o.C = 6
				o.G = 1
			}
		},
	}

	// 12. balloons
	Registry["balloons"] = &SceneDef{
		Pal:  []string{"#ff7aa8", "#ffe07a", "#7ad0f0", "#8ae0b0", "#ffffff", "#a8745a", "#c8a0f8", "#cfeec0", "#f4ecb0", "#b8e0a8"},
		Ink:  "#6a4a3a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f2c4dc"}, {0.5, "#ffe2ee"}, {0.75, "#fff2e6"}, {1, "#eef4dc"}})
			g.Glow(w*0.5, h*0.74, h*0.5, "#fff8e8a0")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 6; k++ {
				z := 0.6 + 0.4*Hash(int32(k), 5)
				bx := balloonXs[k]
				if bx < 0 {
					bx = A + bx
				}
				p.PX[k] = bx + 0.02*math.Sin(t*0.2+float64(k))
				p.PY[k] = 0.65 - Wrap(Hash(int32(k), 2)+t*(0.006+0.006*z), 0.8)*0.75
				p.PZ[k] = z
				p.NAPC[k] = float64(balloonColors[k][0])
				p.NAPF[k] = float64(balloonColors[k][1])
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 6; k++ {
				r := 0.05*p.PZ[k] + 0.015
				dx := x - p.PX[k]
				dy := y - p.PY[k]
				if math.Abs(dx) > r*1.2 || dy < -r*1.3 || dy > r*1.6 {
					continue
				}
				rx := r
				if dy > 0 {
					rx = r * math.Max(0.15, 1-dy/(r*1.25))
				}
				u := dx / rx
				v := math.Min(0, dy) / (r * 1.15)
				if u*u+v*v < 1 && dy < r*1.1 {
					o.T = 1
					if int(math.Floor((dx/rx+1)*2.5))%2 != 0 {
						o.C = int(p.NAPF[k])
					} else {
						o.C = int(p.NAPC[k])
					}
					return
				}
				if dy > r*1.32 && dy < r*1.55 && math.Abs(dx) < r*0.2 {
					o.T = 1
					o.C = 5
					return
				}
				if dy > r*1.1 && dy < r*1.32 && math.Abs(math.Abs(dx)-r*0.16) < o.CW*0.5 {
					o.G = 16
					o.C = 5
					o.V = 0.8
					return
				}
			}
			if y > 0.75 {
				z := (y - 0.75) / 0.25
				u := (x - A/2) / (z + 0.25)
				row := int32(math.Floor(1 / (z + 0.12)))
				col := int32(math.Floor(u * 2.2))
				if math.Abs(Wrap(u*2.2, 1)-0.5) > 0.47 {
					o.G = 16
					o.C = 9
					o.V = 0.5
					return
				}
				o.T = 1
				o.C = 7 + int(math.Floor(Hash(col, row)*3))
				return
			}
			m := Noise(x*1.5-t*0.01, y*6)
			if y < 0.5 && m > 0.7 {
				o.V = 0.5
				o.C = 4
				o.G = 3
			}
		},
	}

	// 13. reef
	Registry["reef"] = &SceneDef{
		Pal:  []string{"#ffffff", "#ff7a8a", "#ffb04a", "#a87aff", "#ffe060", "#3a8ad0", "#f6e8c4", "#e0cc9a", "#3ab8b0"},
		Ink:  "#4a6a7a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#6ad4e6"}, {0.5, "#9ae2ee"}, {1, "#c4eeee"}})
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 12; k++ {
				dir := -1.0
				if k%2 != 0 {
					dir = 1.0
				}
				p.PX[k] = Wrap(dir*t*(0.03+0.03*Hash(int32(k), 1))+Hash(int32(k), 2)*3, A+0.3) - 0.15
				p.PY[k] = 0.2 + 0.55*Hash(int32(k), 3) + 0.015*math.Sin(t+float64(k))
				p.PZ[k] = dir
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 12; k++ {
				dx := (x - p.PX[k]) * p.PZ[k]
				dy := y - p.PY[k]
				if math.Abs(dy) < 0.014 && dx > -0.04 && dx < 0.025 {
					if dx > -0.012 && (dx/0.025)*(dx/0.025)+(dy/0.012)*(dy/0.012) < 1 {
						o.T = 1
						if k%3 != 0 {
							o.C = 4
						} else {
							o.C = 5
						}
						return
					}
					if dx <= -0.012 && math.Abs(dy) < (-0.012-dx)*0.5 {
						o.T = 1
						if k%3 != 0 {
							o.C = 2
						} else {
							o.C = 5
						}
						return
					}
				}
			}
			for c := 0; c < len(reefCorals); c++ {
				rc := reefCorals[c]
				cx := rc[0]
				X := cx
				if cx < 0 {
					X = A + cx
				}
				q := (0.9 - y) / rc[1]
				if q < 0 || q > 1 {
					continue
				}
				if math.Abs(x-X) < rc[2]*(1-q*0.6) && Fbm(x*16+cx*9, y*16) > 0.38+q*0.12 {
					o.T = 1
					o.C = int(rc[3])
					if q > 0.85 {
						o.C = 0
					}
					return
				}
			}
			if y > 0.88+0.01*math.Sin(x*5) {
				o.T = 1
				if math.Sin(x*40+y*120) > 0.6 {
					o.C = 7
				} else {
					o.C = 6
				}
				return
			}
			q := math.Abs(Noise(x*5+t*0.15, y*5) - Noise(x*5+4, y*5-t*0.12))
			if q < 0.035 {
				o.V = 0.45
				o.C = 0
				o.G = 14
				return
			}
			if Hash(int32(i), 7) > 0.96 {
				d := Wrap(t*0.08*(1+Hash(int32(i), 2))+Hash(int32(i), 3), 1.1)
				if math.Abs(y-1+d) < o.CH*0.5 {
					o.G = 15
					o.C = 0
					o.V = 0.7
				}
			}
		},
	}

	// 14. popart
	Registry["popart"] = &SceneDef{
		Pal:  []string{"#ff2a2a", "#ffe02a", "#2a64ff", "#111111", "#ffffff", "#ff8ac8", "#22c4a0"},
		Ink:  "#111111",
		InkA: 0.2,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#fff4d4"}, {1, "#ffeec4"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			{
				dx := x - A*0.2
				dy := y - 0.45
				r := math.Hypot(dx, dy)
				a := math.Atan2(dy, dx) + t*0.05
				R := 0.2 + 0.08*Tri(a*12/6.283)
				R2 := 0.11 + 0.04*Tri(a*8/6.283+0.5)
				if math.Abs(r-R) < 0.01 || math.Abs(r-R2) < 0.008 {
					o.T = 1
					o.C = 3
					return
				}
				if r < R {
					o.T = 1
					if r < R2 || DotFill(x, y, 0.035, 0.35+0.4*(r-R2)/(R-R2)) {
						o.C = 0
					} else {
						o.C = 1
					}
					return
				}
			}
			{
				cx := A - 0.26
				cy := 0.34
				u := (x - cx) / 0.2
				v := (y - cy) / 0.13
				e := math.Hypot(u, v)
				ty := (y - cy - 0.1) / 0.16
				tail := ty > 0 && ty < 1 && x > cx-0.05-ty*0.1 && x < cx+0.03-ty*0.17
				if math.Abs(e-1) < 0.06 {
					o.T = 1
					o.C = 3
					return
				}
				if e < 1 {
					o.T = 1
					if e < 0.5 && math.Abs(v) < 0.25 && (math.Abs(u+0.35) < 0.09 || math.Abs(u) < 0.09 || math.Abs(u-0.35) < 0.09) {
						o.C = 3
					} else {
						o.C = 4
					}
					return
				}
				if tail {
					o.T = 1
					o.C = 3
					return
				}
			}
			if DotFill(x, y, 0.045, 0.15+0.6*y) {
				o.T = 1
				if Hash(int32(i), int32(j)) < Sat((x-A*0.3)/(A*0.4)) {
					o.C = 5
				} else {
					o.C = 2
				}
			}
		},
	}

	// 15. cranes
	Registry["cranes"] = &SceneDef{
		Pal:  []string{"#ffffff", "#f4a6b8", "#d8708e", "#8ac8e0", "#4a8ab0", "#f0d890", "#c8a860", "#d8d0e4", "#c4b4d0", "#f8e4ea", "#e2eef8", "#f6eedc"},
		Ink:  "#7a6a7a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#e6ddf0"}, {0.6, "#f8ecea"}, {1, "#fbf3e6"}})
			for L := 0; L < 2; L++ {
				col := "#e8dde8"
				if L != 0 {
					col = "#ddd0e4"
				}
				pts := make([]Point, 0, int(w/4)+4)
				pts = append(pts, Point{0, h})
				for px := 0.0; px <= w+4; px += 4 {
					x := px / h
					yy := (0.78 + float64(L)*0.06 - (0.14-float64(L)*0.05)*math.Pow(Tri(x*(1.3+float64(L))+float64(L)*0.4), 1.6)) * h
					pts = append(pts, Point{px, yy})
				}
				pts = append(pts, Point{w, h})
				g.FillPoly(pts, SolidFill(col), 1.0)
			}
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 10; k++ {
				p.PX[k] = Wrap(Hash(int32(k), 1)*(A+0.4)+t*(0.02+0.015*Hash(int32(k), 2)), A+0.4) - 0.2
				p.PY[k] = 0.1 + 0.55*Hash(int32(k), 3) - 0.02*math.Sin(t*0.3+float64(k))
				p.PZ[k] = math.Sin(t*(2+Hash(int32(k), 4)) + float64(k)*3)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 10; k++ {
				s := 1.5 + 1*Hash(int32(k), 5)
				du := (x - p.PX[k]) / s
				dv := (y - p.PY[k]) / s
				blue := k%3 == 0
				if math.Abs(du) > 0.06 || math.Abs(dv) > 0.06 {
					continue
				}
				if math.Abs(du)/0.03+math.Abs(dv)/0.01 < 1 {
					o.T = 1
					if blue {
						o.C = 3
					} else {
						o.C = 1
					}
					return
				}
				f := p.PZ[k]
				wh := 0.045 * f
				signNegWh := 0.0
				if -wh > 0 {
					signNegWh = 1
				} else if -wh < 0 {
					signNegWh = -1
				}
				if math.Abs(wh) > 0.004 && dv*signNegWh > 0 && math.Abs(dv) < math.Abs(wh) && math.Abs(du+0.004) < 0.022*(1-math.Abs(dv/wh)) {
					o.T = 1
					if blue {
						if du > 0 {
							o.C = 4
						} else {
							o.C = 3
						}
					} else {
						if du > 0 {
							o.C = 2
						} else {
							o.C = 1
						}
					}
					return
				}
				if du > 0.025 && du < 0.045 && math.Abs(dv+(du-0.025)*0.9) < 0.005 {
					o.G = 17
					if blue {
						o.C = 4
					} else {
						o.C = 2
					}
					o.V = 0.9
					return
				}
			}
			if y > 0.7 && Noise(x*2+t*0.02, y*9) > 0.62 {
				o.V = 0.45
				o.C = 7
				o.G = 14
				return
			}
			u := x / 0.22
			v := y / 0.19
			fu := u - math.Floor(u)
			fv := v - math.Floor(v)
			if fu < 0.03 || fv < 0.035 || math.Abs(fu+fv-1) < 0.03 {
				o.V = 0.4
				o.C = 8
				if fu < 0.03 {
					o.G = 16
				} else if fv < 0.035 {
					o.G = 3
				} else {
					o.G = 17
				}
				return
			}
			diag := int32(0)
			if fu+fv > 1 {
				diag = 1
			}
			fh := Hash(int32(math.Floor(u))*2+diag, int32(math.Floor(v)))
			if fh > 0.55 {
				o.T = 1
				o.C = 9 + int(math.Floor((fh-0.55)/0.15))
			}
		},
	}

	// 16. tea
	Registry["tea"] = &SceneDef{
		Pal:  []string{"#98a286", "#24201c", "#4a4038", "#6e9a2e", "#c4dc84", "#ece2c8", "#cdbc94", "#e2d2a8", "#a8946a", "#f4bccb", "#e494ac"},
		Ink:  "#6a5a40",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f4f0e2"}, {1, "#e6dcc4"}})
			g.Glow(w*0.5, h*0.3, h*0.7, "#fffaf090")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			cx := A * 0.22
			rim := 0.6
			bot := 0.82
			dx := x - cx
			if y > rim && y < bot {
				q := (y - rim) / (bot - rim)
				w := 0.15 * math.Sqrt(1-q*q*0.7)
				if math.Abs(dx) < w {
					o.T = 1
					if dx > w*0.4 || q > 0.92 {
						o.C = 2
					} else {
						o.C = 1
					}
					return
				}
			}
			if math.Abs(y-rim) < 0.014 && math.Abs(dx) < 0.15 {
				o.T = 1
				if math.Abs(dx) < 0.135 {
					if Noise(x*40, y*40+t*0.2) > 0.55 {
						o.C = 4
					} else {
						o.C = 3
					}
				} else {
					o.C = 2
				}
				return
			}
			if y < rim {
				s := rim - y
				xs := cx + 0.03*math.Sin(s*12-t*1.4) + 0.02*math.Sin(s*5+t*0.6)
				if math.Abs(x-xs) < 0.015+s*0.1 && s < 0.5 {
					n := Noise(x*18, y*16+t*1.1)
					if n > 0.4+s*0.35 {
						o.V = 0.95 * (1 - s/0.5)
						o.C = 0
						if n > 0.6 {
							o.G = 14
						} else {
							o.G = -1
						}
						return
					}
				}
			}
			{
				wdx := x - A*0.05
				if y > 0.55 && y < 0.7 && math.Abs(wdx) < 0.013 {
					o.T = 1
					o.C = 7
					return
				}
				if y >= 0.7 && y < 0.82 {
					q := (y - 0.7) / 0.12
					ww := 0.013 + 0.04*math.Sin(q*2.2)
					if math.Abs(wdx) < ww {
						if q > 0.85 {
							o.T = 1
							o.C = 8
						} else {
							o.G = 16
							if math.Abs(wdx) > ww*0.7 {
								o.C = 8
							} else {
								o.C = 7
							}
							o.V = 1
						}
						return
					}
				}
			}
			{
				px := A - 0.2
				pdx := x - px
				for m := 0; m < 3; m++ {
					mx := px + float64(m-1)*0.06
					my := 0.76
					if m == 1 {
						my = 0.73
					}
					u := (x - mx) / 0.035
					v := (y - my) / 0.028
					if u*u+v*v < 1 {
						o.T = 1
						if y < my-0.01 {
							o.C = 9
						} else {
							o.C = 10
						}
						return
					}
				}
				u := pdx / 0.14
				v := (y - 0.8) / 0.02
				if u*u+v*v < 1 {
					o.T = 1
					o.C = 5
					return
				}
			}
			if y > 0.82 {
				o.T = 1
				if Wrap(x, 0.06) < 0.006 {
					o.C = 8
				} else if y > 0.9 {
					o.C = 6
				} else {
					o.C = 5
				}
				return
			}
		},
	}

	// 17. oasis
	Registry["oasis"] = &SceneDef{
		Pal:  []string{"#fff8dc", "#f6d898", "#e6b866", "#c89040", "#2e7a4e", "#5ab070", "#7a5030", "#3ab8c8", "#a8e8f0", "#8a6040"},
		Ink:  "#8a6a40",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f6d8a0"}, {0.5, "#fff0d4"}, {1, "#f0d8a0"}})
			g.Glow(w-h*0.3, h*0.2, h*0.35, "#fffbe8d0")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			if y > 0.55 && y < 0.72 {
				x += 0.004 * math.Sin(y*90+t*4)
			}
			for q := 0; q < len(oasisPalms); q++ {
				P := oasisPalms[q]
				res := palm(x, y, P[0], P[1], P[2], P[3], t, P[4])
				if res != 0 {
					o.T = 1
					if res == 1 {
						o.C = 6
					} else if res == 2 {
						o.C = 4
					} else {
						o.C = 5
					}
					return
				}
			}
			px := x - A*0.18
			py := y - 0.85
			if (px*px)/0.05+(py*py)/0.0012 < 1 {
				o.T = 1
				if math.Sin(x*50+t*1.5) > 0.5 {
					o.C = 8
				} else {
					o.C = 7
				}
				return
			}
			for k := 0; k < 3; k++ {
				cx := Wrap(A-0.1-t*0.006-float64(k)*0.07, A+0.4) - 0.2
				cy := 0.66
				dx := x - cx
				dy := y - cy
				u := dx / 0.022
				v := dy / 0.01
				stride := 0.004 * math.Sin(t*3+float64(k))
				if u*u+v*v < 1 ||
					(math.Abs(dx) < 0.008 && dy < -0.004 && dy > -0.017) ||
					(math.Abs(dx+0.026) < 0.005 && dy < 0 && dy > -0.022) ||
					(math.Abs(dy-0.016) < 0.008 && (math.Abs(dx-0.012+stride) < 0.003 || math.Abs(dx+0.012-stride) < 0.003)) {
					o.T = 1
					o.C = 9
					return
				}
			}
			far := 0.68 - 0.04*math.Sin(x*1.6+1) - 0.02*Noise(x*4, 3)
			near := 0.88 - 0.05*math.Sin(x*2.4+0.3)
			if y > near {
				o.T = 1
				if math.Sin(x*30+y*90) > 0.7 {
					o.C = 3
				} else {
					o.C = 2
				}
				return
			}
			if y > far {
				o.T = 1
				o.C = 1
				return
			}
			if math.Hypot(x-(A-0.3), y-0.2) < 0.06 {
				o.T = 1
				o.C = 0
				return
			}
		},
	}

	// 18. lavender
	Registry["lavender"] = &SceneDef{
		Pal:  []string{"#b48ae0", "#8a5ac8", "#dcc4f2", "#6a9a4a", "#ffd86a", "#ffe9b0", "#f0c040", "#3a3a2a", "#5a4a7a"},
		Ink:  "#5a4a6a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#ffd8c4"}, {0.45, "#ffe4d4"}, {0.56, "#f6d4e6"}, {1, "#e8cce8"}})
			g.Glow(w-h*0.3, h*0.52, h*0.4, "#ffe9b0c0")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 6; k++ {
				base := A * 0.85
				if k < 3 {
					base = A * 0.15
				}
				p.PX[k] = base + 0.08*math.Sin(t*(0.7+0.3*float64(k))+float64(k))
				p.PY[k] = 0.66 + 0.1*Hash(int32(k), 1) + 0.03*math.Sin(t*(1.3+0.2*float64(k))+float64(k)*2)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 6; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.6 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					o.G = 15
					if math.Sin(t*20+float64(k)) > 0 {
						o.C = 6
					} else {
						o.C = 7
					}
					o.V = 1
					return
				}
			}
			H := 0.55
			if y > H {
				z := (y - H) / (1 - H)
				u := (x - A/2) / (z + 0.02)
				f := Wrap(u*3, 1)
				sway := 0.04 * math.Sin(t*1.2+y*12)
				if math.Abs(f-0.5+sway) < 0.3 {
					h := Hash(int32(i), int32(j))
					if z > 0.45 && h > 0.55 {
						if h > 0.8 {
							o.G = 20
						} else {
							o.G = 16
						}
						o.C = 2
						o.V = 1
						return
					}
					o.T = 1
					if Noise(x*20, y*30) > 0.55 {
						o.C = 1
					} else {
						o.C = 0
					}
					return
				}
				o.T = 1
				o.C = 3
				return
			}
			{
				tx := A * 0.18
				dx := x - tx
				if y > H-0.1 && y < H && math.Abs(dx) < 0.006 {
					o.T = 1
					o.C = 8
					return
				}
				u := dx / 0.06
				v := (y - H + 0.13) / 0.05
				if u*u+v*v < 1 && Fbm(x*18, y*18) > 0.35 {
					o.T = 1
					o.C = 8
					return
				}
			}
			if math.Hypot(x-(A-0.3), y-H) < 0.08 {
				o.T = 1
				if y > H-0.03 {
					o.C = 5
				} else {
					o.C = 4
				}
				return
			}
		},
	}

	// 19. windmills
	Registry["windmills"] = &SceneDef{
		Pal:  []string{"#f6f6f4", "#ece4d4", "#c8b8a0", "#a85a3a", "#ff5a6a", "#ffd04a", "#ff8ad0", "#6ab04a", "#4a8a3a", "#8ab8e0"},
		Ink:  "#6a5a4a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#aeb4bf"}, {0.55, "#d9dce2"}, {1, "#eeede6"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for w := 0; w < len(windmillTowers); w++ {
				W := windmillTowers[w]
				px := W[0]
				base := W[1]
				h := W[2]
				cx := px
				if px < 0 {
					cx = A + px
				}
				top := base - h
				dx := x - cx
				hub := top - 0.015
				if onBlade(dx, y-hub, t*W[3], 4, h*0.75, 0.018) {
					r := math.Hypot(dx, y-hub)
					if Wrap(r*45, 1) > 0.35 {
						o.T = 1
					} else {
						o.T = 0
					}
					o.C = 0
					o.V = 0.9
					o.G = 4
					return
				}
				if y > top && y < base {
					wd := h * (0.12 + 0.1*(y-top)/h)
					if math.Abs(dx) < wd {
						o.T = 1
						if dx > wd*0.4 {
							o.C = 2
						} else {
							o.C = 1
						}
						if math.Abs(dx) < wd*0.25 && y > base-h*0.2 {
							o.C = 3
						}
						return
					}
				}
				if y > top-h*0.1 && y <= top && math.Abs(dx) < h*0.14-(top-y)*1.2 {
					o.T = 1
					o.C = 3
					return
				}
			}
			if y > 0.74 {
				z := (y - 0.74) / 0.26
				row := int(math.Floor(1 / (z + 0.1) * 2))
				if math.Abs(y-0.82-0.01*math.Sin(x*4)) < 0.008 {
					o.T = 1
					o.C = 9
					return
				}
				o.T = 1
				o.C = tulipBands[row%6]
				if o.C != 7 && o.C != 8 && Hash(int32(i), int32(j)) > 0.7 {
					o.T = 0
					o.G = 15
					o.V = 1
				}
				return
			}
			if y > 0.7-0.03*math.Sin(x*1.8) {
				o.T = 1
				o.C = 8
				return
			}
			for k := 0; k < 4; k++ {
				s := 0.06 + 0.03*Hash(int32(k), 3)
				cx := Wrap(Hash(int32(k), 1)*A+t*0.012, A+0.4) - 0.2
				cy := 0.1 + 0.3*Hash(int32(k), 2)
				if cumulus((x-cx)/s, (y-cy)/s, k+3) {
					o.T = 1
					o.C = 0
					return
				}
			}
		},
	}

	// 20. island
	Registry["island"] = &SceneDef{
		Pal:  []string{"#ffffff", "#3ac0d0", "#1a8ab0", "#f6e2a8", "#2a8a4a", "#5ab060", "#8a5a30", "#fff0a0", "#5a6a7a", "#7ad8e0"},
		Ink:  "#4a6a7a",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#7ccaf0"}, {0.57, "#c8ecf8"}, {0.58, "#5ad0dc"}, {1, "#2aa0c0"}})
			g.Glow(w-h*0.3, h*0.18, h*0.3, "#fffbe0c0")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 5; k++ {
				p.PX[k] = Wrap(Hash(int32(k), 1)*A+t*(0.02+0.02*Hash(int32(k), 2)), A+0.2) - 0.1
				p.PY[k] = 0.15 + 0.25*Hash(int32(k), 3) + 0.02*math.Sin(t+float64(k))
				if math.Sin(t*5+float64(k)*2) > 0 {
					p.PZ[k] = 12
				} else {
					p.PZ[k] = 13
				}
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 5; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.6 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					o.G = int(p.PZ[k])
					o.C = 8
					o.V = 1
					return
				}
			}
			for isl := 0; isl < 2; isl++ {
				cx := A * 0.16
				cy := 0.66
				rx := 0.22
				if isl != 0 {
					cx = A - 0.14
					cy = 0.63
					rx = 0.12
				}
				var palms [][4]float64
				if cx < A/2 {
					palms = islandPalmsL[:]
				} else {
					palms = islandPalmsR[:]
				}
				for q := 0; q < len(palms); q++ {
					P := palms[q]
					res := palm(x, y, cx+P[0], cy-0.01, P[1], P[2], t, P[3])
					if res != 0 {
						o.T = 1
						if res == 1 {
							o.C = 6
						} else if res == 2 {
							o.C = 4
						} else {
							o.C = 5
						}
						return
					}
				}
				u := (x - cx) / rx
				v := (y - cy) / 0.04
				if u*u+v*v < 1 && v > -1 {
					o.T = 1
					o.C = 3
					return
				}
				if u*u+v*v < 1.6 && y > cy {
					o.V = 0.6 + 0.3*math.Sin(t*2+x*30)
					o.C = 0
					o.G = 14
					return
				}
			}
			if y > 0.58 {
				z := (y - 0.58) / 0.42
				if math.Sin(x*(20/(z+0.2))+t*0.8+y*60) > 0.85-z*0.1 {
					o.V = 0.4 + 0.4*z
					if z > 0.5 {
						o.C = 9
					} else {
						o.C = 0
					}
					o.G = 14
				}
				return
			}
			if math.Hypot(x-(A-0.3), y-0.18) < 0.05 {
				o.T = 1
				o.C = 7
				return
			}
			{
				m := Noise(x*1.6-t*0.01, y*7)
				if y < 0.45 && m > 0.72 {
					o.V = 0.55
					o.C = 0
					o.G = 3
				}
			}
		},
	}

	// 21. opart
	Registry["opart"] = &SceneDef{
		Pal:  []string{"#121212", "#444444", "#e23a3a"},
		Ink:  "#f6f6f2",
		InkA: 0.15,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f7f7f3"}, {1, "#efefea"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			d1 := math.Hypot(x-A*(0.22+0.03*math.Sin(t*0.1)), y-0.5)
			d2 := math.Hypot(x-A*(0.78-0.03*math.Sin(t*0.1)), y-0.5)
			if d1 < 0.015 || d2 < 0.015 {
				o.T = 1
				o.C = 2
				return
			}
			s := math.Sin(d1*70-t*0.6) + math.Sin(d2*70+t*0.6)
			if s > 0.9 {
				o.T = 1
				o.C = 0
				return
			}
			if s > 0.3 {
				o.V = 0.7
				o.C = 1
			}
		},
	}

	// 22. zen
	Registry["zen"] = &SceneDef{
		Pal:  []string{"#f6efe4", "#d8ccb8", "#8a8478", "#625c50", "#5a8a4a", "#7aa860", "#e8a0b0", "#c4b8a2"},
		Ink:  "#6a6050",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#f4ece0"}, {1, "#ece2d2"}})
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 12; k++ {
				p.PX[k] = Wrap(Hash(int32(k), 1)*A+t*0.012+0.03*math.Sin(t*0.6+float64(k)), A+0.1) - 0.05
				p.PY[k] = Wrap(Hash(int32(k), 2)+t*(0.012+0.01*Hash(int32(k), 3)), 1.1) - 0.05
				p.PZ[k] = float64(int(math.Floor(t*1.5+float64(k))) % 4)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 12; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.55 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					idx := int(p.PZ[k])
					if idx < 0 {
						idx += 4
					}
					o.G = zenPetalGlyphs[idx]
					o.C = 6
					o.V = 1
					return
				}
			}
			dmin := 9.0
			for z := 0; z < len(zenStones); z++ {
				S := zenStones[z]
				cx := S[0]
				cy := S[1]
				r := S[2]
				X := cx
				if cx < 0 {
					X = A + cx
				}
				d := math.Hypot(x-X, (y-cy)*1.4) - r
				if d < 0 {
					o.T = 1
					if Fbm(x*14, y*14) > 0.55+(y-cy)*4 {
						if Noise(x*30, y*30) > 0.5 {
							o.C = 5
						} else {
							o.C = 4
						}
					} else if x-X > r*0.2 {
						o.C = 3
					} else {
						o.C = 2
					}
					return
				}
				dmin = math.Min(dmin, d)
			}
			var s float64
			if dmin < 0.16 {
				s = math.Sin(dmin * 80)
			} else {
				s = math.Sin(y*95 + 0.5*math.Sin(x*2))
			}
			if s > 0.55 {
				o.V = 0.55
				if s > 0.85 {
					o.C = 7
				} else {
					o.C = 1
				}
				if dmin < 0.16 {
					o.G = 14
				} else {
					o.G = 3
				}
			}
		},
	}

	// 23. winter
	Registry["winter"] = &SceneDef{
		Pal:  []string{"#ffffff", "#173a30", "#245446", "#e6f2fa", "#c2dcf0", "#6d8ead", "#7a4928", "#ffb84d", "#8fb1cf", "#4a2a16"},
		Ink:  "#4d6f8c",
		InkA: 0.32,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#89b0d4"}, {0.52, "#bed8ee"}, {0.78, "#d9eaf7"}, {1, "#eaf3fb"}})
			g.Glow(w*0.24, h*0.82, h*0.38, "#ffbe5536")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			spd := 1.0 + 0.4*o.E
			for k := 0; k < 64; k++ {
				z := Hash(int32(k), 13)
				p.PX[k] = Hash(int32(k), 3)*A + 0.022*math.Sin(t*(0.6+z)+float64(k))
				p.PY[k] = Wrap(Hash(int32(k), 7)+t*spd*(0.022+0.045*z), 1.1) - 0.05
				p.PZ[k] = z
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 64; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.55 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					z := p.PZ[k]
					if z > 0.74 {
						o.T = 1
						o.C = 0
					} else {
						if z > 0.46 {
							o.G = 6
						} else {
							o.G = 1
						}
						o.C = 0
						o.V = 1
					}
					return
				}
			}
			cx := 0.24
			base := 0.90
			eave := 0.80
			peak := 0.69
			hw := 0.11
			dx := x - cx
			if dx > 0.046 && dx < 0.074 && y < eave-0.02 && y > peak-0.025 {
				o.T = 1
				o.C = 5
				return
			}
			if y < peak-0.02 && y > peak-0.28 {
				for pf := 0; pf < 5; pf++ {
					age := Wrap(t*0.14+float64(pf)*0.2, 1)
					py := peak - 0.03 - age*0.22
					px := cx + 0.06 + age*0.042 + 0.01*math.Sin(t*1.3+float64(pf)*1.7)
					rx := 0.012 + age*0.018
					ry := 0.01 + age*0.014
					sd := math.Hypot((x-px)/rx, (y-py)/ry)
					if sd < 1 {
						o.V = (1 - age) * (1 - sd*0.45) * 0.85
						o.C = 0
						if sd < 0.5 {
							o.G = 3
						} else {
							o.G = 2
						}
						return
					}
				}
			}
			if math.Abs(dx) < hw+0.018 && y >= peak && y <= base {
				roofY := peak + (math.Abs(dx)/(hw+0.018))*(eave-peak)
				if y >= roofY && y < roofY+0.034 {
					o.T = 1
					if y < roofY+0.022 {
						o.C = 0
					} else {
						o.C = 4
					}
					return
				}
				if y >= roofY+0.034 && math.Abs(dx) < hw {
					win := (math.Abs(dx+0.054) < 0.019 || math.Abs(dx-0.054) < 0.019) && y > eave+0.024 && y < base-0.028
					door := math.Abs(dx) < 0.017 && y > base-0.068
					o.T = 1
					if win {
						o.C = 7
					} else if door {
						o.C = 9
					} else {
						o.C = 6
					}
					return
				}
			}
			for k := 0; k < len(pinesList); k++ {
				P := pinesList[k]
				px := P[0]
				if px < 0 {
					px = A + px
				}
				if math.Abs(px-cx) < 0.19 {
					continue
				}
				h := P[2] * 0.95
				q := (y - P[1] + h) / h
				if q < 0 || q > 1 {
					continue
				}
				pdx := x - px
				if q > 0.87 {
					if math.Abs(pdx) < h*0.045 {
						o.T = 1
						o.C = 6
						return
					}
					continue
				}
				tier := math.Mod(q*4.2, 1.0)
				phw := h * 0.36 * (q*0.75 + 0.25) * (0.62 + 0.38*tier)
				if math.Abs(pdx) < phw {
					o.T = 1
					if tier < 0.22 || math.Abs(pdx) > phw-0.01 {
						o.C = 0
					} else if pdx < 0 {
						o.C = 2
					} else {
						o.C = 1
					}
					return
				}
			}
			if y > 0.90+0.012*math.Sin(x*4) {
				if x > 0.40 && x < A-0.14 && y > 0.925 {
					sh := math.Sin(x*36 + y*80 + t*0.6)
					o.T = 1
					if sh > 0.7 {
						o.C = 0
					} else {
						o.C = 4
					}
					return
				}
				o.T = 1
				o.C = 3
				return
			}
			m := 0.56 - 0.24*Tri(x*1.15+0.2) - 0.09*Tri(x*2.7+0.4) - 0.02*Fbm(x*8, 2)
			if y > m {
				o.T = 1
				if y < m+0.065+0.03*Noise(x*18, 4) {
					o.C = 0
				} else {
					o.C = 8
				}
			}
		},
	}
}
