package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

type settingsList struct {
	title, prompt string
	items         []string
}

func settingsOptions(language bool) settingsList {
	pick := locale.Pick
	back := pick("Back", "返回", "返回", "返回")
	if language {
		title := fmt.Sprintf("%s    %s / %s", pick("Language", "界面语言", "介面語言", "介面語言"), locale.Preference(), locale.Language())
		if os.Getenv("RINB_LANG") != "" {
			title += "    (RINB_LANG)"
		}
		return settingsList{title, pick("Language > ", "语言 > ", "語言 > ", "語言 > "), []string{
			pick("Follow system (default)", "跟随系统（默认）", "跟隨系統（預設）", "跟隨系統（默認）"),
			"简体中文", "繁體中文（台灣）", "繁體中文（香港）", "English", back}}
	}
	return settingsList{"Rinb  /  " + pick("Settings", "设置", "設定", "設置"), pick("Choice > ", "选择 > ", "選擇 > ", "選擇 > "), []string{
		pick("My commands", "查看自定义命令", "檢視自定義命令", "查看自定義命令"),
		pick("Add command or program", "添加命令或程序", "新增命令或程式", "添加命令或程序"),
		pick("Remove command", "移除命令", "移除命令", "移除命令"),
		locale.T("包管理器"),
		pick("View PATH", "查看 PATH", "檢視 PATH", "查看 PATH"),
		pick("Check for updates", "检查更新", "檢查更新", "檢查更新"),
		pick("Language", "界面语言 / Language", "介面語言 / Language", "介面語言 / Language"),
		pick("Back to shell", "返回终端", "返回終端", "返回終端")}}
}

func stepChoice(index, n int, key rune) (int, bool) {
	switch key {
	case 0, 3, 4, 27, 'q', 'Q':
		return n - 1, true
	case '\r', '\n':
		return index, true
	case dialog.Up, dialog.Left:
		return (index + n - 1) % n, false
	case dialog.Down, dialog.Right:
		return (index + 1) % n, false
	}
	if key >= '0' && int(key-'0') < n {
		return (int(key-'0') + n - 1) % n, false
	}
	return index, false
}

// Render to the terminal. Bash captures only the numeric result on stdout.
func settingsChoice(args []string) (int, error) {
	if !dialog.Interactive() || len(args) != 2 || (args[0] != "main" && args[0] != "language") {
		return 1, errors.New(locale.T("需要交互终端"))
	}
	opts := settingsOptions(args[0] == "language")
	n := len(opts.items)
	current, _ := strconv.Atoi(args[1])
	if current < 1 || current >= n {
		current = 1
	}
	index := current - 1
	k := dialog.OpenKeyboard()
	if k != nil {
		defer k.Close()
	}
	reader := bufio.NewReader(os.Stdin)
	fmt.Fprintln(os.Stderr, "\n  "+opts.title)
	first := true
	for {
		var b strings.Builder
		if !first && k != nil {
			fmt.Fprintf(&b, "\r\x1b[%dA", n+1)
		}
		first = false
		for i, item := range opts.items {
			row := fmt.Sprintf("  %d  %s", (i+1)%n, item)
			if k != nil {
				if index == i {
					row = ">" + row[1:]
					if os.Getenv("NO_COLOR") == "" {
						row = "\x1b[7m" + row + "\x1b[0m"
					}
				}
				row = "\r\x1b[2K" + row
			}
			b.WriteString(row + "\n")
		}
		if k != nil {
			b.WriteString(locale.Pick("  ↑↓ / 0-9   Enter Select   Esc Back", "  ↑↓ / 数字   回车确认   Esc 返回", "  ↑↓ / 數字   Enter 確認   Esc 返回", "  ↑↓ / 數字   Enter 確認   Esc 返回") + "\n")
		}
		b.WriteString(opts.prompt)
		if _, err := fmt.Fprint(os.Stderr, b.String()); err != nil {
			return 1, err
		}
		if k == nil {
			line, e := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			if e != nil || line == "" || line == "q" || line == "Q" {
				index = n - 1
				break
			}
			if j, e := strconv.Atoi(line); e == nil && j >= 0 && j < n {
				index = (j + n - 1) % n
				break
			}
			continue
		}
		next, done := stepChoice(index, n, k.Read())
		index = next
		if done {
			fmt.Fprintln(os.Stderr)
			break
		}
	}
	fmt.Println((index + 1) % n)
	return 0, nil
}
