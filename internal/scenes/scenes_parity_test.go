package scenes

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/agy/agy-theme/internal/catalog"
)

func TestAll53CatalogThemesInRegistry(t *testing.T) {
	all := catalog.LoadCatalog()
	if len(all) != 53 {
		t.Fatalf("expected 53 themes in catalog, got %d", len(all))
	}
	darkCount, lightCount := 0, 0
	for _, th := range all {
		if th.Light {
			lightCount++
		} else {
			darkCount++
		}
		sc, ok := Registry[th.ID]
		if !ok || sc == nil {
			t.Errorf("catalog theme %q (light=%v) missing from scenes.Registry", th.ID, th.Light)
			continue
		}
		if len(sc.Pal) == 0 {
			t.Errorf("scene %q has empty palette", th.ID)
		}
		if sc.F == nil {
			t.Errorf("scene %q has nil F", th.ID)
		}
	}
	if darkCount != 30 || lightCount != 23 {
		t.Errorf("catalog split got dark=%d light=%d, want dark=30 light=23", darkCount, lightCount)
	}
	if len(Registry) != 53 {
		t.Errorf("len(scenes.Registry) = %d, want 53", len(Registry))
	}
}

func TestAll53ScenesAll4GlyphStyles(t *testing.T) {
	all := catalog.LoadCatalog()
	styles := []string{"ascii", "braille", "blocks", "katakana"}

	for _, th := range all {
		th := th
		t.Run(th.ID, func(t *testing.T) {
			if Registry[th.ID] == nil {
				t.Fatalf("scene %q not registered", th.ID)
			}
			for _, style := range styles {
				wantGlyphs := GlyphSet(style)
				ev := NewEvaluator(320, 180, th, style, "normal")
				for _, sec := range []float64{0.0, 4.0} {
					fg := ev.SampleFrame(sec, 0.25, 0.0)
					if len(fg.BgOps) < 3 {
						t.Fatalf("scene %q style=%s expected >=3 BgOps, got %d", th.ID, style, len(fg.BgOps))
					}
					if len(fg.Glyphs) != len(wantGlyphs) {
						t.Fatalf("scene %q style=%s glyphs len=%d want %d", th.ID, style, len(fg.Glyphs), len(wantGlyphs))
					}
					for k := range wantGlyphs {
						if fg.Glyphs[k] != wantGlyphs[k] {
							t.Fatalf("scene %q style=%s glyph[%d]=%q want %q", th.ID, style, k, fg.Glyphs[k], wantGlyphs[k])
						}
					}
					if len(fg.Cells) != fg.Cols*fg.Rows {
						t.Fatalf("scene %q style=%s cells len=%d want %d", th.ID, style, len(fg.Cells), fg.Cols*fg.Rows)
					}
					active := 0
					for idx, cell := range fg.Cells {
						if cell.GlyphIdx < 0 || cell.GlyphIdx >= len(fg.Glyphs) {
							t.Fatalf("scene %q style=%s t=%.1f cell %d GlyphIdx=%d out of [0,%d)",
								th.ID, style, sec, idx, cell.GlyphIdx, len(fg.Glyphs))
						}
						if cell.ColorIdx < 0 || cell.ColorIdx >= len(fg.Pal) {
							t.Fatalf("scene %q style=%s t=%.1f cell %d ColorIdx=%d out of [0,%d)",
								th.ID, style, sec, idx, cell.ColorIdx, len(fg.Pal))
						}
						if cell.Alpha < 0 || cell.Alpha > 1.0001 {
							t.Fatalf("scene %q style=%s t=%.1f cell %d Alpha=%f out of [0,1]",
								th.ID, style, sec, idx, cell.Alpha)
						}
						if cell.TileAlpha < 0 || cell.TileAlpha > 1.0001 {
							t.Fatalf("scene %q style=%s t=%.1f cell %d TileAlpha=%f out of [0,1]",
								th.ID, style, sec, idx, cell.TileAlpha)
						}
						if cell.GlyphIdx > 0 {
							active++
						}
					}
					if active == 0 {
						t.Errorf("scene %q style=%s t=%.1f produced 0 active cells", th.ID, style, sec)
					}
				}
			}
		})
	}
}

func TestConcurrentLightEvaluatorsSafe(t *testing.T) {
	lightIDs := []string{
		"clouds", "boats", "sakura", "snow", "meadow", "bamboo", "tide", "autumn", "alpine",
		"inkwash", "glacier", "balloons", "reef", "popart", "cranes", "tea", "oasis",
		"lavender", "windmills", "island", "opart", "zen", "winter",
	}
	var wg sync.WaitGroup
	for _, id := range lightIDs {
		th := catalog.GetTheme(id)
		if th == nil {
			t.Fatalf("missing light theme %q", id)
		}
		if Registry[id] == nil {
			t.Fatalf("light scene %q not registered", id)
		}
		wg.Add(1)
		go func(theme catalog.Theme) {
			defer wg.Done()
			ev := NewEvaluator(320, 180, theme, "ascii", "normal")
			for f := 0; f < 4; f++ {
				fg := ev.SampleFrame(float64(f)*0.5, 0.25, 0.0)
				if len(fg.Cells) == 0 {
					t.Errorf("%s produced empty cells", theme.ID)
				}
			}
		}(*th)
	}
	wg.Wait()
}

type frameSummary struct {
	tiles   int
	glyphs  int
	bgRects int
	bgPolys int
	digest  uint64
}

func summarizeGoFrame(fg *FrameGrid) frameSummary {
	h := fnv.New64a()
	tiles, glyphs := 0, 0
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
				tileColor := strings.ToLower(fg.Pal[cell.ColorIdx])
				ta := int(jsRound(cell.TileAlpha * 1000))
				fmt.Fprintf(h, "r:%d,%d,%d,%d,%s,%d;", x+fg.Gap, y+fg.Gap, fg.AW-fg.Gap, fg.AH-fg.Gap, tileColor, ta)
				glyphs++
				ga := int(jsRound(cell.Alpha * 1000))
				fmt.Fprintf(h, "g:%d,%d,%d,%d,%d;", x, y, cell.GlyphIdx, inkRow, ga)
			} else {
				glyphs++
				ga := int(jsRound(cell.Alpha * 1000))
				fmt.Fprintf(h, "g:%d,%d,%d,%d,%d;", x, y, cell.GlyphIdx, cell.ColorIdx, ga)
			}
		}
	}

	bgRects, bgPolys := 0, 0
	for _, op := range fg.BgOps {
		switch op.Kind {
		case Rect:
			if op.W > 0 && op.H > 0 {
				bgRects++
			}
		case Poly:
			bgPolys++
		}
	}

	return frameSummary{
		tiles:   tiles,
		glyphs:  glyphs,
		bgRects: bgRects,
		bgPolys: bgPolys,
		digest:  h.Sum64(),
	}
}

func TestJSFrameParityGoldenAndLive(t *testing.T) {
	// Golden digests generated from `node engine/render-frames.mjs <id> ascii normal 320 180 1 0.12`
	// (t=4.0, energy=0.25, pulse=0). Digest hashes every tile rect (position, size, Pal[ColorIdx] hex color,
	// TileAlpha) and every glyph (position, GlyphIdx, ColorIdx/inkRow, Alpha), plus BgOps Rect/Poly counts.
	golden := []struct {
		id      string
		tiles   int
		glyphs  int
		bgRects int
		bgPolys int
		digest  uint64
	}{
		// Representative dark & polygon scenes
		{"jelly", 38, 241, 4, 0, 0x7c7ddef679378146},
		{"lagoon", 124, 419, 3, 4, 0xf6ac41f4be9ceb5a},
		{"dunes", 47, 331, 154, 3, 0xa3c0f6d1aef82efa},
		{"santa", 149, 326, 4, 0, 0x7eb06a5aebea83db},
		// All 23 light scenes (including boats and alpine)
		{"clouds", 25, 119, 4, 0, 0x7bb80d422e5362d6},
		{"boats", 11, 208, 3, 0, 0x01d089b536e627dd},
		{"sakura", 229, 368, 4, 0, 0x0a801f0e8ba26e9b},
		{"snow", 359, 624, 3, 0, 0x4e666c47db229a03},
		{"meadow", 60, 238, 4, 2, 0x9b3564be99e064b6},
		{"bamboo", 217, 474, 4, 0, 0x9df5806186100732},
		{"tide", 80, 328, 4, 0, 0xfda43d81c1af45ad},
		{"autumn", 277, 385, 4, 0, 0xa01cc04dd07e36fe},
		{"alpine", 18, 280, 4, 4, 0x3c9a5bf9be73a088},
		{"inkwash", 34, 341, 3, 0, 0x2bca98a9ed47afb9},
		{"glacier", 638, 1086, 3, 0, 0x8cf8d046326e53e2},
		{"balloons", 219, 441, 4, 0, 0x3aa6341ca3092f1c},
		{"reef", 151, 342, 3, 0, 0x5cde4ff7d560c5f4},
		{"popart", 378, 669, 3, 0, 0x06abc6312ab92ab0},
		{"cranes", 259, 809, 3, 2, 0x92fc36167f05fe24},
		{"tea", 204, 359, 4, 0, 0xab4a1be6a25991de},
		{"oasis", 314, 513, 4, 0, 0xda43e12cb007bad1},
		{"lavender", 294, 693, 4, 0, 0x69e0b4d045284146},
		{"windmills", 266, 581, 3, 0, 0x9c3bf91eb58e9b61},
		{"island", 67, 248, 4, 0, 0xe63ead392fbeb25a},
		{"opart", 155, 551, 3, 0, 0x891c32a28ef2a996},
		{"zen", 53, 489, 3, 0, 0x23b765a7ea16329e},
		{"winter", 447, 783, 4, 0, 0xd689ed92206e7605},
	}

	for _, tc := range golden {
		tc := tc
		t.Run("golden/"+tc.id, func(t *testing.T) {
			th := catalog.GetTheme(tc.id)
			if th == nil {
				t.Fatalf("missing catalog theme %q", tc.id)
			}
			if Registry[tc.id] == nil {
				t.Fatalf("scene %q not registered in scenes.Registry", tc.id)
			}
			ev := NewEvaluator(320, 180, *th, "ascii", "normal")
			fg := ev.SampleFrame(4.0, 0.25, 0.0)
			got := summarizeGoFrame(fg)
			if got.tiles != tc.tiles || got.glyphs != tc.glyphs ||
				got.bgRects != tc.bgRects || got.bgPolys != tc.bgPolys ||
				got.digest != tc.digest {
				t.Errorf("%s golden mismatch:\n  got:  tiles=%d glyphs=%d bgRects=%d bgPolys=%d digest=0x%016x\n  want: tiles=%d glyphs=%d bgRects=%d bgPolys=%d digest=0x%016x",
					tc.id, got.tiles, got.glyphs, got.bgRects, got.bgPolys, got.digest,
					tc.tiles, tc.glyphs, tc.bgRects, tc.bgPolys, tc.digest)
			}
		})
	}

	// Live Node parity check against engine/render-frames.mjs when present on disk.
	// Silently omitted once JS engine files are deleted in Task 6 (no t.Skip/warning).
	renderFramesPath := filepath.Join("..", "..", "engine", "render-frames.mjs")
	if _, err := os.Stat(renderFramesPath); err != nil {
		return
	}
	nodePath, err := exec.LookPath("node")
	if err != nil {
		return
	}

	representative := []string{"jelly", "boats", "lagoon", "dunes", "alpine", "santa"}
	for _, id := range representative {
		id := id
		t.Run("live-js/"+id, func(t *testing.T) {
			th := catalog.GetTheme(id)
			if th == nil {
				t.Fatalf("missing catalog theme %q", id)
			}
			if Registry[id] == nil {
				t.Fatalf("scene %q not registered", id)
			}

			cmd := exec.Command(nodePath, renderFramesPath, id, "ascii", "normal", "320", "180", "1", "0.12")
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("node render-frames.mjs %s failed: %v", id, err)
			}

			var jsRes struct {
				BgOps []struct {
					Type   string      `json:"type"`
					W      float64     `json:"w"`
					H      float64     `json:"h"`
					Points [][]float64 `json:"points"`
				} `json:"bgOps"`
				Frames [][][]json.RawMessage `json:"frames"`
			}
			if err := json.Unmarshal(out, &jsRes); err != nil {
				t.Fatalf("unmarshal JS output for %s: %v", id, err)
			}
			if len(jsRes.Frames) != 1 {
				t.Fatalf("expected 1 JS frame for %s, got %d", id, len(jsRes.Frames))
			}

			h := fnv.New64a()
			jsTiles, jsGlyphs := 0, 0
			for _, op := range jsRes.Frames[0] {
				if len(op) == 0 {
					continue
				}
				var kind string
				if err := json.Unmarshal(op[0], &kind); err != nil {
					t.Fatalf("op kind unmarshal: %v", err)
				}
				switch kind {
				case "r":
					var x, y, w, hh int
					var fill string
					var alpha float64
					_ = json.Unmarshal(op[1], &x)
					_ = json.Unmarshal(op[2], &y)
					_ = json.Unmarshal(op[3], &w)
					_ = json.Unmarshal(op[4], &hh)
					_ = json.Unmarshal(op[5], &fill)
					_ = json.Unmarshal(op[6], &alpha)
					jsTiles++
					fmt.Fprintf(h, "r:%d,%d,%d,%d,%s,%d;", x, y, w, hh, strings.ToLower(fill), int(math.Round(alpha*1000)))
				case "g":
					var x, y, colIdx, rowIdx int
					var alpha float64
					_ = json.Unmarshal(op[1], &x)
					_ = json.Unmarshal(op[2], &y)
					_ = json.Unmarshal(op[3], &colIdx)
					_ = json.Unmarshal(op[4], &rowIdx)
					_ = json.Unmarshal(op[5], &alpha)
					jsGlyphs++
					fmt.Fprintf(h, "g:%d,%d,%d,%d,%d;", x, y, colIdx, rowIdx, int(math.Round(alpha*1000)))
				}
			}

			jsBgRects, jsBgPolys := 0, 0
			var jsPolyLens []int
			for _, bo := range jsRes.BgOps {
				switch bo.Type {
				case "rect":
					if bo.W > 0 && bo.H > 0 {
						jsBgRects++
					}
				case "poly":
					jsBgPolys++
					jsPolyLens = append(jsPolyLens, len(bo.Points))
				}
			}

			ev := NewEvaluator(320, 180, *th, "ascii", "normal")
			fg := ev.SampleFrame(4.0, 0.25, 0.0)
			got := summarizeGoFrame(fg)

			var goPolyLens []int
			for _, op := range fg.BgOps {
				if op.Kind == Poly {
					goPolyLens = append(goPolyLens, len(op.Points))
				}
			}

			if got.tiles != jsTiles || got.glyphs != jsGlyphs ||
				got.bgRects != jsBgRects || got.bgPolys != jsBgPolys ||
				got.digest != h.Sum64() {
				t.Errorf("%s live JS parity mismatch:\n  Go: tiles=%d glyphs=%d bgRects=%d bgPolys=%d digest=0x%016x\n  JS: tiles=%d glyphs=%d bgRects=%d bgPolys=%d digest=0x%016x",
					id, got.tiles, got.glyphs, got.bgRects, got.bgPolys, got.digest,
					jsTiles, jsGlyphs, jsBgRects, jsBgPolys, h.Sum64())
			}
			if len(goPolyLens) != len(jsPolyLens) {
				t.Errorf("%s polygon count mismatch: Go=%v JS=%v", id, goPolyLens, jsPolyLens)
			} else {
				for k := range goPolyLens {
					if goPolyLens[k] != jsPolyLens[k] {
						t.Errorf("%s poly[%d] vertex count mismatch: Go=%d JS=%d", id, k, goPolyLens[k], jsPolyLens[k])
					}
				}
			}
		})
	}
}
