package dialog

import (
	"golang.org/x/sys/unix"
	"os"
)

func terminal(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	return err == nil
}

func confirm(title, body string) bool {
	fd := int(os.Stdin.Fd())
	saved, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return false
	}
	mode := *saved
	mode.Lflag &^= unix.ICANON | unix.ECHO | unix.ISIG | unix.IEXTEN
	mode.Cc[unix.VMIN], mode.Cc[unix.VTIME] = 1, 0
	if unix.IoctlSetTermios(fd, unix.TCSETSF, &mode) != nil {
		return false
	}
	defer unix.IoctlSetTermios(fd, unix.TCSETS, saved)
	return selectOption(os.Stderr, title, body, readKey, os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb")
}

func readKey() key {
	read := func(escape bool) byte {
		if escape {
			wait := []unix.PollFd{{Fd: int32(os.Stdin.Fd()), Events: unix.POLLIN}}
			if n, err := unix.Poll(wait, 100); err != nil || n != 1 {
				return 0
			}
		}
		var c [1]byte
		if n, err := os.Stdin.Read(c[:]); err != nil || n != 1 {
			return 0
		}
		return c[0]
	}
	switch read(false) {
	case 'y', 'Y':
		return yes
	case 'n', 'N':
		return no
	case '\r', '\n':
		return enter
	case 0, 3, 4:
		return cancel
	case 27:
		if b := read(true); b == '[' || b == 'O' {
			switch read(true) {
			case 'D':
				return yes
			case 'C':
				return no
			}
		}
		return cancel
	default:
		return reset
	}
}
