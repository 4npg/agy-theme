package scenes

import (
	"math"
	"sync"
	"testing"

	"github.com/agy/agy-theme/internal/catalog"
)

func assertClose(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.17g, want %.17g (diff %.3e > %.3e)", name, got, want, math.Abs(got-want), tol)
	}
}

func TestMathParityWithJS(t *testing.T) {
	// Exact vectors verified against Node.js (engine/wallpaper-scenes.js).
	assertClose(t, "Hash(0,0)", Hash(0, 0), 0.0, 0)
	assertClose(t, "Hash(1,2)", Hash(1, 2), 0.49724659905768931, 1e-15)
	assertClose(t, "Hash(-3,7)", Hash(-3, 7), 0.31379541126079857, 1e-15)
	assertClose(t, "Hash(12345,-67890)", Hash(12345, -67890), 0.30770778632722795, 1e-15)

	assertClose(t, "Noise(1.25,2.75)", Noise(1.25, 2.75), 0.61754849247154198, 1e-15)
	assertClose(t, "Noise(-0.3,4.1)", Noise(-0.3, 4.1), 0.38398427649362388, 1e-15)

	assertClose(t, "Fbm(1.25,2.75)", Fbm(1.25, 2.75), 0.63527750835454844, 1e-15)
	assertClose(t, "Fbm(-2.4,0.8)", Fbm(-2.4, 0.8), 0.65268429601969924, 1e-15)

	assertClose(t, "Wrap(-0.3,1.0)", Wrap(-0.3, 1.0), 0.69999999999999996, 1e-15)
	assertClose(t, "Wrap(3.7,1.5)", Wrap(3.7, 1.5), 0.70000000000000018, 1e-15)
	assertClose(t, "Wrap(-2.2,1.5)", Wrap(-2.2, 1.5), 0.79999999999999982, 1e-15)

	assertClose(t, "Tri(0.25)", Tri(0.25), 0.5, 1e-15)
	assertClose(t, "Tri(-0.3)", Tri(-0.3), 0.60000000000000009, 1e-15)

	assertClose(t, "Sat(-0.5)", Sat(-0.5), 0.0, 0)
	assertClose(t, "Sat(0.4)", Sat(0.4), 0.4, 0)
	assertClose(t, "Sat(1.5)", Sat(1.5), 1.0, 0)

	assertClose(t, "Sm(0.2,0.8,0.5)", Sm(0.2, 0.8, 0.5), 0.5, 1e-15)
	assertClose(t, "Sm(0.2,0.8,0.35)", Sm(0.2, 0.8, 0.35), 0.15625, 1e-15)
}

func TestGlyphSet(t *testing.T) {
	modes := []string{"ascii", "braille", "blocks", "katakana"}
	for _, m := range modes {
		g := GlyphSet(m)
		if len(g) != 24 {
			t.Errorf("GlyphSet(%q) len = %d, want 24", m, len(g))
		}
		if g[0] != ' ' {
			t.Errorf("GlyphSet(%q)[0] = %q, want ' '", m, g[0])
		}
		if g[12] != 'v' || g[23] != 'Z' {
			t.Errorf("GlyphSet(%q) special glyphs mismatch: [12]=%q [23]=%q", m, g[12], g[23])
		}
	}
	// Unknown mode falls back to ascii.
	fallback := GlyphSet("unknown")
	ascii := GlyphSet("ascii")
	if len(fallback) != len(ascii) {
		t.Fatalf("fallback len = %d, want %d", len(fallback), len(ascii))
	}
	for i := range ascii {
		if fallback[i] != ascii[i] {
			t.Errorf("fallback[%d] = %q, want %q", i, fallback[i], ascii[i])
		}
	}
}

func TestAll30DarkScenesRegisteredAndEvaluateCleanly(t *testing.T) {
	all := catalog.LoadCatalog()
	var dark []catalog.Theme
	for _, th := range all {
		if !th.Light {
			dark = append(dark, th)
		}
	}
	if len(dark) != 30 {
		t.Fatalf("expected 30 dark themes in catalog, got %d", len(dark))
	}

	for _, th := range dark {
		th := th
		t.Run(th.ID, func(t *testing.T) {
			sc, ok := Registry[th.ID]
			if !ok || sc == nil {
				t.Fatalf("dark scene %q not registered in scenes.Registry", th.ID)
			}
			if len(sc.Pal) == 0 {
				t.Fatalf("dark scene %q has empty palette", th.ID)
			}
			if sc.F == nil {
				t.Fatalf("dark scene %q has nil F", th.ID)
			}

			ev := NewEvaluator(320, 180, th, "ascii", "normal")
			for _, sec := range []float64{0.0, 4.0} {
				fg := ev.SampleFrame(sec, 0.25, 0.0)
				if fg.Cols <= 0 || fg.Rows <= 0 {
					t.Fatalf("scene %q t=%.1f invalid grid %dx%d", th.ID, sec, fg.Cols, fg.Rows)
				}
				if fg.AW <= 0 || fg.AH <= 0 {
					t.Fatalf("scene %q t=%.1f invalid cell size %dx%d", th.ID, sec, fg.AW, fg.AH)
				}
				if len(fg.Cells) != fg.Cols*fg.Rows {
					t.Fatalf("scene %q t=%.1f cells len=%d want %d", th.ID, sec, len(fg.Cells), fg.Cols*fg.Rows)
				}
				if len(fg.Glyphs) != 24 {
					t.Fatalf("scene %q t=%.1f glyphs len=%d want 24", th.ID, sec, len(fg.Glyphs))
				}
				if len(fg.BgOps) < 3 {
					t.Errorf("scene %q expected at least 3 BgOps (bg + 2 side beams), got %d", th.ID, len(fg.BgOps))
				}

				nonEmpty := 0
				for idx, c := range fg.Cells {
					if c.GlyphIdx < 0 || c.GlyphIdx >= len(fg.Glyphs) {
						t.Fatalf("scene %q t=%.1f cell %d GlyphIdx=%d out of range [0,%d)", th.ID, sec, idx, c.GlyphIdx, len(fg.Glyphs))
					}
					if c.ColorIdx < 0 || c.ColorIdx >= len(fg.Pal) {
						t.Fatalf("scene %q t=%.1f cell %d ColorIdx=%d out of range [0,%d)", th.ID, sec, idx, c.ColorIdx, len(fg.Pal))
					}
					if c.Alpha < 0 || c.Alpha > 1.0001 {
						t.Fatalf("scene %q t=%.1f cell %d Alpha=%f out of [0,1]", th.ID, sec, idx, c.Alpha)
					}
					if c.TileAlpha < 0 || c.TileAlpha > 1.0001 {
						t.Fatalf("scene %q t=%.1f cell %d TileAlpha=%f out of [0,1]", th.ID, sec, idx, c.TileAlpha)
					}
					if c.GlyphIdx > 0 {
						nonEmpty++
					}
				}
				if nonEmpty == 0 {
					t.Errorf("scene %q t=%.1f produced 0 non-empty cells", th.ID, sec)
				}
			}
		})
	}
}

func TestDirtyTrackingAndPulseAndGridLines(t *testing.T) {
	th := catalog.GetTheme("aurora")
	if th == nil {
		t.Fatal("aurora theme not found")
	}
	// Height > 220 so base=14 (ch=14 >= 8) emits faint grid lines in BgOps and topH=38/h.
	ev := NewEvaluator(640, 360, *th, "braille", "normal")
	f0 := ev.SampleFrame(1.0, 0.2, 0.0)
	hasLine := false
	for _, op := range f0.BgOps {
		if op.Kind == Line {
			hasLine = true
			break
		}
	}
	if !hasLine {
		t.Errorf("expected faint grid Line ops in BgOps when height=360 (ch=14 >= 8)")
	}
	for i, c := range f0.Cells {
		if !c.Dirty {
			t.Fatalf("frame 0 cell %d should be Dirty=true", i)
		}
	}

	// Re-sampling identical parameters should mark 0 cells dirty.
	f1 := ev.SampleFrame(1.0, 0.2, 0.0)
	dirtyCount := 0
	for _, c := range f1.Cells {
		if c.Dirty {
			dirtyCount++
		}
	}
	if dirtyCount != 0 {
		t.Errorf("identical frame re-sample had %d dirty cells, want 0", dirtyCount)
	}

	// Sampling with pulse > 0 should dirty some cells without panic.
	f2 := ev.SampleFrame(1.5, 0.4, 0.5)
	dirtyAfter := 0
	for _, c := range f2.Cells {
		if c.Dirty {
			dirtyAfter++
		}
	}
	if dirtyAfter == 0 {
		t.Errorf("expected some dirty cells after advancing t and setting pulse=0.5")
	}
}

func TestConcurrentEvaluatorsSafe(t *testing.T) {
	ids := []string{"catnap", "dunes", "stainedglass", "fireflies", "santa", "volcano", "radar", "kelp"}
	var wg sync.WaitGroup
	for _, id := range ids {
		th := catalog.GetTheme(id)
		if th == nil {
			t.Fatalf("missing theme %q", id)
		}
		wg.Add(1)
		go func(theme catalog.Theme) {
			defer wg.Done()
			ev := NewEvaluator(320, 180, theme, "ascii", "normal")
			for f := 0; f < 4; f++ {
				fg := ev.SampleFrame(float64(f)*0.5, 0.3, 0.1)
				if len(fg.Cells) == 0 {
					t.Errorf("%s empty cells", theme.ID)
				}
			}
		}(*th)
	}
	wg.Wait()
}

func TestJSFrameParity30DarkScenes(t *testing.T) {
	// Golden tile/glyph counts and cell digests generated directly from
	// `node engine/render-frames.mjs <id> ascii normal 320 180 1 0.12` (t=4.0, energy=0.25).
	cases := []struct {
		id     string
		tiles  int
		glyphs int
		sum    int
	}{
		{"aurora", 261, 892, 1929158},
		{"lagoon", 124, 419, 1097087},
		{"koi", 139, 258, 671963},
		{"jelly", 38, 241, 492191},
		{"fireflies", 398, 581, 1662460},
		{"moon", 87, 315, 716114},
		{"dunes", 47, 331, 863278},
		{"rain", 219, 487, 1467426},
		{"lanterns", 13, 115, 218864},
		{"galaxy", 2, 173, 339308},
		{"code", 0, 420, 764209},
		{"retro", 96, 566, 1455430},
		{"lava", 217, 306, 904195},
		{"catnap", 51, 405, 909216},
		{"supercell", 196, 793, 1962291},
		{"vents", 189, 352, 1046242},
		{"candles", 231, 331, 1157870},
		{"neon", 613, 995, 2700921},
		{"blackhole", 19, 268, 594432},
		{"volcano", 221, 341, 1087469},
		{"starry", 149, 1204, 2591762},
		{"radar", 18, 258, 448394},
		{"saturn", 62, 154, 444884},
		{"kelp", 161, 252, 867484},
		{"glitch", 100, 220, 487925},
		{"peacock", 519, 1184, 2840487},
		{"blueprint", 22, 549, 1047485},
		{"stainedglass", 408, 860, 2220181},
		{"christmas", 205, 335, 1173965},
		{"santa", 149, 326, 977692},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.id, func(t *testing.T) {
			th := catalog.GetTheme(tc.id)
			if th == nil {
				t.Fatalf("missing catalog theme %q", tc.id)
			}
			ev := NewEvaluator(320, 180, *th, "ascii", "normal")
			fg := ev.SampleFrame(4.0, 0.25, 0.0)
			tiles, glyphs, sum := 0, 0, 0
			inkRow := len(fg.Pal)
			for j := 0; j < fg.Rows; j++ {
				for i := 0; i < fg.Cols; i++ {
					cell := fg.Cells[j*fg.Cols+i]
					if cell.GlyphIdx == 0 {
						continue
					}
					x := i * fg.AW
					y := j * fg.AH
					if cell.Tile {
						tiles++
						sum = (sum + (x+fg.Gap)*3 + (y+fg.Gap)*7) % 1000000007
						glyphs++
						sum = (sum + x*5 + y*11 + cell.GlyphIdx*13 + inkRow*17) % 1000000007
					} else {
						glyphs++
						sum = (sum + x*5 + y*11 + cell.GlyphIdx*13 + cell.ColorIdx*17) % 1000000007
					}
				}
			}
			if tiles != tc.tiles || glyphs != tc.glyphs || sum != tc.sum {
				t.Errorf("%s mismatch vs JS: got tiles=%d glyphs=%d sum=%d; want tiles=%d glyphs=%d sum=%d",
					tc.id, tiles, glyphs, sum, tc.tiles, tc.glyphs, tc.sum)
			}
		})
	}
}
