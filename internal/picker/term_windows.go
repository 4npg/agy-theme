//go:build windows

package picker

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	winKeyEventType    = 0x0001
	winVKBack          = 0x08
	winVKTab           = 0x09
	winVKReturn        = 0x0D
	winVKEscape        = 0x1B
	winVKPrior         = 0x21
	winVKNext          = 0x22
	winVKUp            = 0x26
	winVKDown          = 0x28
	winLeftCtrlMask    = 0x0008
	winRightCtrlMask   = 0x0004
	winCtrlPressedMask = winLeftCtrlMask | winRightCtrlMask
)

var (
	kernel32DLL           = windows.NewLazySystemDLL("kernel32.dll")
	procReadConsoleInputW = kernel32DLL.NewProc("ReadConsoleInputW")
)

type winKeyEventRecord struct {
	KeyDown         int32
	RepeatCount     uint16
	VirtualKeyCode  uint16
	VirtualScanCode uint16
	UnicodeChar     uint16
	ControlKeyState uint32
}

type winInputRecord struct {
	EventType uint16
	_         uint16
	KeyEvent  winKeyEventRecord
}

type winTerminal struct {
	inHandle    windows.Handle
	outHandle   windows.Handle
	origInMode  uint32
	origOutMode uint32
	closed      bool
}

// IsInteractiveTTY returns true only when both stdin and stdout are attached to a Win32 console (including ConPTY).
func IsInteractiveTTY() bool {
	var inMode, outMode uint32
	inErr := windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &inMode)
	outErr := windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &outMode)
	return inErr == nil && outErr == nil
}

func pickerInputMode(orig uint32) uint32 {
	clearMask := uint32(windows.ENABLE_LINE_INPUT |
		windows.ENABLE_ECHO_INPUT |
		windows.ENABLE_PROCESSED_INPUT |
		windows.ENABLE_VIRTUAL_TERMINAL_INPUT)
	return (orig &^ clearMask) | windows.ENABLE_WINDOW_INPUT
}

// OpenTerminal switches stdin/stdout into raw Win32 console + VT output mode and returns a restorable Terminal.
func OpenTerminal() (Terminal, error) {
	inHandle := windows.Handle(os.Stdin.Fd())
	outHandle := windows.Handle(os.Stdout.Fd())

	var origInMode, origOutMode uint32
	if err := windows.GetConsoleMode(inHandle, &origInMode); err != nil {
		return nil, errors.New("stdin is not an interactive Windows console")
	}
	if err := windows.GetConsoleMode(outHandle, &origOutMode); err != nil {
		return nil, errors.New("stdout is not an interactive Windows console")
	}

	newInMode := pickerInputMode(origInMode)
	if err := windows.SetConsoleMode(inHandle, newInMode); err != nil {
		return nil, err
	}

	newOutMode := origOutMode | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	if err := windows.SetConsoleMode(outHandle, newOutMode); err != nil {
		_ = windows.SetConsoleMode(inHandle, origInMode)
		return nil, err
	}

	return &winTerminal{
		inHandle:    inHandle,
		outHandle:   outHandle,
		origInMode:  origInMode,
		origOutMode: origOutMode,
	}, nil
}

func (t *winTerminal) Size() (int, int) {
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(t.outHandle, &info); err != nil {
		return 80, 24
	}
	w := int(info.Window.Right-info.Window.Left) + 1
	h := int(info.Window.Bottom-info.Window.Top) + 1
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	return w, h
}

func (t *winTerminal) ReadKey() (Key, error) {
	for {
		var rec winInputRecord
		var count uint32
		r1, _, callErr := procReadConsoleInputW.Call(
			uintptr(t.inHandle),
			uintptr(unsafe.Pointer(&rec)),
			1,
			uintptr(unsafe.Pointer(&count)),
		)
		if r1 == 0 {
			return Key{}, callErr
		}
		if count == 0 || rec.EventType != winKeyEventType {
			continue
		}
		ev := rec.KeyEvent
		if ev.KeyDown == 0 {
			continue
		}

		if ev.UnicodeChar == 3 || (ev.VirtualKeyCode == 'C' && (ev.ControlKeyState&winCtrlPressedMask) != 0) {
			return Key{Kind: KeyCtrlC}, nil
		}

		switch ev.VirtualKeyCode {
		case winVKEscape:
			return Key{Kind: KeyEsc}, nil
		case winVKUp:
			return Key{Kind: KeyUp}, nil
		case winVKDown:
			return Key{Kind: KeyDown}, nil
		case winVKPrior:
			return Key{Kind: KeyPageUp}, nil
		case winVKNext:
			return Key{Kind: KeyPageDown}, nil
		case winVKReturn:
			return Key{Kind: KeyEnter}, nil
		case winVKTab:
			return Key{Kind: KeyTab}, nil
		case winVKBack:
			return Key{Kind: KeyBackspace}, nil
		default:
			if ev.UnicodeChar >= 0x20 {
				return Key{Kind: KeyRune, Rune: rune(ev.UnicodeChar)}, nil
			}
		}
	}
}

func (t *winTerminal) Write(s string) {
	_, _ = os.Stdout.WriteString(s)
}

func (t *winTerminal) Close() error {
	if t.closed {
		return nil
	}
	t.closed = true
	_ = windows.SetConsoleMode(t.inHandle, t.origInMode)
	_ = windows.SetConsoleMode(t.outHandle, t.origOutMode)
	return nil
}
