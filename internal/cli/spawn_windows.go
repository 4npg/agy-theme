//go:build windows

package cli

import (
	"errors"
	"os/exec"
	"strconv"
	"syscall"
	"testing"

	"github.com/agy/agy-theme/internal/state"
	"golang.org/x/sys/windows"
)

func spawnDetachedRender(exePath, themeID, glyphs string, animated bool, env state.Env) error {
	if testing.Testing() {
		return errors.New("detached background render disabled during go test")
	}
	cmd := exec.Command(exePath, "_render-bg", themeID, glyphs, strconv.FormatBool(animated))
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Env = envMapToSlice(env)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags:    windows.CREATE_NO_WINDOW | windows.DETACHED_PROCESS,
		NoInheritHandles: true,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
	return nil
}
