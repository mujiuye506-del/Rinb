package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

// Only quotes group arguments. Backslashes in Windows paths are literal.
// There is no shell expansion, history file or external command interpreter.
func miniArgs(line string) ([]string, error) {
	var args []string
	var word strings.Builder
	var quote rune
	started := false
	finish := func() {
		if started {
			args = append(args, word.String())
			word.Reset()
			started = false
		}
	}
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '"' || r == '\'':
			started = true
			quote = r
		case unicode.IsSpace(r):
			finish()
		default:
			started = true
			word.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, errors.New(locale.Pick("Unclosed quote", "引号未闭合", "引號未閉合", "引號未閉合"))
	}
	finish()
	return args, nil
}

func miniCommand(args []string) (int, error) {
	if len(args) == 0 {
		return 0, nil
	}
	switch args[0] {
	case "help", "--help":
		fmt.Println("help   pwd   cd [DIR]   ls [DIR]   echo   exit\nverify   packages   pkg   language   path status   --version")
		fmt.Println(locale.Pick("Use Rinb tools directly, e.g. ps or top --once. No pipes or redirection.", "可直接使用 ps、top --once 等已安装命令。不支持管道和重定向。", "可直接使用 ps、top --once 等已安裝命令。不支援管線和重新導向。", "可直接使用 ps、top --once 等已安裝命令。不支援管道和重新導向。"))
	case "pwd":
		dir, e := os.Getwd()
		if e != nil {
			return 1, e
		}
		fmt.Println(dir)
	case "echo":
		fmt.Println(strings.Join(args[1:], " "))
	case "cd", "ls":
		if len(args) > 2 {
			return 2, fmt.Errorf("%s [DIR]", args[0])
		}
		dir := "."
		if len(args) == 2 {
			dir = args[1]
		} else if args[0] == "cd" {
			home, e := os.UserHomeDir()
			if e != nil {
				return 1, e
			}
			dir = home
		}
		if args[0] == "cd" {
			if e := os.Chdir(dir); e != nil {
				return 1, e
			}
			return 0, nil
		}
		files, e := os.ReadDir(dir)
		if e != nil {
			return 1, e
		}
		for _, f := range files {
			suffix := ""
			if f.IsDir() {
				suffix = "/"
			}
			fmt.Println(f.Name() + suffix)
		}
	case "verify", "packages", "pkg", "language", "--version", "update":
		return run(args)
	case "path":
		if len(args) == 2 {
			return userPath(args[1])
		}
		return 2, errors.New("path status | install | remove")
	default:
		if packageFor(args[0]) != "" || scriptFor(args[0]) != "" {
			return run(args)
		}
		return 2, fmt.Errorf("%s %q · help", locale.Pick("Unknown command", "未知命令", "未知命令", "未知命令"), args[0])
	}
	return 0, nil
}

func mini() (int, error) {
	if !dialog.Interactive() || !dialog.StdoutTerminal() {
		return 1, errors.New(locale.T("需要交互终端"))
	}
	fmt.Println("Rinb Mini", version, " | ", identityLabel(), " |  help · exit")
	input := bufio.NewReader(os.Stdin)
	for {
		dir, _ := os.Getwd()
		fmt.Printf("Rinb %s > ", dir)
		line, err := input.ReadString('\n')
		if err != nil {
			return 0, nil
		}
		args, e := miniArgs(line)
		if e == nil {
			if len(args) > 0 && args[0] == "rinb" {
				args = args[1:]
			}
			if len(args) == 1 && args[0] == "exit" {
				return 0, nil
			}
			var code int
			code, e = miniCommand(args)
			if e == nil && code != 0 {
				fmt.Fprintln(os.Stderr, "exit", code)
			}
		}
		if e != nil {
			fmt.Fprintln(os.Stderr, "rinb:", e)
		}
	}
}
