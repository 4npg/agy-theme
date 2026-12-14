package hooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/cli"
	"github.com/agy/agy-theme/internal/osc"
	"github.com/agy/agy-theme/internal/state"
)

var themeSlashRe = regexp.MustCompile(`(?i)^/(?:agy-theme:)?theme(?:\s+(.*))?$`)

type preInvocationInput struct {
	HookEventName string `json:"hookEventName"`
	InvocationNum int    `json:"invocationNum"`
	LastUserInput string `json:"lastUserInput"`
}

type preInvocationSystemMessage struct {
	SystemMessage string `json:"systemMessage"`
}

type preInvocationStep struct {
	SystemMessage preInvocationSystemMessage `json:"systemMessage"`
}

type preInvocationResponse struct {
	InjectSteps         []preInvocationStep `json:"injectSteps"`
	TerminationBehavior string              `json:"terminationBehavior"`
}

func stripUTF8BOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
}

func encodeTerminateResponse(message string) ([]byte, error) {
	payload := preInvocationResponse{
		InjectSteps: []preInvocationStep{
			{SystemMessage: preInvocationSystemMessage{SystemMessage: message}},
		},
		TerminationBehavior: "terminate",
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// RunPreInvocation intercepts single-line `/theme ...` and `/agy-theme:theme ...` commands
// on invocationNum == 0, executes them locally, and returns a strict protojson terminate payload
// with zero LLM tokens consumed. All other inputs, errors, and panics fail open with `{}`.
func RunPreInvocation(stdinJSON []byte, opts cli.Options) (out []byte) {
	out = []byte("{}")
	defer func() {
		if r := recover(); r != nil {
			out = []byte("{}")
		}
	}()

	cleaned := bytes.TrimSpace(stripUTF8BOM(stdinJSON))
	if len(cleaned) == 0 {
		return []byte("{}")
	}

	var input preInvocationInput
	if err := json.Unmarshal(cleaned, &input); err != nil {
		return []byte("{}")
	}
	if input.InvocationNum != 0 {
		return []byte("{}")
	}

	trimmed := strings.TrimSpace(input.LastUserInput)
	if trimmed == "" || strings.ContainsAny(trimmed, "\r\n") {
		return []byte("{}")
	}

	matches := themeSlashRe.FindStringSubmatch(trimmed)
	if matches == nil {
		return []byte("{}")
	}

	args := strings.Fields(matches[1])
	if len(args) == 0 {
		args = []string{"list"}
	}

	res := cli.RunThemeCommand(args, opts)
	encoded, err := encodeTerminateResponse(res.Output)
	if err != nil {
		return []byte("{}")
	}
	return encoded
}

// RunSessionStart syncs moved plugin root binary paths into AGY settings.json when enabled
// and optionally restores session OSC backdrop colors, always returning `{}`.
func RunSessionStart(_ []byte, opts cli.Options) (out []byte) {
	out = []byte("{}")
	defer func() {
		if r := recover(); r != nil {
			out = []byte("{}")
		}
	}()

	env := opts.Env
	if env == nil {
		env = state.OSEnv()
	}
	st := state.LoadState(env)
	if !st.Enabled {
		return []byte("{}")
	}

	pluginRoot := opts.PluginRoot
	if pluginRoot == "" {
		pluginRoot = state.ResolvePluginRoot("", env)
	}
	statusLineCmd, titleCmd := cli.BuildCommands(pluginRoot)

	paths := state.GetConfigPaths(env)
	_, backupErr := os.Stat(paths.BackupPath)
	needsSync := backupErr != nil
	if cur, err := state.ReadJSONMap(paths.SettingsPath); err == nil {
		if !needsSync {
			if sl, ok := cur["statusLine"].(map[string]any); ok && sl["command"] != statusLineCmd {
				needsSync = true
			}
			if tt, ok := cur["title"].(map[string]any); ok && tt["command"] != titleCmd {
				needsSync = true
			}
		}
	} else if errors.Is(err, os.ErrNotExist) {
		needsSync = true
	} else {
		// Existing settings.json is malformed or unreadable: fail open without wiping it.
		needsSync = false
	}

	if needsSync {
		_ = state.BackupAndUpdateAgySettings(func(cfg map[string]any) {
			if sl, ok := cfg["statusLine"].(map[string]any); ok && sl["command"] != statusLineCmd {
				sl["command"] = statusLineCmd
			}
			if tt, ok := cfg["title"].(map[string]any); ok && tt["command"] != titleCmd {
				tt["command"] = titleCmd
			}
		}, env)
	}

	if st.Backdrop {
		if th := catalog.GetTheme(st.Theme); th != nil {
			osc.WriteToTty(osc.BuildApplySequence(th), opts.TtyPath)
		}
	}
	return []byte("{}")
}
