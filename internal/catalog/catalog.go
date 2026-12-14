package catalog

import (
	"encoding/json"
	"strings"
	"sync"

	"github.com/agy/agy-theme/engine"
)

// Theme represents a single color/scene theme entry in themes-catalog.json.
type Theme struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Light  bool   `json:"light"`
	Sky    string `json:"sky"`
	Floor  string `json:"floor"`
	Beam   string `json:"beam"`
	Chrome string `json:"chrome"`
	Panel  string `json:"panel"`
	Card   string `json:"card"`
	FG     string `json:"fg"`
	Muted  string `json:"muted"`
	Border string `json:"border"`
	Accent string `json:"accent"`
	Ink    string `json:"ink"`
	Glyph  string `json:"glyph"`
}

// PillPalette holds the TrueColor hex tokens used by the Waybar statusline pills.
type PillPalette struct {
	Surface  string `json:"surface"`
	FG       string `json:"fg"`
	Muted    string `json:"muted"`
	DarkText string `json:"darkText"`
	Normal   string `json:"normal"`
	Insert   string `json:"insert"`
	Visual   string `json:"visual"`
	Accent   string `json:"accent"`
	Accent2  string `json:"accent2"`
	Green    string `json:"green"`
	Yellow   string `json:"yellow"`
	Red      string `json:"red"`
}

var (
	catalogOnce  sync.Once
	cachedThemes []Theme
	cachedByID   map[string]Theme
)

var tokyoNightIDs = map[string]struct{}{
	"aurora":    {},
	"jelly":     {},
	"moon":      {},
	"rain":      {},
	"lanterns":  {},
	"galaxy":    {},
	"retro":     {},
	"catnap":    {},
	"neon":      {},
	"starry":    {},
	"saturn":    {},
	"kelp":      {},
	"glitch":    {},
	"blueprint": {},
	"santa":     {},
}

var solarizedDarkIDs = map[string]struct{}{
	"lagoon":    {},
	"koi":       {},
	"fireflies": {},
	"peacock":   {},
	"christmas": {},
}

var solarizedLightIDs = map[string]struct{}{
	"autumn":  {},
	"oasis":   {},
	"tea":     {},
	"zen":     {},
	"inkwash": {},
	"cranes":  {},
	"popart":  {},
}

func initCatalog() {
	catalogOnce.Do(func() {
		var parsed []Theme
		if err := json.Unmarshal(engine.CatalogJSON, &parsed); err != nil {
			panic("catalog: failed to parse embedded themes-catalog.json: " + err.Error())
		}
		cachedThemes = parsed
		cachedByID = make(map[string]Theme, len(parsed))
		for _, t := range parsed {
			cachedByID[t.ID] = t
		}
	})
}

// LoadCatalog returns a copy of all 53 embedded themes.
func LoadCatalog() []Theme {
	initCatalog()
	out := make([]Theme, len(cachedThemes))
	copy(out, cachedThemes)
	return out
}

// GetTheme resolves a theme by case-insensitive, whitespace-trimmed ID, or returns nil.
func GetTheme(id string) *Theme {
	key := strings.ToLower(strings.TrimSpace(id))
	if key == "" {
		return nil
	}
	initCatalog()
	t, ok := cachedByID[key]
	if !ok {
		return nil
	}
	copyVal := t
	return &copyVal
}

// MapAgyColorScheme maps a Theme to the closest built-in Antigravity CLI colorScheme.
func MapAgyColorScheme(t Theme) string {
	if t.ID == "" {
		return "terminal"
	}
	if t.Light {
		if _, ok := solarizedLightIDs[t.ID]; ok {
			return "solarized light"
		}
		return "light"
	}
	if _, ok := tokyoNightIDs[t.ID]; ok {
		return "tokyo night"
	}
	if _, ok := solarizedDarkIDs[t.ID]; ok {
		return "solarized dark"
	}
	return "dark"
}

// BuildPillPalette derives statusline pill colors for the given Theme (falling back to jelly if zero).
func BuildPillPalette(t Theme) PillPalette {
	if t.ID == "" && t.Card == "" && t.FG == "" {
		if fallback := GetTheme("jelly"); fallback != nil {
			t = *fallback
		}
	}
	if t.Light {
		return PillPalette{
			Surface:  t.Card,
			FG:       t.FG,
			Muted:    t.Muted,
			DarkText: "#ffffff",
			Normal:   t.Accent,
			Insert:   "#2e8b57",
			Visual:   "#7c5cbf",
			Accent:   t.Accent,
			Accent2:  t.Muted,
			Green:    "#2e8b57",
			Yellow:   "#b7791f",
			Red:      "#c53030",
		}
	}
	ink := t.Ink
	if ink == "" {
		ink = t.Accent
	}
	return PillPalette{
		Surface:  t.Card,
		FG:       t.FG,
		Muted:    t.Muted,
		DarkText: t.Panel,
		Normal:   t.Accent,
		Insert:   "#73daca",
		Visual:   ink,
		Accent:   t.Accent,
		Accent2:  ink,
		Green:    "#73daca",
		Yellow:   "#e0af68",
		Red:      "#f7768e",
	}
}
