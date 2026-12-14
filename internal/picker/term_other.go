//go:build !windows

package picker

import "errors"

// IsInteractiveTTY returns false on non-Windows platforms.
func IsInteractiveTTY() bool {
	return false
}

// OpenTerminal returns an unsupported error on non-Windows platforms.
func OpenTerminal() (Terminal, error) {
	return nil, errors.New("interactive live picker is only supported on Windows Terminal")
}
