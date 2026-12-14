package cli

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unicode"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/osc"
	"github.com/agy/agy-theme/internal/render"
	"github.com/agy/agy-theme/internal/state"
	"github.com/agy/agy-theme/internal/wt"
)

var (
	validGlyphs = []string{"ascii", "braille", "blocks", "katakana"}
	validPills  = []string{"pills", "minimal", "off"}
)

// Options configures environment, plugin root, TTY target, async render override, and deterministic clock overrides.
type Options struct {
	Env             state.Env
	PluginRoot      string
	TtyPath         string
	NowMs           int64
	AsyncRenderFunc func(themeID, glyphs string, animated bool, env state.Env) error
}

// CommandResult captures CLI exit code, user-facing output text, and any emitted OSC sequence.
type CommandResult struct {
	ExitCode    int
	Output      string
	OscSequence string
}

func quoteIfNeeded(p string) string {
	for _, r := range p {
		if unicode.IsSpace(r) {
			return `"` + p + `"`
		}
	}
	return p
}

// ResolveBinaryPath returns the plugin's agy-theme executable path for pluginRoot.
func ResolveBinaryPath(pluginRoot string) string {
	binPath := filepath.Join(pluginRoot, "bin", "agy-theme.exe")
	if runtime.GOOS != "windows" {
		if _, err := os.Stat(binPath); err != nil {
			binPath = filepath.Join(pluginRoot, "bin", "agy-theme")
		}
	}
	return binPath
}

// BuildCommands returns the AGY settings.json statusLine.command and title.command strings for pluginRoot.
func BuildCommands(pluginRoot string) (statusLineCmd, titleCmd string) {
	quoted := quoteIfNeeded(ResolveBinaryPath(pluginRoot))
	return fmt.Sprintf("%s statusline", quoted), fmt.Sprintf("%s title", quoted)
}

func envMapToSlice(env state.Env) []string {
	if len(env) == 0 {
		return os.Environ()
	}
	out := make([]string, 0, len(env))
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

func resolveThemeOrJelly(id string) catalog.Theme {
	if th := catalog.GetTheme(id); th != nil {
		return *th
	}
	if th := catalog.GetTheme("jelly"); th != nil {
		return *th
	}
	return catalog.Theme{}
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func themePolarity(light bool) string {
	if light {
		return "light"
	}
	return "dark"
}

func applyAgySettingsForState(st state.State, pluginRoot string, env state.Env, wtSynced bool) error {
	theme := resolveThemeOrJelly(st.Theme)
	statusLineCmd, titleCmd := BuildCommands(pluginRoot)

	var scheme string
	switch {
	case st.Backdrop || st.ColorschemeMode == "terminal":
		scheme = "terminal"
	case st.ColorschemeMode == "agy":
		scheme = catalog.MapAgyColorScheme(theme)
	default:
		if wtSynced {
			if theme.Light {
				scheme = "light"
			} else {
				scheme = "terminal"
			}
		} else {
			scheme = catalog.MapAgyColorScheme(theme)
		}
	}

	return state.BackupAndUpdateAgySettings(func(cfg map[string]any) {
		cfg["colorScheme"] = scheme
		cfg["statusLine"] = map[string]any{
			"type":               "command",
			"command":            statusLineCmd,
			"enabled":            true,
			"padding":            0,
			"stack_with_default": false,
		}
		cfg["title"] = map[string]any{
			"type":    "command",
			"command": titleCmd,
			"enabled": true,
		}
		if st.Vim != nil {
			if *st.Vim {
				cfg["editorMode"] = "vim"
				cfg["vimInsertFirst"] = true
			} else {
				cfg["editorMode"] = "default"
				cfg["vimInsertFirst"] = false
			}
		}
	}, env)
}

func appendWarning(msg, warning string) string {
	if warning == "" {
		return msg
	}
	return msg + "\n" + warning
}

func syncThemeAndTerminal(st state.State, pluginRoot string, opts Options, env state.Env) (string, bool, bool, error) {
	theme := resolveThemeOrJelly(st.Theme)
	paths := state.GetConfigPaths(env)

	var gifPath string
	needAsync := false
	if st.BgOpacity > 0 {
		gifOpts := render.GifOptions{
			Theme:         theme,
			Glyphs:        st.Glyphs,
			Animated:      st.Animated,
			WallpapersDir: paths.WallpapersDir,
			Env:           env,
		}
		if cachedPath, ok := render.CachedWallpaperGif(gifOpts); ok {
			gifPath = cachedPath
		} else if env.Get("AGY_SKIP_GIF_RENDER") == "1" {
			gifPath = ""
		} else if env.Get("AGY_SYNC_GIF_RENDER") == "1" || (testing.Testing() && opts.AsyncRenderFunc == nil) {
			var gifErr error
			gifPath, _, gifErr = render.EnsureWallpaperGif(gifOpts)
			if gifErr != nil {
				return "", false, false, gifErr
			}
		} else {
			gifPath = ""
			needAsync = true
		}
	}

	wtSynced, wtReason, wtErr := wt.BackupAndUpdateWtSettings(theme, gifPath, st.BgOpacity, env)
	if wtErr != nil {
		return "", false, false, wtErr
	}

	var warning string
	if wtReason == "wt-invalid-json" {
		warning = "Note: Windows Terminal settings.json has invalid JSON and was left untouched."
	}

	if err := applyAgySettingsForState(st, pluginRoot, env, wtSynced); err != nil {
		return "", false, false, err
	}
	return warning, wtSynced, needAsync, nil
}

func triggerAsyncRender(st state.State, pluginRoot string, opts Options, env state.Env) {
	spawnFn := opts.AsyncRenderFunc
	if spawnFn == nil {
		exePath, err := os.Executable()
		if err != nil || exePath == "" {
			exePath = ResolveBinaryPath(pluginRoot)
		}
		spawnFn = func(themeID, glyphs string, animated bool, e state.Env) error {
			return spawnDetachedRender(exePath, themeID, glyphs, animated, e)
		}
	}
	if err := spawnFn(st.Theme, st.Glyphs, st.Animated, env); err != nil {
		// Synchronous fallback if detached spawn fails so wallpaper still renders.
		theme := resolveThemeOrJelly(st.Theme)
		paths := state.GetConfigPaths(env)
		if gifPath, _, gifErr := render.EnsureWallpaperGif(render.GifOptions{
			Theme:         theme,
			Glyphs:        st.Glyphs,
			Animated:      st.Animated,
			WallpapersDir: paths.WallpapersDir,
			Env:           env,
		}); gifErr == nil && gifPath != "" {
			_, _, _ = wt.BackupAndUpdateWtSettings(theme, gifPath, st.BgOpacity, env)
		}
	}
}

func applyAndSync(st state.State, env state.Env, pluginRoot string, opts Options, mutate func(*state.State)) (state.State, string, string) {
	candidate := st
	if mutate != nil {
		mutate(&candidate)
	}

	var warning string
	var wtSynced, needAsync bool
	if candidate.Enabled {
		var syncErr error
		warning, wtSynced, needAsync, syncErr = syncThemeAndTerminal(candidate, pluginRoot, opts, env)
		if syncErr != nil {
			return state.State{}, "", fmt.Sprintf("Failed to sync settings: %v", syncErr)
		}
	}

	next, err := state.SaveState(mutate, env)
	if err != nil {
		return state.State{}, "", fmt.Sprintf("Failed to save state: %v", err)
	}

	if next.Enabled && wtSynced && needAsync {
		triggerAsyncRender(next, pluginRoot, opts, env)
	}
	return next, warning, ""
}

// RunRenderBackground renders an uncached wallpaper GIF in a detached worker and patches
// Windows Terminal only if the persisted state still matches the requested theme tuple.
func RunRenderBackground(args []string, opts Options) int {
	if len(args) < 3 {
		return 1
	}
	env := opts.Env
	if env == nil {
		env = state.OSEnv()
	}

	themeID := strings.ToLower(strings.TrimSpace(args[0]))
	glyphs := strings.ToLower(strings.TrimSpace(args[1]))
	animated := strings.EqualFold(strings.TrimSpace(args[2]), "true")

	themePtr := catalog.GetTheme(themeID)
	if themePtr == nil {
		return 1
	}

	paths := state.GetConfigPaths(env)
	gifPath, _, err := render.EnsureWallpaperGif(render.GifOptions{
		Theme:         *themePtr,
		Glyphs:        glyphs,
		Animated:      animated,
		WallpapersDir: paths.WallpapersDir,
		Env:           env,
	})
	if err != nil || gifPath == "" {
		return 1
	}

	st := state.LoadState(env)
	if !st.Enabled || st.Theme != themeID || st.Glyphs != glyphs || st.Animated != animated || st.BgOpacity <= 0 {
		return 0
	}

	if _, _, wtErr := wt.BackupAndUpdateWtSettings(*themePtr, gifPath, st.BgOpacity, env); wtErr != nil {
		return 1
	}
	return 0
}

func formatThemeList(st state.State, filter string) string {
	all := catalog.LoadCatalog()
	var dark, light []catalog.Theme
	for _, t := range all {
		if t.Light {
			light = append(light, t)
		} else {
			dark = append(dark, t)
		}
	}

	lines := []string{
		fmt.Sprintf(
			"AGY Theme (53 scenes) | active: %s (%s) | anim: %s | glyphs: %s | banner: %d | backdrop: %s",
			st.Theme, onOff(st.Enabled), onOff(st.Animated), st.Glyphs, st.BannerRows, onOff(st.Backdrop),
		),
		"",
	}

	addGroup := func(label string, items []catalog.Theme) {
		lines = append(lines, fmt.Sprintf("%s (%d):", label, len(items)))
		for i := 0; i < len(items); i += 3 {
			end := i + 3
			if end > len(items) {
				end = len(items)
			}
			cols := make([]string, 0, end-i)
			for _, t := range items[i:end] {
				mark := " "
				if t.ID == st.Theme {
					mark = "*"
				}
				cols = append(cols, fmt.Sprintf("%s %-13s (%s)", mark, t.ID, t.Name))
			}
			lines = append(lines, "  "+strings.Join(cols, "  "))
		}
		lines = append(lines, "")
	}

	if filter != "light" {
		addGroup("Dark", dark)
	}
	if filter != "dark" {
		addGroup("Light", light)
	}
	lines = append(
		lines,
		"Commands: /theme <id|random|list|status|off|uninstall> | animation <on|off> | pause | play | glyphs <ascii|braille|blocks|katakana> | banner <0..5> | bg <0.0-1.0|scene|transparent> | pills <pills|minimal|off> | colorscheme <auto|terminal|agy> | vim <on|off> | backdrop <on|off> | prewarm [all|dark|light]",
	)
	return strings.Join(lines, "\n")
}

func formatStatus(st state.State, env state.Env) string {
	th := catalog.GetTheme(st.Theme)
	paths := state.GetConfigPaths(env)

	themeLine := "theme: " + st.Theme
	if th != nil {
		themeLine = fmt.Sprintf("theme: %s (%s, %s)", st.Theme, th.Name, themePolarity(th.Light))
	}
	vimVal := "auto"
	if st.Vim != nil {
		vimVal = onOff(*st.Vim)
	}

	return strings.Join([]string{
		fmt.Sprintf("enabled: %t", st.Enabled),
		themeLine,
		"animation: " + onOff(st.Animated),
		"glyphs: " + st.Glyphs,
		fmt.Sprintf("bannerRows: %d", st.BannerRows),
		"bannerBg: " + st.BannerBg,
		"bgOpacity: " + strconv.FormatFloat(st.BgOpacity, 'g', -1, 64),
		"pillsStyle: " + st.PillsStyle,
		"colorschemeMode: " + st.ColorschemeMode,
		"backdrop (OSC): " + onOff(st.Backdrop),
		"vim: " + vimVal,
		"stateFile: " + paths.StatePath,
	}, "\n")
}

func parseBoolArg(val string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "on", "true", "1", "yes", "enable", "enabled", "play":
		return true, true
	case "off", "false", "0", "no", "disable", "disabled", "pause":
		return false, true
	default:
		return false, false
	}
}

func runPrewarm(scope string, st state.State, env state.Env) CommandResult {
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "dark" && scope != "light" {
		return CommandResult{ExitCode: 1, Output: "Usage: /theme prewarm [all|dark|light]"}
	}

	all := catalog.LoadCatalog()
	pool := make([]catalog.Theme, 0, len(all))
	for _, t := range all {
		if scope == "dark" && t.Light {
			continue
		}
		if scope == "light" && !t.Light {
			continue
		}
		pool = append(pool, t)
	}

	glyphs := st.Glyphs
	if glyphs == "" {
		glyphs = "ascii"
	}
	paths := state.GetConfigPaths(env)

	workers := min(8, runtime.NumCPU())
	if workers < 1 {
		workers = 1
	}
	if workers > len(pool) && len(pool) > 0 {
		workers = len(pool)
	}

	jobs := make(chan catalog.Theme, len(pool))
	for _, t := range pool {
		jobs <- t
	}
	close(jobs)

	var rendered atomic.Int64
	var cached atomic.Int64
	var skipped atomic.Int64
	var failed atomic.Int64

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				gifPath, wasCached, err := render.EnsureWallpaperGif(render.GifOptions{
					Theme:         t,
					Glyphs:        glyphs,
					Animated:      st.Animated,
					WallpapersDir: paths.WallpapersDir,
					Env:           env,
				})
				switch {
				case err != nil:
					failed.Add(1)
				case gifPath == "":
					skipped.Add(1)
				case wasCached:
					cached.Add(1)
				default:
					rendered.Add(1)
				}
			}
		}()
	}
	wg.Wait()

	exitCode := 0
	if failed.Load() > 0 {
		exitCode = 1
	}
	out := fmt.Sprintf(
		"Prewarm %s (%d scenes): %d rendered, %d cached, %d skipped, %d failed (glyphs %s · anim %s).",
		scope, len(pool), rendered.Load(), cached.Load(), skipped.Load(), failed.Load(), glyphs, onOff(st.Animated),
	)
	return CommandResult{ExitCode: exitCode, Output: out}
}

// RunThemeCommand executes a `/theme` subcommand or scene switch against injected Options.
func RunThemeCommand(args []string, opts Options) CommandResult {
	env := opts.Env
	if env == nil {
		env = state.OSEnv()
	}
	pluginRoot := opts.PluginRoot
	if pluginRoot == "" {
		pluginRoot = state.ResolvePluginRoot("", env)
	}

	cmd := ""
	if len(args) > 0 {
		cmd = strings.ToLower(strings.TrimSpace(args[0]))
	}
	arg2 := ""
	if len(args) > 1 {
		arg2 = strings.ToLower(strings.TrimSpace(args[1]))
	}

	st := state.LoadState(env)

	switch cmd {
	case "", "list", "-l", "--list":
		return CommandResult{ExitCode: 0, Output: formatThemeList(st, arg2)}

	case "status", "info":
		return CommandResult{ExitCode: 0, Output: formatStatus(st, env)}

	case "off", "disable", "uninstall", "reset":
		hadBackdrop := st.Backdrop
		paths := state.GetConfigPaths(env)
		var failed []string

		agyBackupExists := false
		if _, err := os.Stat(paths.BackupPath); err == nil {
			agyBackupExists = true
		} else if !os.IsNotExist(err) {
			failed = append(failed, fmt.Sprintf("AGY settings backup (%v)", err))
		}

		wtBackupExists := false
		if wtPath := wt.GetWtSettingsPath(env); wtPath != "" {
			if _, wtErr := os.Stat(wtPath); wtErr == nil {
				if _, err := os.Stat(paths.WtBackupPath); err == nil {
					wtBackupExists = true
				} else if !os.IsNotExist(err) {
					failed = append(failed, fmt.Sprintf("Windows Terminal backup (%v)", err))
				}
			} else if !os.IsNotExist(wtErr) {
				failed = append(failed, fmt.Sprintf("Windows Terminal settings (%v)", wtErr))
			}
		}

		if agyBackupExists && !state.RestoreAgySettings(env) {
			failed = append(failed, "AGY settings")
		}
		if wtBackupExists && !wt.RestoreWtSettings(env) {
			failed = append(failed, "Windows Terminal settings")
		}
		if len(failed) > 0 {
			return CommandResult{
				ExitCode: 1,
				Output:   fmt.Sprintf("Failed to restore %s. Original backups and current state were preserved.", strings.Join(failed, " and ")),
			}
		}

		next, err := state.SaveState(func(s *state.State) {
			s.Enabled = false
			s.Backdrop = false
		}, env)
		if err != nil {
			return CommandResult{ExitCode: 1, Output: fmt.Sprintf("Failed to save state: %v", err)}
		}
		oscSeq := ""
		if hadBackdrop {
			oscSeq = osc.BuildResetSequence()
			osc.WriteToTty(oscSeq, opts.TtyPath)
		}
		return CommandResult{
			ExitCode:    0,
			Output:      fmt.Sprintf("AGY Theme disabled and original settings restored (%s).", next.Theme),
			OscSequence: oscSeq,
		}

	case "pick", "picker", "select":
		quotedBin := quoteIfNeeded(ResolveBinaryPath(pluginRoot))
		return CommandResult{
			ExitCode: 0,
			Output:   fmt.Sprintf("Interactive picker requires a TTY. Run !%s pick (or %s pick).", quotedBin, quotedBin),
		}

	case "pause", "play":
		animated := cmd == "play"
		next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
			s.Animated = animated
		})
		if errMsg != "" {
			return CommandResult{ExitCode: 1, Output: errMsg}
		}
		return CommandResult{ExitCode: 0, Output: appendWarning(fmt.Sprintf("ASCII animation %s.", onOff(next.Animated)), warning)}

	case "animation", "anim":
		parsed, ok := parseBoolArg(arg2)
		if !ok {
			return CommandResult{ExitCode: 1, Output: "Usage: /theme animation <on|off>"}
		}
		next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
			s.Animated = parsed
		})
		if errMsg != "" {
			return CommandResult{ExitCode: 1, Output: errMsg}
		}
		return CommandResult{ExitCode: 0, Output: appendWarning(fmt.Sprintf("ASCII animation %s.", onOff(next.Animated)), warning)}

	case "glyphs", "glyph":
		if !slices.Contains(validGlyphs, arg2) {
			return CommandResult{ExitCode: 1, Output: fmt.Sprintf("Usage: /theme glyphs <%s>", strings.Join(validGlyphs, "|"))}
		}
		next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
			s.Glyphs = arg2
		})
		if errMsg != "" {
			return CommandResult{ExitCode: 1, Output: errMsg}
		}
		return CommandResult{ExitCode: 0, Output: appendWarning(fmt.Sprintf("Glyph style set to %s.", next.Glyphs), warning)}

	case "banner", "rows":
		n, err := strconv.Atoi(arg2)
		if err != nil || n < 0 || n > 5 {
			return CommandResult{ExitCode: 1, Output: "Usage: /theme banner <0..5>"}
		}
		next, err := state.SaveState(func(s *state.State) {
			s.BannerRows = n
		}, env)
		if err != nil {
			return CommandResult{ExitCode: 1, Output: fmt.Sprintf("Failed to save state: %v", err)}
		}
		return CommandResult{ExitCode: 0, Output: fmt.Sprintf("ASCII banner height set to %d rows.", next.BannerRows)}

	case "bg", "opacity", "banner-bg":
		if (cmd == "bg" || cmd == "banner-bg") && (arg2 == "scene" || arg2 == "transparent") {
			next, err := state.SaveState(func(s *state.State) {
				s.BannerBg = arg2
			}, env)
			if err != nil {
				return CommandResult{ExitCode: 1, Output: fmt.Sprintf("Failed to save state: %v", err)}
			}
			return CommandResult{ExitCode: 0, Output: fmt.Sprintf("Banner background set to %s.", next.BannerBg)}
		}
		if (cmd == "bg" || cmd == "opacity") && arg2 != "" {
			num, err := strconv.ParseFloat(arg2, 64)
			if err == nil && !math.IsNaN(num) && !math.IsInf(num, 0) && num >= 0 && num <= 1 {
				if num == 0 {
					num = 0
				}
				next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
					s.BgOpacity = num
				})
				if errMsg != "" {
					return CommandResult{ExitCode: 1, Output: errMsg}
				}
				return CommandResult{
					ExitCode: 0,
					Output:   appendWarning(fmt.Sprintf("Wallpaper opacity set to %s.", strconv.FormatFloat(next.BgOpacity, 'g', -1, 64)), warning),
				}
			}
		}
		usage := "Usage: /theme bg <0.0-1.0|scene|transparent>"
		if cmd == "banner-bg" {
			usage = "Usage: /theme banner-bg <scene|transparent>"
		} else if cmd == "opacity" {
			usage = "Usage: /theme opacity <0.0-1.0>"
		}
		return CommandResult{ExitCode: 1, Output: usage}

	case "pills", "bar":
		if !slices.Contains(validPills, arg2) {
			return CommandResult{ExitCode: 1, Output: fmt.Sprintf("Usage: /theme pills <%s>", strings.Join(validPills, "|"))}
		}
		next, err := state.SaveState(func(s *state.State) {
			s.PillsStyle = arg2
		}, env)
		if err != nil {
			return CommandResult{ExitCode: 1, Output: fmt.Sprintf("Failed to save state: %v", err)}
		}
		return CommandResult{ExitCode: 0, Output: fmt.Sprintf("Statusline pills style set to %s.", next.PillsStyle)}

	case "colorscheme", "scheme":
		if arg2 != "auto" && arg2 != "terminal" && arg2 != "agy" {
			return CommandResult{ExitCode: 1, Output: "Usage: /theme colorscheme <auto|terminal|agy>"}
		}
		next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
			s.ColorschemeMode = arg2
		})
		if errMsg != "" {
			return CommandResult{ExitCode: 1, Output: errMsg}
		}
		return CommandResult{ExitCode: 0, Output: appendWarning(fmt.Sprintf("Color scheme mode set to %s.", next.ColorschemeMode), warning)}

	case "vim":
		parsed, ok := parseBoolArg(arg2)
		if !ok {
			return CommandResult{ExitCode: 1, Output: "Usage: /theme vim <on|off>"}
		}
		next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
			v := parsed
			s.Vim = &v
		})
		if errMsg != "" {
			return CommandResult{ExitCode: 1, Output: errMsg}
		}
		return CommandResult{ExitCode: 0, Output: appendWarning(fmt.Sprintf("Prompt Vim mode %s.", onOff(next.Vim != nil && *next.Vim)), warning)}

	case "backdrop", "osc":
		parsed, ok := parseBoolArg(arg2)
		if !ok {
			return CommandResult{ExitCode: 1, Output: "Usage: /theme backdrop <on|off>"}
		}
		next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
			s.Enabled = true
			s.Backdrop = parsed
		})
		if errMsg != "" {
			return CommandResult{ExitCode: 1, Output: errMsg}
		}
		theme := resolveThemeOrJelly(next.Theme)
		oscSeq := osc.BuildResetSequence()
		if parsed {
			oscSeq = osc.BuildApplySequence(&theme)
		}
		osc.WriteToTty(oscSeq, opts.TtyPath)
		return CommandResult{
			ExitCode:    0,
			Output:      appendWarning(fmt.Sprintf("Session OSC backdrop %s (%s).", onOff(parsed), theme.Name), warning),
			OscSequence: oscSeq,
		}

	case "prewarm":
		return runPrewarm(arg2, st, env)
	}

	targetID := cmd
	if cmd == "random" || cmd == "shuffle" {
		all := catalog.LoadCatalog()
		pool := make([]catalog.Theme, 0, len(all))
		for _, t := range all {
			switch arg2 {
			case "all":
				pool = append(pool, t)
			case "light":
				if t.Light {
					pool = append(pool, t)
				}
			default:
				if !t.Light {
					pool = append(pool, t)
				}
			}
		}
		others := make([]catalog.Theme, 0, len(pool))
		for _, t := range pool {
			if t.ID != st.Theme {
				others = append(others, t)
			}
		}
		switch {
		case len(others) > 0:
			targetID = others[rand.IntN(len(others))].ID
		case len(pool) > 0:
			targetID = pool[0].ID
		case len(all) > 0:
			targetID = all[0].ID
		}
	}

	themePtr := catalog.GetTheme(targetID)
	if themePtr == nil {
		return CommandResult{
			ExitCode: 1,
			Output:   fmt.Sprintf("Unknown theme or subcommand %q. Run \"/theme list\" to see all 53 scenes.", cmd),
		}
	}
	theme := *themePtr

	next, warning, errMsg := applyAndSync(st, env, pluginRoot, opts, func(s *state.State) {
		s.Enabled = true
		s.Theme = theme.ID
	})
	if errMsg != "" {
		return CommandResult{ExitCode: 1, Output: errMsg}
	}

	oscSeq := ""
	if next.Backdrop {
		oscSeq = osc.BuildApplySequence(&theme)
		osc.WriteToTty(oscSeq, opts.TtyPath)
	}

	return CommandResult{
		ExitCode: 0,
		Output: appendWarning(fmt.Sprintf(
			"Switched to %s (%s · %s · anim %s · glyphs %s).",
			theme.Name, theme.ID, themePolarity(theme.Light), onOff(next.Animated), next.Glyphs,
		), warning),
		OscSequence: oscSeq,
	}
}
