package scenes

import (
	"math"

	"github.com/agy/agy-theme/internal/catalog"
)

type duneLayer struct {
	base, height, freq, phase float64
	shadow, lit               string
}

var (
	aurLayers = [3][4]float64{
		{-0.05, 0.62, 0.4, 1},
		{0.42, 0.66, 0.32, 0.95},
		{0.2, 0.6, 0.22, 0.7},
	}
	koiFish = [3][8]float64{
		{0.83, 0.3, 0.1, 0.09, 0.11, 0, 0.3, 0},
		{0.86, 0.72, 0.08, 0.07, -0.09, 2, 0.24, 1},
		{0.13, 0.5, 0.06, 0.16, 0.08, 4, 0.27, 2},
	}
	koiPal   = [3][2]int{{1, 3}, {2, 1}, {4, 2}}
	lilyPads = [6][5]float64{
		{0.05, 0.16, 0.1, 1, 0},
		{0.95, 0.1, 0.085, 4, 1},
		{0.93, 0.9, 0.11, 2, 0},
		{0.08, 0.87, 0.09, 5, 1},
		{0.035, 0.52, 0.06, 0.5, 0},
		{0.97, 0.52, 0.055, 3, 0},
	}
	jellyList = [4][4]float64{
		{0.12, 0.25, 0.3, 0},
		{0.87, 0.6, 0.26, 2},
		{0.2, 1.05, 0.2, 1},
		{0.8, 1.3, 0.18, 0},
	}
	fireflyTrees = [4][3]float64{
		{0.02, -0.05, 0.24},
		{0.98, 0, 0.22},
		{0.13, 0.2, 0.15},
		{0.88, 0.28, 0.13},
	}
	duneLayers = [3]duneLayer{
		{0.94, 0.13, 0.42, 0.3, "#7a3a34", "#c46a40"},
		{0.8, 0.11, 0.62, 0.75, "#5e2e3e", "#9a4c44"},
		{0.69, 0.09, 0.95, 0.1, "#442240", "#743448"},
	}
	neonSC      = [4]int{0, 1, 2, 5}
	saturnMoons = [3][4]float64{
		{0.48, 0.06, 0, 0.016},
		{0.6, 0.04, 2, 0.012},
		{0.72, 0.025, 4, 0.02},
	}
	ventsList = [3][3]float64{
		{0.1, 0.4, 0.045},
		{0.24, 0.6, 0.035},
		{0.87, 0.34, 0.05},
	}
	candlesList = [6][3]float64{
		{0.08, 0.44, 0.035},
		{0.17, 0.27, 0.03},
		{0.26, 0.36, 0.025},
		{-0.09, 0.52, 0.04},
		{-0.19, 0.3, 0.03},
		{-0.28, 0.2, 0.024},
	}
	starryStars = [6][3]float64{
		{0.1, 0.12, 0.05},
		{0.24, 0.4, 0.04},
		{0.42, 0.1, 0.035},
		{-0.3, 0.1, 0.05},
		{-0.16, 0.44, 0.04},
		{0.36, 0.52, 0.03},
	}
	starrySwirls = [3][3]float64{
		{0.3, 0.3, 0.12},
		{0.56, 0.2, 0.09},
		{0.8, 0.36, 0.11},
	}
	gearsList = [5][5]float64{
		{0.16, 0.42, 0.13, 14, 0.3},
		{0.36, 0.557, 0.09, 10, -0.42},
		{0.112, 0.626, 0.06, 7, -0.6},
		{-0.22, 0.4, 0.15, 16, 0.25},
		{-0.398, 0.563, 0.07, 8, -0.54},
	}
)

func duneY(x float64, L int) (float64, float64) {
	D := duneLayers[L]
	q := x*D.freq + D.phase
	p := q - math.Floor(q)
	var crest float64
	if p < 0.72 {
		crest = math.Pow(p/0.72, 1.6)
	} else {
		crest = math.Pow((1-p)/0.28, 0.9)
	}
	y := D.base - D.height*crest - 0.012*Noise(x*4+float64(L)*5, float64(L))
	return y, p
}

func duneSlip(p float64, L int) float64 {
	q := (p - 0.72) / 0.28
	if q > 0 {
		return duneLayers[L].height * 2.2 * math.Sqrt(q) * (1 - q)
	}
	return 0
}

func retroY(x, A float64) float64 {
	tr := Tri(x*2.3 + 0.2)
	return 0.6 - (0.05+0.13*tr*tr+0.02*Noise(x*8, 4))*Sm(A*0.12, A*0.38, math.Abs(x-A/2))
}

func turtle(x, y, cx, cy, ang, s, t, seed float64, o *CellOut) bool {
	dx := x - cx
	dy := y - cy
	if dx*dx+dy*dy > s*s*0.75 {
		return false
	}
	ca := math.Cos(ang)
	sa := math.Sin(ang)
	u := (dx*ca + dy*sa) / s
	v := (-dx*sa + dy*ca) / s
	e := (u/0.55)*(u/0.55) + (v/0.42)*(v/0.42)
	if e < 1 {
		o.T = 1
		if e > 0.72 {
			o.C = 2
		} else if math.Sin(u*13)+math.Sin(v*13+u*6) > 0.9 {
			o.C = 2
		} else if e < 0.25 && u > -0.1 {
			o.C = 8
		} else {
			o.C = 1
		}
		return true
	}
	if ((u-0.68)/0.17)*((u-0.68)/0.17)+(v/0.12)*(v/0.12) < 1 {
		o.T = 1
		o.C = 3
		return true
	}
	flap := math.Sin(t*1.5+seed) * 0.45
	for k := -1.0; k <= 1.0; k += 2.0 {
		for f := 0; f < 2; f++ {
			pu := 0.22
			pv := k * 0.34
			th := k * (2.1 + flap)
			flLen := 0.5
			wd := 0.12
			if f != 0 {
				pu = -0.38
				pv = k * 0.28
				th = k * (2.6 + flap*0.3)
				flLen = 0.24
				wd = 0.08
			}
			ct := math.Cos(th)
			st := math.Sin(th)
			a := (u-pu)*ct + (v-pv)*st
			p := -(u-pu)*st + (v-pv)*ct
			if a > 0 && a < flLen && math.Abs(p) < wd*(1-a/flLen*0.8) {
				o.T = 1
				o.C = 3
				return true
			}
		}
	}
	return false
}

func napF(x, A float64) float64 {
	return 0.8 + 0.03*math.Sin(x*3.1+2) + 0.018*Noise(x*6, 3)
}

func napY(x, A float64) float64 {
	q := (x - A + 0.36) / 0.8
	return 0.845 + 0.018*math.Sin(x*2.6+1) + 0.05*q*q
}

func napCat(u, v, t float64, o *CellOut) bool {
	if u < -1.35 || u > 1.3 || v < -0.75 || v > 0.8 {
		return false
	}
	yb := (v-0.58)/(1+0.04*math.Sin(t*1.15)) + 0.58
	hx := u + 0.78
	hy := v - 0.22 - 0.012*math.Sin(t*1.15)
	hd := math.Hypot(hx, hy*1.08)
	if hy < -0.14 {
		for _, ear := range [2]float64{-0.26, 0.2} {
			twitch := 0.0
			if ear > 0 && o.E != 0 {
				twitch = o.E * 0.045 * math.Sin(t*7)
			}
			w := 0.19 * (hy + 0.63) / 0.49
			dx := math.Abs(hx - ear - twitch)
			if hy > -0.63 && dx < w {
				o.T = 1
				if dx < w*0.42 && hy > -0.5 {
					o.C = 7
				} else {
					o.C = 4
				}
				return true
			}
		}
	}
	if hd < 0.4 {
		o.T = 1
		o.C = 4
		if math.Abs(hy+0.03) < 0.055 && (math.Abs(hx+0.2) < 0.075 || math.Abs(hx-0.2) < 0.075) {
			o.C = 8
			o.G = 3
		} else if math.Abs(hx) < 0.07 && math.Abs(hy-0.11) < 0.05 {
			o.C = 7
		} else if hy > 0.08 {
			o.C = 6
		} else if hy < -0.2 && math.Abs(math.Sin(hx*14)) > 0.75 {
			o.C = 5
		}
		return true
	}
	if hd < 0.47 {
		o.T = 1
		o.C = 8
		return true
	}
	tv := 0.47 + 0.09*math.Sin(u*1.5+0.4+o.E*math.Sin(t*3.2)*0.7)
	td := math.Abs(v - tv)
	if u > -0.42 && u < 1.08 && td < 0.13 {
		o.T = 1
		if u < -0.2 {
			o.C = 6
		} else if math.Sin(u*9) > 0.35 {
			o.C = 5
		} else {
			o.C = 4
		}
		return true
	}
	if u > -0.42 && u < 1.08 && td < 0.2 && v < tv {
		o.T = 1
		o.C = 8
		return true
	}
	q := (u-0.1)*(u-0.1) + (yb/0.6)*(yb/0.6)
	if q < 1 {
		o.T = 1
		if math.Sin(u*7+yb*2.4) > 0.42 {
			o.C = 5
		} else if q > 0.78 && yb > 0.2 {
			o.C = 5
		} else {
			o.C = 4
		}
		return true
	}
	return false
}

func bhDisk(dx, dy, rd, t float64, o *CellOut, back bool) bool {
	if rd < 0.09 || rd > 0.34 {
		return false
	}
	a := math.Atan2(dy*3.4, dx)
	I := (Noise(a*3-t*0.5/rd, rd*24)*0.6 + 0.4) * (1 - (rd-0.09)/0.25) * (1.1 - 0.5*dx/rd)
	if I < 0.12 {
		return false
	}
	mul := 1.2
	if back {
		mul = 0.7
	}
	o.V = math.Min(1, I*mul)
	if I > 0.75 {
		o.C = 0
	} else if I > 0.5 {
		o.C = 1
	} else if I > 0.3 {
		o.C = 2
	} else {
		o.C = 3
	}
	if I > 0.85 && !back {
		o.T = 1
	}
	return true
}

func radarWave(x, q float64) float64 {
	return 0.5 + 0.13*math.Sin(x*16-q*3)*math.Sin(x*2.4+q*0.7)
}

func glitchShape(x, y, t, A float64) bool {
	{
		dx := x - A*0.18
		dy := y - 0.5
		c := math.Cos(t * 0.2)
		s := math.Sin(t * 0.2)
		m := math.Max(math.Abs(dx*c-dy*s), math.Abs(dx*s+dy*c))
		if m < 0.24 && Wrap(m-t*0.02, 0.06) < 0.016 {
			return true
		}
	}
	{
		dx := x - (A - 0.2)
		dy := y - 0.48
		r := 0.2
		d := math.Hypot(dx, dy)
		if d < r {
			if d > r-0.01 {
				return true
			}
			lat := math.Asin(math.Max(-1, math.Min(1, dy/r)))
			cosLat := math.Cos(lat)
			lonArg := 0.0
			if cosLat != 0 {
				lonArg = dx / (r * cosLat)
			}
			lon := math.Asin(math.Max(-1, math.Min(1, lonArg)))
			return math.Abs(math.Sin(lat*5)) < 0.12 || math.Abs(math.Sin(lon*3+t*0.6)) < 0.08
		}
	}
	return false
}

func init() {
	registerDarkScenes()
}

func registerDarkScenes() {
	// 1. aurora
	Registry["aurora"] = &SceneDef{
		Pal: []string{"#c9ffe4", "#62f0aa", "#2fc0a8", "#a27cff", "#ff86cc", "#1c3450", "#0d1a29", "#d3e3f3", "#e8f0ff", "#2a6f72"},
		Ink: "#0a1622",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#030915"}, {0.55, "#0a1d2e"}, {0.8, "#10354a"}, {1, "#081828"}})
			g.Glow(w*0.5, h*0.45, h*0.9, "#22c49a24")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			far := 0.66 - 0.15*Tri(x*1.3+0.2) - 0.06*Tri(x*3.1+0.6) - 0.02*Noise(x*9, 1)
			near := 0.79 - 0.07*Tri(x*2.2+0.5) - 0.03*Noise(x*12, 2)
			lake := 0.87
			yy := y
			refl := 1.0
			if y > lake {
				yy = 2*lake - y + 0.01*math.Sin(y*160+t*2)
				refl = 0.38
			} else if y > near {
				o.T = 1
				o.C = 6
				return
			} else if y > far {
				o.T = 1
				if y < far+0.03 && Noise(x*36, y*36) > 0.35 {
					o.C = 7
				} else {
					o.C = 5
				}
				return
			}
			v := 0.0
			c := 1
			for L := 0; L < 3; L++ {
				C := aurLayers[L]
				s := (x - A*C[0]) / (A * C[1])
				if s < 0 || s > 1 {
					continue
				}
				env := Sm(0, 0.18, s) * Sm(0, 0.18, 1-s)
				hem := C[2] + 0.07*math.Sin(s*5.2+t*0.09+float64(L)*2) + 0.035*math.Sin(s*13-t*0.15+float64(L))
				d := hem - yy
				if d < -0.02 {
					continue
				}
				var rise float64
				if d < 0 {
					rise = 1 + d*50
				} else {
					rise = math.Exp(-d * (2.6 + float64(L)*0.8))
				}
				ray := 0.45 + 0.55*Noise(s*60+float64(L)*9, t*0.18+float64(L))
				pulse := 0.7 + 0.3*math.Sin(s*7-t*0.35+float64(L)*1.7)
				I := env * rise * ray * pulse * C[3] * (1 + 0.35*o.E)
				if I > v {
					v = I
					if d < 0.025 {
						c = 0
					} else if d < 0.08 {
						c = 1
					} else if d < 0.17 {
						c = 2
					} else if L == 1 {
						c = 4
					} else {
						c = 3
					}
				}
			}
			v *= refl
			if v > 0.08 {
				o.V = math.Min(1, v)
				o.C = c
				if v > 0.78 && refl == 1 && c == 0 {
					o.T = 1
				} else if refl < 1 {
					if v > 0.25 {
						o.G = 14
					} else {
						o.G = -1
					}
				}
				return
			}
			if y > lake {
				if Noise(x*14, y*60+t*0.4) > 0.74 {
					o.V = 0.25
					o.C = 9
					o.G = 14
				}
				return
			}
			h := Hash(int32(i), int32(j))
			if h > 0.985 {
				base := 0.35
				gg := 1
				if h > 0.997 {
					base = 0.9
					gg = 6
				}
				o.V = base * (0.6 + 0.4*math.Sin(t*2+h*90))
				o.C = 8
				o.G = gg
			}
		},
	}

	// 2. lagoon
	Registry["lagoon"] = &SceneDef{
		Pal: []string{"#b4f5ec", "#cdb75a", "#7f8c3c", "#e0cb72", "#43a693", "#e9fffb", "#e2617f", "#f3e7c9", "#e7d58a", "#d9c99a"},
		Ink: "#2f4a3a",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#3a9290"}, {0.45, "#196a73"}, {1, "#063f55"}})
			for k := 0; k < 4; k++ {
				x := w * (0.1 + float64(k)*0.27)
				fill := FillStyle{
					Kind: LinearGrad,
					X0:   x, Y0: 0,
					X1: x + w*0.12, Y1: h,
					Stops: []GradStop{{0, "#9ff5ea30"}, {1, "#9ff5ea00"}},
				}
				g.FillPoly([]Point{{x, 0}, {x + w*0.06, 0}, {x + w*0.2, h}, {x + w*0.08, h}}, fill, 1.0)
			}
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 9; k++ {
				p.PX[k] = Hash(int32(k), 1)*A + 0.012*math.Sin(t*1.3+float64(k))
				p.PY[k] = 1.05 - Wrap(t*0.05*(1+Hash(int32(k), 2))+Hash(int32(k), 4), 1.3)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 9; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.5 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					o.G = 15
					o.C = 5
					o.V = 0.85
					return
				}
			}
			if turtle(x, y, A*0.8+0.09*math.Sin(t*0.06), 0.3+0.08*math.Sin(t*0.09), math.Atan2(0.0072*math.Cos(t*0.09), 0.0054*math.Cos(t*0.06)), 0.27, t, 0, o) {
				return
			}
			if turtle(x, y, A*0.15+0.07*math.Cos(t*0.05), 0.62+0.06*math.Sin(t*0.07), math.Atan2(0.0042*math.Cos(t*0.07), -0.0035*math.Sin(t*0.05)), 0.19, t, 2, o) {
				return
			}
			{
				dx := x - A*0.92
				dy := y - 0.95
				if (dx/0.13)*(dx/0.13)+(dy/0.17)*(dy/0.17) < 1 && Noise(x*20, y*20) > 0.4 {
					o.T = 1
					o.C = 6
					return
				}
			}
			{
				dx := x - A*0.06
				dy := y - 0.9
				r := math.Hypot(dx, dy)
				a := math.Atan2(dy, dx) + t*0.05
				if r < 0.055*(0.45+0.55*math.Abs(math.Cos(a*2.5))) {
					o.T = 1
					o.C = 7
					return
				}
			}
			if y > 0.62 {
				for k := 0; k < 11; k++ {
					sx := Hash(int32(k), 7) * A
					hh := 0.14 + 0.22*Hash(int32(k), 3)
					if y < 1-hh {
						continue
					}
					q := (1 - y) / hh
					ph := q*5 - t*1.1 + float64(k)
					sway := math.Sin(ph) * 0.03 * q
					if math.Abs(x-sx-sway) < o.CW*0.7 {
						s := math.Cos(ph)
						if s > 0.35 {
							o.G = 17
						} else if s < -0.35 {
							o.G = 18
						} else {
							o.G = 16
						}
						o.C = 4
						o.V = 0.9
						return
					}
				}
			}
			if y > 0.955+0.02*math.Sin(x*5) {
				o.T = 1
				o.C = 9
				return
			}
			n1 := Noise(x*6+t*0.13, y*6-t*0.09)
			n2 := Noise(x*6-t*0.1+9.3, y*6+t*0.07+4.1)
			ww := 1 - math.Abs(n1-n2)*7
			if ww > 0.45 {
				o.V = (ww - 0.45) * 1.6 * (1.1 - y*0.6)
				o.C = 0
			}
		},
	}

	// 3. koi
	Registry["koi"] = &SceneDef{
		Pal: []string{"#8fe3c0", "#f6f3e8", "#ef7d3a", "#cf3d2e", "#1b2621", "#78b858", "#4a8a3c", "#f7b9cd", "#5aa489"},
		Ink: "#2a3b2f",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#3c6f5f"}, {0.5, "#27594b"}, {1, "#183f35"}})
			g.Glow(w*0.5, h*0.5, h*0.9, "#000c0820")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 3; k++ {
				F := koiFish[k]
				a := t*F[4] + F[5]
				cx := A*F[0] + F[2]*math.Cos(a)
				cy := F[1] + F[3]*math.Sin(a)
				dx := x - cx
				dy := y - cy
				L := F[6]
				if dx*dx+dy*dy > L*L*0.36 {
					continue
				}
				ang := math.Atan2(F[3]*math.Cos(a)*F[4], -F[2]*math.Sin(a)*F[4])
				ca := math.Cos(ang)
				sa := math.Sin(ang)
				u := (dx*ca + dy*sa) / (L * 0.5)
				v := (-dx*sa + dy*ca) / (L * 0.5)
				v -= math.Sin(u*2.4+t*(4.2+2.5*o.E)+float64(k)) * (0.065 + 0.025*o.E) * (1 - u)
				pi := int(F[7])
				if u > -0.72 && u < 1 {
					q := (u - 0.18) / 0.86
					ww := 0.32 * math.Pow(math.Max(0, 1-q*q), 0.6)
					if math.Abs(v) < ww {
						o.T = 1
						if Noise(u*2.6+float64(k)*9, v*5+float64(k)*3) > 0.56 {
							o.C = koiPal[pi][1]
						} else {
							o.C = koiPal[pi][0]
						}
						return
					}
					if u > 0.2 && u < 0.5 && math.Abs(v) < ww+0.12 {
						o.V = 0.6
						o.C = koiPal[pi][0]
						return
					}
				}
				if u <= -0.6 && u > -1.2 && math.Abs(v) < 0.04+(-0.6-u)*0.6 {
					o.V = 0.8
					o.C = koiPal[pi][0]
					return
				}
				if math.Abs(v) < 0.5 && u < 1.1 {
					o.V = 0.12
					o.C = 8
				}
			}
			for k := 0; k < len(lilyPads); k++ {
				P := lilyPads[k]
				dx := x - A*P[0]
				dy := y - P[1] - 0.004*math.Sin(t*0.5+float64(k))
				r := P[2]
				d := math.Hypot(dx, dy)
				if d > r {
					continue
				}
				aa := Wrap(math.Atan2(dy, dx)-P[3], math.Pi*2)
				if aa < 0.5 && d > r*0.15 {
					continue
				}
				if P[4] != 0 && d < r*0.34 {
					o.T = 1
					o.C = 7
					return
				}
				o.T = 1
				if d > r*0.82 || math.Abs(math.Sin(aa*4)) < 0.08 {
					o.C = 6
				} else {
					o.C = 5
				}
				return
			}
			for k := 0; k < 4; k++ {
				cyc := t*0.16 + float64(k)*0.27
				pr := Wrap(cyc, 1)
				n := int32(math.Floor(cyc))
				d := math.Hypot(x-A*Hash(int32(k), n+11), (y-0.15-0.7*Hash(int32(k), n+12))*1.8)
				if math.Abs(d-pr*0.2) < 0.008 {
					o.V = (1 - pr) * 0.9
					o.C = 0
					return
				}
			}
			wn := Noise(x*2.6+t*0.04, y*5.5-t*0.02) * 7
			wl := math.Abs(wn - jsRound(wn))
			if wl < 0.04 && Hash(int32(i), int32(j>>1)) > 0.5 {
				o.G = 14
				o.C = 8
				o.V = 0.45
			}
		},
	}

	// 4. jelly
	Registry["jelly"] = &SceneDef{
		Pal: []string{"#f5a8d9", "#c79ff5", "#f8c8a4", "#fff0fa", "#a5c8f2", "#5a7fc4", "#8e6bd0"},
		Ink: "#3a2346",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#14466a"}, {0.4, "#0b2741"}, {1, "#040b18"}})
			g.Glow(w*0.5, 0, h*0.9, "#4fa0e030")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 4; k++ {
				J := jellyList[k]
				s := J[2]
				cx := A*J[0] + 0.03*math.Sin(t*0.17+float64(k)*2)
				cy := Wrap(J[1]-t*0.011*(1+float64(k)*0.15), 1.6) - 0.25
				dx := x - cx
				if math.Abs(dx) > s*0.75 {
					continue
				}
				dy := y - cy
				if dy < -s*0.6 || dy > s*1.9 {
					continue
				}
				u := dx / s
				v := dy / s
				pulse := 0.5 + 0.5*math.Sin(t*1.7+float64(k)*2.3)
				rx := 0.48 * (1 + 0.1*pulse)
				ry := 0.52 * (1 - 0.12*pulse)
				if v < 0.06 {
					e := (u/rx)*(u/rx) + ((v-0.06)/ry)*((v-0.06)/ry)
					if e < 1 {
						o.T = 1
						if e < 0.28 {
							o.C = 3
						} else {
							o.C = int(J[3])
						}
						return
					}
					if e < 1.7 {
						o.V = (1.7 - e) * 0.7
						o.C = int(J[3])
						return
					}
					continue
				}
				if v < 0.14 && math.Abs(u) < rx*(1-(v-0.06)*2) {
					o.V = 0.9
					o.C = int(J[3])
					o.G = 12
					return
				}
				arm := math.Sin(v*6-t*1.6+float64(k)) * 0.05
				if v < 0.85 && math.Abs(u-arm) < 0.07*(1-v)+o.CW/s*0.4 {
					o.V = 0.9 - 0.5*v
					o.C = 3
					return
				}
				for n := 0; n < 6; n++ {
					u0 := -0.4 + float64(n)*0.16
					tLen := 1.2 + 0.5*Hash(int32(k), int32(n))
					if v > tLen {
						continue
					}
					w := math.Sin(v*8-t*2.1+float64(n)*1.3+float64(k)) * 0.08 * v
					if math.Abs(u-u0-w) < o.CW/s*0.55 {
						o.V = (1-v/tLen)*0.85 + 0.15
						o.C = int(J[3])
						if Hash(int32(n), int32(j)) > 0.55 {
							o.G = 16
						} else {
							o.G = -1
						}
						return
					}
				}
			}
			jj := int32(j) - int32(math.Floor(t*(0.8+Hash(int32(i), 0)*1.4)+Hash(int32(i), 1)*40))
			if Hash(int32(i), jj) > 0.98 {
				o.V = 0.35
				o.C = 4
				o.G = 1
			} else if Hash(int32(i), int32(j)) > 0.994 {
				o.V = 0.2
				o.C = 5
			}
		},
	}

	// 5. fireflies
	Registry["fireflies"] = &SceneDef{
		Pal: []string{"#fbffb8", "#d8ef6f", "#7f9e3c", "#04100b", "#0a1d15", "#4f8a55", "#123224"},
		Ink: "#020906",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#0b2a26"}, {0.6, "#16392f"}, {1, "#1e4433"}})
			g.Glow(w*0.5, h*0.7, h*0.8, "#9cd07a22")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			exp := 3 - 1.6*o.E
			for k := 0; k < 30; k++ {
				p.PX[k] = Hash(int32(k), 1)*A + 0.06*math.Sin(t*0.27*(1+Hash(int32(k), 3))+float64(k))
				p.PY[k] = 0.1 + 0.74*Hash(int32(k), 2) + 0.05*math.Cos(t*0.23*(1+Hash(int32(k), 5))+float64(k)*1.7)
				p.PZ[k] = math.Pow(0.5+0.5*math.Sin(t*(0.7+Hash(int32(k), 4)*0.8)+float64(k)*3), exp)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			best := 0.0
			for k := 0; k < 30; k++ {
				dx := x - p.PX[k]
				if dx > 0.08 || dx < -0.08 {
					continue
				}
				dy := y - p.PY[k]
				if dy > 0.08 || dy < -0.08 {
					continue
				}
				gl := p.PZ[k]
				if gl < 0.04 {
					continue
				}
				d := math.Hypot(dx, dy)
				if d < o.CH*0.5 {
					if gl > 0.3 {
						o.T = 1
						o.G = -1
					} else {
						o.T = 0
						o.G = 19
					}
					o.C = 0
					o.V = gl
					return
				}
				if d < 0.075 {
					q := 1 - d/0.075
					best = math.Max(best, gl*q*q)
				}
			}
			if best > 0.05 {
				o.V = math.Min(0.55, best*1.2)
				if best > 0.3 {
					o.C = 1
					o.G = -1
				} else {
					o.C = 2
					if Hash(int32(i), int32(j)) > 0.5 {
						o.G = 1
					} else {
						o.G = 2
					}
				}
				return
			}
			for k := 0; k < len(fireflyTrees); k++ {
				T := fireflyTrees[k]
				dx := x - A*T[0]
				r := T[2]
				if math.Abs(dx) > r*1.1 {
					continue
				}
				if math.Abs(dx) < r*0.1 && y > T[1]+r {
					o.T = 1
					o.C = 3
					return
				}
				e := (dx/r)*(dx/r) + ((y-T[1]-r*0.6)/(r*1.7))*((y-T[1]-r*0.6)/(r*1.7))
				if e < 1 && Fbm(x*8+float64(k), y*8) > 0.3+e*0.25 {
					o.T = 1
					if e > 0.6 {
						o.C = 4
					} else {
						o.C = 3
					}
					return
				}
			}
			hill := 0.82 - 0.08*Fbm(x*3.5, 2.3)
			if y > hill {
				if y < hill+0.035 {
					h := Hash(int32(i), int32(j))
					lean := math.Sin(t*0.8 + x*6)
					if h < 0.35 {
						return
					}
					o.V = 0.75
					o.C = 5
					if h > 0.8 {
						o.G = 20
					} else if lean > 0.3 {
						o.G = 17
					} else if lean < -0.3 {
						o.G = 18
					} else {
						o.G = 16
					}
					return
				}
				o.T = 1
				if y > 0.93 {
					o.C = 3
				} else {
					o.C = 4
				}
				return
			}
			if y > 0.45 && Noise(x*3+t*0.03, y*4) > 0.7 {
				o.V = 0.2
				o.C = 6
			}
		},
	}

	// 6. moon
	Registry["moon"] = &SceneDef{
		Pal: []string{"#f6f0cf", "#d6cfa6", "#e2e9ff", "#8a9be0", "#5b6fb4", "#a9b8ea", "#fff6d8", "#34478e", "#f6f0cf"},
		Ink: "#6a6650",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#060a1a"}, {0.6, "#16225a"}, {0.86, "#25387a"}, {1, "#0d1638"}})
			g.Glow(w*0.8, h*0.2, h*0.5, "#a3b2f048")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			sea := 0.86
			if y > sea {
				col := math.Abs(x-A*0.8) < 0.05+(y-sea)*0.5 && Noise(x*30, y*70+t*0.6) > 0.42
				if col {
					o.V = 0.85 - (y-sea)*3
					o.C = 8
					o.G = 14
					return
				}
				if math.Sin(y*120+Noise(x*3+t*0.1, y*9)*6+x*2-t*0.8) > 0.7 {
					o.V = 0.45
					o.C = 7
					o.G = 14
				}
				return
			}
			c := Fbm(x*1.6-t*0.014, y*7+2) + 0.32*math.Sin(y*12.5-4.05) - 0.68
			if c > 0.03 {
				o.T = 1
				if c > 0.1 {
					o.C = 3
				} else {
					o.C = 4
				}
				return
			}
			if c > -0.01 {
				o.V = 0.5
				o.C = 4
				return
			}
			dx := x - A*0.8
			dy := y - 0.2
			r := 0.11
			d := math.Hypot(dx, dy)
			if d < r {
				o.T = 1
				if Noise(dx*22+3, dy*22+7) > 0.62 || dx+dy*0.3 < -r*0.7 {
					o.C = 1
				} else {
					o.C = 0
				}
				return
			}
			if d < r*2.4 && Hash(int32(i), int32(j)) > 0.3 {
				hh := 1 - (d-r)/(r*1.4)
				if hh > 0 {
					o.V = hh * hh * 0.7
					o.C = 5
					return
				}
			}
			cyc := math.Mod(t, 11)
			if cyc < 1.1 {
				pr := cyc / 1.1
				px := x - A*(0.18+0.3*pr)
				py := y - 0.06 - 0.16*pr
				along := -(px*0.88 + py*0.47)
				if along > 0 && along < 0.16 && math.Abs(px*0.47-py*0.88) < o.CH*0.4 {
					o.V = (1 - along/0.16) * (1 - pr*0.3)
					o.C = 6
					o.G = 18
					return
				}
			}
			h := Hash(int32(i), int32(j))
			if h > 0.986 {
				base := 0.35
				gg := 1
				if h > 0.997 {
					base = 0.9
					gg = 6
				}
				o.V = base * (0.55 + 0.45*math.Sin(t*1.7+h*100))
				o.C = 2
				o.G = gg
			}
		},
	}

	// 7. dunes
	Registry["dunes"] = &SceneDef{
		Pal:  []string{"#ffe7b0", "#ff9d5c", "#ffd08c", "#e98f58", "#a4523f", "#5e2e4c", "#f6dcc0", "#2c1428", "#ffb070", "#ffc98a", "#8a4150"},
		Ink:  "#6a3424",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#140a24"}, {0.38, "#4a1d42"}, {0.64, "#d4643c"}, {0.75, "#f08a4a"}, {1, "#5a2a2a"}})
			g.Glow(w-h*0.36, h*0.6, h*0.75, "#ffb36080")
			for L := 2; L >= 0; L-- {
				D := duneLayers[L]
				pts := make([]Point, 0, int(w/4)+4)
				pts = append(pts, Point{0, h})
				for px := 0.0; px <= w+4; px += 4 {
					yy, _ := duneY(px/h, L)
					pts = append(pts, Point{px, yy * h})
				}
				pts = append(pts, Point{w, h})
				g.FillPoly(pts, SolidFill(D.shadow), 1.0)
				litFill := SolidFill(D.lit)
				for px := 0.0; px <= w; px += 2 {
					yy, dp := duneY(px/h, L)
					sh := h * duneSlip(dp, L)
					if sh > 0 {
						g.FillRect(px, yy*h, 2, sh, litFill, 1.0)
					}
				}
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			nY, nP := duneY(x, 0)
			mY, mP := duneY(x, 1)
			fY, fP := duneY(x, 2)
			L := -1
			if y > nY {
				L = 0
			} else if y > mY {
				L = 1
			} else if y > fY {
				L = 2
			}
			if L >= 0 {
				var top, dp, k float64
				switch L {
				case 0:
					top, dp, k = nY, nP, 1.0
				case 1:
					top, dp, k = mY, mP, 0.75
				default:
					top, dp, k = fY, fP, 0.5
				}
				depth := y - top
				lit := depth < duneSlip(dp, L)
				if depth < o.CH*0.9 {
					o.G = 3
					if lit {
						o.C = 0
					} else if L == 2 {
						o.C = 10
					} else {
						o.C = 2
					}
					o.V = k
					return
				}
				if L == 0 && Hash(int32(i)+int32(math.Floor(t*7)), int32(j)) > 0.99 {
					o.G = 1
					o.C = 2
					o.V = 0.9
					return
				}
				freq := 160.0
				if lit {
					freq = 120.0
				}
				rip := math.Sin(x*38 + depth*freq + 2*Noise(x*6, y*6+float64(L)))
				if rip > 0.55 {
					o.G = 14
					if lit {
						o.C = 2
						o.V = 0.7 * k * (rip - 0.4)
					} else {
						o.C = 3
						o.V = 0.4 * k * (rip - 0.4)
					}
				}
				return
			}
			dx := x - (A - 0.36)
			dy := y - 0.6
			r := 0.2
			d := math.Hypot(dx, dy)
			if d < r {
				o.T = 1
				if dy < -0.1 {
					o.C = 0
				} else if dy < 0.03 {
					o.C = 9
				} else {
					o.C = 1
				}
				return
			}
			if d < r*1.9 && Hash(int32(i), int32(j)) > 0.25 {
				hh := 1 - (d-r)/(r*0.9)
				o.V = hh * hh * 0.75
				o.C = 8
				return
			}
			h := Hash(int32(i), int32(j))
			if y < 0.4 && h > 0.986 {
				base := 0.4
				gg := 1
				if h > 0.997 {
					base = 0.9
					gg = 6
				}
				o.V = base * (1 - y*1.6) * (0.6 + 0.4*math.Sin(t*1.5+h*60))
				o.C = 6
				o.G = gg
			}
		},
	}

	// 8. rain
	Registry["rain"] = &SceneDef{
		Pal: []string{"#8fb0e6", "#1c2742", "#26345a", "#ffd27a", "#ff9f5a", "#5d7cb5", "#cfe0ff", "#9fd0ff", "#ff5fa2"},
		Ink: "#0b1220",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#070c18"}, {0.6, "#101a30"}, {0.9, "#1a2848"}, {1, "#0b1222"}})
			g.Glow(w*0.5, h*0.92, h*0.6, "#ff9f5a1c")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			if Hash(int32(i), 9) > 0.42 {
				for k := 0; k < 2; k++ {
					d := Wrap(t*(0.9+0.5*Hash(int32(i), int32(k+2)))+Hash(int32(i), int32(k+4))*3, 1.35) - 0.15 - y
					if d > 0 && d < 0.08 {
						o.V = 0.3 + 0.55*(1-d/0.08)
						o.C = 0
						if d < 0.025 {
							o.G = 16
						} else {
							o.G = -1
						}
						return
					}
				}
			}
			if y > 0.9 {
				for k := 0; k < 4; k++ {
					cyc := t*0.7 + float64(k)*0.25
					pr := Wrap(cyc, 1)
					d := math.Hypot(x-A*Hash(int32(k), int32(math.Floor(cyc))), (y-0.95)*4)
					if math.Abs(d-pr*0.09) < 0.009 {
						o.V = (1 - pr) * 0.85
						o.C = 5
						o.G = 14
						return
					}
				}
				b := int32(math.Floor(x / 0.085))
				if Hash(b, 3) > 0.45 && Noise(x*30, y*20+t) > 0.58 {
					o.V = 0.45
					if Hash(b, 4) > 0.5 {
						o.C = 3
					} else {
						o.C = 4
					}
					o.G = 16
				}
				return
			}
			b := int32(math.Floor(x / 0.085))
			top := 0.9 - (0.14+0.46*Hash(b, 1))*(0.3+0.7*math.Min(1, math.Abs(x-A/2)/(A*0.5)))
			if y > top {
				o.T = 1
				if b%2 != 0 {
					o.C = 1
				} else {
					o.C = 2
				}
				if Hash(b, 5) > 0.82 && y > top+0.05 && y < top+0.2 && math.Abs((x/0.085-float64(b))-0.5) < 0.22 {
					if math.Sin(t*9) > -0.8 {
						o.C = 8
					} else {
						o.C = 2
					}
					return
				}
				if i%3 == 1 && j%2 == 0 && y > top+0.03 && Hash(int32(i), int32(j)) > 0.45 {
					if Hash(int32(i), int32(j)+int32(math.Floor(t*0.15))) > 0.93 {
						o.C = 2
					} else if h7 := Hash(int32(i), 7); h7 > 0.66 {
						o.C = 7
					} else if h7 > 0.33 {
						o.C = 3
					} else {
						o.C = 4
					}
				}
				return
			}
			if Hash(int32(i), int32(j)) > 0.993 {
				o.V = 0.25
				o.C = 6
				o.G = 1
			}
		},
	}

	// 9. lanterns
	Registry["lanterns"] = &SceneDef{
		Pal:  []string{"#ffe2a0", "#d9532f", "#ff9a4e", "#ffb46a", "#191736", "#4a5ca0", "#c9d2ff", "#ff8a45"},
		Ink:  "#5a1f14",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#070b22"}, {0.5, "#171c48"}, {0.67, "#3d2c5a"}, {0.69, "#121838"}, {1, "#060918"}})
			g.Glow(w*0.5, h*0.68, h*0.7, "#ff9a5a26")
			pts := make([]Point, 0, int(w/4)+4)
			pts = append(pts, Point{0, h * 0.68})
			A := w / h
			for px := 0.0; px <= w+4; px += 4 {
				x := px / h
				yy := (0.678 - (0.02+0.06*Fbm(x*3, 1.3))*Sm(A*0.2, A*0.45, math.Abs(x-A/2))) * h
				pts = append(pts, Point{px, yy})
			}
			pts = append(pts, Point{w, h * 0.68})
			g.FillPoly(pts, SolidFill("#16142f"), 1.0)
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 26; k++ {
				z := Hash(int32(k), 9)
				p.PZ[k] = z
				p.PX[k] = Hash(int32(k), 1)*A + 0.025*math.Sin(t*0.3+float64(k))
				p.PY[k] = 0.66 - Wrap(Hash(int32(k), 2)*0.8+t*(0.006+0.012*z), 0.8)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			H := 0.68
			best := 0.0
			for k := 0; k < 26; k++ {
				z := p.PZ[k]
				s := 0.01 + 0.028*z
				dx := x - p.PX[k]
				if dx > s*3 || dx < -s*3 {
					continue
				}
				dy := y - p.PY[k]
				hit := false
				if z > 0.4 {
					hit = math.Abs(dx) < s*0.7 && math.Abs(dy) < s
				} else {
					hit = math.Abs(dx) < o.CW*0.5 && math.Abs(dy) < o.CH*0.5
				}
				if hit {
					if z > 0.4 {
						o.T = 1
						if dy < -s*0.55 {
							o.C = 1
						} else if math.Abs(dx) < s*0.35 {
							o.C = 0
						} else {
							o.C = 2
						}
					} else {
						o.G = 19
						o.C = 0
						o.V = 0.85 + 0.15*math.Sin(t*7+float64(k)*3)
					}
					return
				}
				d := math.Hypot(dx, dy) / s
				if d < 3 {
					q := 1 - d/3
					best = math.Max(best, q*q*(0.4+0.6*z))
				}
				if y > H && math.Abs(y-(2*H-p.PY[k])) < s*1.6 && math.Abs(dx) < s*0.7 {
					sh := math.Sin(y*300 + t*3 + float64(k))
					if sh > -0.2 {
						o.G = 3
						o.C = 7
						o.V = 0.35 + 0.4*z*(sh+0.2)
						return
					}
				}
			}
			if best > 0.08 {
				o.V = best * 0.6
				o.C = 3
				if Hash(int32(i), int32(j)) > 0.5 {
					o.G = 1
				} else {
					o.G = 2
				}
				return
			}
			if y > H {
				if Hash(int32(i), int32(j)) > 0.8 && math.Sin(x*40+y*200-t*0.8) > 0.6 {
					o.G = 3
					o.C = 5
					o.V = 0.3 + 0.3*(y-H)/(1-H)
				}
				return
			}
			h := Hash(int32(i), int32(j))
			if y < 0.5 && h > 0.988 {
				o.V = 0.5 * (0.6 + 0.4*math.Sin(t*1.3+h*50))
				o.C = 6
				o.G = 1
			}
		},
	}

	// 10. galaxy
	Registry["galaxy"] = &SceneDef{
		Pal: []string{"#fff4dc", "#f4a6d8", "#8fb8ff", "#b8a8ff", "#c45ab0", "#3fb8c0", "#e8ecff", "#ffe9a8"},
		Ink: "#0a0718",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#04030e"}, {0.6, "#0a0820"}, {1, "#110a26"}})
			g.Glow(w-h*0.42, h*0.42, h*0.6, "#6a4ab030")
			g.Glow(h*0.3, h*0.8, h*0.6, "#2a8a9a1c")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			cyc := math.Floor(t / 7)
			pr := (t/7 - cyc) * 2.5
			if pr < 1 {
				sx := Hash(int32(cyc), 1) * A * 0.8
				sy := 0.05 + 0.2*Hash(int32(cyc), 2)
				hx := sx + pr*0.6
				back := hx - x
				if x > sx && back > 0 && back < 0.18 && math.Abs(y-sy-(x-sx)*0.5) < o.CH*0.5 {
					o.V = 1 - back/0.18
					o.C = 6
					if back < o.CW {
						o.G = 5
					} else {
						o.G = 18
					}
					return
				}
			}
			dx := x - (A - 0.36)
			dy := y - 0.42
			rx := dx*0.94 + dy*0.34
			ry := (dy*0.94 - dx*0.34) * 2.6
			r := math.Hypot(rx, ry)
			if r < 0.5 {
				arm := 0.5 + 0.5*math.Cos(2*(math.Atan2(ry, rx)-math.Log(r+0.01)*2.6-t*0.04))
				core := math.Exp(-r / 0.05)
				if core > 0.5 {
					o.T = 1
					o.C = 0
					return
				}
				v := core*1.6 + math.Pow(arm, 2.5)*math.Exp(-r/0.26)*(0.9+1.2*Fbm(x*14, y*14))
				if v > 0.1 {
					o.V = math.Min(1, v)
					if core > 0.15 {
						o.C = 7
					} else if r < 0.12 || Hash(int32(i), int32(j)) > 0.8 {
						o.C = 1
					} else {
						o.C = 2
					}
					return
				}
			}
			{
				m := Fbm(x*2.4+t*0.006, y*2.4) - 0.36 - 0.3*math.Hypot(x/(A*0.4), (1-y)/0.6)
				if m > 0 {
					o.V = math.Min(0.4, m*2)
					if Noise(x*3, y*3) > 0.5 {
						o.C = 4
					} else {
						o.C = 5
					}
					if m > 0.12 {
						o.G = 2
					} else {
						o.G = 1
					}
					return
				}
			}
			fd := math.Hypot((x-0.25)/0.06, (y-0.2)/0.02)
			if fd < 1 {
				o.V = (1 - fd) * 0.6
				o.C = 3
				return
			}
			h := Hash(int32(i), int32(j))
			if h > 0.985 {
				if h > 0.997 {
					o.V = 0.9
					o.G = 5
				} else {
					o.V = 0.3 + 0.2*math.Sin(t*(1+h*3)+h*90) + 0.2
					o.G = 1
				}
				if h > 0.993 {
					o.C = 7
				} else {
					o.C = 6
				}
			}
		},
	}

	// 11. code
	Registry["code"] = &SceneDef{
		Pal: []string{"#eaffef", "#5dff8a", "#22c25e", "#0f5a2c"},
		Ink: "#001a08",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#010805"}, {1, "#03140a"}})
			g.Glow(w*0.5, h*0.5, h*0.9, "#0a4a2030")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			if Hash(int32(i), 9) > 0.3-0.22*o.E {
				streams := 2
				if o.E > 0.35 {
					streams = 3
				}
				for k := 0; k < streams; k++ {
					sLen := 0.25 + 0.35*Hash(int32(i), int32(k+5))
					d := Wrap(t*(0.12+0.22*Hash(int32(i), int32(k+2)))+Hash(int32(i), int32(k+4))*3, 1.6) - 0.3 - y
					if d > 0 && d < sLen {
						q := d / sLen
						o.V = 1 - q*0.85
						if d < o.CH {
							o.C = 0
						} else if q < 0.3 {
							o.C = 1
						} else {
							o.C = 2
						}
						o.G = 3 + int(math.Floor(Hash(int32(i), int32(j)+int32(math.Floor(t*(2+6*Hash(int32(j), int32(i))))))*19))
						return
					}
				}
			}
			if Hash(int32(i), int32(j)) > 0.975 {
				o.V = 0.2
				o.C = 3
				o.G = 3 + int(math.Floor(Hash(int32(j), int32(i))*19))
			}
		},
	}

	// 12. retro
	Registry["retro"] = &SceneDef{
		Pal:  []string{"#ffe066", "#ff8a3d", "#ff2d8a", "#24093f", "#ff5ad8", "#ff4fd8", "#6ad8ff", "#f2e6ff"},
		Ink:  "#3a0820",
		InkA: 0.3,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#0b021d"}, {0.4, "#25093f"}, {0.6, "#6a1b5a"}, {0.601, "#12042a"}, {1, "#1c0638"}})
			g.Glow(w-h*0.5, h*0.5, h*0.6, "#ff3d8a38")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			if y > 0.6 {
				z := (y - 0.6) / 0.4
				vp := A / 2
				n := jsRound((x - vp) / (z + 0.03) * 1.5)
				if math.Abs(x-vp-n/1.5*(z+0.03)) < o.CW*0.55 {
					if n < 0 {
						o.G = 17
					} else if n > 0 {
						o.G = 18
					} else {
						o.G = 16
					}
					o.C = 6
					o.V = 0.25 + 0.6*z
					return
				}
				dz := o.CH / 0.8
				if z > 0.04 && math.Floor(4/(z-dz+0.12)+t*0.6) != math.Floor(4/(z+dz+0.12)+t*0.6) {
					o.G = 3
					o.C = 5
					o.V = 0.15 + 0.85*z
				}
				return
			}
			ridge := retroY(x, A)
			if y > ridge {
				if y-ridge < o.CH {
					s := retroY(x+0.01, A) - ridge
					if math.Abs(s) < 0.002 {
						o.G = 3
					} else if s < 0 {
						o.G = 17
					} else {
						o.G = 18
					}
					o.C = 4
					o.V = 1
				} else {
					o.T = 1
					o.C = 3
				}
				return
			}
			d := math.Hypot(x-(A-0.3), y-0.44)
			if d < 0.16 {
				q := (y - 0.28) / 0.32
				if !(q > 0.45 && math.Sin(y*120+t*1.5) > 1.4-q*2) {
					o.T = 1
					if q < 0.35 {
						o.C = 0
					} else if q < 0.65 {
						o.C = 1
					} else {
						o.C = 2
					}
					return
				}
			}
			h := Hash(int32(i), int32(j))
			if y < 0.45 && h > 0.988 {
				o.V = 0.5 + 0.3*math.Sin(t*1.7+h*40)
				o.C = 7
				o.G = 1
			}
		},
	}

	// 13. lava
	Registry["lava"] = &SceneDef{
		Pal:  []string{"#ffe27a", "#ff9a3c", "#ff4a5a", "#ff7a4a", "#ffb0d0"},
		Ink:  "#6a1020",
		InkA: 0.32,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#14051f"}, {0.6, "#250929"}, {1, "#3a0d22"}})
			g.Glow(w*0.5, h*1.05, h*0.7, "#ff6a2a40")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 9; k++ {
				sign := -1.0
				if k%2 != 0 {
					sign = 1.0
				}
				p.PX[k] = A/2 + sign*A*(0.3+0.17*Hash(int32(k), 1)) + 0.04*math.Sin(t*0.13+float64(k))
				p.PY[k] = 0.5 + 0.42*math.Sin(t*(0.05+0.05*Hash(int32(k), 2))+float64(k)*2.1)
				rad := 0.035 + 0.045*Hash(int32(k), 3)
				p.PZ[k] = rad * rad
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			F := 0.0
			if y > 0.95+0.015*math.Sin(x*5+t*0.4) {
				F = 1.6
			}
			for k := 0; k < 9; k++ {
				dx := x - p.PX[k]
				dy := (y - p.PY[k]) * 0.8
				F += p.PZ[k] * (1 + 0.28*o.E) / (dx*dx + dy*dy + 1e-4)
			}
			if F > 1 {
				o.T = 1
				if F > 2.6 {
					o.C = 0
				} else if F > 1.5 {
					o.C = 1
				} else {
					o.C = 2
				}
				return
			}
			if F > 0.7 {
				o.V = (F - 0.7) * 1.4
				o.C = 3
				if Hash(int32(i), int32(j)) > 0.5 {
					o.G = 1
				} else {
					o.G = 2
				}
				return
			}
			if Hash(int32(i), 5) > 0.93 && math.Abs(y-1+Wrap(t*0.05*(1+Hash(int32(i), 2))+Hash(int32(i), 3), 1.1)) < o.CH*0.5 {
				o.G = 15
				o.C = 4
				o.V = 0.6
			}
		},
	}

	// 14. catnap
	Registry["catnap"] = &SceneDef{
		Pal:  []string{"#ffffff", "#9fe8ff", "#b79cff", "#ff9fd6", "#f0a95e", "#c8743a", "#fff0dc", "#ffa9a0", "#2a1c2e", "#141d3c", "#22325a", "#e9efff", "#fff0b8"},
		Ink:  "#5a3218",
		InkA: 0.34,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#04061a"}, {0.5, "#0d1140"}, {0.8, "#211c5e"}, {1, "#0b0f2a"}})
			g.Glow(w*0.55, h*0.28, h*0.9, "#5b4bd034")
			A := w / h
			drawHill := func(fn func(float64, float64) float64, color string) {
				pts := make([]Point, 0, int(w/4)+4)
				pts = append(pts, Point{0, h})
				for px := 0.0; px <= w+4; px += 4 {
					pts = append(pts, Point{px, fn(px/h, A) * h})
				}
				pts = append(pts, Point{w, h})
				g.FillPoly(pts, SolidFill(color), 1.0)
			}
			drawHill(napF, "#141d3c")
			drawHill(napY, "#22325a")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			p.NAPN = 0
			duty := math.Min(0.88, 0.34+0.28*o.E+0.35*o.P)
			for k := 0; k < 120 && p.NAPN < 64; k++ {
				q := Wrap(t/(5+9*Hash(int32(k), 7))+Hash(int32(k), 8), 1) / duty
				if q >= 1 {
					continue
				}
				d := q * (0.9 + 0.5*Hash(int32(k), 4))
				idx := p.NAPN
				p.PX[idx] = Hash(int32(k), 1)*(A+0.75) - d*0.6
				p.PY[idx] = Hash(int32(k), 2)*0.6 - 0.3 + d*0.8
				p.PZ[idx] = 0.14 + 0.3*Hash(int32(k), 3)
				p.NAPF[idx] = math.Sin(q * math.Pi)
				p.NAPC[idx] = Hash(int32(k), 5) * 3
				p.NAPN++
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			cx := A - 0.36
			s := 0.15
			cy := napY(cx, A) - s*0.56
			if napCat((x-cx)/s, (y-cy)/s, t, o) {
				return
			}
			for k := 0; k < 3; k++ {
				q := Wrap(t*0.11+float64(k)/3.0, 1)
				zx := cx - s*1.05 + 0.07*q + 0.012*math.Sin(t+float64(k)*2)
				zy := cy - s*0.55 - q*0.24
				if math.Abs(x-zx) < o.CW*0.5 && math.Abs(y-zy) < o.CH*0.5 {
					if q < 0.45 {
						o.G = 22
					} else {
						o.G = 23
					}
					o.C = 12
					o.V = 1 - q*0.62
					return
				}
			}
			near := napY(x, A)
			far := napF(x, A)
			if y > near {
				if y-near < o.CH && Hash(int32(i), 9) > 0.35 {
					if Hash(int32(i), 4) > 0.5 {
						o.G = 17
					} else {
						o.G = 18
					}
					o.C = 10
					o.V = 0.8
					return
				}
				if Noise(x*22, y*44) > 0.62 {
					o.V = 0.34
					o.C = 11
					if Hash(int32(i), int32(j)) > 0.5 {
						o.G = 1
					} else {
						o.G = 2
					}
				}
				return
			}
			if y > far {
				if Noise(x*18+5, y*36) > 0.7 {
					o.V = 0.28
					o.C = 2
					o.G = 1
				}
				return
			}
			for k := 0; k < p.NAPN; k++ {
				if y > p.PY[k]+o.CH || y < p.PY[k]-p.PZ[k] {
					continue
				}
				rx := x - p.PX[k]
				ry := y - p.PY[k]
				back := rx*0.6 - ry*0.8
				side := math.Abs(rx*0.8 + ry*0.6)
				if back < -o.CH*0.5 || back > p.PZ[k] || side > o.CW*0.95 {
					continue
				}
				if back < o.CH*0.8 && side < o.CW*0.55 {
					o.T = 1
					o.G = 6
					o.C = 0
					return
				}
				f := 1 - back/p.PZ[k]
				if side < o.CW*0.5 {
					o.G = 17
				} else {
					o.G = 1
				}
				o.V = p.NAPF[k] * (f*0.85 + 0.25)
				if f > 0.68 {
					o.C = 1 + int(p.NAPC[k])
				} else if f > 0.3 {
					o.C = 1
				} else {
					o.C = 2
				}
				return
			}
			h := Hash(int32(i), int32(j))
			band := Noise(x*1.5+4, y*2.4-x*0.9)
			if h > 0.985-band*0.05 {
				base := 0.32
				gg := 1
				if h > 0.996 {
					base = 0.9
					gg = 5
				}
				o.V = base * (0.62 + 0.38*math.Sin(t*1.6+h*70))
				o.C = 11
				o.G = gg
			}
		},
	}

	// 15. supercell
	Registry["supercell"] = &SceneDef{
		Pal: []string{"#f4f0b0", "#c8c878", "#8a8a4a", "#5a5e34", "#383c22", "#ecd070", "#b8962e", "#e8eeff", "#7a8a5a"},
		Ink: "#1e2012",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#262a18"}, {0.45, "#4a5030"}, {0.63, "#b8b070"}, {0.69, "#5a5a34"}, {1, "#3a3820"}})
			g.Glow(w*0.5, h*0.64, h*0.5, "#f4e8a040")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			cx := A * 0.74
			cy := 0.3
			flash := o.P > 0.5 || Wrap(t, 9) < 0.12
			if y > 0.4 && y < 0.69 {
				q := (y - 0.4) / 0.29
				fx := cx + 0.05 + 0.04*math.Sin(y*9+t*0.9)*q
				ww := 0.05*math.Pow(1-q, 1.4) + 0.006
				if math.Abs(x-fx) < ww {
					o.T = 1
					if x < fx {
						o.C = 3
					} else {
						o.C = 4
					}
					return
				}
				if q > 0.85 && math.Abs(x-fx) < 0.07 && Noise(x*30+t*2, y*30) > 0.55 {
					o.V = 0.6
					o.C = 6
					o.G = 2
					return
				}
			}
			dx := (x - cx) / (A * 0.55)
			dy := (y - cy) / 0.16
			r := math.Hypot(dx, dy)
			if r < 1+0.15*Noise(x*3, 1) && y < 0.44 {
				band := math.Sin(math.Atan2(dy, dx)*2 + r*9 - t*0.35 + 1.5*Noise(x*4, y*6))
				o.T = 1
				if flash {
					o.C = 1
				} else if band > 0.5 {
					o.C = 2
				} else if band > -0.2 {
					o.C = 3
				} else {
					o.C = 4
				}
				if r < 0.25 && band > 0.3 {
					if flash {
						o.C = 0
					} else {
						o.C = 2
					}
				}
				return
			}
			if y < 0.38 && Fbm(x*2-t*0.02, y*5) > 0.52+y {
				o.T = 1
				if flash {
					o.C = 2
				} else {
					o.C = 4
				}
				return
			}
			if x < A*0.3 && y > 0.3 && y < 0.66 && Hash(int32(i), int32(j)+int32(math.Floor(t*8))) > 0.55 {
				o.V = 0.35
				o.C = 8
				o.G = 16
				return
			}
			if y > 0.69 {
				wave := math.Sin(x*7 - t*2.2 + y*18 + Noise(x*2, y*4)*2)
				z := (y - 0.69) / 0.31
				if z > 0.5 && wave > 0.2 {
					o.T = 1
					if wave > 0.7 {
						o.C = 5
					} else {
						o.C = 6
					}
					return
				}
				if wave > 0.4 {
					o.G = 17
				} else if wave < -0.4 {
					o.G = 18
				} else {
					o.G = 16
				}
				if wave > 0 {
					o.C = 5
				} else {
					o.C = 6
				}
				o.V = 0.5 + 0.4*z
			}
		},
	}

	// 16. vents
	Registry["vents"] = &SceneDef{
		Pal: []string{"#fff2d0", "#ffb040", "#e04a1a", "#161212", "#2e2624", "#f4f2ec", "#d8203a", "#6a605c", "#a0948e"},
		Ink: "#050303",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#040303"}, {1, "#140a08"}})
			g.Glow(w*0.1, h*0.4, h*0.22, "#ff6a2030")
			g.Glow(w*0.24, h*0.6, h*0.18, "#ff6a2028")
			g.Glow(w*0.87, h*0.34, h*0.22, "#ff6a2030")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for _, vn := range ventsList {
				xf, top, w := vn[0], vn[1], vn[2]
				cx := A*xf + 0.015*math.Sin(y*13+xf*9)
				dx := x - cx
				ww := w * (0.8 + 0.4*Noise(y*14, xf*20)) * (1 + (y-top)*0.6)
				if y > top && math.Abs(dx) < ww {
					if math.Abs(Noise(x*22, y*16)-0.5) < 0.04 {
						o.T = 1
						if math.Sin(t*3+y*40) > 0 {
							o.C = 1
						} else {
							o.C = 2
						}
						return
					}
					o.T = 1
					if y < top+0.015 {
						o.C = 0
					} else if dx > ww*0.3 {
						o.C = 4
					} else {
						o.C = 3
					}
					return
				}
				if y < top {
					s := top - y
					drift := 0.06 * math.Sin(s*5+t*0.3)
					if math.Abs(dx-drift) < 0.02+s*0.35 {
						m := Fbm(x*9-t*0.1, y*7+t*0.5)
						if m > 0.42+s*0.4 {
							o.V = 0.55 + (m-0.42)*1.5
							if s < 0.04 {
								o.C = 2
							} else if m > 0.6 {
								o.C = 8
							} else {
								o.C = 7
							}
							return
						}
					}
				}
				if math.Abs(dx) < w*3.2 && math.Abs(dx) > ww && y > 0.8 {
					col := int32(math.Floor(x / 0.012))
					hh := 0.03 + 0.08*Hash(col, 3)
					tip := 0.93 - hh
					if Hash(col, 1) > 0.45 && y > tip {
						o.T = 1
						if y < tip+0.02 {
							o.C = 6
						} else {
							o.C = 5
						}
						return
					}
				}
			}
			if y > 0.93-0.02*Fbm(x*6, 4) {
				o.T = 1
				if math.Abs(Noise(x*14, y*8)-0.5) < 0.03 {
					o.C = 2
				} else {
					o.C = 3
				}
				return
			}
			if Hash(int32(i), int32(j)-int32(math.Floor(t*1.5))) > 0.993 {
				o.V = 0.25
				o.C = 8
				o.G = 1
			}
		},
	}

	// 17. candles
	Registry["candles"] = &SceneDef{
		Pal:  []string{"#fffbe8", "#ffd474", "#ff9a30", "#f4e8d0", "#d4bf98", "#3e2616", "#64401f", "#ffc878", "#1e120a"},
		Ink:  "#2a1a0a",
		InkA: 0.35,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#120804"}, {0.6, "#22140a"}, {0.86, "#2e1a0c"}, {1, "#1a0e06"}})
			for _, C := range candlesList {
				gx := C[0] * h
				if C[0] < 0 {
					gx = w + C[0]*h
				}
				g.Glow(gx, h*(0.82-C[1]), h*0.3, "#ffb05a26")
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < len(candlesList); k++ {
				C := candlesList[k]
				cx := C[0]
				if cx < 0 {
					cx = A + cx
				}
				w := C[2]
				top := 0.86 - C[1]
				dx := x - cx
				fx := cx + 0.004*math.Sin(t*7+float64(k)) + 0.008*(Noise(t*2, float64(k))-0.5)
				fy := top - 0.06
				u := (x - fx) / (w * 0.85)
				v := (y - fy) / 0.06
				if v > -1.3 && v < 1 {
					var lim float64
					if v < 0 {
						lim = math.Pow(1+v/1.3, 1.5)
					} else {
						lim = math.Sqrt(1 - v*v)
					}
					if math.Abs(u) < lim {
						r := math.Hypot(u, v*0.7)
						o.T = 1
						if r < 0.35 {
							o.C = 0
						} else if r < 0.7 {
							o.C = 1
						} else {
							o.C = 2
						}
						return
					}
				}
				if math.Abs(dx) < 0.004 && y > top-0.012 && y <= top {
					o.T = 1
					o.C = 8
					return
				}
				if y > top && y < 0.86 && math.Abs(dx) < w {
					o.T = 1
					if y < top+0.012 {
						o.C = 7
					} else if dx > w*0.35 {
						o.C = 4
					} else {
						o.C = 3
					}
					return
				}
				d := math.Hypot(x-fx, (y-fy)*1.2)
				if d < 0.16 && Hash(int32(i), int32(j)) > 0.55 {
					q := 1 - d/0.16
					gl := q * q * (0.8 + 0.2*math.Sin(t*6+float64(k)))
					if gl > 0.06 {
						o.V = gl * 0.6
						o.C = 7
						o.G = 1
						return
					}
				}
				if y > 0.87 && math.Abs(dx) < w*0.8 && Hash(int32(i), int32(j)+int32(math.Floor(t*4))) > 0.5 {
					o.V = 0.35 * (1 - (y-0.87)/0.13)
					o.C = 7
					o.G = 16
					return
				}
			}
			if y > 0.86 {
				o.T = 1
				if math.Sin(x*4+3*Noise(x*2, y*25)) > 0.5 {
					o.C = 6
				} else {
					o.C = 5
				}
				return
			}
			if Hash(int32(i), int32(math.Floor(float64(j)+t*0.6))) > 0.996 {
				o.V = 0.3
				o.C = 7
				o.G = 1
			}
		},
	}

	// 18. neon
	Registry["neon"] = &SceneDef{
		Pal: []string{"#ff3fbf", "#3ff0ff", "#ffe14a", "#0a0714", "#150d24", "#9a5cff", "#ffffff", "#ff5a3a", "#1a1230"},
		Ink: "#05030a",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#05030c"}, {0.45, "#1a0c2c"}, {0.46, "#0a0614"}, {1, "#120a20"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			vx := A / 2
			vy := 0.45
			ax := x - vx
			ay := y - vy
			hw := 0.06 + math.Abs(ay)*1.4
			if math.Abs(ax) > hw {
				u := 1 / math.Abs(ax)
				hgt := ay / math.Abs(ax)
				side := int32(1)
				if ax < 0 {
					side = 0
				}
				k := int32(math.Floor(u*1.2 + float64(side)*0.5))
				f := Wrap(u*1.2+float64(side)*0.5, 1)
				col := neonSC[int(math.Floor(Hash(k, side+7)*4))]
				if hgt > -0.55 && hgt < -0.12 && f > 0.25 && f < 0.55 && Hash(k, side+3) > 0.25 {
					on := math.Sin(t*(3+5*Hash(k, side))+float64(k)) > -0.85
					o.T = 1
					if on {
						o.C = col
					} else {
						o.C = 4
					}
					if on && math.Abs(hgt+0.335) < 0.06 && Hash(int32(math.Floor(f*30)), k) > 0.5 {
						o.C = 6
					}
					return
				}
				if hgt > -0.6 && hgt < -0.07 && f > 0.2 && f < 0.6 && Hash(k, side+3) > 0.25 {
					o.V = 0.4
					o.C = col
					return
				}
				o.T = 1
				u4 := int32(math.Floor(u * 4))
				if (u4+side)%2 != 0 {
					o.C = 3
				} else {
					o.C = 4
				}
				if hgt < -0.7 && Wrap(u*4, 1) < 0.5 && Wrap(hgt*4, 1) < 0.5 && Hash(u4+side, int32(math.Floor(hgt*4))) > 0.55 {
					if Hash(u4+side, 9) > 0.5 {
						o.C = 2
					} else {
						o.C = 5
					}
				}
				return
			}
			if ay > 0 {
				k := int32(math.Floor(1 / hw * 1.2))
				side := int32(1)
				if ax < 0 {
					side = 0
				}
				if math.Abs(math.Abs(ax)-hw) < hw*0.45 && Hash(int32(i), int32(j)+int32(math.Floor(t*3))) > 0.5 {
					o.V = 0.25 + 0.25*math.Sin(t*2+float64(i))
					o.C = neonSC[int(math.Floor(Hash(k, side+7)*4))]
					o.G = 16
					return
				}
				if math.Abs(ax) < 0.006+ay*0.02 && Wrap(0.3/(ay+0.02)-t*0.5, 1) < 0.4 {
					o.V = 0.5
					o.C = 2
					o.G = 16
					return
				}
				if Noise(x*20, y*6-t*0.4) > 0.72 {
					o.V = 0.25
					o.C = 6
					o.G = 2
					return
				}
				o.T = 1
				o.C = 8
				return
			}
			if math.Abs(y-(vy-hw*0.9)) < 0.004 {
				o.V = 0.4
				o.C = 5
				o.G = 3
				return
			}
			if Hash(int32(i), int32(j)+int32(math.Floor(t*2))) > 0.992 {
				o.V = 0.3
				o.C = 6
				o.G = 1
			}
		},
	}

	// 19. blackhole
	Registry["blackhole"] = &SceneDef{
		Pal: []string{"#fff8e8", "#ffc46a", "#ff7a3a", "#b03a6a", "#000000", "#cfd8ff", "#9a7cff"},
		Ink: "#000000",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#04020a"}, {1, "#0a0614"}})
			g.Glow(w-h*0.5, h*0.48, h*0.8, "#ffb04a22")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			dx := (x - (A - 0.5)) / 2.2
			dy := (y - 0.48) / 2.2
			d := math.Hypot(dx, dy)
			rd := math.Hypot(dx, dy*3.4)
			if dy > 0 && bhDisk(dx, dy, rd, t, o, false) {
				return
			}
			if d < 0.075 {
				o.T = 1
				o.C = 4
				return
			}
			if d < 0.09 {
				o.V = 0.9
				o.C = 6
				return
			}
			if dy <= 0 && bhDisk(dx, dy, rd, t, o, true) {
				return
			}
			if dy < 0.02 && d > 0.09 && d < 0.14 {
				I := (1 - (d-0.09)/0.05) * (0.6 + 0.4*Noise(math.Atan2(dy, dx)*5+t*0.4, 3))
				if I > 0.2 {
					o.V = I * 0.8
					if I > 0.5 {
						o.C = 1
					} else {
						o.C = 2
					}
					return
				}
			}
			if d > 0.2 {
				Stars(o, i, j, t, 5, y, 1.1)
			}
		},
	}

	// 20. volcano
	Registry["volcano"] = &SceneDef{
		Pal: []string{"#fff2a8", "#ffa040", "#ff5020", "#a02a1a", "#1a1012", "#2e1c1a", "#4a3e42", "#7a6a6a", "#ffd0a0"},
		Ink: "#0a0406",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#0c0610"}, {0.5, "#1e0c14"}, {1, "#2a0e10"}})
			g.Glow(h*0.36, h*0.42, h*0.45, "#ff5a2030")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			cx := A * 0.2
			for k := 0; k < 24; k++ {
				q := Wrap(t*(0.35+0.2*Hash(int32(k), 1))+Hash(int32(k), 2), 1)
				vx := (Hash(int32(k), 3) - 0.5) * 0.5
				p.PX[k] = cx + vx*q
				p.PY[k] = 0.42 - (0.5+0.3*Hash(int32(k), 4))*q + 0.75*q*q
				p.PZ[k] = q
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			cx := A * 0.2
			peak := 0.42
			for k := 0; k < 24; k++ {
				if p.PY[k] < peak+0.02 && math.Abs(x-p.PX[k]) < o.CW*0.5 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					o.G = 6
					if p.PZ[k] < 0.5 {
						o.C = 8
					} else {
						o.C = 1
					}
					o.V = 1 - p.PZ[k]*0.6
					return
				}
			}
			dx := x - cx
			hw := (y-peak)/0.53*0.34 + 0.035
			if y > peak && math.Abs(dx) < hw {
				for s := -1.0; s <= 1.0; s += 2.0 {
					px := cx + s*(y-peak)*0.32 + 0.015*math.Sin(y*22+s)
					if math.Abs(x-px) < 0.008+(y-peak)*0.015 {
						fl := 0.55 + 0.45*math.Sin(y*45-t*2.5)
						if fl > 0.5 {
							o.T = 1
						} else {
							o.T = 0
						}
						if fl > 0.85 {
							o.C = 0
						} else if fl > 0.5 {
							o.C = 1
						} else {
							o.C = 2
						}
						o.V = fl
						return
					}
				}
				if y < peak+0.02 {
					o.T = 1
					o.C = 1
					return
				}
				o.T = 1
				if dx < -hw*0.2 {
					o.C = 5
				} else {
					o.C = 4
				}
				return
			}
			if y < peak {
				s := peak - y
				drift := s * 0.35
				ww := 0.04 + s*0.45
				m := Fbm(x*3.2-t*0.05, y*3+t*0.08)
				if math.Abs(dx-drift) < ww*(m+0.3) {
					o.V = math.Min(0.8, 0.3+m*0.6)
					if s < 0.06 {
						o.C = 2
					} else if m > 0.6 {
						o.C = 7
					} else {
						o.C = 6
					}
					if m > 0.55 {
						o.G = 3
					} else {
						o.G = 2
					}
					return
				}
			}
			{
				r := 0.88 - 0.12*Tri(x*1.2+0.4) - 0.03*Noise(x*8, 2)
				if x > A*0.55 && y > r {
					o.T = 1
					o.C = 4
					return
				}
			}
			Stars(o, i, j, t, 8, y, 0.45)
		},
	}

	// 21. starry
	Registry["starry"] = &SceneDef{
		Pal: []string{"#fff8c0", "#ffd84a", "#e8a820", "#7aa8ec", "#4a74c8", "#24458e", "#0c1a34", "#141c28", "#ffcf5a"},
		Ink: "#081430",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#10245e"}, {0.6, "#1c3c84"}, {1, "#0c1838"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < len(starryStars); k++ {
				S := starryStars[k]
				sx := S[0]
				if sx < 0 {
					sx = A + sx
				}
				d := math.Hypot(x-sx, y-S[1])
				if d < S[2]*0.3 {
					o.T = 1
					o.C = 0
					return
				}
				if d < S[2] {
					ring := math.Sin(d/S[2]*14 - t*1.5 + float64(k))
					if ring > 0.2 {
						o.V = 0.9
						if ring > 0.7 {
							o.C = 1
						} else {
							o.C = 2
						}
						return
					}
				}
			}
			{
				d := math.Hypot(x-(A-0.12), y-0.14)
				if d < 0.06 && math.Hypot(x-(A-0.1), y-0.125) > 0.05 {
					o.T = 1
					o.C = 1
					return
				}
			}
			{
				q := (0.98 - y) / 0.86
				dx := x - A*0.09
				ww := 0.0
				if q > 0 && q < 1 {
					ww = 0.06 * math.Pow(1-q, 0.6) * (1 + 0.25*math.Sin(y*30+t*0.8))
				}
				if math.Abs(dx) < ww {
					o.T = 1
					if math.Sin(y*50+dx*80) > 0.4 {
						o.C = 7
					} else {
						o.C = 6
					}
					return
				}
			}
			if y > 0.86 {
				col := int32(math.Floor(x / 0.05))
				hh := 0.03 + 0.05*Hash(col, 1)
				if y > 0.95-hh {
					o.T = 1
					if Hash(int32(i), int32(j)) > 0.86 && y > 0.96-hh+0.015 {
						o.C = 8
					} else {
						o.C = 7
					}
					return
				}
			}
			ang := (Noise(x*1.3+t*0.015, y*1.6) - 0.5) * 3
			band := 0.0
			for _, sw := range starrySwirls {
				dx := x - sw[0]*A
				dy := y - sw[1]
				r := sw[2]
				d := math.Hypot(dx, dy)
				wgt := math.Exp(-d / (r * 1.6))
				ang = ang*(1-wgt) + (math.Atan2(dy, dx)+math.Pi/2)*wgt
				if wgt > 0.45 {
					band = math.Sin(d/r*9 - math.Atan2(dy, dx)*0.5 - t*0.4)
				}
			}
			a := Wrap(ang, math.Pi)
			n := Noise(x*5, y*5+t*0.05)
			if a < 0.39 || a > 2.75 {
				o.G = 3
			} else if a < 1.18 {
				o.G = 18
			} else if a < 1.96 {
				o.G = 16
			} else {
				o.G = 17
			}
			o.V = 0.5 + 0.4*n
			if band > 0.35 {
				o.C = 3
				o.V = 0.95
				if band > 0.85 {
					o.T = 1
					o.C = 4
				}
			} else if y > 0.78 {
				o.C = 5
			} else if n > 0.62 {
				o.C = 3
			} else if n > 0.4 {
				o.C = 4
			} else {
				o.C = 5
			}
		},
	}

	// 22. radar
	Registry["radar"] = &SceneDef{
		Pal: []string{"#fff2c4", "#ffc24a", "#c8861c", "#6a4612", "#2e1e08", "#ff7a3a"},
		Ink: "#0a0602",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#0c0702"}, {1, "#160c03"}})
			g.Glow(w-h*0.42, h*0.5, h*0.45, "#ffb04a14")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			for k := 0; k < 7; k++ {
				a := Hash(int32(k), 1)*6.283 + t*0.02*(Hash(int32(k), 2)-0.5)
				r := 0.08 + 0.3*Hash(int32(k), 3)
				p.PX[k] = A - 0.42 + r*math.Cos(a)
				p.PY[k] = 0.5 + r*math.Sin(a)
				p.PZ[k] = a
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			scan := 1.0
			if j%2 != 0 {
				scan = 0.75
			}
			cx := A - 0.42
			dx := x - cx
			dy := y - 0.5
			r := math.Hypot(dx, dy)
			sw := Wrap(t*1.1, 6.283)
			if r < 0.4 {
				lag := Wrap(sw-Wrap(math.Atan2(dy, dx), 6.283), 6.283)
				for k := 0; k < 7; k++ {
					if math.Abs(x-p.PX[k]) < o.CW*0.6 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
						age := Wrap(sw-Wrap(p.PZ[k], 6.283), 6.283)
						o.V = math.Max(0.15, 1-age/3.5)
						if age < 0.4 {
							o.C = 0
						} else {
							o.C = 1
						}
						if age < 0.25 {
							o.T = 1
						} else {
							o.T = 0
						}
						o.G = 19
						return
					}
				}
				if lag < 0.03 {
					o.T = 1
					o.C = 0
					return
				}
				if lag < 1.3 {
					q := 1 - lag/1.3
					v := q * q
					if v > 0.05 {
						o.V = v * 0.8 * scan
						if v > 0.5 {
							o.C = 1
						} else {
							o.C = 2
						}
						return
					}
				}
				if math.Abs(r-jsRound(r/0.1)*0.1) < 0.004 || math.Abs(dx) < o.CW*0.3 || math.Abs(dy) < o.CH*0.3 {
					o.V = 0.4 * scan
					o.C = 3
					o.G = 1
				}
				return
			}
			if math.Abs(r-0.41) < 0.006 {
				o.V = 0.7
				o.C = 2
				return
			}
			L := 0.04
			R := A * 0.32
			inX := x > L && x < R
			inY := y > 0.25 && y < 0.75
			if inX && inY {
				if math.Abs(y-radarWave(x, t)) < o.CH*0.6 {
					o.T = 1
					o.C = 0
					return
				}
				if math.Abs(y-radarWave(x, t-0.12)) < o.CH*0.6 {
					o.V = 0.55
					o.C = 2
					return
				}
				if Wrap(x-L, 0.08) < o.CW*0.5 || Wrap(y-0.25, 0.05) < o.CH*0.5 {
					o.V = 0.3 * scan
					o.C = 3
					o.G = 1
				}
				return
			}
			if inY && (math.Abs(x-L) < o.CW*0.5 || math.Abs(x-R) < o.CW*0.5) {
				o.V = 0.6
				o.C = 2
				o.G = 16
				return
			}
			if inX && (math.Abs(y-0.25) < o.CH*0.5 || math.Abs(y-0.75) < o.CH*0.5) {
				o.V = 0.6
				o.C = 2
				o.G = 3
				return
			}
			if inX && y > 0.8 && y < 0.9 {
				h := Hash(int32(i), int32(j)+int32(math.Floor(t*3)))
				if h > 0.45 {
					o.V = 0.6 * scan
					if h > 0.9 {
						o.C = 5
					} else {
						o.C = 1
					}
					o.G = 3 + int(math.Floor(h*8))
				}
			}
		},
	}

	// 23. saturn
	Registry["saturn"] = &SceneDef{
		Pal: []string{"#effdff", "#b4f0fa", "#6cd0e6", "#2e92b4", "#145a7a", "#d4ecff", "#7a9cbc", "#dce8ff", "#9ae8c8"},
		Ink: "#020a12",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#020a12"}, {1, "#05182a"}})
			g.Glow(w-h*0.4, h*0.5, h*0.5, "#4ad0e81c")
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			cx := A - 0.4
			cy := 0.5
			r := 0.2
			dx := x - cx
			dy := y - cy
			d := math.Hypot(dx, dy)
			ry := (dy + dx*0.5) * 2.2
			rr := math.Hypot(dx, ry)
			rw := math.Max(0.006, o.CH*0.45)
			ring := math.Abs(rr-0.3) < rw || math.Abs(rr-0.34) < rw*0.7 || math.Abs(rr-0.37) < rw*0.5
			if ring && (ry > 0 || d > r) {
				o.V = 0.7
				if rr < 0.32 {
					o.C = 5
				} else {
					o.C = 6
				}
				o.G = 3
				return
			}
			if d < r {
				z := math.Sqrt(1 - (d/r)*(d/r))
				lit := (-dx*0.7-dy*0.35)/r + z*0.55
				sx := Wrap(t*0.02, 1)*2 - 1
				if dy < -r*0.82 && math.Sin(t*2+dx*40) > -0.2 {
					o.T = 1
					o.C = 8
					return
				}
				su := (dx/r - sx) / 0.16
				sv := (dy/r - 0.2) / 0.07
				spot := math.Abs(sx) < 0.9 && su*su+sv*sv < 1
				o.T = 1
				if spot {
					o.C = 4
				} else if lit > 0.95 {
					o.C = 0
				} else if lit > 0.6 {
					o.C = 1
				} else if lit > 0.25 {
					o.C = 2
				} else if lit > -0.1 {
					o.C = 3
				} else {
					o.C = 4
				}
				if !spot && o.C < 3 && math.Sin(dy/r*18+Noise(x*6, y*30)*2) > 0.85 {
					o.C++
				}
				return
			}
			for m := 0; m < len(saturnMoons); m++ {
				M := saturnMoons[m]
				a := t*M[1] + M[2]
				mx := cx + M[0]*math.Cos(a)
				my := cy - M[0]*0.2*math.Cos(a) + M[0]*0.25*math.Sin(a)
				if math.Sin(a) < 0 && math.Hypot(mx-cx, my-cy) < r {
					continue
				}
				if math.Hypot(x-mx, y-my) < M[3] {
					o.T = 1
					if x < mx {
						o.C = 1
					} else {
						o.C = 3
					}
					return
				}
			}
			Stars(o, i, j, t, 7, y, 1.1)
		},
	}

	// 24. kelp
	Registry["kelp"] = &SceneDef{
		Pal: []string{"#eef6ff", "#9ab8d4", "#d4a83c", "#8a661c", "#f0cc64", "#0a2440", "#14385a", "#c4e2ff", "#4e6c8c"},
		Ink: "#030c18",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#2a6e9e"}, {0.5, "#103e6a"}, {1, "#061c3a"}})
			for k := 0; k < 4; k++ {
				x := w * (0.05 + float64(k)*0.3)
				fill := FillStyle{
					Kind: LinearGrad,
					X0:   x, Y0: 0,
					X1: x + w*0.1, Y1: h,
					Stops: []GradStop{{0, "#c4e2ff22"}, {1, "#c4e2ff00"}},
				}
				g.FillPoly([]Point{{x, 0}, {x + w*0.05, 0}, {x + w*0.16, h}, {x + w*0.07, h}}, fill, 1.0)
			}
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			cx := A*0.78 + 0.05*math.Sin(t*0.2)
			cy := 0.4 + 0.05*math.Sin(t*0.27)
			R := 0.13
			for k := 0; k < 60; k++ {
				lat := (Hash(int32(k), 1) - 0.5) * 2.6
				a := Hash(int32(k), 2)*6.283 + t*(0.5+0.2*Hash(int32(k), 3))
				p.PX[k] = cx + R*math.Cos(lat)*math.Cos(a)
				p.PY[k] = cy + R*0.8*math.Sin(lat)
				p.PZ[k] = math.Cos(lat) * math.Sin(a)
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for k := 0; k < 60; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.5 && math.Abs(y-p.PY[k]) < o.CH*0.5 {
					if p.PZ[k] > 0 {
						o.T = 1
						o.C = 0
					} else {
						o.V = 0.55
						o.C = 8
						o.G = 3
					}
					return
				}
			}
			for s := 0; s < 7; s++ {
				var X float64
				if s < 4 {
					X = A * (0.03 + float64(s)*0.07)
				} else {
					X = A * (0.96 - float64(s-4)*0.07)
				}
				hh := 0.5 + 0.4*Hash(int32(s), 1)
				if y < 0.95-hh {
					continue
				}
				q := (0.95 - y) / hh
				dx := x - X - 0.05*q*q*math.Sin(t*0.5+float64(s)*1.3)
				if math.Abs(dx) < 0.007 {
					o.T = 1
					o.C = 3
					return
				}
				seg := Wrap(y*9+float64(s)*0.37, 1)
				side := -1.0
				if int(math.Floor(y*9+float64(s)*0.37))%2 != 0 {
					side = 1.0
				}
				u := dx * side
				if u > 0.007 && u < 0.06 && math.Abs(seg-0.5-(u-0.007)*3) < 0.22*(1-(u-0.007)/0.053) {
					o.T = 1
					if u < 0.02 {
						o.C = 2
					} else {
						o.C = 4
					}
					if u < 0.016 && math.Abs(seg-0.5) < 0.1 {
						o.T = 0
						o.G = 15
						o.V = 1
					}
					return
				}
			}
			if y > 0.93-0.025*Fbm(x*5, 1) {
				o.T = 1
				if Noise(x*20, y*20) > 0.55 {
					o.C = 6
				} else {
					o.C = 5
				}
				return
			}
			if Hash(int32(i), 7) > 0.95 {
				d := Wrap(t*0.1*(1+Hash(int32(i), 2))+Hash(int32(i), 3), 1.1)
				if math.Abs(y-1+d) < o.CH*0.5 {
					o.G = 15
					o.C = 7
					o.V = 0.7
				}
			}
		},
	}

	// 25. glitch
	Registry["glitch"] = &SceneDef{
		Pal: []string{"#ffffff", "#ff2a6a", "#2af0ff", "#20202e", "#f4f02a", "#7a7a96", "#34344a"},
		Ink: "#040408",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#050508"}, {1, "#0a0a12"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			band := int32(math.Floor(y * 24))
			tick := int32(math.Floor(t * 5))
			jolt := 0.0
			if Hash(band, tick) > 0.86 {
				jolt = (Hash(tick, band) - 0.5) * 0.25
			}
			roll := Wrap(t*0.13, 1.2) - 0.1
			if math.Abs(y-roll) < 0.02 {
				if Hash(int32(i), int32(j)+int32(math.Floor(t*30))) > 0.4 {
					o.V = 0.5
					o.C = 5
					o.G = 3 + int(math.Floor(Hash(int32(j), int32(i)+tick)*9))
				}
				return
			}
			X := x + jolt
			sep := 0.012 + 0.01*o.E
			if jolt != 0 {
				sep += 0.02
			}
			r := glitchShape(X-sep, y, t, A)
			c := glitchShape(X+sep, y, t, A)
			if r && c {
				o.T = 1
				if jolt != 0 {
					o.C = 4
				} else {
					o.C = 0
				}
				return
			}
			if r {
				o.T = 1
				o.C = 1
				return
			}
			if c {
				o.T = 1
				o.C = 2
				return
			}
			if jolt != 0 && Hash(int32(i), band) > 0.7 {
				o.V = 0.4
				o.C = 6
				o.G = 3
				return
			}
			if Hash(int32(i), int32(j)+int32(math.Floor(t*24))) > 0.992 {
				o.V = 0.5
				o.C = 5
				o.G = 3 + int(math.Floor(Hash(int32(i), int32(j))*9))
			}
		},
	}

	// 26. peacock
	Registry["peacock"] = &SceneDef{
		Pal: []string{"#f4d860", "#14806e", "#2a58d0", "#0a1650", "#5ab84a", "#8a3ab0", "#d4f0a0", "#06121a", "#38d0bc"},
		Ink: "#020a0e",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#04100e"}, {1, "#081e1c"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			sx := 0.3
			sy := 0.26
			row := int(math.Floor(y/sy + 0.5))
			off := 0.0
			if row%2 != 0 {
				off = sx / 2
			}
			col := math.Floor((x-off)/sx + 0.5)
			ex := x - off - col*sx - 0.008*math.Sin(t*0.5+y*4)
			ey := y - float64(row)*sy
			d := math.Hypot(ex/0.12, ey/0.155)
			shimmer := math.Sin(t*0.7+col*1.3+float64(row)*2.1) > 0.3
			if d < 1 {
				o.T = 1
				if d < 0.28 {
					o.C = 3
				} else if d < 0.45 {
					if shimmer {
						o.C = 5
					} else {
						o.C = 2
					}
				} else if d < 0.62 {
					if shimmer {
						o.C = 8
					} else {
						o.C = 1
					}
				} else if d < 0.78 {
					o.C = 0
				} else {
					o.C = 4
				}
				if d < 0.14 && ex < 0 {
					o.C = 6
				}
				return
			}
			a := math.Atan2(y-1.4, x-A/2)
			if math.Sin(a*140+Noise(x*3, y*3)*4) > 0.35 {
				o.V = 0.35 + 0.25*Noise(x*6, y*6)
				if Noise(x*2+t*0.05, y*2) > 0.5 {
					o.C = 8
				} else {
					o.C = 1
				}
				if math.Abs(a+math.Pi/2) < 0.35 {
					o.G = 16
				} else if a < -math.Pi/2 {
					o.G = 18
				} else {
					o.G = 17
				}
			}
		},
	}

	// 27. blueprint
	Registry["blueprint"] = &SceneDef{
		Pal: []string{"#ffffff", "#cfe2ff", "#8ab2ee", "#5a86d0", "#ffd84a", "#2a5aa8"},
		Ink: "#0a2a6a",
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#0f3c8c"}, {1, "#0a2c6c"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for n := 0; n < len(gearsList); n++ {
				G := gearsList[n]
				cx := G[0]
				if cx < 0 {
					cx = A + cx
				}
				dx := x - cx
				dy := y - G[1]
				R := G[2]
				if math.Abs(dx) >= R+0.06 || math.Abs(dy) >= R+0.06+o.CH*0.5 {
					continue
				}
				if math.Abs(dx) < R+0.035 && math.Abs(dy) < R+0.035 {
					r := math.Hypot(dx, dy)
					if r < R+0.035 {
						a := math.Atan2(dy, dx) - t*G[4]
						pr := Wrap(a*G[3]/6.283, 1)
						rimDist := math.Abs(r - R)
						if pr < 0.5 {
							rimDist = math.Abs(r - R - 0.022)
						}
						if rimDist < 0.004 || ((pr < 0.04 || math.Abs(pr-0.5) < 0.04) && r > R && r < R+0.022) {
							o.T = 1
							o.C = 0
							return
						}
						if math.Abs(r-R*0.78) < 0.004 || math.Abs(r-R*0.25) < 0.004 || math.Abs(r-R*0.1) < 0.004 {
							o.V = 0.9
							o.C = 1
							return
						}
						if r > R*0.25 && r < R*0.78 {
							for s := 0; s < 5; s++ {
								sa := a - float64(s)*1.2566
								if math.Abs(math.Sin(sa))*r < 0.005 && math.Cos(sa) > 0 {
									o.V = 0.9
									o.C = 1
									return
								}
							}
						}
					}
				}
				if ((math.Abs(dy) < o.CH*0.3 && math.Abs(dx) < R+0.06) || (math.Abs(dx) < o.CW*0.3 && math.Abs(dy) < R+0.06)) && Wrap(dx+dy, 0.03) < 0.018 {
					o.V = 0.5
					o.C = 3
					if math.Abs(dy) < o.CH*0.3 {
						o.G = 3
					} else {
						o.G = 16
					}
					return
				}
				if R > 0.12 && math.Abs(y-(G[1]-R-0.06)) < o.CH*0.5 && math.Abs(dx) < R {
					o.V = 0.9
					o.C = 4
					if math.Abs(math.Abs(dx)-R) < o.CW {
						o.G = 16
					} else {
						o.G = 3
					}
					return
				}
			}
			if Wrap(x, 0.25) < o.CW*0.5 || Wrap(y, 0.25) < o.CH*0.5 {
				o.V = 0.35
				o.C = 3
				o.G = 1
				return
			}
			if Wrap(x, 0.05) < o.CW*0.5 && Wrap(y, 0.05) < o.CH*0.5 {
				o.V = 0.3
				o.C = 5
				o.G = 1
			}
		},
	}

	// 28. stainedglass
	Registry["stainedglass"] = &SceneDef{
		Pal:  []string{"#141016", "#d8283a", "#2a54d0", "#f0b02a", "#249a58", "#8a34b0", "#4ac4e0", "#fff4d0", "#3a302c", "#5a4c44"},
		Ink:  "#0a0806",
		InkA: 0.35,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#1e1814"}, {1, "#2a221c"}})
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			for side := 0; side < 2; side++ {
				cxF := 0.17
				if side != 0 {
					cxF = -0.17
				}
				w := 0.13
				cx := cxF
				if cxF < 0 {
					cx = A + cxF
				}
				dx := x - cx
				archY := 0.14 + w
				inside := math.Abs(dx) < w && y < 0.78 && (y > archY || math.Hypot(dx, y-archY) < w)
				if inside {
					edge, vid := Voronoi(x, y, 0.06)
					if edge < 0.005 || math.Abs(dx) < 0.004 || math.Abs(y-archY-0.2) < 0.004 {
						o.T = 1
						o.C = 0
						return
					}
					o.T = 1
					if Wrap(x*0.7+y*0.5-t*0.04, 0.6) < 0.08 && vid > 0.5 {
						o.C = 7
					} else {
						o.C = 1 + int(math.Floor(vid*6))
					}
					return
				}
				if math.Abs(dx) < w+0.02 && y < 0.8 && (y > archY || math.Hypot(dx, y-archY) < w+0.02) {
					o.T = 1
					o.C = 0
					return
				}
				if y > 0.86 && math.Abs(dx-(y-0.86)*0.6) < w*1.2 && Hash(int32(i), int32(j)) > 0.5 {
					_, vid := Voronoi(dx-(y-0.86)*0.6+cx, 0.3+(y-0.86)*3, 0.06)
					o.V = 0.35
					o.C = 1 + int(math.Floor(vid*6))
					o.G = 1
					return
				}
			}
			if y > 0.86 {
				o.T = 1
				o.C = 8
				return
			}
			row := int(math.Floor(y / 0.06))
			if Wrap(y, 0.06) < o.CH*0.45 || Wrap(x/0.14+float64(row%2)*0.5, 1) < o.CW/0.14*0.45 {
				o.V = 0.3
				o.C = 9
				o.G = 3
			}
		},
	}

	// 29. christmas
	Registry["christmas"] = &SceneDef{
		Pal:  []string{"#ffe680", "#124a2e", "#1c6b42", "#e83a4b", "#ffd04a", "#48c6ff", "#ffffff", "#6b4228", "#d4f0ff", "#a82030"},
		Ink:  "#ffd97d",
		InkA: 0.32,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#040b12"}, {0.55, "#0b1e28"}, {0.84, "#11292a"}, {1, "#1a3338"}})
			g.Glow(w*0.78, h*0.25, h*0.38, "#ffd04a24")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			spd := 1 + 0.35*o.E
			for k := 0; k < 56; k++ {
				z := Hash(int32(k), 17)
				p.PX[k] = Hash(int32(k), 5)*A + 0.02*math.Sin(t*0.5+float64(k))
				p.PY[k] = Wrap(Hash(int32(k), 11)+t*spd*(0.018+0.035*z), 1.05) - 0.03
				p.PZ[k] = z
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			trees := [2][3]float64{{A - 0.2, 0.88, 0.54}, {0.13, 0.89, 0.38}}
			twk := 1 + 0.5*o.E
			for m := 0; m < 2; m++ {
				tx := trees[m][0]
				base := trees[m][1]
				th := trees[m][2]
				top := base - th
				dx := x - tx
				sd := math.Hypot(dx, y-(top-0.02))
				if sd < 0.026 {
					o.T = 1
					o.C = 0
					return
				}
				if sd < 0.07 && (math.Abs(dx) < 0.009 || math.Abs(y-(top-0.02)) < 0.009) {
					o.V = 0.85 + 0.15*math.Sin(t*4*twk+float64(m))
					o.C = 0
					o.G = 6
					return
				}
				q := (y - top) / th
				if q >= 0 && q <= 1 {
					if q > 0.88 {
						if math.Abs(dx) < th*0.05 {
							o.T = 1
							o.C = 7
							return
						}
					} else {
						tier := math.Mod(q*4.8, 1.0)
						hw := th * 0.36 * (q*0.78 + 0.22) * (0.64 + 0.36*tier)
						if math.Abs(dx) < hw {
							bulb := Hash(int32(i*3+m), int32(j*5))
							if bulb > 0.87 && q > 0.08 {
								on := math.Sin(t*3.5*twk+bulb*40+float64(i)) > -0.15
								o.T = 1
								if !on {
									o.C = 1
								} else if bulb > 0.96 {
									o.C = 3
								} else if bulb > 0.93 {
									o.C = 4
								} else if bulb > 0.9 {
									o.C = 5
								} else {
									o.C = 6
								}
								return
							}
							o.T = 1
							if dx < 0 {
								o.C = 2
							} else {
								o.C = 1
							}
							return
						}
					}
				}
				if m == 0 {
					for g := 0; g < 3; g++ {
						gx := tx + float64(g-1)*0.075
						gy := base + 0.015
						gw := 0.026
						gh := 0.034
						if math.Abs(x-gx) < gw && y > gy-gh && y < gy {
							rib := math.Abs(x-gx) < 0.006 || math.Abs(y-(gy-gh*0.5)) < 0.005
							o.T = 1
							if rib {
								o.C = 4
							} else if g == 0 {
								o.C = 3
							} else if g == 1 {
								o.C = 5
							} else {
								o.C = 9
							}
							return
						}
					}
				}
			}
			for k := 0; k < 56; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.5 && math.Abs(y-p.PY[k]) < o.CH*0.45 {
					if p.PZ[k] > 0.5 {
						o.G = 6
					} else {
						o.G = 1
					}
					o.C = 6
					o.V = 0.9
					return
				}
			}
			if y > 0.88+0.01*math.Sin(x*4) {
				o.T = 1
				if Noise(x*16, y*16) > 0.55 {
					o.C = 8
				} else {
					o.C = 6
				}
				return
			}
			h := Hash(int32(i), int32(j))
			if y < 0.58 && h > 0.986 {
				o.V = 0.45 + 0.5*math.Sin(t*1.8+h*50)
				if h > 0.994 {
					o.C = 0
				} else {
					o.C = 8
				}
				o.G = 1
			}
		},
	}

	// 30. santa
	Registry["santa"] = &SceneDef{
		Pal:  []string{"#fff4cc", "#ff3b4e", "#e63244", "#ffd25a", "#e0a268", "#ffffff", "#1b285c", "#2c3d82", "#9ac2ff", "#ffcf70", "#185236"},
		Ink:  "#ffe699",
		InkA: 0.32,
		Bg: func(g *BgRecorder, w, h float64, theme catalog.Theme) {
			g.Grad([]GradStop{{0, "#04081a"}, {0.55, "#0b1436"}, {1, "#182452"}})
			g.Glow(w*0.76, h*0.24, h*0.4, "#fff4cc30")
		},
		Pre: func(t, A float64, o *CellOut, p *Particles) {
			spd := 1 + 0.35*o.E
			for k := 0; k < 50; k++ {
				z := Hash(int32(k), 23)
				p.PX[k] = Hash(int32(k), 19)*A + 0.02*math.Sin(t*0.4+float64(k))
				p.PY[k] = Wrap(Hash(int32(k), 29)+t*spd*(0.02+0.035*z), 1.05) - 0.03
				p.PZ[k] = z
			}
		},
		F: func(x, y, t, A float64, o *CellOut, i, j int, p *Particles) {
			sx := Wrap(t*0.06, A+1.05) - 0.52
			sy := 0.25 + 0.022*math.Sin(t*1.3)
			rx := x - sx
			ry := y - sy
			if rx > -0.2 && rx < 0.02 && ry > -0.07 && ry < 0.065 {
				runner := ry > 0.042 && ry < 0.058 && rx > -0.19 && rx < 0.015
				curl := rx > -0.005 && rx < 0.02 && ry > 0.02 && ry <= 0.046
				if runner || curl {
					o.T = 1
					o.C = 3
					return
				}
				body := ry > 0.005 && ry < 0.042 && rx > -0.185 && rx < -0.015
				back := rx > -0.195 && rx < -0.155 && ry > -0.03 && ry <= 0.015
				if body || back {
					o.T = 1
					o.C = 2
					return
				}
				if rx > -0.11 && rx < -0.045 && ry > -0.065 && ry <= 0.005 {
					hat := ry < -0.038 && rx > -0.095 && rx < -0.055
					pom := math.Hypot(rx+0.098, ry+0.052) < 0.012
					face := ry >= -0.038 && ry < -0.018 && rx > -0.088 && rx < -0.052
					o.T = 1
					if pom {
						o.C = 5
					} else if hat {
						o.C = 2
					} else if face {
						o.C = 5
					} else {
						o.C = 2
					}
					return
				}
				if rx > -0.16 && rx < -0.112 && ry > -0.045 && ry <= 0.005 {
					o.T = 1
					o.C = 4
					return
				}
			}
			if rx >= 0.01 && rx < 0.12 && math.Abs(ry-0.008) < 0.004 {
				o.V = 0.85
				o.C = 3
				o.G = 2
				return
			}
			for r := 0; r < 2; r++ {
				rcx := 0.15 + float64(r)*0.17
				rcy := 0.012 * math.Sin(t*4.2+float64(r)*2.1)
				dx := rx - rcx
				dy := ry - rcy
				if r == 1 && math.Hypot(dx-0.064, dy+0.028) < 0.015 {
					o.T = 1
					o.C = 1
					return
				}
				body := math.Abs(dx) < 0.042 && math.Abs(dy) < 0.018
				neck := dx > 0.022 && dx < 0.048 && dy > -0.032 && dy < 0
				head := dx > 0.034 && dx < 0.066 && dy > -0.04 && dy < -0.014
				antler := dx > 0.024 && dx < 0.052 && dy > -0.062 && dy <= -0.038 && (math.Abs(dx-0.036) < 0.007 || dy < -0.05)
				legF := dx > 0.02 && dx < 0.036 && dy >= 0.016 && dy < 0.046
				legB := dx > -0.038 && dx < -0.022 && dy >= 0.016 && dy < 0.046
				if body || neck || head || antler || legF || legB {
					o.T = 1
					o.C = 4
					return
				}
			}
			mx := A * 0.76
			my := 0.24
			md := math.Hypot(x-mx, y-my)
			if md < 0.1 {
				o.T = 1
				if Noise(x*22, y*22) > 0.64 {
					o.C = 9
				} else {
					o.C = 0
				}
				return
			}
			if rx < -0.19 && rx > -0.58 && math.Abs(ry-0.015*math.Sin(x*16-t*4)) < 0.045*(1-(-rx-0.19)/0.39) {
				if Hash(int32(i)+int32(math.Floor(t*8)), int32(j)) > 0.62 {
					o.V = 0.88
					if Hash(int32(i), int32(j)) > 0.5 {
						o.C = 3
					} else {
						o.C = 0
					}
					o.G = 6
					return
				}
			}
			slot := int32(math.Floor(x / 0.34))
			sx0 := (float64(slot) + 0.5) * 0.34
			hdx := x - sx0
			kind := Hash(slot, 11)
			if kind > 0.26 {
				hw := 0.115 + 0.025*Hash(slot, 3)
				eave := 0.80 - 0.04*Hash(slot, 5)
				peak := eave - 0.105
				if hdx > 0.04 && hdx < 0.068 && y < eave-0.02 && y > peak-0.02 {
					o.T = 1
					o.C = 6
					return
				}
				if math.Abs(hdx) < hw+0.018 && y >= peak && y <= 1 {
					roofY := peak + (math.Abs(hdx)/(hw+0.018))*(eave-peak)
					if y >= roofY && y < roofY+0.034 {
						o.T = 1
						o.C = 5
						return
					}
					if y >= roofY+0.034 && math.Abs(hdx) < hw {
						win := (math.Abs(hdx+0.048) < 0.022 || math.Abs(hdx-0.048) < 0.022) && y > eave+0.032 && y < eave+0.095
						o.T = 1
						if win {
							o.C = 9
						} else if slot%2 != 0 {
							o.C = 7
						} else {
							o.C = 6
						}
						return
					}
				}
			} else {
				th := 0.28
				q := (y - (0.96 - th)) / th
				if q >= 0 && q <= 1 {
					tier := math.Mod(q*4.0, 1.0)
					hw := th * 0.36 * (q*0.75 + 0.25) * (0.64 + 0.36*tier)
					if math.Abs(hdx) < hw {
						o.T = 1
						if tier < 0.24 {
							o.C = 5
						} else {
							o.C = 10
						}
						return
					}
				}
			}
			if y > 0.95+0.01*math.Sin(x*5) {
				o.T = 1
				o.C = 5
				return
			}
			for k := 0; k < 50; k++ {
				if math.Abs(x-p.PX[k]) < o.CW*0.5 && math.Abs(y-p.PY[k]) < o.CH*0.45 {
					if p.PZ[k] > 0.55 {
						o.G = 6
					} else {
						o.G = 1
					}
					o.C = 5
					o.V = 0.9
					return
				}
			}
			h := Hash(int32(i), int32(j))
			if y < 0.78 && h > 0.985 {
				o.V = 0.45 + 0.5*math.Sin(t*1.5+h*40)
				if h > 0.993 {
					o.C = 0
				} else {
					o.C = 8
				}
				o.G = 1
			}
		},
	}
}
