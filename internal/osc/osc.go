package osc

import (
	"fmt"
	"os"
	"runtime"

	"github.com/agy/agy-theme/internal/catalog"
)

// BuildApplySequence builds OSC 10/11/12 escape sequences to set terminal foreground, background, and cursor colors.
func BuildApplySequence(t *catalog.Theme) string {
	if t == nil {
		return ""
	}
	fg := t.FG
	if fg == "" {
		fg = "#e9f4f2"
	}
	bg := t.Panel
	if bg == "" {
		bg = t.Sky
	}
	if bg == "" {
		bg = "#0b1520"
	}
	cursor := t.Accent
	if cursor == "" {
		cursor = fg
	}
	return fmt.Sprintf("\x1b]10;%s\x07\x1b]11;%s\x07\x1b]12;%s\x07", fg, bg, cursor)
}

// BuildResetSequence builds OSC 110/111/112 escape sequences to reset terminal colors to defaults.
func BuildResetSequence() string {
	return "\x1b]110\x07\x1b]111\x07\x1b]112\x07"
}

// WriteToTty writes an OSC sequence to ttyPath (or CONOUT$ on Windows / /dev/tty on Unix when ttyPath is empty).
func WriteToTty(seq, ttyPath string) bool {
	if seq == "" {
		return false
	}

	target := ttyPath
	flags := os.O_WRONLY | os.O_APPEND | os.O_CREATE
	if target == "" {
		flags = os.O_WRONLY
		if runtime.GOOS == "windows" {
			target = `\\.\CONOUT$`
		} else {
			target = "/dev/tty"
		}
	}

	f, err := os.OpenFile(target, flags, 0o644)
	if err != nil {
		return false
	}
	_, writeErr := f.WriteString(seq)
	closeErr := f.Close()
	return writeErr == nil && closeErr == nil
}
