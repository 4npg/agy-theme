package catalog

import "testing"

func TestLoadCatalogAll53Themes(t *testing.T) {
	themes := LoadCatalog()
	if len(themes) != 53 {
		t.Fatalf("expected 53 themes, got %d", len(themes))
	}

	var darkCount, lightCount int
	seen := make(map[string]bool, len(themes))
	for _, th := range themes {
		if th.ID == "" || th.Name == "" {
			t.Fatalf("theme missing ID or Name: %+v", th)
		}
		if seen[th.ID] {
			t.Fatalf("duplicate theme ID: %q", th.ID)
		}
		seen[th.ID] = true
		if th.Sky == "" || th.Floor == "" || th.Beam == "" || th.Chrome == "" ||
			th.Panel == "" || th.Card == "" || th.FG == "" || th.Muted == "" ||
			th.Border == "" || th.Accent == "" || th.Ink == "" || th.Glyph == "" {
			t.Fatalf("theme %q has empty palette field: %+v", th.ID, th)
		}
		if th.Light {
			lightCount++
		} else {
			darkCount++
		}
	}

	if darkCount != 30 {
		t.Fatalf("expected 30 dark themes, got %d", darkCount)
	}
	if lightCount != 23 {
		t.Fatalf("expected 23 light themes, got %d", lightCount)
	}

	// Mutating returned slice must not corrupt cached catalog.
	themes[0].ID = "corrupted"
	fresh := LoadCatalog()
	if fresh[0].ID == "corrupted" {
		t.Fatalf("LoadCatalog returned mutable backing slice")
	}
}

func TestGetTheme(t *testing.T) {
	jelly := GetTheme("jelly")
	if jelly == nil || jelly.Name != "Jellyfish" || jelly.Light {
		t.Fatalf("unexpected jelly theme: %+v", jelly)
	}

	// Trimming and case-insensitivity.
	aurora := GetTheme("  AURORA \t")
	if aurora == nil || aurora.ID != "aurora" || aurora.Name != "Aurora" {
		t.Fatalf("expected trimmed/lowercased aurora, got %+v", aurora)
	}

	if GetTheme("") != nil {
		t.Fatalf("expected nil for empty id")
	}
	if GetTheme("nonexistent") != nil {
		t.Fatalf("expected nil for nonexistent id")
	}

	// Mutating returned pointer must not affect cache.
	jelly.Name = "Mutated"
	if GetTheme("jelly").Name != "Jellyfish" {
		t.Fatalf("GetTheme returned pointer to cached element")
	}
}

func TestMapAgyColorScheme(t *testing.T) {
	cases := []struct {
		id   string
		want string
	}{
		{"jelly", "tokyo night"},
		{"aurora", "tokyo night"},
		{"santa", "tokyo night"},
		{"lagoon", "solarized dark"},
		{"koi", "solarized dark"},
		{"christmas", "solarized dark"},
		{"autumn", "solarized light"},
		{"zen", "solarized light"},
		{"popart", "solarized light"},
		{"sakura", "light"},
		{"clouds", "light"},
		{"boats", "light"},
		{"lava", "dark"},
		{"code", "dark"},
	}

	for _, tc := range cases {
		th := GetTheme(tc.id)
		if th == nil {
			t.Fatalf("theme %q not found in catalog", tc.id)
		}
		got := MapAgyColorScheme(*th)
		if got != tc.want {
			t.Errorf("MapAgyColorScheme(%q) = %q, want %q", tc.id, got, tc.want)
		}
	}

	// All 53 themes map to a valid dark/light built-in scheme matching their light flag.
	for _, th := range LoadCatalog() {
		got := MapAgyColorScheme(th)
		if th.Light {
			if got != "light" && got != "solarized light" {
				t.Errorf("light theme %q mapped to %q", th.ID, got)
			}
		} else {
			if got != "dark" && got != "tokyo night" && got != "solarized dark" {
				t.Errorf("dark theme %q mapped to %q", th.ID, got)
			}
		}
	}

	// Zero-value Theme maps to "terminal".
	if got := MapAgyColorScheme(Theme{}); got != "terminal" {
		t.Errorf("MapAgyColorScheme(Theme{}) = %q, want %q", got, "terminal")
	}
}

func TestBuildPillPalette(t *testing.T) {
	jelly := GetTheme("jelly")
	if jelly == nil {
		t.Fatal("missing jelly theme")
	}
	darkPal := BuildPillPalette(*jelly)
	if darkPal.Surface != jelly.Card || darkPal.FG != jelly.FG || darkPal.Muted != jelly.Muted ||
		darkPal.DarkText != jelly.Panel || darkPal.Normal != jelly.Accent ||
		darkPal.Insert != "#73daca" || darkPal.Visual != jelly.Ink ||
		darkPal.Accent != jelly.Accent || darkPal.Accent2 != jelly.Ink ||
		darkPal.Green != "#73daca" || darkPal.Yellow != "#e0af68" || darkPal.Red != "#f7768e" {
		t.Fatalf("unexpected dark pill palette: %+v", darkPal)
	}

	// Dark theme with empty Ink falls back to Accent.
	noInk := *jelly
	noInk.Ink = ""
	noInkPal := BuildPillPalette(noInk)
	if noInkPal.Visual != noInk.Accent || noInkPal.Accent2 != noInk.Accent {
		t.Fatalf("expected empty Ink to fall back to Accent, got %+v", noInkPal)
	}

	sakura := GetTheme("sakura")
	if sakura == nil {
		t.Fatal("missing sakura theme")
	}
	lightPal := BuildPillPalette(*sakura)
	if lightPal.Surface != sakura.Card || lightPal.FG != sakura.FG || lightPal.Muted != sakura.Muted ||
		lightPal.DarkText != "#ffffff" || lightPal.Normal != sakura.Accent ||
		lightPal.Insert != "#2e8b57" || lightPal.Visual != "#7c5cbf" ||
		lightPal.Accent != sakura.Accent || lightPal.Accent2 != sakura.Muted ||
		lightPal.Green != "#2e8b57" || lightPal.Yellow != "#b7791f" || lightPal.Red != "#c53030" {
		t.Fatalf("unexpected light pill palette: %+v", lightPal)
	}

	// Zero-value theme falls back to jelly.
	fallbackPal := BuildPillPalette(Theme{})
	if fallbackPal != darkPal {
		t.Fatalf("expected zero-value BuildPillPalette to fall back to jelly: got %+v, want %+v", fallbackPal, darkPal)
	}
}
