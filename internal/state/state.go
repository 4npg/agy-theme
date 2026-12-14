package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Env represents an injected environment map for deterministic testing and path resolution.
type Env map[string]string

// OSEnv captures the current process environment into an Env map.
func OSEnv() Env {
	env := make(Env)
	for _, entry := range os.Environ() {
		if k, v, ok := strings.Cut(entry, "="); ok {
			env[k] = v
		}
	}
	return env
}

// Get looks up key in Env, checking exact match first and falling back to case-insensitive lookup.
func (e Env) Get(key string) string {
	if e == nil {
		return ""
	}
	if v, ok := e[key]; ok {
		return v
	}
	for k, v := range e {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return ""
}

// State is the persisted configuration in agy-theme-state.json.
type State struct {
	Enabled         bool    `json:"enabled"`
	Theme           string  `json:"theme"`
	Glyphs          string  `json:"glyphs"`
	Animated        bool    `json:"animated"`
	BannerRows      int     `json:"bannerRows"`
	BannerBg        string  `json:"bannerBg"`
	BgOpacity       float64 `json:"bgOpacity"`
	PillsStyle      string  `json:"pillsStyle"`
	MinimalPills    bool    `json:"minimalPills"`
	ColorschemeMode string  `json:"colorschemeMode"`
	Backdrop        bool    `json:"backdrop"`
	Vim             *bool   `json:"vim"`
}

// ConfigPaths holds all resolved Antigravity CLI configuration and plugin state paths.
type ConfigPaths struct {
	HomeDir       string
	GeminiHome    string
	AgyDir        string
	SettingsPath  string
	StatePath     string
	BackupPath    string
	WtBackupPath  string
	WallpapersDir string
}

var managedSettingsKeys = []string{
	"colorScheme",
	"statusLine",
	"title",
	"editorMode",
	"vimInsertFirst",
}

// DefaultState returns the canonical default theme state.
func DefaultState() State {
	return State{
		Enabled:         false,
		Theme:           "jelly",
		Glyphs:          "ascii",
		Animated:        true,
		BannerRows:      0,
		BannerBg:        "scene",
		BgOpacity:       0.35,
		PillsStyle:      "pills",
		MinimalPills:    false,
		ColorschemeMode: "auto",
		Backdrop:        false,
		Vim:             nil,
	}
}

// GetConfigPaths resolves AGY CLI paths from the provided Env map.
func GetConfigPaths(env Env) ConfigPaths {
	homeDir := env.Get("HOME")
	if homeDir == "" {
		homeDir = env.Get("USERPROFILE")
	}
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	geminiHome := env.Get("GEMINI_HOME")
	if geminiHome == "" {
		geminiHome = filepath.Join(homeDir, ".gemini")
	}
	agyDir := filepath.Join(geminiHome, "antigravity-cli")
	return ConfigPaths{
		HomeDir:       homeDir,
		GeminiHome:    geminiHome,
		AgyDir:        agyDir,
		SettingsPath:  filepath.Join(agyDir, "settings.json"),
		StatePath:     filepath.Join(agyDir, "agy-theme-state.json"),
		BackupPath:    filepath.Join(agyDir, "agy-theme-backup.json"),
		WtBackupPath:  filepath.Join(agyDir, "wt-settings-backup.json"),
		WallpapersDir: filepath.Join(agyDir, "agy-theme-wallpapers"),
	}
}

func stripUTF8BOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
}

// ReadJSON reads a JSON file with UTF-8 BOM stripping and unmarshals into dst.
func ReadJSON(path string, dst any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	cleaned := bytes.TrimSpace(stripUTF8BOM(raw))
	if len(cleaned) == 0 {
		return errors.New("empty json file")
	}
	return json.Unmarshal(cleaned, dst)
}

// ReadJSONMap reads a JSON object file with UTF-8 BOM stripping while preserving exact numbers.
func ReadJSONMap(path string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cleaned := bytes.TrimSpace(stripUTF8BOM(raw))
	if len(cleaned) == 0 {
		return nil, errors.New("empty json file")
	}
	dec := json.NewDecoder(bytes.NewReader(cleaned))
	dec.UseNumber()
	var out map[string]any
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, errors.New("json value is not an object")
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("unexpected trailing json token")
		}
		return nil, err
	}
	return out, nil
}

// WriteJSONAtomic atomically writes v as indented JSON (without HTML escaping) via temp file + rename.
func WriteJSONAtomic(path string, v any, indent int) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if indent > 0 {
		enc.SetIndent("", strings.Repeat(" ", indent))
	}
	if err := enc.Encode(v); err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := func() {
		_ = os.Remove(tmpPath)
	}

	if _, err := tmpFile.Write(buf.Bytes()); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return err
	}
	// shortcut: skips FlushFileBuffers for ~10-30ms switch latency; atomic temp+rename guards normal crashes, upgrade only if power-loss durability is required
	if err := tmpFile.Close(); err != nil {
		cleanup()
		return err
	}

	var renameErr error
	attempts := 1
	if runtime.GOOS == "windows" {
		attempts = 3
	}
	for i := 0; i < attempts; i++ {
		renameErr = os.Rename(tmpPath, path)
		if renameErr == nil {
			return nil
		}
		if i+1 < attempts {
			time.Sleep(10 * time.Millisecond)
		}
	}
	cleanup()
	return renameErr
}

// LoadState reads agy-theme-state.json merged over DefaultState(), normalizing legacy enabled=false && vim=false to nil.
func LoadState(env Env) State {
	paths := GetConfigPaths(env)
	st := DefaultState()
	if err := ReadJSON(paths.StatePath, &st); err != nil {
		return DefaultState()
	}
	if !st.Enabled && st.Vim != nil && !*st.Vim {
		st.Vim = nil
	}
	return st
}

// SaveState loads the current state, applies patch, persists atomically, and returns the resulting State.
func SaveState(patch func(*State), env Env) (State, error) {
	paths := GetConfigPaths(env)
	next := LoadState(env)
	if patch != nil {
		patch(&next)
	}
	if err := WriteJSONAtomic(paths.StatePath, next, 2); err != nil {
		return State{}, err
	}
	return next, nil
}

// BackupAndUpdateAgySettings snapshots managed keys on first activation and applies mutator to settings.json.
func BackupAndUpdateAgySettings(mutator func(map[string]any), env Env) error {
	paths := GetConfigPaths(env)
	current, err := ReadJSONMap(paths.SettingsPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read %s: %w", paths.SettingsPath, err)
		}
		current = make(map[string]any)
	}

	if _, statErr := os.Stat(paths.BackupPath); os.IsNotExist(statErr) {
		snapshot := make(map[string]any, len(managedSettingsKeys))
		for _, key := range managedSettingsKeys {
			if val, exists := current[key]; exists {
				snapshot[key] = map[string]any{"present": true, "value": val}
			} else {
				snapshot[key] = map[string]any{"present": false}
			}
		}
		if err := WriteJSONAtomic(paths.BackupPath, snapshot, 2); err != nil {
			return err
		}
	}

	if mutator != nil {
		mutator(current)
	}
	return WriteJSONAtomic(paths.SettingsPath, current, 2)
}

// RestoreAgySettings restores managed keys from agy-theme-backup.json and removes the backup file.
func RestoreAgySettings(env Env) bool {
	paths := GetConfigPaths(env)
	snapshot, err := ReadJSONMap(paths.BackupPath)
	if err != nil {
		return false
	}

	current, err := ReadJSONMap(paths.SettingsPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return false
		}
		current = make(map[string]any)
	}

	for _, key := range managedSettingsKeys {
		entry, ok := snapshot[key].(map[string]any)
		present, _ := entry["present"].(bool)
		if ok && present {
			current[key] = entry["value"]
		} else {
			delete(current, key)
		}
	}

	if err := WriteJSONAtomic(paths.SettingsPath, current, 2); err != nil {
		return false
	}
	_ = os.Remove(paths.BackupPath)
	return true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ResolvePluginRoot locates the plugin root directory from env overrides, fallback, or standard install paths.
func ResolvePluginRoot(fallback string, env Env) string {
	paths := GetConfigPaths(env)
	candidates := []string{
		env.Get("PLUGIN_ROOT"),
		env.Get("AGY_PLUGIN_ROOT"),
		fallback,
		filepath.Join(paths.GeminiHome, "config", "plugins", "agy-theme"),
		filepath.Join(paths.GeminiHome, "config", "plugins", "antigravity-cli-ascii-themes"),
		filepath.Join(".agents", "plugins", "agy-theme"),
		filepath.Join(".agents", "plugins", "antigravity-cli-ascii-themes"),
		".",
	}

	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if fileExists(filepath.Join(dir, "engine", "themes-catalog.json")) ||
			fileExists(filepath.Join(dir, "plugin.json")) {
			if abs, err := filepath.Abs(dir); err == nil {
				return abs
			}
			return dir
		}
	}

	if fallback == "" {
		fallback = "."
	}
	if abs, err := filepath.Abs(fallback); err == nil {
		return abs
	}
	return fallback
}
