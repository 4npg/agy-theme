package statusline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/render"
	"github.com/agy/agy-theme/internal/state"
)

const (
	ansiReset = "\x1b[0m"
	ansiBold  = "\x1b[1m"
	capLeft   = "\uE0B6"
	capRight  = "\uE0B4"
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

type modelInfo struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Effort      string `json:"effort"`
}

type workspaceInfo struct {
	CurrentDir string `json:"current_dir"`
	ProjectDir string `json:"project_dir"`
}

type contextWindowInfo struct {
	UsedPercentage *float64 `json:"used_percentage"`
}

type quotaEntry struct {
	RemainingFraction *float64 `json:"remaining_fraction"`
}

type sandboxInfo struct {
	Enabled bool `json:"enabled"`
}

type subagentInfo struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

type vimInfo struct {
	Mode string `json:"mode"`
}

type payload struct {
	Cwd               string                 `json:"cwd"`
	ConversationTitle string                 `json:"conversation_title"`
	Model             *modelInfo             `json:"model"`
	Workspace         *workspaceInfo         `json:"workspace"`
	ContextWindow     *contextWindowInfo     `json:"context_window"`
	Quota             map[string]*quotaEntry `json:"quota"`
	AgentState        string                 `json:"agent_state"`
	CycleMode         string                 `json:"cycle_mode"`
	Sandbox           *sandboxInfo           `json:"sandbox"`
	Subagents         []subagentInfo         `json:"subagents"`
	ArtifactCount     int                    `json:"artifact_count"`
	TaskCount         int                    `json:"task_count"`
	TerminalWidth     float64                `json:"terminal_width"`
	Vim               *vimInfo               `json:"vim"`
}

type dualSpec struct {
	leftBg   string
	leftFg   string
	leftText string
}

func stripUTF8BOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
}

func parsePayload(stdinJSON []byte) (*payload, bool) {
	cleaned := bytes.TrimSpace(stripUTF8BOM(stdinJSON))
	if len(cleaned) == 0 || bytes.Equal(cleaned, []byte("null")) {
		return nil, false
	}
	var p payload
	if err := json.Unmarshal(cleaned, &p); err != nil {
		return nil, false
	}
	return &p, true
}

func hexToRGB(hex string) (uint8, uint8, uint8) {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if h == "" {
		h = "1f2335"
	}
	parseByte := func(start, end int) uint8 {
		if start >= len(h) {
			return 0
		}
		if end > len(h) {
			end = len(h)
		}
		v, err := strconv.ParseUint(h[start:end], 16, 8)
		if err != nil {
			return 0
		}
		return uint8(v)
	}
	return parseByte(0, 2), parseByte(2, 4), parseByte(4, 6)
}

func fgSeq(hex string) string {
	r, g, b := hexToRGB(hex)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

func bgSeq(hex string) string {
	r, g, b := hexToRGB(hex)
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b)
}

func stripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}

func visualLen(s string) int {
	return utf8.RuneCountInString(stripANSI(s))
}

func formatPill(bgHex, fgHex, text string, bold bool) string {
	b := ""
	if bold {
		b = ansiBold
	}
	return fgSeq(bgHex) + capLeft + ansiReset +
		bgSeq(bgHex) + fgSeq(fgHex) + b + " " + text + " " + ansiReset +
		fgSeq(bgHex) + capRight + ansiReset
}

func formatDualPill(leftBg, leftFg, leftText, rightBg, rightFg, rightText string) string {
	return fgSeq(leftBg) + capLeft + ansiReset +
		bgSeq(leftBg) + fgSeq(leftFg) + ansiBold + " " + leftText + " " + ansiReset +
		bgSeq(rightBg) + fgSeq(rightFg) + " " + rightText + " " + ansiReset +
		fgSeq(rightBg) + capRight + ansiReset
}

func pathBase(dir string) string {
	if dir == "" {
		return ""
	}
	norm := dir
	if runtime.GOOS != "windows" && strings.Contains(norm, `\`) {
		norm = strings.ReplaceAll(norm, `\`, "/")
	}
	b := filepath.Base(norm)
	if b == "" || b == "." || b == "/" || b == `\` {
		return dir
	}
	return b
}

func getGitBranchFast(dir string) string {
	if dir == "" {
		return ""
	}
	cur := dir
	for i := 0; i < 6; i++ {
		headPath := filepath.Join(cur, ".git", "HEAD")
		raw, err := os.ReadFile(headPath)
		if err == nil {
			content := strings.TrimSpace(string(raw))
			if strings.HasPrefix(content, "ref: ") {
				return strings.Replace(content, "ref: refs/heads/", "", 1)
			}
			runes := []rune(content)
			if len(runes) > 7 {
				return string(runes[:7])
			}
			return content
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return ""
}

var statusModelEffortRe = regexp.MustCompile(`(?i)\s*\((Low|Medium|High|XHigh|Max)\)\s*$`)

func formatModel(model *modelInfo) string {
	if model == nil {
		return "agy"
	}
	name := model.DisplayName
	if name == "" {
		name = model.ID
	}
	if name == "" {
		name = "agy"
	}
	name = strings.TrimSpace(statusModelEffortRe.ReplaceAllString(name, ""))
	if model.Effort == "" {
		return name
	}
	effortMap := map[string]string{
		"low":    "low",
		"medium": "med",
		"high":   "high",
		"xhigh":  "xhigh",
		"max":    "max",
	}
	eff := effortMap[strings.ToLower(model.Effort)]
	if eff == "" {
		eff = model.Effort
	}
	return name + " · " + eff
}

func makeBar(pct, width int) string {
	if pct < 0 {
		pct = 0
	} else if pct > 100 {
		pct = 100
	}
	filled := int(math.Floor((float64(pct)/100.0)*float64(width) + 0.5))
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func getLowestQuota(quota map[string]*quotaEntry) (int, bool) {
	if len(quota) == 0 {
		return 0, false
	}
	found := false
	minFrac := 0.0
	for _, entry := range quota {
		if entry != nil && entry.RemainingFraction != nil {
			f := *entry.RemainingFraction
			if !found || f < minFrac {
				minFrac = f
				found = true
			}
		}
	}
	if !found {
		return 0, false
	}
	return int(math.Floor(minFrac*100.0 + 0.5)), true
}

func renderPillsBar(data *payload, palette catalog.PillPalette, width int, style string) string {
	isMinimal := style == "minimal"
	var stateIcons map[string]string
	if isMinimal {
		stateIcons = map[string]string{
			"idle": "✓", "working": "⚡", "tool_use": "⚙",
			"reviewing": "◎", "authenticating": "⌘", "initializing": "◌", "error": "✕",
		}
	} else {
		stateIcons = map[string]string{
			"idle": "󰄬", "working": "󱐋", "tool_use": "󰒓",
			"reviewing": "󰈈", "authenticating": "󰌋", "initializing": "󰔟", "error": "󰅚",
		}
	}

	stateIcon := stateIcons[data.AgentState]
	if stateIcon == "" {
		stateIcon = "✦"
	}
	isBusy := data.AgentState == "working" || data.AgentState == "tool_use"

	modeLabel := stateIcon + " AGY"
	if isBusy {
		modeLabel = stateIcon + " RUN"
	}
	modeColor := palette.Normal
	if isBusy {
		modeColor = palette.Yellow
	}

	if data.Vim != nil && data.Vim.Mode != "" {
		vm := strings.ToUpper(data.Vim.Mode)
		vimPrefix := " "
		if isMinimal {
			vimPrefix = ""
		}
		switch {
		case strings.HasPrefix(vm, "INS"):
			modeLabel = vimPrefix + "INS " + stateIcon
			modeColor = palette.Insert
		case strings.HasPrefix(vm, "VIS"):
			modeLabel = vimPrefix + "VIS " + stateIcon
			modeColor = palette.Visual
		default:
			modeLabel = vimPrefix + "NOR " + stateIcon
			if isBusy {
				modeColor = palette.Yellow
			} else {
				modeColor = palette.Normal
			}
		}
	}

	var leftItems []string
	var rightItems []string

	pushLeft := func(text, bgHex, fgHex string, bold bool, dual *dualSpec) {
		if isMinimal {
			b := ""
			if bold {
				b = ansiBold
			}
			leftItems = append(leftItems, fgSeq(bgHex)+b+text+ansiReset)
		} else if dual != nil {
			leftItems = append(leftItems, formatDualPill(dual.leftBg, dual.leftFg, dual.leftText, bgHex, fgHex, text))
		} else {
			leftItems = append(leftItems, formatPill(bgHex, fgHex, text, bold))
		}
	}

	pushRight := func(text, bgHex, fgHex string, bold bool, dual *dualSpec) {
		if isMinimal {
			b := ""
			if bold {
				b = ansiBold
			}
			rightItems = append(rightItems, fgSeq(fgHex)+b+text+ansiReset)
		} else if dual != nil {
			rightItems = append(rightItems, formatDualPill(dual.leftBg, dual.leftFg, dual.leftText, bgHex, fgHex, text))
		} else {
			rightItems = append(rightItems, formatPill(bgHex, fgHex, text, bold))
		}
	}

	pushLeft(modeLabel, modeColor, palette.DarkText, true, nil)

	if data.CycleMode != "" {
		cmText := data.CycleMode
		cmColor := palette.Accent
		switch data.CycleMode {
		case "auto":
			if isMinimal {
				cmText = "auto"
			} else {
				cmText = "󰁨 auto"
			}
			cmColor = palette.Accent
		case "plan":
			if isMinimal {
				cmText = "plan"
			} else {
				cmText = "󰙅 plan"
			}
			cmColor = palette.Accent2
		case "accept-edits":
			if isMinimal {
				cmText = "edits"
			} else {
				cmText = "󰏫 edits"
			}
			cmColor = palette.Green
		}
		bgHex := palette.Surface
		if isMinimal {
			bgHex = cmColor
		}
		pushLeft(cmText, bgHex, cmColor, true, nil)
	}

	modelStr := formatModel(data.Model)
	var modelDual *dualSpec
	modelBg := palette.Surface
	if isMinimal {
		modelBg = palette.Accent2
	} else {
		modelDual = &dualSpec{leftBg: palette.Accent2, leftFg: palette.DarkText, leftText: "󰚩"}
	}
	pushLeft(modelStr, modelBg, palette.FG, false, modelDual)

	curDir := data.Cwd
	if data.Workspace != nil && data.Workspace.CurrentDir != "" {
		curDir = data.Workspace.CurrentDir
	}
	folder := pathBase(curDir)
	branch := getGitBranchFast(curDir)
	if folder != "" {
		gitPart := ""
		if branch != "" {
			branchPrefix := " "
			if isMinimal {
				branchPrefix = "@"
			}
			gitPart = " " + fgSeq(palette.Accent) + branchPrefix + branch + fgSeq(palette.FG)
		}
		dirLabel := folder + gitPart
		dirBg := palette.Normal
		if !isMinimal {
			dirLabel = fgSeq(palette.Normal) + "󰉋" + fgSeq(palette.FG) + " " + folder + gitPart
			dirBg = palette.Surface
		}
		pushLeft(dirLabel, dirBg, palette.FG, false, nil)
	}

	var badges []string
	runningSub := 0
	for _, s := range data.Subagents {
		if s.Status == "running" {
			runningSub++
		}
	}
	if runningSub > 0 {
		prefix := "󱙺 "
		if isMinimal {
			prefix = "sub:"
		}
		badges = append(badges, fgSeq(palette.Accent2)+prefix+strconv.Itoa(runningSub))
	}
	if data.TaskCount > 0 {
		prefix := "󰑐 "
		if isMinimal {
			prefix = "tsk:"
		}
		badges = append(badges, fgSeq(palette.Yellow)+prefix+strconv.Itoa(data.TaskCount))
	}
	if data.ArtifactCount > 0 {
		prefix := "󰈙 "
		if isMinimal {
			prefix = "art:"
		}
		badges = append(badges, fgSeq(palette.Accent)+prefix+strconv.Itoa(data.ArtifactCount))
	}
	if data.Sandbox != nil && data.Sandbox.Enabled {
		label := "󰒃"
		if isMinimal {
			label = "sbx"
		}
		badges = append(badges, fgSeq(palette.Green)+label)
	}
	if len(badges) > 0 {
		pushRight(strings.Join(badges, " "), palette.Surface, palette.FG, false, nil)
	}

	if quotaPct, ok := getLowestQuota(data.Quota); ok {
		qColor := palette.Red
		if quotaPct > 40 {
			qColor = palette.Green
		} else if quotaPct > 15 {
			qColor = palette.Yellow
		}
		prefix := "󱑂 "
		if isMinimal {
			prefix = "q:"
		}
		pushRight(fmt.Sprintf("%s%d%%", prefix, quotaPct), palette.Surface, qColor, true, nil)
	}

	ctxPct := 0
	if data.ContextWindow != nil && data.ContextWindow.UsedPercentage != nil {
		ctxPct = int(math.Floor(*data.ContextWindow.UsedPercentage + 0.5))
	}
	ctxColor := palette.Accent
	if ctxPct >= 80 {
		ctxColor = palette.Red
	} else if ctxPct >= 50 {
		ctxColor = palette.Yellow
	}
	barWidth := 4
	if width >= 100 {
		barWidth = 6
	}
	bar := makeBar(ctxPct, barWidth)
	var ctxDual *dualSpec
	if !isMinimal {
		ctxDual = &dualSpec{leftBg: ctxColor, leftFg: palette.DarkText, leftText: "󰋊"}
	}
	pushRight(fmt.Sprintf("%s %d%%", bar, ctxPct), palette.Surface, ctxColor, false, ctxDual)

	sep := " "
	if isMinimal {
		sep = " " + fgSeq(palette.Muted) + "│" + ansiReset + " "
	}
	measure := func(items []string) int {
		if len(items) == 0 {
			return 0
		}
		return visualLen(strings.Join(items, sep))
	}

	for measure(leftItems)+measure(rightItems)+2 > width && len(rightItems) > 2 {
		rightItems = rightItems[1:]
	}
	for measure(leftItems)+measure(rightItems)+2 > width && len(leftItems) > 1 {
		leftItems = leftItems[:len(leftItems)-1]
	}
	for measure(leftItems)+measure(rightItems)+2 > width && len(rightItems) > 1 {
		rightItems = rightItems[1:]
	}

	leftStr := strings.Join(leftItems, sep)
	rightStr := strings.Join(rightItems, sep)
	gap := width - visualLen(leftStr) - visualLen(rightStr)
	if gap >= 1 {
		return leftStr + strings.Repeat(" ", gap) + rightStr
	}
	combined := leftStr + " " + rightStr
	if visualLen(combined) <= width {
		return combined
	}
	return rightStr
}

// RenderStatusLine renders the optional ASCII banner and Waybar statusline pills for AGY CLI.
// Returns "" when disabled or when stdinJSON is empty or malformed.
func RenderStatusLine(stdinJSON []byte, env state.Env, nowMs int64) string {
	data, ok := parsePayload(stdinJSON)
	if !ok {
		return ""
	}
	st := state.LoadState(env)
	if !st.Enabled {
		return ""
	}

	themePtr := catalog.GetTheme(st.Theme)
	if themePtr == nil {
		themePtr = catalog.GetTheme("jelly")
	}
	var theme catalog.Theme
	if themePtr != nil {
		theme = *themePtr
	}
	palette := catalog.BuildPillPalette(theme)

	width := 100
	if !math.IsNaN(data.TerminalWidth) && !math.IsInf(data.TerminalWidth, 0) && data.TerminalWidth > 0 {
		w := data.TerminalWidth
		if w < 20 {
			w = 20
		} else if w > 240 {
			w = 240
		}
		width = int(w)
	}
	isBusy := data.AgentState == "working" || data.AgentState == "tool_use"

	var lines []string
	if st.BannerRows > 0 {
		energy := 0.2
		if isBusy {
			energy = 0.8
		}
		bannerLines := render.RenderAsciiBanner(render.BannerOptions{
			ThemeID:  theme.ID,
			Width:    width,
			Rows:     st.BannerRows,
			Glyphs:   st.Glyphs,
			Animated: st.Animated,
			BannerBg: st.BannerBg,
			Energy:   energy,
			NowMs:    nowMs,
		})
		lines = append(lines, bannerLines...)
	}

	pillsStyle := st.PillsStyle
	if pillsStyle == "" {
		if st.MinimalPills {
			pillsStyle = "minimal"
		} else {
			pillsStyle = "pills"
		}
	}
	if pillsStyle != "off" {
		lines = append(lines, renderPillsBar(data, palette, width, pillsStyle))
	}

	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
