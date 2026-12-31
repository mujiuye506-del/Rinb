//go:build !windows && !linux

package dialog

import (
	"bufio"
	"fmt"
	"os"
)

func terminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func confirm(title, body string) bool {
	fmt.Fprintf(os.Stderr, "%s\n%s\n输入 YES 确认，其他输入取消 > ", title, body)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	return err == nil && line == "YES\n"
}
