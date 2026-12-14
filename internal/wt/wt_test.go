package wt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/state"
)

func makeTempWtEnv(t *testing.T) (string, string, state.Env) {
	t.Helper()
	tmp := t.TempDir()
	wtPath := filepath.Join(tmp, "wt", "settings.json")
	return tmp, wtPath, state.Env{
		"HOME":                 tmp,
		"USERPROFILE":          tmp,
		"GEMINI_HOME":          filepath.Join(tmp, ".gemini"),
		"AGY_WT_SETTINGS_PATH": wtPath,
	}
}

func mustTheme(t *testing.T, id string) catalog.Theme {
	t.Helper()
	th := catalog.GetTheme(id)
	if th == nil {
		t.Fatalf("missing theme %q in catalog", id)
	}
	return *th
}

func TestGetWtSettingsPathStrictEnv(t *testing.T) {
	// Even when real process env has LOCALAPPDATA / AGY_WT_SETTINGS_PATH set,
	// GetWtSettingsPath must read strictly from the injected state.Env map.
	t.Setenv("LOCALAPPDATA", `C:\ProcessEnvShouldNotLeak`)
	t.Setenv("AGY_WT_SETTINGS_PATH", `C:\ProcessEnvShouldNotLeak\settings.json`)

	if got := GetWtSettingsPath(nil); got != "" {
		t.Fatalf("GetWtSettingsPath(nil) = %q, want empty", got)
	}
	if got := GetWtSettingsPath(state.Env{}); got != "" {
		t.Fatalf("GetWtSettingsPath(empty) = %q, want empty (must never leak os.Getenv)", got)
	}
	if got := GetWtSettingsPath(state.Env{"AGY_WT_SETTINGS_PATH": ""}); got != "" {
		t.Fatalf("GetWtSettingsPath(blank AGY_WT_SETTINGS_PATH) = %q, want empty", got)
	}
	if got := GetWtSettingsPath(state.Env{
		"AGY_WT_SETTINGS_PATH": "/x/settings.json",
		"LOCALAPPDATA":         `C:\Ignored`,
	}); got != "/x/settings.json" {
		t.Fatalf("GetWtSettingsPath override = %q, want /x/settings.json", got)
	}

	wantLocal := filepath.Join(
		`C:\Users\X\AppData\Local`,
		"Packages",
		"Microsoft.WindowsTerminal_8wekyb3d8bbwe",
		"LocalState",
		"settings.json",
	)
	if got := GetWtSettingsPath(state.Env{"LOCALAPPDATA": `C:\Users\X\AppData\Local`}); got != wantLocal {
		t.Fatalf("GetWtSettingsPath(LOCALAPPDATA) = %q, want %q", got, wantLocal)
	}
}

func TestBuildWtThemeAndScheme(t *testing.T) {
	jelly := mustTheme(t, "jelly")
	darkTheme, darkScheme := BuildWtThemeAndScheme(jelly)
	if darkTheme["name"] != "AGY Hyprland" {
		t.Fatalf("darkTheme.name = %v", darkTheme["name"])
	}
	win, _ := darkTheme["window"].(map[string]any)
	if win["applicationTheme"] != "dark" || win["useMica"] != false {
		t.Fatalf("unexpected darkTheme.window: %+v", win)
	}
	tabRow, _ := darkTheme["tabRow"].(map[string]any)
	if tabRow["background"] != jelly.Chrome+"E6" || tabRow["unfocusedBackground"] != jelly.Chrome+"B3" {
		t.Fatalf("unexpected darkTheme.tabRow: %+v", tabRow)
	}
	if darkScheme["name"] != "AGY "+jelly.Name || darkScheme["background"] != jelly.Panel ||
		darkScheme["foreground"] != jelly.FG || darkScheme["black"] != jelly.Sky ||
		darkScheme["brightWhite"] != "#FFFFFF" || darkScheme["purple"] != jelly.Ink {
		t.Fatalf("unexpected darkScheme: %+v", darkScheme)
	}

	// Empty ink fallback for dark theme.
	noInk := jelly
	noInk.Ink = ""
	_, noInkScheme := BuildWtThemeAndScheme(noInk)
	if noInkScheme["purple"] != "#BB9AF7" || noInkScheme["brightPurple"] != "#C7A9FF" {
		t.Fatalf("unexpected empty ink fallback: purple=%v brightPurple=%v", noInkScheme["purple"], noInkScheme["brightPurple"])
	}

	boats := mustTheme(t, "boats")
	lightTheme, lightScheme := BuildWtThemeAndScheme(boats)
	lWin, _ := lightTheme["window"].(map[string]any)
	if lWin["applicationTheme"] != "light" {
		t.Fatalf("lightTheme.window.applicationTheme = %v", lWin["applicationTheme"])
	}
	if lightScheme["name"] != "AGY "+boats.Name || lightScheme["background"] != boats.Panel ||
		lightScheme["foreground"] != boats.FG || lightScheme["black"] != boats.FG ||
		lightScheme["brightWhite"] != boats.Panel || lightScheme["red"] != "#C53030" {
		t.Fatalf("unexpected lightScheme: %+v", lightScheme)
	}
}

func TestBackupUpdateMultiSwitchAndRestore(t *testing.T) {
	tmp, wtPath, env := makeTempWtEnv(t)
	if err := os.MkdirAll(filepath.Dir(wtPath), 0o755); err != nil {
		t.Fatal(err)
	}

	originalWt := map[string]any{
		"$help":          "https://aka.ms/terminal-documentation",
		"defaultProfile": "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}",
		"theme":          "system",
		"themes": []any{
			map[string]any{"name": "Custom User Theme", "window": map[string]any{"applicationTheme": "dark"}},
		},
		"schemes": []any{
			map[string]any{"name": "User Custom Scheme", "background": "#111111", "foreground": "#eeeeee"},
		},
		"profiles": map[string]any{
			"defaults": map[string]any{
				"font":             map[string]any{"face": "Cascadia Mono", "size": float64(12)},
				"opacity":          float64(100),
				"unrelatedDefault": "keep-me",
			},
			"list": []any{
				map[string]any{"guid": "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}", "name": "Windows PowerShell"},
				map[string]any{"guid": "{0caa0dad-35be-5f56-a8ff-afceeeaa6101}", "name": "Command Prompt"},
			},
		},
	}
	origBytes, err := json.MarshalIndent(originalWt, "", "    ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wtPath, append(origBytes, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}

	jelly := mustTheme(t, "jelly")
	boats := mustTheme(t, "boats")
	gif1 := filepath.Join(tmp, "jelly-ascii.gif")
	gif2 := filepath.Join(tmp, "boats-ascii-static.gif")

	synced1, reason1, err1 := BackupAndUpdateWtSettings(jelly, gif1, 0.35, env)
	if err1 != nil || !synced1 || reason1 != "" {
		t.Fatalf("first sync failed: synced=%v reason=%q err=%v", synced1, reason1, err1)
	}
	synced2, reason2, err2 := BackupAndUpdateWtSettings(boats, gif2, 0.25, env)
	if err2 != nil || !synced2 || reason2 != "" {
		t.Fatalf("second sync failed: synced=%v reason=%q err=%v", synced2, reason2, err2)
	}

	updatedRaw, err := os.ReadFile(wtPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updatedRaw), "\n    \"theme\": \"AGY Hyprland\"") {
		t.Fatalf("expected 4-space indentation in WT settings.json, got:\n%s", string(updatedRaw))
	}

	var updated map[string]any
	if err := json.Unmarshal(updatedRaw, &updated); err != nil {
		t.Fatal(err)
	}
	if updated["theme"] != "AGY Hyprland" || updated["alwaysShowTabs"] != false ||
		updated["showTabsInTitlebar"] != true || updated["useAcrylicInTabRow"] != true {
		t.Fatalf("unexpected managed root keys: %+v", updated)
	}
	profiles := updated["profiles"].(map[string]any)
	defaults := profiles["defaults"].(map[string]any)
	if defaults["colorScheme"] != "AGY "+boats.Name || defaults["backgroundImage"] != gif2 ||
		defaults["backgroundImageOpacity"] != 0.25 || defaults["unrelatedDefault"] != "keep-me" {
		t.Fatalf("unexpected profiles.defaults: %+v", defaults)
	}
	if !reflect.DeepEqual(profiles["list"], originalWt["profiles"].(map[string]any)["list"]) {
		t.Fatalf("profiles.list was mutated: %+v", profiles["list"])
	}

	// Both AGY schemes exist before restore.
	schemes := updated["schemes"].([]any)
	var hasJelly, hasBoats bool
	for _, s := range schemes {
		sm := s.(map[string]any)
		if sm["name"] == "AGY "+jelly.Name {
			hasJelly = true
		}
		if sm["name"] == "AGY "+boats.Name {
			hasBoats = true
		}
	}
	if !hasJelly || !hasBoats {
		t.Fatalf("expected both AGY schemes present before restore, got %+v", schemes)
	}

	// Restore must clean up ALL AGY * schemes, restore original WT settings exactly, and remove backup.
	if !RestoreWtSettings(env) {
		t.Fatal("RestoreWtSettings returned false, want true")
	}
	finalRaw, err := os.ReadFile(wtPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(finalRaw), "\n    \"defaultProfile\":") {
		t.Fatalf("expected 4-space indentation after restore")
	}
	var finalWt map[string]any
	if err := json.Unmarshal(finalRaw, &finalWt); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(finalWt, originalWt) {
		t.Fatalf("restored WT settings differ from original:\ngot:  %#v\nwant: %#v", finalWt, originalWt)
	}

	wtBackupPath := state.GetConfigPaths(env).WtBackupPath
	if _, err := os.Stat(wtBackupPath); !os.IsNotExist(err) {
		t.Fatalf("expected wt backup file to be deleted after restore")
	}
}

func TestAgyRiceBackupSeeding(t *testing.T) {
	tmp, wtPath, env := makeTempWtEnv(t)
	if err := os.MkdirAll(filepath.Dir(wtPath), 0o755); err != nil {
		t.Fatal(err)
	}

	preRiceWt := map[string]any{
		"defaultProfile": "{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}",
		"profiles": map[string]any{
			"defaults": map[string]any{},
			"list": []any{
				map[string]any{"guid": "{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}", "name": "Git Bash"},
			},
		},
		"schemes": []any{},
		"themes":  []any{},
	}
	agyRiceBackupPath := filepath.Join(tmp, ".config", "agy-rice", "wt-settings.backup.json")
	if err := state.WriteJSONAtomic(agyRiceBackupPath, preRiceWt, 4); err != nil {
		t.Fatal(err)
	}

	jelly := mustTheme(t, "jelly")
	hyprTheme, wtScheme := BuildWtThemeAndScheme(jelly)
	ricedWt := map[string]any{
		"defaultProfile":     "{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}",
		"theme":              "AGY Hyprland",
		"alwaysShowTabs":     false,
		"showTabsInTitlebar": true,
		"useAcrylicInTabRow": true,
		"themes":             []any{hyprTheme},
		"schemes":            []any{wtScheme},
		"profiles": map[string]any{
			"defaults": map[string]any{
				"colorScheme":            wtScheme["name"],
				"font":                   map[string]any{"face": "FiraCode Nerd Font", "size": 11, "weight": "normal"},
				"backgroundImage":        filepath.Join(tmp, ".config", "agy-rice", "wallpapers", "jelly-ascii.gif"),
				"backgroundImageOpacity": 0.35,
			},
			"list": []any{
				map[string]any{"guid": "{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}", "name": "Git Bash"},
			},
		},
	}
	if err := state.WriteJSONAtomic(wtPath, ricedWt, 4); err != nil {
		t.Fatal(err)
	}

	aurora := mustTheme(t, "aurora")
	synced, reason, err := BackupAndUpdateWtSettings(aurora, filepath.Join(tmp, "aurora-ascii.gif"), 0.35, env)
	if err != nil || !synced || reason != "" {
		t.Fatalf("BackupAndUpdateWtSettings failed: synced=%v reason=%q err=%v", synced, reason, err)
	}

	if !RestoreWtSettings(env) {
		t.Fatal("RestoreWtSettings returned false")
	}

	raw, err := os.ReadFile(wtPath)
	if err != nil {
		t.Fatal(err)
	}
	var restored map[string]any
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"theme", "alwaysShowTabs", "showTabsInTitlebar", "useAcrylicInTabRow"} {
		if _, exists := restored[k]; exists {
			t.Fatalf("expected seeded restore to remove root key %q", k)
		}
	}
	if themes := restored["themes"].([]any); len(themes) != 0 {
		t.Fatalf("expected empty themes slice, got %+v", themes)
	}
	if schemes := restored["schemes"].([]any); len(schemes) != 0 {
		t.Fatalf("expected empty schemes slice, got %+v", schemes)
	}
	profiles := restored["profiles"].(map[string]any)
	if defaults := profiles["defaults"].(map[string]any); len(defaults) != 0 {
		t.Fatalf("expected empty profiles.defaults, got %+v", defaults)
	}
	if !reflect.DeepEqual(profiles["list"], preRiceWt["profiles"].(map[string]any)["list"]) {
		t.Fatalf("profiles.list mutated after seeded restore")
	}
}

func TestZeroOpacityAndEmptyGifPathAndMissingWT(t *testing.T) {
	tmp, wtPath, env := makeTempWtEnv(t)
	jelly := mustTheme(t, "jelly")

	// Missing WT settings.json -> wt-missing
	synced, reason, err := BackupAndUpdateWtSettings(jelly, "", 0.35, env)
	if err != nil || synced || reason != "wt-missing" {
		t.Fatalf("expected wt-missing, got synced=%v reason=%q err=%v", synced, reason, err)
	}
	if RestoreWtSettings(env) {
		t.Fatal("expected RestoreWtSettings to return false when WT settings missing")
	}

	// Invalid JSON -> wt-invalid-json
	if err := os.MkdirAll(filepath.Dir(wtPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wtPath, []byte("{invalid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	synced, reason, err = BackupAndUpdateWtSettings(jelly, "", 0.35, env)
	if err != nil || synced || reason != "wt-invalid-json" {
		t.Fatalf("expected wt-invalid-json, got synced=%v reason=%q err=%v", synced, reason, err)
	}

	// Valid WT settings with empty gifPath -> backgroundImage: null, backgroundImageOpacity: 0
	baseWt := map[string]any{"profiles": map[string]any{"defaults": map[string]any{}, "list": []any{}}}
	if err := state.WriteJSONAtomic(wtPath, baseWt, 4); err != nil {
		t.Fatal(err)
	}
	synced, reason, err = BackupAndUpdateWtSettings(jelly, "", 0.35, env)
	if err != nil || !synced || reason != "" {
		t.Fatalf("empty gifPath sync failed: synced=%v reason=%q err=%v", synced, reason, err)
	}
	raw, _ := os.ReadFile(wtPath)
	var wtData map[string]any
	_ = json.Unmarshal(raw, &wtData)
	defaults := wtData["profiles"].(map[string]any)["defaults"].(map[string]any)
	if wtData["theme"] != "AGY Hyprland" || defaults["colorScheme"] != "AGY "+jelly.Name {
		t.Fatalf("expected theme & scheme synced even without gifPath: %+v", wtData)
	}
	if defaults["backgroundImage"] != nil || defaults["backgroundImageOpacity"] != float64(0) {
		t.Fatalf("expected backgroundImage=nil and opacity=0 for empty gifPath, got bg=%v op=%v",
			defaults["backgroundImage"], defaults["backgroundImageOpacity"])
	}

	// Valid gifPath with bgOpacity: 0 -> backgroundImage: null, backgroundImageOpacity: 0
	synced, reason, err = BackupAndUpdateWtSettings(jelly, filepath.Join(tmp, "jelly.gif"), 0, env)
	if err != nil || !synced || reason != "" {
		t.Fatalf("bgOpacity=0 sync failed: synced=%v reason=%q err=%v", synced, reason, err)
	}
	raw, _ = os.ReadFile(wtPath)
	_ = json.Unmarshal(raw, &wtData)
	defaults = wtData["profiles"].(map[string]any)["defaults"].(map[string]any)
	if defaults["backgroundImage"] != nil || defaults["backgroundImageOpacity"] != float64(0) {
		t.Fatalf("expected backgroundImage=nil and opacity=0 for bgOpacity=0, got bg=%v op=%v",
			defaults["backgroundImage"], defaults["backgroundImageOpacity"])
	}
}
