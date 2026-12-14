package statusline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/agy/agy-theme/internal/state"
)

func makeTempEnv(t *testing.T) (string, state.Env) {
	t.Helper()
	tmp := t.TempDir()
	return tmp, state.Env{
		"HOME":        tmp,
		"USERPROFILE": tmp,
		"GEMINI_HOME": filepath.Join(tmp, ".gemini"),
	}
}

const samplePayloadJSON = `{
  "cwd": "C:\\work\\demo",
  "conversation_title": "Fix auth bug",
  "model": { "id": "Gemini 4 Hydrogen (High)", "display_name": "Gemini 4 Hydrogen (High)", "effort": "high" },
  "workspace": { "current_dir": "C:\\work\\demo", "project_dir": "C:\\work\\demo" },
  "context_window": { "used_percentage": 27.4 },
  "quota": { "gemini-weekly": { "remaining_fraction": 0.88 } },
  "agent_state": "working",
  "cycle_mode": "auto",
  "sandbox": { "enabled": true },
  "subagents": [{ "name": "research", "role": "Reviewer", "status": "running" }],
  "artifact_count": 2,
  "task_count": 1,
  "terminal_width": 110,
  "vim": { "mode": "INSERT" }
}`

func TestRenderStatusLineBannerAndPills(t *testing.T) {
	_, env := makeTempEnv(t)
	if _, err := state.SaveState(func(s *state.State) {
		s.Enabled = true
		s.Theme = "jelly"
		s.BannerRows = 3
		s.PillsStyle = "pills"
		s.Animated = true
	}, env); err != nil {
		t.Fatal(err)
	}

	out := RenderStatusLine([]byte(samplePayloadJSON), env, 2500)
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("expected trailing newline in statusline output")
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 lines (3 banner + 1 pills), got %d:\n%s", len(lines), out)
	}

	pillPlain := stripANSI(lines[3])
	for _, want := range []string{"INS", "auto", "Gemini 4 Hydrogen · high", "demo", "88%", "27%"} {
		if !strings.Contains(pillPlain, want) {
			t.Errorf("pills line %q missing %q", pillPlain, want)
		}
	}
	if !strings.Contains(lines[3], "\uE0B6") || !strings.Contains(lines[3], "\uE0B4") {
		t.Errorf("expected Powerline cap glyphs in pills mode, got %q", lines[3])
	}
	if w := utf8.RuneCountInString(pillPlain); w > 110 {
		t.Errorf("pills visual width = %d, want <= 110", w)
	}

	// Deterministic nowMs: animated banner changes across timestamps.
	outLater := RenderStatusLine([]byte(samplePayloadJSON), env, 8500)
	if outLater == out {
		t.Errorf("expected animated banner output to vary with nowMs")
	}
}

func TestRenderStatusLinePillsOnlyMinimalNarrowAndDisabled(t *testing.T) {
	_, env := makeTempEnv(t)
	if _, err := state.SaveState(func(s *state.State) {
		s.Enabled = true
		s.Theme = "jelly"
	}, env); err != nil {
		t.Fatal(err)
	}

	// Default enabled state has bannerRows: 0 (pills only).
	defaultOut := RenderStatusLine([]byte(samplePayloadJSON), env, 1000)
	defaultLines := strings.Split(strings.TrimSuffix(defaultOut, "\n"), "\n")
	if len(defaultLines) != 1 {
		t.Fatalf("expected 1 line when bannerRows=0, got %d", len(defaultLines))
	}
	if !strings.Contains(stripANSI(defaultLines[0]), "INS") {
		t.Fatalf("expected INS mode in default pills output: %q", stripANSI(defaultLines[0]))
	}

	// Minimal pills mode.
	if _, err := state.SaveState(func(s *state.State) {
		s.Theme = "aurora"
		s.BannerRows = 0
		s.PillsStyle = "minimal"
	}, env); err != nil {
		t.Fatal(err)
	}
	minOut := RenderStatusLine([]byte(samplePayloadJSON), env, 1000)
	minLines := strings.Split(strings.TrimSuffix(minOut, "\n"), "\n")
	if len(minLines) != 1 {
		t.Fatalf("expected 1 line in minimal mode, got %d", len(minLines))
	}
	minPlain := stripANSI(minLines[0])
	if !strings.Contains(minPlain, "│") {
		t.Fatalf("expected minimal separator '│', got %q", minPlain)
	}
	if strings.Contains(minPlain, "\uE0B6") {
		t.Fatalf("minimal pills should not contain Powerline cap glyph: %q", minPlain)
	}

	// Narrow width truncation.
	narrowPayload := strings.Replace(samplePayloadJSON, `"terminal_width": 110`, `"terminal_width": 30`, 1)
	narrowOut := RenderStatusLine([]byte(narrowPayload), env, 1000)
	narrowPlain := stripANSI(strings.TrimSuffix(narrowOut, "\n"))
	if w := utf8.RuneCountInString(narrowPlain); w > 30 {
		t.Fatalf("narrow width visual len = %d (%q), want <= 30", w, narrowPlain)
	}

	// pillsStyle: off with bannerRows: 0 -> empty.
	if _, err := state.SaveState(func(s *state.State) {
		s.PillsStyle = "off"
		s.BannerRows = 0
	}, env); err != nil {
		t.Fatal(err)
	}
	if got := RenderStatusLine([]byte(samplePayloadJSON), env, 1000); got != "" {
		t.Fatalf("expected empty output when bannerRows=0 and pillsStyle=off, got %q", got)
	}

	// Disabled state -> empty.
	if _, err := state.SaveState(func(s *state.State) {
		s.Enabled = false
		s.BannerRows = 3
		s.PillsStyle = "pills"
	}, env); err != nil {
		t.Fatal(err)
	}
	if got := RenderStatusLine([]byte(samplePayloadJSON), env, 1000); got != "" {
		t.Fatalf("expected empty output when disabled, got %q", got)
	}
}

func TestRenderStatusLineMalformedAndEmptyStdin(t *testing.T) {
	_, env := makeTempEnv(t)
	if _, err := state.SaveState(func(s *state.State) {
		s.Enabled = true
		s.Theme = "jelly"
	}, env); err != nil {
		t.Fatal(err)
	}

	for _, raw := range [][]byte{nil, []byte(""), []byte("   \n"), []byte("{bad-json"), []byte("null"), []byte("[1,2,3]")} {
		if got := RenderStatusLine(raw, env, 1000); got != "" {
			t.Errorf("RenderStatusLine(%q) = %q, want empty", string(raw), got)
		}
	}

	// Valid empty JSON object should still render when enabled.
	if got := RenderStatusLine([]byte("{}"), env, 1000); got == "" {
		t.Fatalf("RenderStatusLine({}) returned empty when enabled")
	}
}

func TestRenderStatusLineZeroQuotaAndGitBranch(t *testing.T) {
	tmp, env := makeTempEnv(t)
	if _, err := state.SaveState(func(s *state.State) {
		s.Enabled = true
		s.Theme = "jelly"
		s.PillsStyle = "minimal"
	}, env); err != nil {
		t.Fatal(err)
	}

	// Fake repo directory with .git/HEAD
	repoDir := filepath.Join(tmp, "work", "my-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".git", "HEAD"), []byte("ref: refs/heads/feat/go-port\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(repoDir, "pkg")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}

	quotedSubDir, err := json.Marshal(subDir)
	if err != nil {
		t.Fatal(err)
	}
	payload := `{"cwd":` + string(quotedSubDir) + `,"quota":{"weekly":{"remaining_fraction":0}},"terminal_width":120}`
	out := stripANSI(RenderStatusLine([]byte(payload), env, 1000))
	if !strings.Contains(out, "pkg @feat/go-port") {
		t.Errorf("expected git branch in statusline, got %q", out)
	}
	if !strings.Contains(out, "q:0%") {
		t.Errorf("expected explicit 0%% quota pill, got %q", out)
	}
}

func TestRenderTitlePlainTextAndEdgeCases(t *testing.T) {
	title := RenderTitle([]byte(samplePayloadJSON))
	if strings.Contains(title, "\x1b[") {
		t.Fatalf("title must not contain ANSI escapes: %q", title)
	}
	if strings.ContainsAny(title, "\r\n") {
		t.Fatalf("title must be single line: %q", title)
	}
	for _, want := range []string{"⚡ agy", "demo", "Gemini 4 Hydrogen", "Fix auth bug"} {
		if !strings.Contains(title, want) {
			t.Errorf("title %q missing %q", title, want)
		}
	}

	// Empty stdin -> empty string; malformed -> safe plain fallback without ANSI.
	if got := RenderTitle([]byte("")); got != "" {
		t.Errorf("RenderTitle empty = %q, want empty", got)
	}
	if got := RenderTitle([]byte("{bad-json")); got != "✦ agy" {
		t.Errorf("RenderTitle malformed = %q, want %q", got, "✦ agy")
	}

	// Long/control-char conversation title is sanitized and bounded to 36 runes.
	longTitle := `{"agent_state":"idle","conversation_title":"line1\nline2\t\u001b[31m0123456789abcdefghijklmnopqrstuvwxyz"}`
	sanitized := RenderTitle([]byte(longTitle))
	if strings.ContainsAny(sanitized, "\x1b\r\n\t") {
		t.Fatalf("sanitized title contains control chars: %q", sanitized)
	}
}

func TestRenderStatusLineExtremeTerminalWidthFloatClamp(t *testing.T) {
	_, env := makeTempEnv(t)
	if _, err := state.SaveState(func(s *state.State) {
		s.Enabled = true
		s.Theme = "jelly"
		s.BannerRows = 1
		s.PillsStyle = "off"
	}, env); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		widthJSON string
		wantWidth int
	}{
		{"huge_float_clamped_to_240", `1e100`, 240},
		{"tiny_float_clamped_to_20", `5`, 20},
		{"zero_uses_default_100", `0`, 100},
		{"negative_uses_default_100", `-12`, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := `{"terminal_width":` + tc.widthJSON + `}`
			out := RenderStatusLine([]byte(in), env, 1000)
			line := stripANSI(strings.TrimSuffix(out, "\n"))
			if got := utf8.RuneCountInString(line); got != tc.wantWidth {
				t.Fatalf("banner width for terminal_width=%s = %d, want %d", tc.widthJSON, got, tc.wantWidth)
			}
		})
	}
}
