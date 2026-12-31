package dialog

import "os"

// Arrow keys are distinct from all printable characters.
const (
	Up rune = -1 - iota
	Down
	Left
	Right
)

type Keyboard struct {
	Read   func() rune
	Close  func()
	Width  int
	Height int
}

// OpenKeyboard leaves non-interactive and non-VT terminals in line mode.
func OpenKeyboard() *Keyboard {
	if !Interactive() || os.Getenv("TERM") == "dumb" {
		return nil
	}
	k := openKeyboard()
	if k != nil && (k.Width < 56 || k.Height < 20) {
		k.Close()
		return nil
	}
	return k
}
