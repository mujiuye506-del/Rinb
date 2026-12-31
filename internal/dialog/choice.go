package dialog

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"rinb/internal/locale"
)

// Quote paths without doubling Windows separators. Control characters and
// invisible Unicode formatting stay escaped even on an ANSI-capable terminal.
func Path(path string) string {
	quoted := strconv.Quote(path)
	if os.PathSeparator == '\\' {
		quoted = strings.ReplaceAll(quoted, "\\\\", "\\")
	}
	return quoted
}

type key byte

const (
	cancel key = iota
	yes
	no
	enter
	reset
)

func selectOption(w io.Writer, title, body string, read func() key, color bool) bool {
	if _, err := fmt.Fprintf(w, locale.T("\n%s\n%s\n左右键或 Y/N 选择，回车确认，Esc 取消\n"), title, body); err != nil {
		return false
	}
	selected := false
	paint := func(label string, active bool) string {
		if !active {
			return "  " + label
		}
		if color {
			return "> \x1b[7m" + label + "\x1b[0m"
		}
		return "> " + label
	}
	for {
		if _, err := fmt.Fprintf(w, locale.T("\r%s    %s（默认） "), paint(locale.T("[ 是 ]"), selected), paint(locale.T("[ 否 ]"), !selected)); err != nil {
			return false
		}
		switch read() {
		case yes:
			selected = true
		case no, reset:
			selected = false
		case enter:
			_, err := fmt.Fprintln(w)
			return err == nil && selected
		default:
			fmt.Fprintln(w)
			return false
		}
	}
}
