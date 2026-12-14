package osc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/agy/agy-theme/internal/catalog"
)

func TestBuildApplySequence(t *testing.T) {
	if got := BuildApplySequence(nil); got != "" {
		t.Fatalf("BuildApplySequence(nil) = %q, want empty", got)
	}

	jelly := catalog.GetTheme("jelly")
	if jelly == nil {
		t.Fatal("missing jelly theme")
	}
	got := BuildApplySequence(jelly)
	want := "\x1b]10;" + jelly.FG + "\x07\x1b]11;" + jelly.Panel + "\x07\x1b]12;" + jelly.Accent + "\x07"
	if got != want {
		t.Fatalf("BuildApplySequence(jelly) = %q, want %q", got, want)
	}

	// Fallbacks when fields are empty: panel -> sky -> default, fg -> default, accent -> fg.
	partial := &catalog.Theme{Sky: "#112233"}
	gotPartial := BuildApplySequence(partial)
	wantPartial := "\x1b]10;#e9f4f2\x07\x1b]11;#112233\x07\x1b]12;#e9f4f2\x07"
	if gotPartial != wantPartial {
		t.Fatalf("BuildApplySequence(partial) = %q, want %q", gotPartial, wantPartial)
	}

	empty := &catalog.Theme{}
	gotEmpty := BuildApplySequence(empty)
	wantEmpty := "\x1b]10;#e9f4f2\x07\x1b]11;#0b1520\x07\x1b]12;#e9f4f2\x07"
	if gotEmpty != wantEmpty {
		t.Fatalf("BuildApplySequence(empty) = %q, want %q", gotEmpty, wantEmpty)
	}
}

func TestBuildResetSequence(t *testing.T) {
	want := "\x1b]110\x07\x1b]111\x07\x1b]112\x07"
	if got := BuildResetSequence(); got != want {
		t.Fatalf("BuildResetSequence() = %q, want %q", got, want)
	}
}

func TestWriteToTty(t *testing.T) {
	tmp := t.TempDir()
	ttyFile := filepath.Join(tmp, "fake-tty.out")

	if WriteToTty("", ttyFile) {
		t.Fatal("WriteToTty with empty sequence should return false")
	}

	seq1 := BuildApplySequence(catalog.GetTheme("jelly"))
	if !WriteToTty(seq1, ttyFile) {
		t.Fatal("WriteToTty failed to write to temp tty file")
	}
	seq2 := BuildResetSequence()
	if !WriteToTty(seq2, ttyFile) {
		t.Fatal("WriteToTty failed on second append write")
	}

	raw, err := os.ReadFile(ttyFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != seq1+seq2 {
		t.Fatalf("tty file content = %q, want %q", string(raw), seq1+seq2)
	}

	// Non-existent parent directory should return false without panicking.
	badPath := filepath.Join(tmp, "missing-dir", "sub", "tty")
	if WriteToTty(seq1, badPath) {
		t.Fatal("WriteToTty to invalid path should return false")
	}
}
