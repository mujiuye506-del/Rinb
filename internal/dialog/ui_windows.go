package dialog

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

func terminal(f *os.File) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) == nil
}

// INPUT_RECORD containing a KEY_EVENT_RECORD. Non-key events share this
// 20-byte union and are ignored.
type inputRecord struct {
	event, padding              uint16
	down                        int32
	repeat, virtual, scan, char uint16
	modifiers                   uint32
}

var readConsoleInput = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleInputW")

func readKey(in windows.Handle) key {
	for {
		status, err := windows.WaitForSingleObject(in, 60000)
		if err != nil || status != windows.WAIT_OBJECT_0 {
			return cancel
		}
		var event inputRecord
		var count uint32
		ok, _, _ := readConsoleInput.Call(uintptr(in), uintptr(unsafe.Pointer(&event)), 1, uintptr(unsafe.Pointer(&count)))
		if ok == 0 || count != 1 {
			return cancel
		}
		if event.event != 1 || event.down == 0 {
			continue
		}
		switch event.virtual {
		case 0x1b:
			return cancel
		case 0x10, 0x11, 0x12:
			continue // modifiers alone
		}
		if event.modifiers&0xf != 0 {
			return cancel
		} // Alt or Ctrl
		switch event.virtual {
		case 0x25:
			return yes // VK_LEFT
		case 0x27:
			return no // VK_RIGHT
		case 0x0d:
			return enter
		}
		switch event.char {
		case 'y', 'Y':
			return yes
		case 'n', 'N':
			return no
		default:
			return reset
		}
	}
}

func confirm(title, body string) (ok bool) {
	// Ask has already rejected redirected input and non-interactive callers.
	// Use an independent console handle and normalize the input modes left
	// by the parent shell. Restore them before returning to PowerShell/Bash.
	var out, mode uint32
	if windows.GetConsoleMode(windows.Handle(os.Stderr.Fd()), &out) != nil {
		return false
	}
	name, err := windows.UTF16PtrFromString("CONIN$")
	if err != nil {
		return false
	}
	in, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(in)
	if windows.GetConsoleMode(in, &mode) != nil {
		return false
	}
	raw := mode &^ (windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT | windows.ENABLE_PROCESSED_INPUT | windows.ENABLE_VIRTUAL_TERMINAL_INPUT)
	if windows.SetConsoleMode(in, raw) != nil {
		return false
	}
	defer func() {
		if windows.SetConsoleMode(in, mode) != nil {
			ok = false
		}
	}()
	if windows.FlushConsoleInputBuffer(in) != nil {
		return false
	}
	color := out&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 && os.Getenv("NO_COLOR") == ""
	return selectOption(os.Stderr, title, body, func() key { return readKey(in) }, color)
}

func openKeyboard() *Keyboard {
	in, out := windows.Handle(os.Stdin.Fd()), windows.Handle(os.Stderr.Fd())
	var input, output uint32
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(out, &info) != nil || windows.GetConsoleMode(in, &input) != nil || windows.GetConsoleMode(out, &output) != nil {
		return nil
	}
	if windows.SetConsoleMode(out, output|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING|windows.ENABLE_PROCESSED_OUTPUT) != nil {
		return nil
	}
	raw := input &^ (windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT | windows.ENABLE_PROCESSED_INPUT | windows.ENABLE_VIRTUAL_TERMINAL_INPUT)
	if windows.SetConsoleMode(in, raw) != nil {
		windows.SetConsoleMode(out, output)
		return nil
	}
	return &Keyboard{
		Width: int(info.Window.Right - info.Window.Left + 1), Height: int(info.Window.Bottom - info.Window.Top + 1),
		Close: func() { windows.SetConsoleMode(in, input); windows.SetConsoleMode(out, output) },
		Read: func() rune {
			for {
				var event inputRecord
				var count uint32
				ok, _, _ := readConsoleInput.Call(uintptr(in), uintptr(unsafe.Pointer(&event)), 1, uintptr(unsafe.Pointer(&count)))
				if ok == 0 || count != 1 {
					return 0
				}
				if event.event != 1 || event.down == 0 {
					continue
				}
				switch event.virtual {
				case 0x26:
					return Up
				case 0x28:
					return Down
				case 0x25:
					return Left
				case 0x27:
					return Right
				}
				if event.char != 0 {
					return rune(event.char)
				}
			}
		},
	}
}

// StopRequested drains pending console events during a live display without
// blocking on mouse motion, key releases or window resize events.
func (k *Keyboard) StopRequested() bool {
	in := windows.Handle(os.Stdin.Fd())
	var pending uint32
	if windows.GetNumberOfConsoleInputEvents(in, &pending) != nil {
		return true
	}
	for ; pending > 0; pending-- {
		var event inputRecord
		var count uint32
		ok, _, _ := readConsoleInput.Call(uintptr(in), uintptr(unsafe.Pointer(&event)), 1, uintptr(unsafe.Pointer(&count)))
		if ok == 0 || count != 1 {
			return true
		}
		if event.event == 1 && event.down != 0 {
			switch event.char {
			case 'q', 'Q', 3, 27:
				return true
			}
		}
	}
	return false
}
