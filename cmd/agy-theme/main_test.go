package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/cli"
	"github.com/agy/agy-theme/internal/state"
)

func makeMainTestEnv(t *testing.T) (string, state.Env) {
	t.Helper()
	tmp := t.TempDir()
	wtPath := filepath.Join(tmp, "wt", "settings.json")
	return tmp, state.Env{
		"HOME":                 tmp,
		"USERPROFILE":          tmp,
		"GEMINI_HOME":          filepath.Join(tmp, ".gemini"),
		"AGY_WT_SETTINGS_PATH": wtPath,
		"AGY_SKIP_GIF_RENDER":  "1",
	}
}

func TestRunMainAllRoutesInProcess(t *testing.T) {
	tmp, env := makeMainTestEnv(t)
	pluginRoot := filepath.Join(tmp, "plugin")

	// 1. No args -> list
	var out bytes.Buffer
	code := runMain(nil, strings.NewReader(""), &out, env, pluginRoot)
	if code != 0 || !strings.Contains(out.String(), "AGY Theme (53 scenes)") {
		t.Fatalf("no-args route failed: code=%d out=%q", code, out.String())
	}

	// 2. "-" with empty stdin -> list
	out.Reset()
	code = runMain([]string{"-"}, strings.NewReader(""), &out, env, pluginRoot)
	if code != 0 || !strings.Contains(out.String(), "AGY Theme (53 scenes)") {
		t.Fatalf("dash route (empty stdin) failed: code=%d out=%q", code, out.String())
	}

	// 3. "-" with stdin args -> executes CLI command
	out.Reset()
	code = runMain([]string{"-"}, strings.NewReader("jelly"), &out, env, pluginRoot)
	if code != 0 || !strings.Contains(out.String(), "Jellyfish") {
		t.Fatalf("dash route (jelly stdin) failed: code=%d out=%q", code, out.String())
	}

	// 4. Direct unknown theme -> exit 1
	out.Reset()
	code = runMain([]string{"no_such_scene"}, strings.NewReader(""), &out, env, pluginRoot)
	if code != 1 || !strings.Contains(out.String(), "Unknown theme") {
		t.Fatalf("unknown route failed: code=%d out=%q", code, out.String())
	}

	// 5. statusline route
	out.Reset()
	slStdin := `{"cwd":"C:\\work\\demo","terminal_width":100,"agent_state":"idle"}`
	code = runMain([]string{"statusline"}, strings.NewReader(slStdin), &out, env, pluginRoot)
	if code != 0 || !strings.Contains(out.String(), "demo") {
		t.Fatalf("statusline route failed: code=%d out=%q", code, out.String())
	}

	// 6. title route
	out.Reset()
	code = runMain([]string{"title"}, strings.NewReader(slStdin), &out, env, pluginRoot)
	if code != 0 || !strings.Contains(out.String(), "✦ agy · demo") {
		t.Fatalf("title route failed: code=%d out=%q", code, out.String())
	}

	// 7. hook pre-invocation route (both match & passthrough)
	out.Reset()
	preIn := `{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme boats"}`
	code = runMain([]string{"hook", "pre-invocation"}, strings.NewReader(preIn), &out, env, pluginRoot)
	if code != 0 {
		t.Fatalf("hook pre-invocation exit=%d", code)
	}
	var parsed map[string]any
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil || parsed["terminationBehavior"] != "terminate" {
		t.Fatalf("unexpected pre-invocation output: %q (err=%v)", out.String(), err)
	}

	// 8. hook session-start route
	out.Reset()
	code = runMain([]string{"hook", "session-start"}, strings.NewReader(`{}`), &out, env, pluginRoot)
	if code != 0 || out.String() != "{}" {
		t.Fatalf("hook session-start failed: code=%d out=%q", code, out.String())
	}

	// 9. unknown hook subcommand fails open cleanly with {}
	out.Reset()
	code = runMain([]string{"hook", "unknown"}, strings.NewReader(`{}`), &out, env, pluginRoot)
	if code != 0 || out.String() != "{}" {
		t.Fatalf("unknown hook failed: code=%d out=%q", code, out.String())
	}
}

func TestCompiledBinarySmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary build smoke test in -short mode")
	}

	tmp, env := makeMainTestEnv(t)
	exeName := "agy-theme"
	if runtime.GOOS == "windows" {
		exeName = "agy-theme.exe"
	}
	binDir := filepath.Join(tmp, "plugin", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	exePath := filepath.Join(binDir, exeName)

	buildCmd := exec.Command("go", "build", "-o", exePath, ".")
	if buildOut, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, string(buildOut))
	}

	envSlice := []string{}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(k) {
		case "HOME", "USERPROFILE", "GEMINI_HOME", "AGY_WT_SETTINGS_PATH", "AGY_SKIP_GIF_RENDER", "LOCALAPPDATA", "PLUGIN_ROOT", "AGY_PLUGIN_ROOT":
			continue
		}
		envSlice = append(envSlice, kv)
	}
	for k, v := range env {
		envSlice = append(envSlice, k+"="+v)
	}

	// Invoke hook pre-invocation via compiled executable.
	cmd := exec.Command(exePath, "hook", "pre-invocation")
	cmd.Env = envSlice
	cmd.Stdin = strings.NewReader(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme status"}`)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compiled pre-invocation failed: %v\n%s", err, string(out))
	}
	var parsed map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil || parsed["terminationBehavior"] != "terminate" {
		t.Fatalf("unexpected compiled binary output: %q (err=%v)", string(out), err)
	}

	// Verify compiled binary statusline & title routes exit 0 cleanly on malformed stdin.
	for _, sub := range []string{"statusline", "title"} {
		c := exec.Command(exePath, sub)
		c.Env = envSlice
		c.Stdin = strings.NewReader("{bad-json")
		if subOut, err := c.CombinedOutput(); err != nil {
			t.Fatalf("compiled %s failed on malformed stdin: %v\n%s", sub, err, string(subOut))
		}
	}
}

func TestPluginRootFromExecutableSymlinkAndFallback(t *testing.T) {
	tmp := t.TempDir()
	realRoot := filepath.Join(tmp, "real-plugin")
	realBinDir := filepath.Join(realRoot, "bin")
	if err := os.MkdirAll(realBinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	realExe := filepath.Join(realBinDir, "agy-theme.exe")
	if err := os.WriteFile(realExe, []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := pluginRootFromExecutable(realExe); got != realRoot {
		t.Fatalf("pluginRootFromExecutable(bin exe) = %q, want %q", got, realRoot)
	}
	if got := pluginRootFromExecutable(filepath.Join(realRoot, "agy-theme.exe")); got != realRoot {
		t.Fatalf("pluginRootFromExecutable(root exe) = %q, want %q", got, realRoot)
	}
	if got := pluginRootFromExecutable(""); got != "" {
		t.Fatalf("pluginRootFromExecutable(empty) = %q, want empty", got)
	}

	// Non-existent path causes EvalSymlinks to fail -> graceful fallback to exe path.
	missingExe := filepath.Join(tmp, "missing-plugin", "bin", "agy-theme.exe")
	wantMissingRoot := filepath.Join(tmp, "missing-plugin")
	if got := pluginRootFromExecutable(missingExe); got != wantMissingRoot {
		t.Fatalf("pluginRootFromExecutable(missing fallback) = %q, want %q", got, wantMissingRoot)
	}

	// Simulated symlink resolution from shim-dir/agy-theme.exe -> real-plugin/bin/agy-theme.exe.
	shimExe := filepath.Join(tmp, "shim-dir", "agy-theme.exe")
	gotSimulated := pluginRootFromExecutableWithEval(shimExe, func(p string) (string, error) {
		if p == shimExe {
			return realExe, nil
		}
		return "", errors.New("unexpected path")
	})
	if gotSimulated != realRoot {
		t.Fatalf("pluginRootFromExecutableWithEval(symlink) = %q, want %q", gotSimulated, realRoot)
	}

	// If EvalSymlinks fails on a symlink-like path, falls back gracefully to original exe path.
	gotErrFallback := pluginRootFromExecutableWithEval(missingExe, func(string) (string, error) {
		return "", errors.New("eval failed")
	})
	if gotErrFallback != wantMissingRoot {
		t.Fatalf("pluginRootFromExecutableWithEval(error fallback) = %q, want %q", gotErrFallback, wantMissingRoot)
	}

	// Real OS symlink check when permitted by the environment.
	linkDir := filepath.Join(tmp, "links")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	linkExe := filepath.Join(linkDir, "agy-theme.exe")
	if err := os.Symlink(realExe, linkExe); err == nil {
		gotResolved := pluginRootFromExecutable(linkExe)
		wantResolved, err := filepath.EvalSymlinks(realRoot)
		if err != nil {
			wantResolved = realRoot
		}
		if gotResolved != wantResolved {
			t.Fatalf("pluginRootFromExecutable(real symlink) = %q, want %q", gotResolved, wantResolved)
		}
	}
}

func TestRunMainRenderBgAndNonTTYPick(t *testing.T) {
	tmp := t.TempDir()
	wtPath := filepath.Join(tmp, "wt", "settings.json")
	pluginRoot := filepath.Join(tmp, "plugin")
	env := state.Env{
		"HOME":                 tmp,
		"USERPROFILE":          tmp,
		"GEMINI_HOME":          filepath.Join(tmp, ".gemini"),
		"AGY_WT_SETTINGS_PATH": wtPath,
	}
	paths := state.GetConfigPaths(env)
	if err := state.WriteJSONAtomic(wtPath, map[string]any{
		"theme":    "system",
		"profiles": map[string]any{"defaults": map[string]any{}},
		"schemes":  []any{},
	}, 4); err != nil {
		t.Fatal(err)
	}
	if _, err := state.SaveState(func(s *state.State) {
		s.Enabled = true
		s.Theme = "boats"
		s.Glyphs = "ascii"
		s.Animated = false
		s.BgOpacity = 0.35
	}, env); err != nil {
		t.Fatal(err)
	}

	// 1. _render-bg route renders GIF and patches WT when state matches.
	var out bytes.Buffer
	code := runMain([]string{"_render-bg", "boats", "ascii", "false"}, strings.NewReader(""), &out, env, pluginRoot)
	if code != 0 {
		t.Fatalf("_render-bg failed: code=%d out=%q", code, out.String())
	}
	wtData, err := state.ReadJSONMap(wtPath)
	if err != nil {
		t.Fatal(err)
	}
	defaults := wtData["profiles"].(map[string]any)["defaults"].(map[string]any)
	wantGif := filepath.Join(paths.WallpapersDir, "boats-ascii-static.gif")
	if defaults["backgroundImage"] != wantGif {
		t.Fatalf("expected WT backgroundImage %q after _render-bg, got %v", wantGif, defaults["backgroundImage"])
	}

	// 2. Non-TTY pick route returns resolved binary hint and exits 0.
	out.Reset()
	code = runMain([]string{"pick"}, strings.NewReader(""), &out, env, pluginRoot)
	if code != 0 {
		t.Fatalf("non-TTY pick failed: code=%d out=%q", code, out.String())
	}
	wantBin := cli.ResolveBinaryPath(pluginRoot)
	if !strings.Contains(out.String(), wantBin) || !strings.Contains(out.String(), "pick") {
		t.Fatalf("expected non-TTY pick output to contain %q and 'pick', got %q", wantBin, out.String())
	}
}

func TestBuildPickerCallbacksBackupPreservation(t *testing.T) {
	boats := catalog.GetTheme("boats")
	if boats == nil {
		t.Fatal("missing boats theme")
	}

	t.Run("disabled_preserves_preexisting_backup_on_revert", func(t *testing.T) {
		tmp, env := makeMainTestEnv(t)
		paths := state.GetConfigPaths(env)
		wtPath := env.Get("AGY_WT_SETTINGS_PATH")
		if err := state.WriteJSONAtomic(wtPath, map[string]any{
			"theme":    "system",
			"profiles": map[string]any{"defaults": map[string]any{"colorScheme": "Campbell"}},
			"schemes":  []any{},
		}, 4); err != nil {
			t.Fatal(err)
		}
		preExistingBackup := map[string]any{"sentinel": true}
		if err := state.WriteJSONAtomic(paths.WtBackupPath, preExistingBackup, 2); err != nil {
			t.Fatal(err)
		}

		st := state.DefaultState()
		st.Enabled = false
		opts := cli.Options{Env: env, PluginRoot: filepath.Join(tmp, "plugin")}
		cb := buildPickerCallbacks(st, opts, nil)

		cb.ApplyPreview(*boats, "")
		if err := cb.Revert(); err != nil {
			t.Fatalf("Revert failed: %v", err)
		}

		backupAfter, err := state.ReadJSONMap(paths.WtBackupPath)
		if err != nil {
			t.Fatalf("pre-existing wt-settings-backup.json was deleted or corrupted: %v", err)
		}
		if backupAfter["sentinel"] != true {
			t.Fatalf("pre-existing backup contents changed: %+v", backupAfter)
		}
		wtAfter, err := state.ReadJSONMap(wtPath)
		if err != nil {
			t.Fatal(err)
		}
		def := wtAfter["profiles"].(map[string]any)["defaults"].(map[string]any)
		if def["colorScheme"] != "Campbell" {
			t.Fatalf("expected pre-picker WT colorScheme 'Campbell' restored, got %v", def["colorScheme"])
		}
	})

	t.Run("disabled_restores_wt_when_picker_created_backup", func(t *testing.T) {
		tmp, env := makeMainTestEnv(t)
		paths := state.GetConfigPaths(env)
		wtPath := env.Get("AGY_WT_SETTINGS_PATH")
		if err := state.WriteJSONAtomic(wtPath, map[string]any{
			"theme":    "system",
			"profiles": map[string]any{"defaults": map[string]any{"colorScheme": "Campbell"}},
			"schemes":  []any{},
		}, 4); err != nil {
			t.Fatal(err)
		}

		st := state.DefaultState()
		st.Enabled = false
		opts := cli.Options{Env: env, PluginRoot: filepath.Join(tmp, "plugin")}
		cb := buildPickerCallbacks(st, opts, nil)

		cb.ApplyPreview(*boats, "")
		if _, err := os.Stat(paths.WtBackupPath); err != nil {
			t.Fatalf("expected picker preview to create wt-settings-backup.json: %v", err)
		}
		if err := cb.Revert(); err != nil {
			t.Fatalf("Revert failed: %v", err)
		}
		if _, err := os.Stat(paths.WtBackupPath); !os.IsNotExist(err) {
			t.Fatalf("expected picker-created wt-settings-backup.json to be removed after Revert, err=%v", err)
		}
		wtAfter, err := state.ReadJSONMap(wtPath)
		if err != nil {
			t.Fatal(err)
		}
		def := wtAfter["profiles"].(map[string]any)["defaults"].(map[string]any)
		if def["colorScheme"] != "Campbell" {
			t.Fatalf("expected restored WT colorScheme 'Campbell', got %v", def["colorScheme"])
		}
	})
}
