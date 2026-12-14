package wt

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/state"
)

var managedRootKeys = []string{
	"theme",
	"alwaysShowTabs",
	"showTabsInTitlebar",
	"useAcrylicInTabRow",
}

var managedProfileDefaultKeys = []string{
	"colorScheme",
	"font",
	"padding",
	"useAcrylic",
	"opacity",
	"cursorShape",
	"antialiasingMode",
	"backgroundImage",
	"backgroundImageOpacity",
	"backgroundImageStretchMode",
	"backgroundImageAlignment",
	"scrollbarState",
}

// GetWtSettingsPath resolves Windows Terminal settings.json strictly from the injected state.Env map.
func GetWtSettingsPath(env state.Env) string {
	if env == nil {
		return ""
	}
	if override := env.Get("AGY_WT_SETTINGS_PATH"); override != "" {
		return override
	}
	if localAppData := env.Get("LOCALAPPDATA"); localAppData != "" {
		return filepath.Join(
			localAppData,
			"Packages",
			"Microsoft.WindowsTerminal_8wekyb3d8bbwe",
			"LocalState",
			"settings.json",
		)
	}
	return ""
}

// BuildWtThemeAndScheme constructs the Windows Terminal AGY Hyprland theme and AGY <Name> color scheme.
func BuildWtThemeAndScheme(t catalog.Theme) (map[string]any, map[string]any) {
	appTheme := "dark"
	if t.Light {
		appTheme = "light"
	}

	hyprTheme := map[string]any{
		"name": "AGY Hyprland",
		"window": map[string]any{
			"applicationTheme": appTheme,
			"useMica":          false,
		},
		"tab": map[string]any{
			"background":          "terminalBackground",
			"unfocusedBackground": "#00000000",
			"showCloseButton":     "hover",
		},
		"tabRow": map[string]any{
			"background":          t.Chrome + "E6",
			"unfocusedBackground": t.Chrome + "B3",
		},
	}

	var wtScheme map[string]any
	if t.Light {
		wtScheme = map[string]any{
			"name":                "AGY " + t.Name,
			"background":          t.Panel,
			"foreground":          t.FG,
			"cursorColor":         t.Accent,
			"selectionBackground": t.Border,
			"black":               t.FG,
			"red":                 "#C53030",
			"green":               "#2F855A",
			"yellow":              "#B7791F",
			"blue":                t.Accent,
			"purple":              "#6B46C1",
			"cyan":                "#2B6CB0",
			"white":               t.Card,
			"brightBlack":         t.Muted,
			"brightRed":           "#E53E3E",
			"brightGreen":         "#38A169",
			"brightYellow":        "#D69E2E",
			"brightBlue":          t.Accent,
			"brightPurple":        "#805AD5",
			"brightCyan":          "#3182CE",
			"brightWhite":         t.Panel,
		}
	} else {
		purple := t.Ink
		if purple == "" {
			purple = "#BB9AF7"
		}
		brightPurple := t.Ink
		if brightPurple == "" {
			brightPurple = "#C7A9FF"
		}
		wtScheme = map[string]any{
			"name":                "AGY " + t.Name,
			"background":          t.Panel,
			"foreground":          t.FG,
			"cursorColor":         t.Accent,
			"selectionBackground": t.Border,
			"black":               t.Sky,
			"red":                 "#F7768E",
			"green":               "#73DACA",
			"yellow":              "#E0AF68",
			"blue":                t.Accent,
			"purple":              purple,
			"cyan":                "#7DCFFF",
			"white":               t.FG,
			"brightBlack":         t.Border,
			"brightRed":           "#FF899D",
			"brightGreen":         "#9ECE6A",
			"brightYellow":        "#FABA4A",
			"brightBlue":          t.Accent,
			"brightPurple":        brightPurple,
			"brightCyan":          "#2AC3DE",
			"brightWhite":         "#FFFFFF",
		}
	}

	return hyprTheme, wtScheme
}

func snapshotKeys(obj map[string]any, keys []string) map[string]any {
	res := make(map[string]any, len(keys))
	for _, k := range keys {
		if obj != nil {
			if val, ok := obj[k]; ok {
				res[k] = map[string]any{"present": true, "value": val}
				continue
			}
		}
		res[k] = map[string]any{"present": false}
	}
	return res
}

func restoreKeys(target map[string]any, snapshot map[string]any, keys []string) {
	for _, k := range keys {
		entry, ok := snapshot[k].(map[string]any)
		present, _ := entry["present"].(bool)
		if ok && present {
			target[k] = entry["value"]
		} else {
			delete(target, k)
		}
	}
}

func buildWtSnapshot(wt map[string]any) map[string]any {
	var hyprEntry any
	if themes, ok := wt["themes"].([]any); ok {
		for _, item := range themes {
			if m, ok := item.(map[string]any); ok && m["name"] == "AGY Hyprland" {
				hyprEntry = m
				break
			}
		}
	}

	agySchemes := make([]any, 0)
	if schemes, ok := wt["schemes"].([]any); ok {
		for _, item := range schemes {
			if m, ok := item.(map[string]any); ok {
				if name, ok := m["name"].(string); ok && strings.HasPrefix(name, "AGY ") {
					agySchemes = append(agySchemes, m)
				}
			}
		}
	}

	var defaults map[string]any
	if profiles, ok := wt["profiles"].(map[string]any); ok {
		defaults, _ = profiles["defaults"].(map[string]any)
	}

	return map[string]any{
		"root":            snapshotKeys(wt, managedRootKeys),
		"hyprTheme":       hyprEntry,
		"agySchemes":      agySchemes,
		"profileDefaults": snapshotKeys(defaults, managedProfileDefaultKeys),
	}
}

func hasPreExistingAgyRiceState(wt map[string]any) bool {
	if wt == nil {
		return false
	}
	if wt["theme"] == "AGY Hyprland" {
		return true
	}
	if themes, ok := wt["themes"].([]any); ok {
		for _, item := range themes {
			if m, ok := item.(map[string]any); ok && m["name"] == "AGY Hyprland" {
				return true
			}
		}
	}
	if schemes, ok := wt["schemes"].([]any); ok {
		for _, item := range schemes {
			if m, ok := item.(map[string]any); ok {
				if name, ok := m["name"].(string); ok && strings.HasPrefix(name, "AGY ") {
					return true
				}
			}
		}
	}
	if profiles, ok := wt["profiles"].(map[string]any); ok {
		if defaults, ok := profiles["defaults"].(map[string]any); ok {
			if cs, ok := defaults["colorScheme"].(string); ok && strings.HasPrefix(cs, "AGY ") {
				return true
			}
			if bg, ok := defaults["backgroundImage"].(string); ok && strings.Contains(bg, "agy-rice") {
				return true
			}
		}
	}
	return false
}

// BackupAndUpdateWtSettings snapshots WT settings on first activation and applies the AGY theme, scheme, and wallpaper.
func BackupAndUpdateWtSettings(t catalog.Theme, gifPath string, bgOpacity float64, env state.Env) (synced bool, reason string, err error) {
	wtPath := GetWtSettingsPath(env)
	if wtPath == "" {
		return false, "wt-missing", nil
	}
	if _, statErr := os.Stat(wtPath); statErr != nil {
		return false, "wt-missing", nil
	}

	currentWt, readErr := state.ReadJSONMap(wtPath)
	if readErr != nil {
		return false, "wt-invalid-json", nil
	}

	paths := state.GetConfigPaths(env)
	if _, statErr := os.Stat(paths.WtBackupPath); os.IsNotExist(statErr) {
		var seed map[string]any
		if hasPreExistingAgyRiceState(currentWt) {
			agyRiceBackupPath := filepath.Join(paths.HomeDir, ".config", "agy-rice", "wt-settings.backup.json")
			if riceMap, err := state.ReadJSONMap(agyRiceBackupPath); err == nil {
				seed = riceMap
			}
		}
		var snapshot map[string]any
		if seed != nil {
			snapshot = buildWtSnapshot(seed)
		} else {
			snapshot = buildWtSnapshot(currentWt)
		}
		if err := state.WriteJSONAtomic(paths.WtBackupPath, snapshot, 2); err != nil {
			return false, "", err
		}
	}

	hyprTheme, wtScheme := BuildWtThemeAndScheme(t)

	currentWt["theme"] = "AGY Hyprland"
	currentWt["alwaysShowTabs"] = false
	currentWt["showTabsInTitlebar"] = true
	currentWt["useAcrylicInTabRow"] = true

	themes, ok := currentWt["themes"].([]any)
	if !ok {
		themes = make([]any, 0)
	}
	themeIdx := -1
	for i, item := range themes {
		if m, ok := item.(map[string]any); ok && m["name"] == "AGY Hyprland" {
			themeIdx = i
			break
		}
	}
	if themeIdx >= 0 {
		themes[themeIdx] = hyprTheme
	} else {
		themes = append(themes, hyprTheme)
	}
	currentWt["themes"] = themes

	schemes, ok := currentWt["schemes"].([]any)
	if !ok {
		schemes = make([]any, 0)
	}
	schemeName := wtScheme["name"]
	schemeIdx := -1
	for i, item := range schemes {
		if m, ok := item.(map[string]any); ok && m["name"] == schemeName {
			schemeIdx = i
			break
		}
	}
	if schemeIdx >= 0 {
		schemes[schemeIdx] = wtScheme
	} else {
		schemes = append(schemes, wtScheme)
	}
	currentWt["schemes"] = schemes

	profiles, ok := currentWt["profiles"].(map[string]any)
	if !ok || profiles == nil {
		profiles = make(map[string]any)
		currentWt["profiles"] = profiles
	}
	defaults, ok := profiles["defaults"].(map[string]any)
	if !ok || defaults == nil {
		defaults = make(map[string]any)
		profiles["defaults"] = defaults
	}

	hasWallpaper := gifPath != "" && bgOpacity > 0
	defaults["colorScheme"] = schemeName
	defaults["font"] = map[string]any{"face": "FiraCode Nerd Font", "size": 11, "weight": "normal"}
	defaults["padding"] = "12, 14, 10, 14"
	defaults["useAcrylic"] = true
	defaults["opacity"] = 90
	defaults["cursorShape"] = "bar"
	defaults["antialiasingMode"] = "cleartype"
	if hasWallpaper {
		defaults["backgroundImage"] = gifPath
		defaults["backgroundImageOpacity"] = bgOpacity
	} else {
		defaults["backgroundImage"] = nil
		defaults["backgroundImageOpacity"] = 0
	}
	defaults["backgroundImageStretchMode"] = "uniformToFill"
	defaults["backgroundImageAlignment"] = "center"
	defaults["scrollbarState"] = "hidden"

	if err := state.WriteJSONAtomic(wtPath, currentWt, 4); err != nil {
		return false, "", err
	}
	return true, "", nil
}

// RestoreWtSettings restores Windows Terminal settings from wt-settings-backup.json and removes the backup file.
func RestoreWtSettings(env state.Env) bool {
	wtPath := GetWtSettingsPath(env)
	if wtPath == "" {
		return false
	}
	if _, err := os.Stat(wtPath); err != nil {
		return false
	}

	paths := state.GetConfigPaths(env)
	backup, err := state.ReadJSONMap(paths.WtBackupPath)
	if err != nil {
		return false
	}
	currentWt, err := state.ReadJSONMap(wtPath)
	if err != nil {
		return false
	}

	if rootSnap, ok := backup["root"].(map[string]any); ok {
		restoreKeys(currentWt, rootSnap, managedRootKeys)
	}

	if profiles, ok := currentWt["profiles"].(map[string]any); ok {
		if defaults, ok := profiles["defaults"].(map[string]any); ok {
			if defSnap, ok := backup["profileDefaults"].(map[string]any); ok {
				restoreKeys(defaults, defSnap, managedProfileDefaultKeys)
			}
		}
	}

	if themes, ok := currentWt["themes"].([]any); ok {
		filtered := make([]any, 0, len(themes))
		for _, item := range themes {
			if m, ok := item.(map[string]any); ok && m["name"] == "AGY Hyprland" {
				continue
			}
			filtered = append(filtered, item)
		}
		if backup["hyprTheme"] != nil {
			filtered = append(filtered, backup["hyprTheme"])
		}
		currentWt["themes"] = filtered
	}

	if schemes, ok := currentWt["schemes"].([]any); ok {
		filtered := make([]any, 0, len(schemes))
		for _, item := range schemes {
			if m, ok := item.(map[string]any); ok {
				if name, ok := m["name"].(string); ok && strings.HasPrefix(name, "AGY ") {
					continue
				}
			}
			filtered = append(filtered, item)
		}
		if agySchemes, ok := backup["agySchemes"].([]any); ok && len(agySchemes) > 0 {
			filtered = append(filtered, agySchemes...)
		}
		currentWt["schemes"] = filtered
	}

	if err := state.WriteJSONAtomic(wtPath, currentWt, 4); err != nil {
		return false
	}
	_ = os.Remove(paths.WtBackupPath)
	return true
}
