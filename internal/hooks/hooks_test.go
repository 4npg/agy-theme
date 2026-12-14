package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agy/agy-theme/internal/cli"
	"github.com/agy/agy-theme/internal/state"
)

func makeTempHookEnv(t *testing.T, initialSettings map[string]any) (string, state.ConfigPaths, string, state.Env) {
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
	return tmp, paths, ttyPath, env
}

func assertTerminateResponse(t *testing.T, raw []byte, wantSubstring string) {
	t.Helper()
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid hook JSON %q: %v", string(raw), err)
	}
	if parsed["terminationBehavior"] != "terminate" {
		t.Fatalf("terminationBehavior = %v, want terminate; raw=%s", parsed["terminationBehavior"], string(raw))
	}
	if _, hasErr := parsed["errorMessage"]; hasErr {
		t.Fatalf("hook output must NOT include errorMessage: %s", string(raw))
	}
	steps, ok := parsed["injectSteps"].([]any)
	if !ok || len(steps) != 1 {
		t.Fatalf("expected 1 injectStep, got %v; raw=%s", parsed["injectSteps"], string(raw))
	}
	stepMap, ok := steps[0].(map[string]any)
	if !ok {
		t.Fatalf("unexpected step shape: %T", steps[0])
	}
	sysMsg, ok := stepMap["systemMessage"].(map[string]any)
	if !ok {
		t.Fatalf("missing systemMessage object: %+v", stepMap)
	}
	if _, hasMeta := sysMsg["metadata"]; hasMeta {
		t.Fatalf("systemMessage must NOT contain metadata key (causes agy.exe protojson panic): %s", string(raw))
	}
	msgText, _ := sysMsg["systemMessage"].(string)
	if wantSubstring != "" && !strings.Contains(msgText, wantSubstring) {
		t.Fatalf("systemMessage %q missing %q", msgText, wantSubstring)
	}
}

func TestRunPreInvocationMatchesAndTerminatesZeroTokens(t *testing.T) {
	_, paths, ttyPath, env := makeTempHookEnv(t, map[string]any{"colorScheme": "dark"})
	opts := cli.Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

	// /theme boats
	out := RunPreInvocation([]byte(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme boats"}`), opts)
	assertTerminateResponse(t, out, "Paper Boats")
	if st := state.LoadState(env); !st.Enabled || st.Theme != "boats" {
		t.Fatalf("expected boats state updated by PreInvocation, got %+v", st)
	}
	settings, err := state.ReadJSONMap(paths.SettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if settings["colorScheme"] != "light" {
		t.Fatalf("expected settings updated to light, got %v", settings["colorScheme"])
	}

	// /agy-theme:theme status (case-insensitive prefix)
	outStatus := RunPreInvocation([]byte(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"  /AGY-THEME:theme status  "}`), opts)
	assertTerminateResponse(t, outStatus, "theme: boats")

	// /theme (empty args -> list)
	outList := RunPreInvocation([]byte(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme"}`), opts)
	assertTerminateResponse(t, outList, "AGY Theme (53 scenes)")

	// Typo / unknown subcommand MUST STILL terminate (never leak to LLM!).
	outTypo := RunPreInvocation([]byte(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme unknown_xyz"}`), opts)
	assertTerminateResponse(t, outTypo, `Unknown theme or subcommand "unknown_xyz"`)
}

func TestRunPreInvocationFailOpenPassthrough(t *testing.T) {
	_, _, ttyPath, env := makeTempHookEnv(t, map[string]any{"colorScheme": "dark"})
	opts := cli.Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}

	cases := []struct {
		name string
		raw  string
	}{
		{"unrelated prefix /theme-other", `{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme-other"}`},
		{"multi-line prompt LF", `{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme boats\nexplain this"}`},
		{"multi-line prompt CR", `{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"/theme boats\rexplain this"}`},
		{"normal prompt hello", `{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"hello"}`},
		{"mid-prompt slash", `{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"please run /theme boats"}`},
		{"invocationNum 1", `{"hookEventName":"PreInvocation","invocationNum":1,"lastUserInput":"/theme boats"}`},
		{"malformed json", `{bad-json`},
		{"empty stdin", ``},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := string(RunPreInvocation([]byte(tc.raw), opts))
			if got != "{}" {
				t.Fatalf("got %q, want {}", got)
			}
		})
	}
	if st := state.LoadState(env); st.Enabled {
		t.Fatalf("passthrough cases must not mutate state, got %+v", st)
	}
}

func TestRunSessionStartSyncsMovedPluginRootAndPreservesSettings(t *testing.T) {
	_, paths, ttyPath, env := makeTempHookEnv(t, map[string]any{
		"colorScheme":   "terminal",
		"altScreenMode": "default",
	})
	oldRoot := filepath.Join(t.TempDir(), "old-root")
	newRoot := filepath.Join(t.TempDir(), "new-root")

	// Disabled / uninitialized: must NOT touch settings.json.
	if got := string(RunSessionStart([]byte(`{}`), cli.Options{Env: env, PluginRoot: newRoot, TtyPath: ttyPath})); got != "{}" {
		t.Fatalf("SessionStart disabled = %q, want {}", got)
	}
	before, err := state.ReadJSONMap(paths.SettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := before["statusLine"]; exists {
		t.Fatalf("SessionStart while disabled must not touch settings.json: %+v", before)
	}

	// Activate on oldRoot, verify backup created, then move pluginRoot -> newRoot and run SessionStart.
	if res := cli.RunThemeCommand([]string{"catnap"}, cli.Options{Env: env, PluginRoot: oldRoot, TtyPath: ttyPath}); res.ExitCode != 0 {
		t.Fatalf("catnap activation failed: %v", res.Output)
	}
	backupBefore, err := state.ReadJSONMap(paths.BackupPath)
	if err != nil {
		t.Fatal(err)
	}

	out := string(RunSessionStart([]byte(`{}`), cli.Options{Env: env, PluginRoot: newRoot, TtyPath: ttyPath}))
	if out != "{}" {
		t.Fatalf("SessionStart output = %q, want {}", out)
	}

	after, err := state.ReadJSONMap(paths.SettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	wantSL, wantTT := cli.BuildCommands(newRoot)
	if after["statusLine"].(map[string]any)["command"] != wantSL {
		t.Fatalf("statusLine.command = %v, want %q", after["statusLine"].(map[string]any)["command"], wantSL)
	}
	if after["title"].(map[string]any)["command"] != wantTT {
		t.Fatalf("title.command = %v, want %q", after["title"].(map[string]any)["command"], wantTT)
	}
	if after["altScreenMode"] != "default" {
		t.Fatalf("altScreenMode mutated: %v", after["altScreenMode"])
	}
	backupAfter, err := state.ReadJSONMap(paths.BackupPath)
	if err != nil || backupAfter["colorScheme"].(map[string]any)["value"] != backupBefore["colorScheme"].(map[string]any)["value"] {
		t.Fatalf("backup mutated by SessionStart")
	}

	// Also upgrades legacy Node.js statusLine/title commands cleanly.
	_ = state.BackupAndUpdateAgySettings(func(cfg map[string]any) {
		cfg["statusLine"].(map[string]any)["command"] = `node "C:\old\scripts\statusline.mjs"`
		cfg["title"].(map[string]any)["command"] = `node "C:\old\scripts\title.mjs"`
	}, env)
	if got := string(RunSessionStart([]byte(`{}`), cli.Options{Env: env, PluginRoot: newRoot, TtyPath: ttyPath})); got != "{}" {
		t.Fatalf("SessionStart upgrade = %q", got)
	}
	upgraded, _ := state.ReadJSONMap(paths.SettingsPath)
	if upgraded["statusLine"].(map[string]any)["command"] != wantSL || upgraded["title"].(map[string]any)["command"] != wantTT {
		t.Fatalf("expected legacy node commands upgraded to %q / %q, got %+v", wantSL, wantTT, upgraded)
	}

	// When backdrop == true, SessionStart emits OSC apply sequence to ttyPath.
	if res := cli.RunThemeCommand([]string{"backdrop", "on"}, cli.Options{Env: env, PluginRoot: newRoot, TtyPath: ttyPath}); res.ExitCode != 0 {
		t.Fatalf("backdrop on failed: %v", res.Output)
	}
	tty2 := filepath.Join(t.TempDir(), "session-tty")
	if got := string(RunSessionStart([]byte(`{}`), cli.Options{Env: env, PluginRoot: newRoot, TtyPath: tty2})); got != "{}" {
		t.Fatalf("SessionStart with backdrop = %q", got)
	}
	if _, err := os.Stat(tty2); err != nil {
		t.Fatalf("expected SessionStart to emit OSC apply when backdrop=true: %v", err)
	}
}

func TestRunSessionStartNeverOverwritesMalformedSettings(t *testing.T) {
	malformed := `{"model":"Gemini","altScreenMode":`

	for _, withBackup := range []bool{true, false} {
		name := "without_backup"
		if withBackup {
			name = "with_backup"
		}
		t.Run(name, func(t *testing.T) {
			_, paths, ttyPath, env := makeTempHookEnv(t, nil)
			if _, err := state.SaveState(func(s *state.State) {
				s.Enabled = true
				s.Theme = "catnap"
			}, env); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(paths.SettingsPath), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(paths.SettingsPath, []byte(malformed), 0o644); err != nil {
				t.Fatal(err)
			}

			backupContent := `{"colorScheme":{"present":true,"value":"dark"}}`
			if withBackup {
				if err := os.WriteFile(paths.BackupPath, []byte(backupContent), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			out := string(RunSessionStart([]byte(`{}`), cli.Options{Env: env, PluginRoot: t.TempDir(), TtyPath: ttyPath}))
			if out != "{}" {
				t.Fatalf("SessionStart output = %q, want {}", out)
			}

			after, err := os.ReadFile(paths.SettingsPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != malformed {
				t.Fatalf("malformed settings.json was overwritten! got %q, want %q", string(after), malformed)
			}

			if withBackup {
				bAfter, err := os.ReadFile(paths.BackupPath)
				if err != nil {
					t.Fatal(err)
				}
				if string(bAfter) != backupContent {
					t.Fatalf("backup file mutated: got %q, want %q", string(bAfter), backupContent)
				}
			} else {
				if _, err := os.Stat(paths.BackupPath); !os.IsNotExist(err) {
					t.Fatalf("backup file must not be created when settings.json is malformed")
				}
			}
		})
	}
}
