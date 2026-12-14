//go:build windows

package picker

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestPickerInputModeClearsVTInput(t *testing.T) {
	orig := uint32(windows.ENABLE_LINE_INPUT |
		windows.ENABLE_ECHO_INPUT |
		windows.ENABLE_PROCESSED_INPUT |
		windows.ENABLE_VIRTUAL_TERMINAL_INPUT |
		windows.ENABLE_EXTENDED_FLAGS)

	got := pickerInputMode(orig)

	for _, forbidden := range []struct {
		name string
		flag uint32
	}{
		{"ENABLE_LINE_INPUT", windows.ENABLE_LINE_INPUT},
		{"ENABLE_ECHO_INPUT", windows.ENABLE_ECHO_INPUT},
		{"ENABLE_PROCESSED_INPUT", windows.ENABLE_PROCESSED_INPUT},
		{"ENABLE_VIRTUAL_TERMINAL_INPUT", windows.ENABLE_VIRTUAL_TERMINAL_INPUT},
	} {
		if got&forbidden.flag != 0 {
			t.Errorf("pickerInputMode did not clear %s (got=0x%x)", forbidden.name, got)
		}
	}
	if got&windows.ENABLE_EXTENDED_FLAGS == 0 {
		t.Errorf("pickerInputMode unexpectedly cleared unrelated flag ENABLE_EXTENDED_FLAGS")
	}
}
