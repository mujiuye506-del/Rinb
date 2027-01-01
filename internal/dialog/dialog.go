// Package dialog keeps destructive actions separate from query-only commands.
package dialog

import (
	"fmt"
	"os"
	"strings"

	"rinb/internal/locale"
)

type Confirm func(title, body string) bool

func Interactive() bool {
	return os.Getenv("RIN_MCP") != "1" && terminal(os.Stdin) && terminal(os.Stderr)
}

func Ask(title, body string) bool {
	if !Interactive() || len(body) > 3000 || strings.Count(body, "\n") > 24 {
		fmt.Fprintln(os.Stderr, locale.T("需要交互终端且目标清单必须能完整显示，请缩小范围。"))
		return false
	}
	return confirm(title, body)
}

func Exit(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func OutputTerminal() bool { return terminal(os.Stderr) }

func StdoutTerminal() bool { return terminal(os.Stdout) }
