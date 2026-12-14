package render

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/scenes"
	"github.com/agy/agy-theme/internal/state"
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}

func TestRenderAsciiBanner(t *testing.T) {
	t.Run("zero rows returns empty slice", func(t *testing.T) {
		lines := RenderAsciiBanner(BannerOptions{
			ThemeID:  "jelly",
			Width:    80,
			Rows:     0,
			Animated: false,
		})
		if len(lines) != 0 {
			t.Fatalf("expected 0 rows, got %d", len(lines))
		}
	})

	t.Run("exact row count and clamped bounds", func(t *testing.T) {
		for _, tc := range []struct {
			rowsIn  int
			rowsOut int
			widthIn int
			colsOut int
		}{
			{1, 1, 60, 60},
			{3, 3, 100, 100},
			{5, 5, 10, 16},
			{12, 8, 300, 240},
		} {
			lines := RenderAsciiBanner(BannerOptions{
				ThemeID:  "jelly",
				Width:    tc.widthIn,
				Rows:     tc.rowsIn,
				Glyphs:   "ascii",
				Animated: false,
				BannerBg: "scene",
			})
			if len(lines) != tc.rowsOut {
				t.Fatalf("rowsIn=%d: expected %d rows, got %d", tc.rowsIn, tc.rowsOut, len(lines))
			}
			for i, line := range lines {
				if !strings.HasSuffix(line, "\x1b[0m") {
					t.Errorf("row %d missing ANSI reset suffix", i)
				}
				if !strings.Contains(line, "\x1b[48;2;") {
					t.Errorf("row %d missing TrueColor background sequence", i)
				}
				if !strings.Contains(line, "\x1b[38;2;") {
					t.Errorf("row %d missing TrueColor foreground sequence", i)
				}
				visible := stripANSI(line)
				if got := utf8.RuneCountInString(visible); got != tc.colsOut {
					t.Errorf("row %d visible rune width = %d, want %d", i, got, tc.colsOut)
				}
			}
		}
	})

	t.Run("transparent background uses default bg escape", func(t *testing.T) {
		lines := RenderAsciiBanner(BannerOptions{
			ThemeID:  "jelly",
			Width:    80,
			Rows:     3,
			Glyphs:   "ascii",
			Animated: false,
			BannerBg: "transparent",
		})
		if len(lines) != 3 {
			t.Fatalf("expected 3 rows, got %d", len(lines))
		}
		foundDefaultBg := false
		for _, line := range lines {
			if strings.Contains(line, "\x1b[49m") {
				foundDefaultBg = true
				break
			}
		}
		if !foundDefaultBg {
			t.Fatalf("expected transparent banner to contain \\x1b[49m")
		}
	})

	t.Run("static is deterministic and animated changes with time", func(t *testing.T) {
		staticA := RenderAsciiBanner(BannerOptions{
			ThemeID:  "jelly",
			Width:    80,
			Rows:     3,
			Animated: false,
			NowMs:    1000,
		})
		staticB := RenderAsciiBanner(BannerOptions{
			ThemeID:  "jelly",
			Width:    80,
			Rows:     3,
			Animated: false,
			NowMs:    99000,
		})
		if strings.Join(staticA, "\n") != strings.Join(staticB, "\n") {
			t.Fatalf("static banner should be identical across different NowMs")
		}

		animA := RenderAsciiBanner(BannerOptions{
			ThemeID:  "jelly",
			Width:    80,
			Rows:     3,
			Animated: true,
			NowMs:    1000,
		})
		animB := RenderAsciiBanner(BannerOptions{
			ThemeID:  "jelly",
			Width:    80,
			Rows:     3,
			Animated: true,
			NowMs:    8500,
		})
		if strings.Join(animA, "\n") == strings.Join(animB, "\n") {
			t.Fatalf("animated banner should vary across distinct timestamps")
		}
	})

	t.Run("handles light theme with polygons and unicode glyphs", func(t *testing.T) {
		lines := RenderAsciiBanner(BannerOptions{
			ThemeID:  "dunes",
			Width:    64,
			Rows:     3,
			Glyphs:   "braille",
			Animated: false,
		})
		if len(lines) != 3 {
			t.Fatalf("expected 3 rows, got %d", len(lines))
		}
		for i, line := range lines {
			if got := utf8.RuneCountInString(stripANSI(line)); got != 64 {
				t.Errorf("row %d visible width = %d, want 64", i, got)
			}
		}
	})

	t.Run("renders all 53 catalog themes without panic", func(t *testing.T) {
		for _, theme := range catalog.LoadCatalog() {
			lines := RenderAsciiBanner(BannerOptions{
				ThemeID:  theme.ID,
				Width:    40,
				Rows:     2,
				Glyphs:   "ascii",
				Animated: false,
			})
			if len(lines) != 2 {
				t.Fatalf("theme %q: expected 2 rows, got %d", theme.ID, len(lines))
			}
		}
	})
}

func TestQuantizer(t *testing.T) {
	w, h := 160, 120
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r := uint8((x * 255) / (w - 1))
			g := uint8((y * 255) / (h - 1))
			b := uint8(((x + y) * 255) / (w + h - 2))
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	// Add a bright accent patch to ensure rare high-contrast colors survive quantization.
	for y := 10; y < 20; y++ {
		for x := 10; x < 20; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 255, G: 40, B: 220, A: 255})
		}
	}

	paletted := QuantizeImage(img, 256)
	if len(paletted.Palette) == 0 || len(paletted.Palette) > 256 {
		t.Fatalf("palette size = %d, want 1..256", len(paletted.Palette))
	}

	var totalErr float64
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			orig := img.RGBAAt(x, y)
			q := color.RGBAModel.Convert(paletted.At(x, y)).(color.RGBA)
			dr := float64(int(orig.R) - int(q.R))
			dg := float64(int(orig.G) - int(q.G))
			db := float64(int(orig.B) - int(q.B))
			totalErr += (absFloat(dr) + absFloat(dg) + absFloat(db)) / 3.0
		}
	}
	meanErr := totalErr / float64(w*h)
	if meanErr > 10.0 {
		t.Fatalf("mean channel quantization error = %.2f, want <= 10.0", meanErr)
	}

	t.Run("empty histogram produces valid 1-color palette", func(t *testing.T) {
		h := NewHistogram()
		q := h.BuildQuantizer(256)
		if len(q.Palette) != 1 {
			t.Fatalf("expected 1-color fallback palette, got %d", len(q.Palette))
		}
		if idx := q.Index(123, 45, 67); idx != 0 {
			t.Fatalf("expected index 0, got %d", idx)
		}
	})
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func TestGlyphAtlasTTFAndBitmapFallback(t *testing.T) {
	aw, ah := 9, 14
	glyphSetNames := []string{"ascii", "braille", "blocks", "katakana"}

	t.Run("explicit bitmap fallback with empty font list", func(t *testing.T) {
		atlas := NewGlyphAtlas(aw, ah, nil)
		if atlas.UsingTTF() {
			t.Fatalf("expected UsingTTF() == false for empty font list")
		}
		spaceMask := atlas.Rasterize(' ')
		if len(spaceMask) != aw*ah {
			t.Fatalf("space mask len = %d, want %d", len(spaceMask), aw*ah)
		}
		for _, a := range spaceMask {
			if a != 0 {
				t.Fatalf("expected space glyph mask to be all zeros")
			}
		}

		for _, name := range glyphSetNames {
			runes := scenes.GlyphSet(name)
			for _, ch := range runes[1:] {
				mask := atlas.Rasterize(ch)
				if len(mask) != aw*ah {
					t.Fatalf("glyph %q (%s) mask len = %d, want %d", ch, name, len(mask), aw*ah)
				}
				nonZero := 0
				for _, a := range mask {
					if a > 0 {
						nonZero++
					}
				}
				if nonZero == 0 {
					t.Errorf("bitmap fallback produced empty mask for glyph %q (%U) in %s", ch, ch, name)
				}
			}
		}
	})

	t.Run("default font candidates", func(t *testing.T) {
		atlas := NewGlyphAtlas(aw, ah, DefaultFontPaths())
		defer atlas.Close()
		t.Logf("default font atlas UsingTTF=%v", atlas.UsingTTF())
		for _, name := range glyphSetNames {
			runes := scenes.GlyphSet(name)
			for _, ch := range runes[1:] {
				mask := atlas.Rasterize(ch)
				if len(mask) != aw*ah {
					t.Fatalf("glyph %q (%s) mask len = %d, want %d", ch, name, len(mask), aw*ah)
				}
				nonZero := 0
				for _, a := range mask {
					if a > 0 {
						nonZero++
					}
				}
				if nonZero == 0 {
					t.Errorf("default atlas produced empty mask for glyph %q (%U) in %s (usingTTF=%v)", ch, ch, name, atlas.UsingTTF())
				}
			}
		}
	})

	t.Run("missing font path falls back to bitmap", func(t *testing.T) {
		atlas := NewGlyphAtlas(aw, ah, []string{"/definitely/missing/font.ttf"})
		defer atlas.Close()
		if atlas.UsingTTF() {
			t.Fatalf("expected UsingTTF() == false for missing font path")
		}
		mask := atlas.Rasterize('#')
		nonZero := 0
		for _, a := range mask {
			if a > 0 {
				nonZero++
			}
		}
		if nonZero == 0 {
			t.Fatalf("expected non-empty bitmap mask for '#'")
		}
	})
}

func TestEnsureWallpaperGif_ThemesAndModes(t *testing.T) {
	tmpDir := t.TempDir()

	// Full 1280x720 animated GIF for jelly to validate real dimensions, timing, and animation.
	t.Run("jelly animated 1280x720", func(t *testing.T) {
		theme := catalog.GetTheme("jelly")
		if theme == nil {
			t.Fatal("missing jelly theme")
		}
		start := time.Now()
		gifPath, cached, err := EnsureWallpaperGif(GifOptions{
			Theme:         *theme,
			Glyphs:        "ascii",
			Animated:      true,
			WallpapersDir: tmpDir,
			Env:           state.Env{},
		})
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("EnsureWallpaperGif(jelly) error: %v", err)
		}
		if cached {
			t.Fatalf("expected cached=false on first render")
		}
		wantName := "jelly-ascii.gif"
		if filepath.Base(gifPath) != wantName {
			t.Fatalf("filename = %q, want %q", filepath.Base(gifPath), wantName)
		}
		info, err := os.Stat(gifPath)
		if err != nil {
			t.Fatalf("stat gif failed: %v", err)
		}
		if info.Size() <= 1000 {
			t.Fatalf("gif size = %d, want > 1000", info.Size())
		}

		raw, err := os.ReadFile(gifPath)
		if err != nil {
			t.Fatalf("read gif: %v", err)
		}
		if !bytes.HasPrefix(raw, []byte("GIF89a")) {
			t.Fatalf("expected GIF89a header, got %q", raw[:6])
		}
		decoded, err := gif.DecodeAll(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("gif.DecodeAll failed: %v", err)
		}
		if len(decoded.Image) != 30 {
			t.Fatalf("frame count = %d, want 30", len(decoded.Image))
		}
		if decoded.LoopCount != 0 {
			t.Fatalf("LoopCount = %d, want 0", decoded.LoopCount)
		}
		if decoded.Config.Width != 1280 || decoded.Config.Height != 720 {
			t.Fatalf("dimensions = %dx%d, want 1280x720", decoded.Config.Width, decoded.Config.Height)
		}
		for i, d := range decoded.Delay {
			if d != 12 {
				t.Fatalf("frame %d delay = %d, want 12", i, d)
			}
		}
		if bytes.Equal(decoded.Image[0].Pix, decoded.Image[15].Pix) {
			t.Fatalf("expected animated jelly frames 0 and 15 to differ")
		}
		t.Logf("rendered jelly 1280x720x30 GIF (%d bytes) in %v", info.Size(), elapsed)
	})

	// Test boats, lagoon, dunes in both animated and static modes.
	for _, themeID := range []string{"boats", "lagoon", "dunes"} {
		theme := catalog.GetTheme(themeID)
		if theme == nil {
			t.Fatalf("missing theme %q", themeID)
		}

		t.Run(themeID+" static", func(t *testing.T) {
			gifPath, cached, err := EnsureWallpaperGif(GifOptions{
				Theme:         *theme,
				Glyphs:        "ascii",
				Animated:      false,
				WallpapersDir: tmpDir,
				Env:           state.Env{},
				Width:         640,
				Height:        360,
			})
			if err != nil {
				t.Fatalf("static render error: %v", err)
			}
			if cached {
				t.Fatalf("expected cached=false")
			}
			wantName := themeID + "-ascii-static.gif"
			if filepath.Base(gifPath) != wantName {
				t.Fatalf("filename = %q, want %q", filepath.Base(gifPath), wantName)
			}
			raw, err := os.ReadFile(gifPath)
			if err != nil {
				t.Fatalf("read gif: %v", err)
			}
			decoded, err := gif.DecodeAll(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("gif.DecodeAll: %v", err)
			}
			if len(decoded.Image) != 1 {
				t.Fatalf("static frame count = %d, want 1", len(decoded.Image))
			}
			if decoded.Delay[0] != 100 {
				t.Fatalf("static delay = %d, want 100", decoded.Delay[0])
			}
			if decoded.Config.Width != 640 || decoded.Config.Height != 360 {
				t.Fatalf("dimensions = %dx%d, want 640x360", decoded.Config.Width, decoded.Config.Height)
			}
		})

		t.Run(themeID+" animated", func(t *testing.T) {
			gifPath, cached, err := EnsureWallpaperGif(GifOptions{
				Theme:         *theme,
				Glyphs:        "ascii",
				Animated:      true,
				WallpapersDir: tmpDir,
				Env:           state.Env{},
				Width:         640,
				Height:        360,
			})
			if err != nil {
				t.Fatalf("animated render error: %v", err)
			}
			if cached {
				t.Fatalf("expected cached=false")
			}
			wantName := themeID + "-ascii.gif"
			if filepath.Base(gifPath) != wantName {
				t.Fatalf("filename = %q, want %q", filepath.Base(gifPath), wantName)
			}
			raw, err := os.ReadFile(gifPath)
			if err != nil {
				t.Fatalf("read gif: %v", err)
			}
			decoded, err := gif.DecodeAll(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("gif.DecodeAll: %v", err)
			}
			if len(decoded.Image) != 30 {
				t.Fatalf("animated frame count = %d, want 30", len(decoded.Image))
			}
			if decoded.LoopCount != 0 {
				t.Fatalf("LoopCount = %d, want 0", decoded.LoopCount)
			}
			if decoded.Delay[0] != 12 {
				t.Fatalf("animated delay = %d, want 12", decoded.Delay[0])
			}
		})
	}
}

func TestEnsureWallpaperGif_CacheHitAndSkip(t *testing.T) {
	tmpDir := t.TempDir()
	theme := catalog.GetTheme("jelly")
	if theme == nil {
		t.Fatal("missing jelly theme")
	}

	t.Run("AGY_SKIP_GIF_RENDER skips when uncached", func(t *testing.T) {
		gifPath, cached, err := EnsureWallpaperGif(GifOptions{
			Theme:         *theme,
			Glyphs:        "braille",
			Animated:      true,
			WallpapersDir: tmpDir,
			Env:           state.Env{"AGY_SKIP_GIF_RENDER": "1"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gifPath != "" || cached {
			t.Fatalf("expected (\"\", false), got (%q, %v)", gifPath, cached)
		}
	})

	t.Run("cache hit returns cached=true without re-rendering", func(t *testing.T) {
		opts := GifOptions{
			Theme:         *theme,
			Glyphs:        "ascii",
			Animated:      false,
			WallpapersDir: tmpDir,
			Env:           state.Env{},
			Width:         320,
			Height:        180,
		}
		path1, cached1, err := EnsureWallpaperGif(opts)
		if err != nil {
			t.Fatalf("first call error: %v", err)
		}
		if cached1 {
			t.Fatalf("expected cached=false on first call")
		}
		info1, err := os.Stat(path1)
		if err != nil {
			t.Fatalf("stat failed: %v", err)
		}

		// Second call even with AGY_SKIP_GIF_RENDER=1 returns cached hit.
		opts.Env = state.Env{"AGY_SKIP_GIF_RENDER": "1"}
		path2, cached2, err := EnsureWallpaperGif(opts)
		if err != nil {
			t.Fatalf("second call error: %v", err)
		}
		if !cached2 || path2 != path1 {
			t.Fatalf("expected cache hit (%q, true), got (%q, %v)", path1, path2, cached2)
		}
		info2, err := os.Stat(path2)
		if err != nil {
			t.Fatalf("stat2 failed: %v", err)
		}
		if !info1.ModTime().Equal(info2.ModTime()) {
			t.Fatalf("cached file was unexpectedly modified")
		}
	})

	t.Run("tiny corrupt file <= 1000 bytes is treated as cache miss", func(t *testing.T) {
		corruptPath := filepath.Join(tmpDir, "jelly-blocks-static.gif")
		if err := os.WriteFile(corruptPath, []byte("tiny"), 0o644); err != nil {
			t.Fatalf("write corrupt file: %v", err)
		}
		gifPath, cached, err := EnsureWallpaperGif(GifOptions{
			Theme:         *theme,
			Glyphs:        "blocks",
			Animated:      false,
			WallpapersDir: tmpDir,
			Env:           state.Env{},
			Width:         320,
			Height:        180,
		})
		if err != nil {
			t.Fatalf("expected overwrite of corrupt cache, got error: %v", err)
		}
		if cached {
			t.Fatalf("expected cached=false for <= 1000 byte file")
		}
		info, err := os.Stat(gifPath)
		if err != nil || info.Size() <= 1000 {
			t.Fatalf("expected valid rendered gif > 1000 bytes, got err=%v size=%d", err, info.Size())
		}
	})
}

func TestCachedWallpaperGif(t *testing.T) {
	tmpDir := t.TempDir()
	theme := catalog.GetTheme("jelly")
	if theme == nil {
		t.Fatal("missing jelly theme")
	}

	opts := GifOptions{
		Theme:         *theme,
		Glyphs:        "ascii",
		Animated:      false,
		WallpapersDir: tmpDir,
		Env:           state.Env{"AGY_SKIP_GIF_RENDER": "1"},
	}

	if gotPath, ok := CachedWallpaperGif(opts); ok || gotPath != "" {
		t.Fatalf("expected miss when file absent, got (%q, %v)", gotPath, ok)
	}

	target := filepath.Join(tmpDir, "jelly-ascii-static.gif")
	if err := os.WriteFile(target, make([]byte, 1000), 0o644); err != nil {
		t.Fatal(err)
	}
	if gotPath, ok := CachedWallpaperGif(opts); ok || gotPath != "" {
		t.Fatalf("expected miss when file size == 1000, got (%q, %v)", gotPath, ok)
	}

	if err := os.WriteFile(target, make([]byte, 1001), 0o644); err != nil {
		t.Fatal(err)
	}
	gotPath, ok := CachedWallpaperGif(opts)
	if !ok || gotPath != target {
		t.Fatalf("expected cache hit (%q, true), got (%q, %v)", target, gotPath, ok)
	}
}
