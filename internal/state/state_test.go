package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeTempEnv(t *testing.T) (string, Env) {
	t.Helper()
	tmp := t.TempDir()
	return tmp, Env{
		"HOME":        tmp,
		"USERPROFILE": tmp,
		"GEMINI_HOME": filepath.Join(tmp, ".gemini"),
	}
}

func TestGetConfigPathsRespectsOverrides(t *testing.T) {
	tmp, env := makeTempEnv(t)
	paths := GetConfigPaths(env)

	if paths.HomeDir != tmp {
		t.Fatalf("HomeDir = %q, want %q", paths.HomeDir, tmp)
	}
	wantAgyDir := filepath.Join(tmp, ".gemini", "antigravity-cli")
	if paths.AgyDir != wantAgyDir {
		t.Fatalf("AgyDir = %q, want %q", paths.AgyDir, wantAgyDir)
	}
	if paths.SettingsPath != filepath.Join(wantAgyDir, "settings.json") {
		t.Fatalf("SettingsPath = %q", paths.SettingsPath)
	}
	if paths.StatePath != filepath.Join(wantAgyDir, "agy-theme-state.json") {
		t.Fatalf("StatePath = %q", paths.StatePath)
	}
	if paths.BackupPath != filepath.Join(wantAgyDir, "agy-theme-backup.json") {
		t.Fatalf("BackupPath = %q", paths.BackupPath)
	}
	if paths.WtBackupPath != filepath.Join(wantAgyDir, "wt-settings-backup.json") {
		t.Fatalf("WtBackupPath = %q", paths.WtBackupPath)
	}
	if paths.WallpapersDir != filepath.Join(wantAgyDir, "agy-theme-wallpapers") {
		t.Fatalf("WallpapersDir = %q", paths.WallpapersDir)
	}
}

func TestDefaultStateAndSaveLoad(t *testing.T) {
	_, env := makeTempEnv(t)

	def := DefaultState()
	if def.Enabled != false || def.Theme != "jelly" || def.Glyphs != "ascii" ||
		def.Animated != true || def.BannerRows != 0 || def.BannerBg != "scene" ||
		def.BgOpacity != 0.35 || def.PillsStyle != "pills" || def.MinimalPills != false ||
		def.ColorschemeMode != "auto" || def.Backdrop != false || def.Vim != nil {
		t.Fatalf("unexpected DefaultState: %+v", def)
	}

	initial := LoadState(env)
	if initial != def {
		t.Fatalf("LoadState when absent = %+v, want %+v", initial, def)
	}

	saved, err := SaveState(func(s *State) {
		s.Enabled = true
		s.Theme = "aurora"
		s.Animated = false
		s.BannerRows = 4
	}, env)
	if err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}
	if !saved.Enabled || saved.Theme != "aurora" || saved.Animated || saved.BannerRows != 4 || saved.Glyphs != "ascii" || saved.Vim != nil {
		t.Fatalf("unexpected saved state: %+v", saved)
	}

	// Verify persisted JSON serializes vim: null explicitly.
	rawBytes, err := os.ReadFile(GetConfigPaths(env).StatePath)
	if err != nil {
		t.Fatalf("failed reading persisted state: %v", err)
	}
	if !bytes.Contains(rawBytes, []byte(`"vim": null`)) {
		t.Fatalf("expected persisted state JSON to contain '\"vim\": null', got:\n%s", string(rawBytes))
	}

	reloaded := LoadState(env)
	if reloaded.Enabled != saved.Enabled || reloaded.Theme != saved.Theme ||
		reloaded.Animated != saved.Animated || reloaded.BannerRows != saved.BannerRows ||
		reloaded.Glyphs != saved.Glyphs || reloaded.Vim != nil {
		t.Fatalf("reloaded state mismatch: got %+v, want %+v", reloaded, saved)
	}
}

func TestLoadStateNormalizesPersistedVimFalseWhenDisabled(t *testing.T) {
	_, env := makeTempEnv(t)
	statePath := GetConfigPaths(env).StatePath
	if err := os.MkdirAll(filepath.Dir(statePath), 0o755); err != nil {
		t.Fatal(err)
	}

	// enabled: false, vim: false -> vim normalizes to nil (with UTF-8 BOM too)
	bom := []byte{0xEF, 0xBB, 0xBF}
	payload := append(bom, []byte(`{"enabled":false,"vim":false,"theme":"jelly"}`)...)
	if err := os.WriteFile(statePath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	migrated := LoadState(env)
	if migrated.Vim != nil {
		t.Fatalf("expected vim to normalize to nil when enabled=false and vim=false, got %v", *migrated.Vim)
	}
	// Missing fields still inherit defaults.
	if migrated.Glyphs != "ascii" || !migrated.Animated || migrated.BgOpacity != 0.35 {
		t.Fatalf("expected partial JSON to inherit defaults, got %+v", migrated)
	}

	// enabled: true, vim: false -> vim remains &false
	if err := os.WriteFile(statePath, []byte(`{"enabled":true,"vim":false,"theme":"jelly"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	explicit := LoadState(env)
	if explicit.Vim == nil || *explicit.Vim != false {
		t.Fatalf("expected vim=false to be preserved when enabled=true, got %v", explicit.Vim)
	}

	// enabled: false, vim: true -> vim remains &true
	if err := os.WriteFile(statePath, []byte(`{"enabled":false,"vim":true,"theme":"jelly"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	vimTrue := LoadState(env)
	if vimTrue.Vim == nil || *vimTrue.Vim != true {
		t.Fatalf("expected vim=true to be preserved when enabled=false, got %v", vimTrue.Vim)
	}
}

func TestWriteJSONAtomicAndBOMStripping(t *testing.T) {
	tmp := t.TempDir()
	target := filepath.Join(tmp, "nested", "data.json")

	// First write with characters that json.Marshal normally HTML-escapes.
	data1 := map[string]any{"cmd": "a && b > c", "count": 1}
	if err := WriteJSONAtomic(target, data1, 2); err != nil {
		t.Fatalf("WriteJSONAtomic first write failed: %v", err)
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"cmd": "a && b > c"`) {
		t.Fatalf("expected unescaped HTML chars in JSON, got:\n%s", string(raw))
	}
	if !strings.HasSuffix(string(raw), "\n") {
		t.Fatalf("expected trailing newline in atomic JSON")
	}

	// Overwrite existing file cleanly.
	data2 := map[string]any{"cmd": "updated", "count": 2}
	if err := WriteJSONAtomic(target, data2, 4); err != nil {
		t.Fatalf("WriteJSONAtomic overwrite failed: %v", err)
	}
	raw2, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw2), "\n    \"cmd\": \"updated\"") {
		t.Fatalf("expected 4-space indentation on overwrite, got:\n%s", string(raw2))
	}

	// Ensure no leftover temp files remain.
	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "data.json" {
		t.Fatalf("expected only data.json in dir, found %d entries", len(entries))
	}
}

func TestBackupAndRestoreAgySettings(t *testing.T) {
	_, env := makeTempEnv(t)
	paths := GetConfigPaths(env)
	if err := os.MkdirAll(filepath.Dir(paths.SettingsPath), 0o755); err != nil {
		t.Fatal(err)
	}

	original := map[string]any{
		"model":             "Gemini 4 Hydrogen (High)",
		"altScreenMode":     "default",
		"colorScheme":       "terminal",
		"vimInsertFirst":    false,
		"trustedWorkspaces": []any{`C:\work`},
	}
	origBytes, err := json.MarshalIndent(original, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	// Write with UTF-8 BOM to verify BOM stripping.
	if err := os.WriteFile(paths.SettingsPath, append([]byte{0xEF, 0xBB, 0xBF}, origBytes...), 0o644); err != nil {
		t.Fatal(err)
	}

	// First activation creates backup and updates managed keys.
	err = BackupAndUpdateAgySettings(func(cfg map[string]any) {
		cfg["colorScheme"] = "tokyo night"
		cfg["statusLine"] = map[string]any{"type": "command", "command": "agy-theme statusline", "enabled": true}
		cfg["title"] = map[string]any{"type": "command", "command": "agy-theme title", "enabled": true}
		cfg["editorMode"] = "vim"
		cfg["vimInsertFirst"] = true
	}, env)
	if err != nil {
		t.Fatalf("first BackupAndUpdateAgySettings failed: %v", err)
	}

	if _, err := os.Stat(paths.BackupPath); err != nil {
		t.Fatalf("expected backup file at %q: %v", paths.BackupPath, err)
	}

	// Second update must NOT overwrite the original backup.
	err = BackupAndUpdateAgySettings(func(cfg map[string]any) {
		cfg["colorScheme"] = "light"
	}, env)
	if err != nil {
		t.Fatalf("second BackupAndUpdateAgySettings failed: %v", err)
	}

	// Restore must restore original values (including falsy vimInsertFirst: false),
	// remove keys not originally present, preserve altScreenMode & unrelated keys,
	// and delete the backup file.
	if !RestoreAgySettings(env) {
		t.Fatal("RestoreAgySettings returned false, want true")
	}
	if _, err := os.Stat(paths.BackupPath); !os.IsNotExist(err) {
		t.Fatalf("expected backup file to be deleted after restore")
	}

	rawRestored, err := os.ReadFile(paths.SettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var after map[string]any
	if err := json.Unmarshal(rawRestored, &after); err != nil {
		t.Fatal(err)
	}
	if after["colorScheme"] != "terminal" {
		t.Fatalf("colorScheme = %v, want terminal", after["colorScheme"])
	}
	if after["altScreenMode"] != "default" {
		t.Fatalf("altScreenMode mutated: %v", after["altScreenMode"])
	}
	if after["model"] != "Gemini 4 Hydrogen (High)" {
		t.Fatalf("model mutated: %v", after["model"])
	}
	if v, ok := after["vimInsertFirst"].(bool); !ok || v != false {
		t.Fatalf("vimInsertFirst = %#v, want false", after["vimInsertFirst"])
	}
	for _, removedKey := range []string{"statusLine", "title", "editorMode"} {
		if _, exists := after[removedKey]; exists {
			t.Fatalf("expected %q to be deleted after restore", removedKey)
		}
	}

	// Calling RestoreAgySettings when backup is absent returns false.
	if RestoreAgySettings(env) {
		t.Fatal("expected RestoreAgySettings to return false when backup is missing")
	}
}

func TestResolvePluginRoot(t *testing.T) {
	tmp, env := makeTempEnv(t)

	// Discovers installed plugin under antigravity-cli-ascii-themes.
	repoNamedDir := filepath.Join(tmp, ".gemini", "config", "plugins", "antigravity-cli-ascii-themes")
	if err := os.MkdirAll(filepath.Join(repoNamedDir, "engine"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoNamedDir, "engine", "themes-catalog.json"), []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}

	resolved := ResolvePluginRoot(filepath.Join(tmp, "nonexistent"), env)
	wantAbs, _ := filepath.Abs(repoNamedDir)
	if resolved != wantAbs {
		t.Fatalf("ResolvePluginRoot = %q, want %q", resolved, wantAbs)
	}

	// PLUGIN_ROOT takes precedence when valid.
	customRoot := filepath.Join(tmp, "custom-plugin")
	if err := os.MkdirAll(customRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customRoot, "plugin.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	env["PLUGIN_ROOT"] = customRoot
	resolvedCustom := ResolvePluginRoot(filepath.Join(tmp, "nonexistent"), env)
	wantCustomAbs, _ := filepath.Abs(customRoot)
	if resolvedCustom != wantCustomAbs {
		t.Fatalf("ResolvePluginRoot with PLUGIN_ROOT = %q, want %q", resolvedCustom, wantCustomAbs)
	}
}

func TestOSEnvAndCaseInsensitiveGet(t *testing.T) {
	t.Setenv("AGY_TEST_OSENV_KEY", "hello-go")
	env := OSEnv()
	if got := env.Get("AGY_TEST_OSENV_KEY"); got != "hello-go" {
		t.Fatalf("OSEnv().Get exact = %q, want hello-go", got)
	}
	if got := env.Get("agy_test_osenv_key"); got != "hello-go" {
		t.Fatalf("OSEnv().Get case-insensitive = %q, want hello-go", got)
	}
	var nilEnv Env
	if got := nilEnv.Get("HOME"); got != "" {
		t.Fatalf("nil Env.Get = %q, want empty", got)
	}
}

func TestReadJSONMapRejectsTrailingTokensAndPreservesNotExist(t *testing.T) {
	tmp := t.TempDir()

	// Missing file preserves os.ErrNotExist.
	_, err := ReadJSONMap(filepath.Join(tmp, "missing.json"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist for missing file, got %v", err)
	}

	// Trailing garbage or second JSON value is rejected.
	for _, tc := range []struct {
		name string
		body []byte
	}{
		{"trailing garbage", []byte(`{"a":1} garbage`)},
		{"second object", []byte(`{"a":1} {"b":2}`)},
		{"empty whitespace", []byte("   \n\t  ")},
		{"non-object array", []byte(`[1, 2, 3]`)},
		{"null", []byte(`null`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(tmp, strings.ReplaceAll(tc.name, " ", "_")+".json")
			if err := os.WriteFile(p, tc.body, 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := ReadJSONMap(p)
			if err == nil {
				t.Fatalf("expected ReadJSONMap to fail on %q", string(tc.body))
			}
			if errors.Is(err, os.ErrNotExist) {
				t.Fatalf("existing invalid file must not report os.ErrNotExist: %v", err)
			}
		})
	}

	// Valid object with UTF-8 BOM and trailing whitespace succeeds.
	validPath := filepath.Join(tmp, "valid.json")
	validPayload := append([]byte{0xEF, 0xBB, 0xBF}, []byte("  {\"a\": 42}\n  ")...)
	if err := os.WriteFile(validPath, validPayload, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadJSONMap(validPath)
	if err != nil {
		t.Fatalf("expected valid BOM JSON map to succeed, got %v", err)
	}
	if got["a"] != json.Number("42") {
		t.Fatalf("got[a] = %#v, want json.Number(\"42\")", got["a"])
	}
}

func TestCorruptedSettingsNeverOverwrittenByBackupOrRestore(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content string
	}{
		{"syntax error", `{"model": "Gemini",`},
		{"trailing token", `{"model": "Gemini"} garbage`},
		{"whitespace only", "   \n  "},
	} {
		t.Run("backup_"+tc.name, func(t *testing.T) {
			_, env := makeTempEnv(t)
			paths := GetConfigPaths(env)
			if err := os.MkdirAll(filepath.Dir(paths.SettingsPath), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(paths.SettingsPath, []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}

			err := BackupAndUpdateAgySettings(func(cfg map[string]any) {
				cfg["colorScheme"] = "tokyo night"
			}, env)
			if err == nil {
				t.Fatalf("expected BackupAndUpdateAgySettings to fail on malformed settings (%s)", tc.name)
			}

			after, readErr := os.ReadFile(paths.SettingsPath)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(after) != tc.content {
				t.Fatalf("settings.json overwritten! got %q, want %q", string(after), tc.content)
			}
			if _, statErr := os.Stat(paths.BackupPath); !os.IsNotExist(statErr) {
				t.Fatalf("agy-theme-backup.json must not be created when settings.json is malformed")
			}
		})
	}

	// RestoreAgySettings with existing malformed settings.json returns false and preserves both files.
	t.Run("restore_malformed_preserves_settings_and_backup", func(t *testing.T) {
		_, env := makeTempEnv(t)
		paths := GetConfigPaths(env)
		if err := os.MkdirAll(filepath.Dir(paths.SettingsPath), 0o755); err != nil {
			t.Fatal(err)
		}
		backupData := map[string]any{
			"colorScheme": map[string]any{"present": true, "value": "dark"},
		}
		if err := WriteJSONAtomic(paths.BackupPath, backupData, 2); err != nil {
			t.Fatal(err)
		}
		malformed := `{"model": "keep-user-bytes",`
		if err := os.WriteFile(paths.SettingsPath, []byte(malformed), 0o644); err != nil {
			t.Fatal(err)
		}

		if RestoreAgySettings(env) {
			t.Fatal("expected RestoreAgySettings to return false when settings.json is malformed")
		}
		after, err := os.ReadFile(paths.SettingsPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(after) != malformed {
			t.Fatalf("malformed settings.json was overwritten: got %q, want %q", string(after), malformed)
		}
		if _, err := os.Stat(paths.BackupPath); err != nil {
			t.Fatalf("expected backup file to remain intact after aborted restore: %v", err)
		}
	})

	// RestoreAgySettings when settings.json genuinely does not exist still succeeds and cleans backup.
	t.Run("restore_missing_settings_succeeds", func(t *testing.T) {
		_, env := makeTempEnv(t)
		paths := GetConfigPaths(env)
		if err := os.MkdirAll(paths.AgyDir, 0o755); err != nil {
			t.Fatal(err)
		}
		backupData := map[string]any{
			"colorScheme": map[string]any{"present": true, "value": "terminal"},
		}
		if err := WriteJSONAtomic(paths.BackupPath, backupData, 2); err != nil {
			t.Fatal(err)
		}

		if !RestoreAgySettings(env) {
			t.Fatal("expected RestoreAgySettings to succeed when settings.json is absent")
		}
		if _, err := os.Stat(paths.BackupPath); !os.IsNotExist(err) {
			t.Fatalf("expected backup file to be removed after restore")
		}
		restored, err := ReadJSONMap(paths.SettingsPath)
		if err != nil {
			t.Fatal(err)
		}
		if restored["colorScheme"] != "terminal" {
			t.Fatalf("restored colorScheme = %v, want terminal", restored["colorScheme"])
		}
	})
}
