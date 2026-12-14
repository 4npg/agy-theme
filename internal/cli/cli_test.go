package cli

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/render"
	"github.com/agy/agy-theme/internal/state"
)

func mustCatalogTheme(t *testing.T, id string) catalog.Theme {
	t.Helper()
	th := catalog.GetTheme(id)
	if th == nil {
		t.Fatalf("missing theme %q", id)
	}
	return *th
}

func makeTempCliEnv(t *testing.T, initialSettings map[string]any, initialWt map[string]any) (string, state.ConfigPaths, string, string, state.Env) {
	t.Helper()
	tmp := t.TempDir()
	wtPath := filepath.Join(tmp, "wt", "settings.json")
	ttyPath := filepath.Join(tmp, "mock-tty")
	env := state.Env{
		"HOME":                 tmp,
		"USERPROFILE":          tmp,
		"GEMINI_HOME":          filepath.Join(tmp, ".gemini"),
		"AGY_WT_SETTINGS_PATH": wtPath,
		"AGY_SKIP_GIF_RENDER":  "1",
	}
	paths := state.GetConfigPaths(env)
	if initialSettings != nil {
		if err := state.WriteJSONAtomic(paths.SettingsPath, initialSettings, 2); err != nil {
			t.Fatal(err)
		}
	}
	if initialWt != nil {
		if err := state.WriteJSONAtomic(wtPath, initialWt, 4); err != nil {
			t.Fatal(err)
		}
	}
	return tmp, paths, wtPath, ttyPath, env
}

func readJSONMapTest(t *testing.T, path string) map[string]any {
	t.Helper()
	m, err := state.ReadJSONMap(path)
	if err != nil {
		t.Fatalf("ReadJSONMap(%q) failed: %v", path, err)
	}
	return m
}

func TestBuildCommandsQuotingAndPaths(t *testing.T) {
	sl, tt := BuildCommands(`C:\plugins\agy-theme`)
	if runtime.GOOS == "windows" {
		wantSL := `C:\plugins\agy-theme\bin\agy-theme.exe statusline`
		wantTT := `C:\plugins\agy-theme\bin\agy-theme.exe title`
		if sl != wantSL || tt != wantTT {
			t.Fatalf("got (%q, %q), want (%q, %q)", sl, tt, wantSL, wantTT)
		}
	}

	slSpace, ttSpace := BuildCommands(`C:\My Plugins\agy theme`)
	if !strings.HasPrefix(slSpace, `"`) || !strings.HasSuffix(slSpace, `" statusline`) {
		t.Fatalf("expected quoted statusline command for spaced path, got %q", slSpace)
	}
	if !strings.HasPrefix(ttSpace, `"`) || !strings.HasSuffix(ttSpace, `" title`) {
		t.Fatalf("expected quoted title command for spaced path, got %q", ttSpace)
	}
}

func TestRunThemeCommandDarkLightContrastWtSyncAndPreservation(t *testing.T) {
	_, paths, wtPath, ttyPath, env := makeTempCliEnv(
		t,
		map[string]any{
			"model":         "Gemini 4 Hydrogen (High)",
			"altScreenMode": "default",
			"colorScheme":   "dark",
		},
		map[string]any{
			"theme": "system",
			"profiles": map[string]any{
				"defaults": map[string]any{"font": map[string]any{"face": "Consolas"}},
				"list":     []any{map[string]any{"name": "PowerShell"}},
			},
			"schemes": []any{},
		},
	)
	pluginRoot := filepath.Join(t.TempDir(), "plugin")

	res := RunThemeCommand([]string{"jelly"}, Options{Env: env, PluginRoot: pluginRoot, TtyPath: ttyPath})
	if res.ExitCode != 0 {
		t.Fatalf("jelly failed: exit=%d out=%q", res.ExitCode, res.Output)
	}
	if !strings.Contains(res.Output, "Jellyfish") {
		t.Fatalf("unexpected output: %q", res.Output)
	}

	st := state.LoadState(env)
	if !st.Enabled || st.Theme != "jelly" || st.Backdrop || st.BannerRows != 0 || st.BgOpacity != 0.35 {
		t.Fatalf("unexpected state after jelly: %+v", st)
	}

	settings := readJSONMapTest(t, paths.SettingsPath)
	if settings["colorScheme"] != "terminal" {
		t.Fatalf("colorScheme with WT synced = %v, want terminal", settings["colorScheme"])
	}
	if settings["altScreenMode"] != "default" {
		t.Fatalf("altScreenMode mutated: %v", settings["altScreenMode"])
	}
	slCfg := settings["statusLine"].(map[string]any)
	ttCfg := settings["title"].(map[string]any)
	wantSL, wantTT := BuildCommands(pluginRoot)
	if slCfg["command"] != wantSL || ttCfg["command"] != wantTT {
		t.Fatalf("statusLine/title commands = (%v, %v), want (%q, %q)", slCfg["command"], ttCfg["command"], wantSL, wantTT)
	}
	if _, err := os.Stat(ttyPath); !os.IsNotExist(err) {
		t.Fatalf("expected no TTY write when backdrop=false")
	}

	wt := readJSONMapTest(t, wtPath)
	if wt["theme"] != "AGY Hyprland" {
		t.Fatalf("wt.theme = %v, want AGY Hyprland", wt["theme"])
	}
	profiles := wt["profiles"].(map[string]any)
	defaults := profiles["defaults"].(map[string]any)
	if defaults["colorScheme"] != "AGY Jellyfish" {
		t.Fatalf("wt colorScheme = %v", defaults["colorScheme"])
	}
	wantList := []any{map[string]any{"name": "PowerShell"}}
	if !reflect.DeepEqual(profiles["list"], wantList) {
		t.Fatalf("wt profiles.list mutated: %#v", profiles["list"])
	}

	// Light scene with WT synced -> AGY colorScheme: light
	lightRes := RunThemeCommand([]string{"boats"}, Options{Env: env, PluginRoot: pluginRoot, TtyPath: ttyPath})
	if lightRes.ExitCode != 0 {
		t.Fatalf("boats failed: %v", lightRes.Output)
	}
	lightSettings := readJSONMapTest(t, paths.SettingsPath)
	if lightSettings["colorScheme"] != "light" {
		t.Fatalf("light colorScheme with WT synced = %v, want light", lightSettings["colorScheme"])
	}
	wtLight := readJSONMapTest(t, wtPath)
	if wtLight["profiles"].(map[string]any)["defaults"].(map[string]any)["colorScheme"] != "AGY Paper Boats" {
		t.Fatalf("unexpected light WT colorScheme")
	}
}

func TestRunThemeCommandWtAbsentFallback(t *testing.T) {
	_, paths, _, ttyPath, env := makeTempCliEnv(
		t,
		map[string]any{"colorScheme": "dark", "altScreenMode": "default"},
		nil, // WT absent
	)
	pluginRoot := t.TempDir()

	res := RunThemeCommand([]string{"jelly"}, Options{Env: env, PluginRoot: pluginRoot, TtyPath: ttyPath})
	if res.ExitCode != 0 {
		t.Fatalf("jelly failed: %v", res.Output)
	}
	settings := readJSONMapTest(t, paths.SettingsPath)
	if settings["colorScheme"] != "tokyo night" {
		t.Fatalf("fallback colorScheme when WT absent = %v, want tokyo night", settings["colorScheme"])
	}
}

func TestRunThemeCommandVimNullPreservationAndMigration(t *testing.T) {
	_, paths, _, ttyPath, env := makeTempCliEnv(
		t,
		map[string]any{
			"colorScheme":    "dark",
			"editorMode":     "vim",
			"vimInsertFirst": true,
		},
		nil,
	)
	pluginRoot := t.TempDir()

	// Legacy persisted enabled: false, vim: false must migrate to vim: nil and preserve editorMode: vim.
	if err := state.WriteJSONAtomic(paths.StatePath, map[string]any{"enabled": false, "vim": false}, 2); err != nil {
		t.Fatal(err)
	}

	if res := RunThemeCommand([]string{"jelly"}, Options{Env: env, PluginRoot: pluginRoot, TtyPath: ttyPath}); res.ExitCode != 0 {
		t.Fatalf("jelly failed: %v", res.Output)
	}
	settings := readJSONMapTest(t, paths.SettingsPath)
	if settings["editorMode"] != "vim" || settings["vimInsertFirst"] != true {
		t.Fatalf("expected existing editorMode=vim preserved, got editorMode=%v vimInsertFirst=%v",
			settings["editorMode"], settings["vimInsertFirst"])
	}

	// Explicit vim off overrides editorMode.
	if res := RunThemeCommand([]string{"vim", "off"}, Options{Env: env, PluginRoot: pluginRoot, TtyPath: ttyPath}); res.ExitCode != 0 {
		t.Fatalf("vim off failed: %v", res.Output)
	}
	settings = readJSONMapTest(t, paths.SettingsPath)
	if settings["editorMode"] != "default" || settings["vimInsertFirst"] != false {
		t.Fatalf("expected vim off to set default/false, got editorMode=%v vimInsertFirst=%v",
			settings["editorMode"], settings["vimInsertFirst"])
	}
}

func TestRunThemeCommandSubcommandsAndResync(t *testing.T) {
	_, paths, wtPath, ttyPath, env := makeTempCliEnv(
		t,
		map[string]any{"colorScheme": "terminal"},
		map[string]any{"theme": "system", "profiles": map[string]any{"defaults": map[string]any{}}, "schemes": []any{}},
	)
	pluginRoot := t.TempDir()

	// Pre-populate cached GIF so WT receives backgroundImage path even with AGY_SKIP_GIF_RENDER=1.
	if err := os.MkdirAll(paths.WallpapersDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cachedGif := filepath.Join(paths.WallpapersDir, "aurora-katakana.gif")
	if err := os.WriteFile(cachedGif, make([]byte, 1200), 0o644); err != nil {
		t.Fatal(err)
	}
	cachedStaticGif := filepath.Join(paths.WallpapersDir, "aurora-katakana-static.gif")
	if err := os.WriteFile(cachedStaticGif, make([]byte, 1200), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := Options{Env: env, PluginRoot: pluginRoot, TtyPath: ttyPath}
	if res := RunThemeCommand([]string{"aurora"}, opts); res.ExitCode != 0 {
		t.Fatalf("aurora failed: %v", res.Output)
	}

	// pause / play / animation
	if res := RunThemeCommand([]string{"animation", "off"}, opts); res.ExitCode != 0 || state.LoadState(env).Animated {
		t.Fatalf("animation off failed: %+v", res)
	}
	if res := RunThemeCommand([]string{"play"}, opts); res.ExitCode != 0 || !state.LoadState(env).Animated {
		t.Fatalf("play failed: %+v", res)
	}
	if res := RunThemeCommand([]string{"pause"}, opts); res.ExitCode != 0 || state.LoadState(env).Animated {
		t.Fatalf("pause failed: %+v", res)
	}
	// Verify glyphs katakana while paused re-syncs WT to static cached GIF.
	if res := RunThemeCommand([]string{"glyphs", "katakana"}, opts); res.ExitCode != 0 || state.LoadState(env).Glyphs != "katakana" {
		t.Fatalf("glyphs katakana failed: %+v", res)
	}
	wt := readJSONMapTest(t, wtPath)
	if bgImg := wt["profiles"].(map[string]any)["defaults"].(map[string]any)["backgroundImage"]; bgImg != cachedStaticGif {
		t.Fatalf("expected paused glyphs katakana to sync WT to %q, got %v", cachedStaticGif, bgImg)
	}
	// play re-syncs WT to animated cached GIF.
	if res := RunThemeCommand([]string{"play"}, opts); res.ExitCode != 0 {
		t.Fatalf("play failed: %v", res.Output)
	}
	wt = readJSONMapTest(t, wtPath)
	if bgImg := wt["profiles"].(map[string]any)["defaults"].(map[string]any)["backgroundImage"]; bgImg != cachedGif {
		t.Fatalf("expected play to sync WT to %q, got %v", cachedGif, bgImg)
	}

	// banner 4
	if res := RunThemeCommand([]string{"banner", "4"}, opts); res.ExitCode != 0 || state.LoadState(env).BannerRows != 4 {
		t.Fatalf("banner 4 failed: %+v", res)
	}

	// dual bg dispatch: 0.25, 0, transparent
	if res := RunThemeCommand([]string{"bg", "0.25"}, opts); res.ExitCode != 0 || state.LoadState(env).BgOpacity != 0.25 {
		t.Fatalf("bg 0.25 failed: %+v", res)
	}
	wt = readJSONMapTest(t, wtPath)
	defaults := wt["profiles"].(map[string]any)["defaults"].(map[string]any)
	if defaults["backgroundImage"] != cachedGif || defaults["backgroundImageOpacity"] != json.Number("0.25") {
		t.Fatalf("expected bg 0.25 in WT, got img=%v op=%#v", defaults["backgroundImage"], defaults["backgroundImageOpacity"])
	}

	if res := RunThemeCommand([]string{"bg", "0"}, opts); res.ExitCode != 0 || state.LoadState(env).BgOpacity != 0 {
		t.Fatalf("bg 0 failed: %+v", res)
	}
	wt = readJSONMapTest(t, wtPath)
	defaults = wt["profiles"].(map[string]any)["defaults"].(map[string]any)
	if defaults["backgroundImage"] != nil || defaults["backgroundImageOpacity"] != json.Number("0") {
		t.Fatalf("expected bg 0 to clear WT backgroundImage, got img=%v op=%#v", defaults["backgroundImage"], defaults["backgroundImageOpacity"])
	}

	if res := RunThemeCommand([]string{"bg", "transparent"}, opts); res.ExitCode != 0 || state.LoadState(env).BannerBg != "transparent" {
		t.Fatalf("bg transparent failed: %+v", res)
	}

	// pills, vim, colorscheme
	if res := RunThemeCommand([]string{"pills", "minimal"}, opts); res.ExitCode != 0 || state.LoadState(env).PillsStyle != "minimal" {
		t.Fatalf("pills minimal failed: %+v", res)
	}
	if res := RunThemeCommand([]string{"vim", "on"}, opts); res.ExitCode != 0 {
		t.Fatalf("vim on failed: %+v", res)
	}
	settings := readJSONMapTest(t, paths.SettingsPath)
	if settings["editorMode"] != "vim" || settings["vimInsertFirst"] != true {
		t.Fatalf("expected vim on in settings: %+v", settings)
	}

	if res := RunThemeCommand([]string{"colorscheme", "agy"}, opts); res.ExitCode != 0 {
		t.Fatalf("colorscheme agy failed: %+v", res)
	}
	settings = readJSONMapTest(t, paths.SettingsPath)
	if settings["colorScheme"] != "tokyo night" {
		t.Fatalf("colorscheme agy -> %v, want tokyo night", settings["colorScheme"])
	}
	if res := RunThemeCommand([]string{"colorscheme", "terminal"}, opts); res.ExitCode != 0 {
		t.Fatalf("colorscheme terminal failed: %+v", res)
	}
	settings = readJSONMapTest(t, paths.SettingsPath)
	if settings["colorScheme"] != "terminal" {
		t.Fatalf("colorscheme terminal -> %v, want terminal", settings["colorScheme"])
	}
}

func TestRunThemeCommandBackdropAndOffRestore(t *testing.T) {
	_, paths, wtPath, ttyPath, env := makeTempCliEnv(
		t,
		map[string]any{"colorScheme": "dark", "model": "Gemini 4 Neon"},
		map[string]any{
			"theme":    "system",
			"profiles": map[string]any{"defaults": map[string]any{"font": map[string]any{"face": "Cascadia Mono"}}},
			"schemes":  []any{},
		},
	)
	opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

	RunThemeCommand([]string{"jelly"}, opts)
	if res := RunThemeCommand([]string{"backdrop", "on"}, opts); res.ExitCode != 0 {
		t.Fatalf("backdrop on failed: %v", res.Output)
	}
	settings := readJSONMapTest(t, paths.SettingsPath)
	if settings["colorScheme"] != "terminal" {
		t.Fatalf("expected terminal colorScheme when backdrop on, got %v", settings["colorScheme"])
	}
	ttyBytes, err := os.ReadFile(ttyPath)
	if err != nil || !strings.Contains(string(ttyBytes), "\x1b]11;") {
		t.Fatalf("expected OSC apply sequence written to tty, err=%v got=%q", err, string(ttyBytes))
	}

	if res := RunThemeCommand([]string{"backdrop", "off"}, opts); res.ExitCode != 0 {
		t.Fatalf("backdrop off failed: %v", res.Output)
	}
	ttyBytes, _ = os.ReadFile(ttyPath)
	if !strings.Contains(string(ttyBytes), "\x1b]111\x07") {
		t.Fatalf("expected OSC reset sequence on backdrop off, got %q", string(ttyBytes))
	}

	// Re-enable backdrop then turn off completely.
	RunThemeCommand([]string{"backdrop", "on"}, opts)
	offRes := RunThemeCommand([]string{"off"}, opts)
	if offRes.ExitCode != 0 {
		t.Fatalf("off failed: %v", offRes.Output)
	}
	if state.LoadState(env).Enabled {
		t.Fatalf("expected enabled=false after off")
	}

	settings = readJSONMapTest(t, paths.SettingsPath)
	if settings["colorScheme"] != "dark" {
		t.Fatalf("restored colorScheme = %v, want dark", settings["colorScheme"])
	}
	if _, ok := settings["statusLine"]; ok {
		t.Fatalf("expected statusLine removed after off")
	}
	if _, ok := settings["title"]; ok {
		t.Fatalf("expected title removed after off")
	}

	ttyBytes, _ = os.ReadFile(ttyPath)
	if !strings.HasSuffix(string(ttyBytes), "\x1b]110\x07\x1b]111\x07\x1b]112\x07") {
		t.Fatalf("expected OSC reset suffix on off, got %q", string(ttyBytes))
	}

	wt := readJSONMapTest(t, wtPath)
	if wt["theme"] != "system" {
		t.Fatalf("restored wt.theme = %v, want system", wt["theme"])
	}
	font := wt["profiles"].(map[string]any)["defaults"].(map[string]any)["font"].(map[string]any)
	if font["face"] != "Cascadia Mono" {
		t.Fatalf("restored font = %v", font)
	}
}

func TestRunThemeCommandRandomAndValidationAndListStatus(t *testing.T) {
	_, _, _, ttyPath, env := makeTempCliEnv(t, map[string]any{"colorScheme": "dark"}, nil)
	opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

	// Random never repeats current theme across consecutive calls.
	for _, scope := range []string{"", "light", "all"} {
		prev := state.LoadState(env).Theme
		args := []string{"random"}
		if scope != "" {
			args = append(args, scope)
		}
		res := RunThemeCommand(args, opts)
		if res.ExitCode != 0 {
			t.Fatalf("random %q failed: %v", scope, res.Output)
		}
		cur := state.LoadState(env).Theme
		if cur == prev {
			t.Fatalf("random %q picked same theme %q", scope, cur)
		}
	}

	// list & status
	listRes := RunThemeCommand([]string{"list"}, opts)
	if listRes.ExitCode != 0 || !strings.Contains(listRes.Output, "Dark (30):") || !strings.Contains(listRes.Output, "Light (23):") {
		t.Fatalf("unexpected list output: %q", listRes.Output)
	}
	statusRes := RunThemeCommand([]string{"status"}, opts)
	if statusRes.ExitCode != 0 || !strings.Contains(statusRes.Output, "bgOpacity:") || !strings.Contains(statusRes.Output, "vim:") {
		t.Fatalf("unexpected status output: %q", statusRes.Output)
	}

	// Invalid arg checks
	for _, bad := range [][]string{
		{"unknown_xyz"},
		{"animation", "maybe"},
		{"glyphs", "emoji"},
		{"banner", "9"},
		{"bg", "1.5"},
		{"opacity", "transparent"},
		{"banner-bg", "0.5"},
		{"pills", "huge"},
		{"colorscheme", "invalid"},
		{"vim", "maybe"},
		{"backdrop", "maybe"},
		{"prewarm", "invalid"},
	} {
		res := RunThemeCommand(bad, opts)
		if res.ExitCode != 1 || res.Output == "" {
			t.Errorf("expected ExitCode 1 with message for %v, got %+v", bad, res)
		}
	}
}

func TestRunThemeCommandPrewarmSkipAndRealCache(t *testing.T) {
	_, paths, _, ttyPath, env := makeTempCliEnv(t, nil, nil)
	opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

	// With AGY_SKIP_GIF_RENDER=1, prewarm honors skip and reports cleanly.
	allSkipRes := RunThemeCommand([]string{"prewarm"}, opts)
	if allSkipRes.ExitCode != 0 || !strings.Contains(allSkipRes.Output, "53 scenes") || !strings.Contains(allSkipRes.Output, "53 skipped") {
		t.Fatalf("prewarm default all with skip failed: %+v", allSkipRes)
	}
	skipRes := RunThemeCommand([]string{"prewarm", "light"}, opts)
	if skipRes.ExitCode != 0 {
		t.Fatalf("prewarm light with skip failed: %+v", skipRes)
	}
	if !strings.Contains(skipRes.Output, "23") || !strings.Contains(skipRes.Output, "skipped") {
		t.Fatalf("expected summary with 23 skipped scenes, got %q", skipRes.Output)
	}

	// Real prewarm into temp wallpapersDir for a tiny subset check: seed 52 cached files and render 1 real GIF ("boats")
	// to verify concurrent pool + real GIF output without waiting on 53 full encodes.
	envNoSkip := state.Env{
		"HOME":        env["HOME"],
		"USERPROFILE": env["USERPROFILE"],
		"GEMINI_HOME": env["GEMINI_HOME"],
	}
	if _, err := state.SaveState(func(s *state.State) {
		s.Animated = false
		s.Glyphs = "ascii"
	}, envNoSkip); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.WallpapersDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Call EnsureWallpaperGif directly for one static scene? Better: prewarm "light" with 22 dummy cached files
	// so only "boats-ascii-static.gif" renders for real!
	lightThemes := 0
	for _, entry := range []string{
		"clouds", "sakura", "snow", "meadow", "bamboo", "tide", "autumn", "alpine", "inkwash", "glacier",
		"balloons", "reef", "popart", "cranes", "tea", "oasis", "lavender", "windmills", "island", "opart", "zen", "winter",
	} {
		lightThemes++
		p := filepath.Join(paths.WallpapersDir, entry+"-ascii-static.gif")
		if err := os.WriteFile(p, make([]byte, 1200), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if lightThemes != 22 {
		t.Fatalf("unexpected fixture count %d", lightThemes)
	}

	realRes := RunThemeCommand([]string{"prewarm", "light"}, Options{Env: envNoSkip, PluginRoot: opts.PluginRoot, TtyPath: ttyPath})
	if realRes.ExitCode != 0 {
		t.Fatalf("real prewarm light failed: %+v", realRes)
	}
	if !strings.Contains(realRes.Output, "1 rendered") || !strings.Contains(realRes.Output, "22 cached") {
		t.Fatalf("expected 1 rendered and 22 cached in output, got %q", realRes.Output)
	}
	boatsGif := filepath.Join(paths.WallpapersDir, "boats-ascii-static.gif")
	info, err := os.Stat(boatsGif)
	if err != nil || info.Size() <= 1000 {
		t.Fatalf("expected real rendered boats-ascii-static.gif > 1000 bytes, err=%v info=%v", err, info)
	}

	// Verify render.EnsureWallpaperGif hits cache immediately on boats now.
	_, cached, err := render.EnsureWallpaperGif(render.GifOptions{
		Theme:         mustCatalogTheme(t, "boats"),
		Glyphs:        "ascii",
		Animated:      false,
		WallpapersDir: paths.WallpapersDir,
		Env:           envNoSkip,
	})
	if err != nil || !cached {
		t.Fatalf("expected cache hit after prewarm, cached=%v err=%v", cached, err)
	}
}

func TestRunThemeCommandSyncErrorsAndWarnings(t *testing.T) {
	// (a) GIF render error preserves WT settings (does not clear backgroundImage) and surfaces ExitCode 1.
	t.Run("gif_error_preserves_wt_and_fails", func(t *testing.T) {
		tmp := t.TempDir()
		wtPath := filepath.Join(tmp, "wt", "settings.json")
		ttyPath := filepath.Join(tmp, "mock-tty")
		env := state.Env{
			"HOME":                 tmp,
			"USERPROFILE":          tmp,
			"GEMINI_HOME":          filepath.Join(tmp, ".gemini"),
			"AGY_WT_SETTINGS_PATH": wtPath,
			"AGY_SYNC_GIF_RENDER":  "1",
		}
		paths := state.GetConfigPaths(env)
		if _, err := state.SaveState(func(s *state.State) {
			s.Enabled = true
			s.Theme = "boats"
		}, env); err != nil {
			t.Fatal(err)
		}
		if err := state.WriteJSONAtomic(paths.SettingsPath, map[string]any{"colorScheme": "dark"}, 2); err != nil {
			t.Fatal(err)
		}
		initialWt := map[string]any{
			"theme": "system",
			"profiles": map[string]any{
				"defaults": map[string]any{
					"backgroundImage":        `C:\existing\wallpaper.gif`,
					"backgroundImageOpacity": 0.5,
				},
			},
		}
		if err := state.WriteJSONAtomic(wtPath, initialWt, 4); err != nil {
			t.Fatal(err)
		}
		// Make WallpapersDir a regular file so EnsureWallpaperGif MkdirAll fails deterministically.
		if err := os.MkdirAll(filepath.Dir(paths.WallpapersDir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(paths.WallpapersDir, []byte("blocker-file"), 0o644); err != nil {
			t.Fatal(err)
		}

		res := RunThemeCommand([]string{"jelly"}, Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath})
		if res.ExitCode != 1 {
			t.Fatalf("expected ExitCode 1 on GIF render failure, got %d (out=%q)", res.ExitCode, res.Output)
		}
		if strings.Contains(res.Output, "Switched to") {
			t.Fatalf("error response must not claim success: %q", res.Output)
		}

		wtAfter := readJSONMapTest(t, wtPath)
		defaults := wtAfter["profiles"].(map[string]any)["defaults"].(map[string]any)
		if defaults["backgroundImage"] != `C:\existing\wallpaper.gif` {
			t.Fatalf("WT backgroundImage was clobbered on GIF error: %v", defaults["backgroundImage"])
		}
		agyAfter := readJSONMapTest(t, paths.SettingsPath)
		if agyAfter["colorScheme"] != "dark" {
			t.Fatalf("AGY colorScheme mutated on sync error: %v", agyAfter["colorScheme"])
		}
		stAfter := state.LoadState(env)
		if stAfter.Theme != "boats" {
			t.Fatalf("state was mutated before sync succeeded: got theme %q, want %q", stAfter.Theme, "boats")
		}
	})

	// (b) wt-invalid-json surfaces warning note while falling back cleanly on AGY contrast.
	t.Run("wt_invalid_json_warns_and_falls_back", func(t *testing.T) {
		_, paths, wtPath, ttyPath, env := makeTempCliEnv(t, map[string]any{"colorScheme": "dark"}, nil)
		if err := os.MkdirAll(filepath.Dir(wtPath), 0o755); err != nil {
			t.Fatal(err)
		}
		malformedWt := "{not valid json"
		if err := os.WriteFile(wtPath, []byte(malformedWt), 0o644); err != nil {
			t.Fatal(err)
		}
		opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

		res := RunThemeCommand([]string{"jelly"}, opts)
		if res.ExitCode != 0 {
			t.Fatalf("expected ExitCode 0 on wt-invalid-json fallback, got %d (%q)", res.ExitCode, res.Output)
		}
		wantNote := "Note: Windows Terminal settings.json has invalid JSON and was left untouched."
		if !strings.Contains(res.Output, wantNote) {
			t.Fatalf("expected warning note %q in output, got %q", wantNote, res.Output)
		}
		if !strings.Contains(res.Output, "Switched to Jellyfish") {
			t.Fatalf("expected switch summary in output, got %q", res.Output)
		}

		agyAfter := readJSONMapTest(t, paths.SettingsPath)
		if agyAfter["colorScheme"] != "tokyo night" {
			t.Fatalf("expected AGY fallback contrast 'tokyo night', got %v", agyAfter["colorScheme"])
		}
		wtRaw, err := os.ReadFile(wtPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(wtRaw) != malformedWt {
			t.Fatalf("invalid WT settings.json was modified: got %q, want %q", string(wtRaw), malformedWt)
		}

		// Subcommand resync also surfaces the WT invalid JSON warning.
		subRes := RunThemeCommand([]string{"glyphs", "braille"}, opts)
		if subRes.ExitCode != 0 || !strings.Contains(subRes.Output, wantNote) {
			t.Fatalf("expected subcommand resync to surface WT warning note, got %+v", subRes)
		}
	})

	// (c) wt-missing degrades cleanly with ExitCode 0 and no warning note.
	t.Run("wt_missing_degrades_cleanly", func(t *testing.T) {
		_, paths, _, ttyPath, env := makeTempCliEnv(t, map[string]any{"colorScheme": "dark"}, nil)
		res := RunThemeCommand([]string{"jelly"}, Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath})
		if res.ExitCode != 0 {
			t.Fatalf("expected ExitCode 0 when WT missing, got %d (%q)", res.ExitCode, res.Output)
		}
		if strings.Contains(res.Output, "Note:") {
			t.Fatalf("did not expect warning note when WT absent, got %q", res.Output)
		}
		agyAfter := readJSONMapTest(t, paths.SettingsPath)
		if agyAfter["colorScheme"] != "tokyo night" {
			t.Fatalf("expected AGY colorScheme 'tokyo night' when WT missing, got %v", agyAfter["colorScheme"])
		}
	})
}

func TestRunThemeCommandNegativeZeroBgNormalized(t *testing.T) {
	_, paths, wtPath, ttyPath, env := makeTempCliEnv(
		t,
		map[string]any{"colorScheme": "dark"},
		map[string]any{"theme": "system", "profiles": map[string]any{"defaults": map[string]any{}}, "schemes": []any{}},
	)
	opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

	if res := RunThemeCommand([]string{"jelly"}, opts); res.ExitCode != 0 {
		t.Fatalf("jelly failed: %v", res.Output)
	}

	res := RunThemeCommand([]string{"bg", "-0"}, opts)
	if res.ExitCode != 0 {
		t.Fatalf("bg -0 failed: %+v", res)
	}
	if strings.Contains(res.Output, "-0") || res.Output != "Wallpaper opacity set to 0." {
		t.Fatalf("expected normalized 'Wallpaper opacity set to 0.', got %q", res.Output)
	}

	st := state.LoadState(env)
	if st.BgOpacity != 0 || math.Signbit(st.BgOpacity) {
		t.Fatalf("expected +0.0 BgOpacity, got %v (signbit=%v)", st.BgOpacity, math.Signbit(st.BgOpacity))
	}

	rawState, err := os.ReadFile(paths.StatePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawState), "-0") {
		t.Fatalf("state file contains -0:\n%s", string(rawState))
	}

	wt := readJSONMapTest(t, wtPath)
	defaults := wt["profiles"].(map[string]any)["defaults"].(map[string]any)
	if defaults["backgroundImageOpacity"] != json.Number("0") {
		t.Fatalf("expected WT backgroundImageOpacity 0, got %#v", defaults["backgroundImageOpacity"])
	}
}

func TestRunThemeCommandOffRestoreFailurePreservesState(t *testing.T) {
	t.Run("agy_corrupt_preserves_state_and_recovers", func(t *testing.T) {
		_, paths, _, ttyPath, env := makeTempCliEnv(
			t,
			map[string]any{"colorScheme": "dark"},
			map[string]any{"theme": "system", "profiles": map[string]any{"defaults": map[string]any{}}, "schemes": []any{}},
		)
		opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}
		if res := RunThemeCommand([]string{"jelly"}, opts); res.ExitCode != 0 {
			t.Fatalf("jelly enable failed: %+v", res)
		}

		if err := os.WriteFile(paths.SettingsPath, []byte("{corrupt agy"), 0o644); err != nil {
			t.Fatal(err)
		}
		res := RunThemeCommand([]string{"off"}, opts)
		if res.ExitCode != 1 {
			t.Fatalf("expected ExitCode 1 when AGY restore fails, got %d (%q)", res.ExitCode, res.Output)
		}
		if !state.LoadState(env).Enabled {
			t.Fatalf("expected state.Enabled to remain true when AGY restore fails")
		}
		if _, err := os.Stat(paths.BackupPath); err != nil {
			t.Fatalf("expected AGY backup to remain intact on restore failure: %v", err)
		}

		if err := state.WriteJSONAtomic(paths.SettingsPath, map[string]any{"colorScheme": "terminal"}, 2); err != nil {
			t.Fatal(err)
		}
		res = RunThemeCommand([]string{"off"}, opts)
		if res.ExitCode != 0 {
			t.Fatalf("expected off to succeed after repairing AGY JSON, got %+v", res)
		}
		if state.LoadState(env).Enabled {
			t.Fatalf("expected state.Enabled to become false after successful restore")
		}
	})

	t.Run("wt_corrupt_preserves_state_and_recovers", func(t *testing.T) {
		_, paths, wtPath, ttyPath, env := makeTempCliEnv(
			t,
			map[string]any{"colorScheme": "dark"},
			map[string]any{"theme": "system", "profiles": map[string]any{"defaults": map[string]any{}}, "schemes": []any{}},
		)
		opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}
		if res := RunThemeCommand([]string{"jelly"}, opts); res.ExitCode != 0 {
			t.Fatalf("jelly enable failed: %+v", res)
		}

		if err := os.WriteFile(wtPath, []byte("{corrupt wt"), 0o644); err != nil {
			t.Fatal(err)
		}
		res := RunThemeCommand([]string{"off"}, opts)
		if res.ExitCode != 1 {
			t.Fatalf("expected ExitCode 1 when WT restore fails, got %d (%q)", res.ExitCode, res.Output)
		}
		if !state.LoadState(env).Enabled {
			t.Fatalf("expected state.Enabled to remain true when WT restore fails")
		}
		if _, err := os.Stat(paths.WtBackupPath); err != nil {
			t.Fatalf("expected WT backup to remain intact on restore failure: %v", err)
		}

		if err := state.WriteJSONAtomic(wtPath, map[string]any{"theme": "AGY Hyprland", "profiles": map[string]any{"defaults": map[string]any{}}}, 4); err != nil {
			t.Fatal(err)
		}
		res = RunThemeCommand([]string{"off"}, opts)
		if res.ExitCode != 0 {
			t.Fatalf("expected off to succeed after repairing WT JSON, got %+v", res)
		}
		if state.LoadState(env).Enabled {
			t.Fatalf("expected state.Enabled to become false after successful restore")
		}
	})

	t.Run("already_disabled_with_corrupt_restore_stays_disabled", func(t *testing.T) {
		_, paths, _, ttyPath, env := makeTempCliEnv(
			t,
			map[string]any{"colorScheme": "dark"},
			nil,
		)
		opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}
		if res := RunThemeCommand([]string{"jelly"}, opts); res.ExitCode != 0 {
			t.Fatalf("jelly enable failed: %+v", res)
		}
		if _, err := state.SaveState(func(s *state.State) { s.Enabled = false }, env); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(paths.SettingsPath, []byte("{corrupt agy"), 0o644); err != nil {
			t.Fatal(err)
		}
		res := RunThemeCommand([]string{"off"}, opts)
		if res.ExitCode != 1 {
			t.Fatalf("expected ExitCode 1, got %+v", res)
		}
		if state.LoadState(env).Enabled {
			t.Fatalf("off failure must preserve Enabled=false, not flip it to true")
		}
	})
}

func TestRunThemeCommandSyncWtWriteErrorPreservesState(t *testing.T) {
	_, _, wtPath, ttyPath, env := makeTempCliEnv(
		t,
		map[string]any{"colorScheme": "dark"},
		map[string]any{"theme": "system", "profiles": map[string]any{"defaults": map[string]any{}}, "schemes": []any{}},
	)
	opts := Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

	if res := RunThemeCommand([]string{"jelly"}, opts); res.ExitCode != 0 {
		t.Fatalf("initial jelly failed: %+v", res)
	}

	// Make WT settings.json read-only so WriteJSONAtomic(wtPath) fails with wtErr != nil while state file remains writable.
	if err := os.Chmod(wtPath, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wtPath, 0o644) })

	res := RunThemeCommand([]string{"boats"}, opts)
	if res.ExitCode != 1 {
		t.Fatalf("expected ExitCode 1 when WT write fails, got %d (%q)", res.ExitCode, res.Output)
	}
	if got := state.LoadState(env).Theme; got != "jelly" {
		t.Fatalf("expected state to stay on jelly after WT write failure, got %q", got)
	}
}

func TestRunThemeCommandAsyncRenderAndStaleGuard(t *testing.T) {
	tmp := t.TempDir()
	wtPath := filepath.Join(tmp, "wt", "settings.json")
	ttyPath := filepath.Join(tmp, "mock-tty")
	env := state.Env{
		"HOME":                 tmp,
		"USERPROFILE":          tmp,
		"GEMINI_HOME":          filepath.Join(tmp, ".gemini"),
		"AGY_WT_SETTINGS_PATH": wtPath,
	}
	paths := state.GetConfigPaths(env)
	if err := state.WriteJSONAtomic(paths.SettingsPath, map[string]any{"colorScheme": "dark"}, 2); err != nil {
		t.Fatal(err)
	}
	if err := state.WriteJSONAtomic(wtPath, map[string]any{
		"theme":    "system",
		"profiles": map[string]any{"defaults": map[string]any{}},
		"schemes":  []any{},
	}, 4); err != nil {
		t.Fatal(err)
	}
	if _, err := state.SaveState(func(s *state.State) {
		s.Animated = false
	}, env); err != nil {
		t.Fatal(err)
	}

	var spawnedTheme, spawnedGlyphs string
	var spawnedAnimated bool
	var stateThemeAtSpawn string
	spawnCount := 0

	opts := Options{
		Env:        env,
		PluginRoot: t.TempDir(),
		TtyPath:    ttyPath,
		AsyncRenderFunc: func(themeID, glyphs string, animated bool, e state.Env) error {
			spawnCount++
			spawnedTheme = themeID
			spawnedGlyphs = glyphs
			spawnedAnimated = animated
			stateThemeAtSpawn = state.LoadState(e).Theme
			return nil
		},
	}

	res := RunThemeCommand([]string{"boats"}, opts)
	if res.ExitCode != 0 {
		t.Fatalf("cold async switch failed: %+v", res)
	}
	if spawnCount != 1 || spawnedTheme != "boats" || spawnedGlyphs != "ascii" || spawnedAnimated {
		t.Fatalf("unexpected async spawn call: count=%d theme=%q glyphs=%q anim=%v", spawnCount, spawnedTheme, spawnedGlyphs, spawnedAnimated)
	}
	if stateThemeAtSpawn != "boats" {
		t.Fatalf("state must be saved BEFORE AsyncRenderFunc runs; saw theme %q", stateThemeAtSpawn)
	}
	wtBefore := readJSONMapTest(t, wtPath)
	defBefore := wtBefore["profiles"].(map[string]any)["defaults"].(map[string]any)
	if defBefore["colorScheme"] != "AGY Paper Boats" {
		t.Fatalf("expected immediate WT colorScheme 'AGY Paper Boats', got %v", defBefore["colorScheme"])
	}
	if defBefore["backgroundImage"] != nil {
		t.Fatalf("expected immediate WT backgroundImage nil before async render, got %v", defBefore["backgroundImage"])
	}

	// Run background worker while state matches -> renders GIF and patches WT backgroundImage.
	if code := RunRenderBackground([]string{"boats", "ascii", "false"}, opts); code != 0 {
		t.Fatalf("RunRenderBackground failed with exit code %d", code)
	}
	wtAfter := readJSONMapTest(t, wtPath)
	defAfter := wtAfter["profiles"].(map[string]any)["defaults"].(map[string]any)
	wantGif := filepath.Join(paths.WallpapersDir, "boats-ascii-static.gif")
	if defAfter["backgroundImage"] != wantGif {
		t.Fatalf("expected WT backgroundImage %q after _render-bg, got %v", wantGif, defAfter["backgroundImage"])
	}

	// Switch to sakura, clear WT backgroundImage, then run stale boats worker -> must NOT overwrite WT!
	if res := RunThemeCommand([]string{"sakura"}, opts); res.ExitCode != 0 {
		t.Fatalf("sakura switch failed: %+v", res)
	}
	if code := RunRenderBackground([]string{"boats", "ascii", "false"}, opts); code != 0 {
		t.Fatalf("stale RunRenderBackground returned %d", code)
	}
	wtStale := readJSONMapTest(t, wtPath)
	defStale := wtStale["profiles"].(map[string]any)["defaults"].(map[string]any)
	if defStale["colorScheme"] != "AGY Sakura" {
		t.Fatalf("stale worker overwrote colorScheme: got %v", defStale["colorScheme"])
	}
	if defStale["backgroundImage"] != nil {
		t.Fatalf("stale worker overwrote backgroundImage: got %v", defStale["backgroundImage"])
	}
}

func TestRunThemeCommandPickNonTTYHint(t *testing.T) {
	_, _, _, ttyPath, env := makeTempCliEnv(t, map[string]any{"colorScheme": "dark"}, nil)
	pluginRoot := t.TempDir()
	res := RunThemeCommand([]string{"pick"}, Options{Env: env, PluginRoot: pluginRoot, TtyPath: ttyPath})
	if res.ExitCode != 0 {
		t.Fatalf("expected ExitCode 0 for non-TTY pick hint, got %d (%q)", res.ExitCode, res.Output)
	}
	wantBin := ResolveBinaryPath(pluginRoot)
	if !strings.Contains(res.Output, wantBin) || !strings.Contains(res.Output, "pick") {
		t.Fatalf("expected non-TTY pick hint to contain %q and 'pick', got %q", wantBin, res.Output)
	}
}
