package statusline

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

var (
	titleModelEffortRe = regexp.MustCompile(`\s*\([^)]*\)\s*$`)
	titleControlRe     = regexp.MustCompile(`[\x00-\x1f\x7f]`)
)

// RenderTitle renders a plain single-line terminal window title without ANSI escapes.
// Returns "" on empty stdin and "✦ agy" on malformed JSON.
func RenderTitle(stdinJSON []byte) string {
	cleaned := bytes.TrimSpace(stripUTF8BOM(stdinJSON))
	if len(cleaned) == 0 {
		return ""
	}
	if bytes.Equal(cleaned, []byte("null")) {
		return "✦ agy"
	}
	var data payload
	if err := json.Unmarshal(cleaned, &data); err != nil {
		return "✦ agy"
	}

	icons := map[string]string{
		"idle":           "✦",
		"working":        "⚡",
		"tool_use":       "⚙",
		"reviewing":      "◈",
		"authenticating": "⌘",
		"initializing":   "◌",
		"error":          "✕",
	}
	icon := icons[data.AgentState]
	if icon == "" {
		icon = "✦"
	}

	dir := data.Cwd
	if data.Workspace != nil && data.Workspace.CurrentDir != "" {
		dir = data.Workspace.CurrentDir
	}
	folder := pathBase(dir)
	if folder == "" {
		folder = "agy"
	}

	model := ""
	if data.Model != nil {
		model = data.Model.DisplayName
		if model == "" {
			model = data.Model.ID
		}
		model = strings.TrimSpace(titleModelEffortRe.ReplaceAllString(model, ""))
	}

	parts := []string{icon + " agy", folder}
	if model != "" {
		parts = append(parts, model)
	}
	if data.ConversationTitle != "" {
		conv := strings.NewReplacer("\r", " ", "\n", " ", "\t", " ", "\x1b", " ").Replace(data.ConversationTitle)
		runes := []rune(conv)
		if len(runes) > 36 {
			conv = string(runes[:36])
		}
		parts = append(parts, conv)
	}

	return titleControlRe.ReplaceAllString(strings.Join(parts, " · "), "")
}
