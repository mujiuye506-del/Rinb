package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

func zipSize(keys []string) string {
	var size int64
	for _, key := range keys {
		a, err := pinnedAsset(key)
		if err != nil {
			return "—"
		}
		size += a.Size
	}
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%.2f MiB", float64(size)/(1<<20))
	case size >= 1024:
		return fmt.Sprintf("%.1f KiB", float64(size)/1024)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

func downloadLabel(keys []string) string {
	label := locale.Pick("Download", "下载合计", "下載合計", "下載合計")
	if os.Getenv("RINB_PACKAGE_DIR") != "" {
		label = locale.Pick("Offline ZIP", "离线 ZIP", "離線 ZIP", "離線 ZIP")
	}
	return label + " " + zipSize(keys)
}

func packageRows(installed []string, wide bool) []string {
	var rows []string
	for i, p := range catalog {
		status := locale.T("可安装")
		id, size := strconv.Itoa(i), zipSize([]string{p.key})
		if i == 0 {
			status = locale.T("基础包")
			id = "-"
			size = "-"
		} else if slices.Contains(installed, p.key) {
			status = locale.T("已安装")
		}
		row := fmt.Sprintf(" %2s  %-9s  [%s]  %10s", id, p.key, status, size)
		if wide {
			row += "   " + p.commands
		}
		rows = append(rows, row)
	}
	return rows
}

var menuActions = []string{"i", "u", "r"}

type packageMenu struct {
	cursor, action int
	checked        []string
	command        string
}

func (m *packageMenu) key(c rune) ([]string, bool) {
	switch c {
	case 0, 3, 4, 27:
		return nil, true
	case dialog.Up:
		m.cursor--
		if m.cursor < 1 {
			m.cursor = len(catalog) - 1
		}
	case dialog.Down:
		m.cursor = m.cursor%(len(catalog)-1) + 1
	case dialog.Left, dialog.Right:
		if m.command != "" {
			break
		}
		delta := 1
		if c == dialog.Left {
			delta = -1
		}
		m.action = (m.action + delta + len(menuActions)) % len(menuActions)
	case 8, 127:
		if len(m.command) > 0 {
			m.command = m.command[:len(m.command)-1]
		}
	case '\n', '\r':
		fields := strings.Fields(strings.ToLower(m.command))
		if len(m.checked) > 0 {
			if len(fields) == 0 {
				fields = []string{menuActions[m.action]}
			}
			if len(fields) == 1 && slices.Contains([]string{"i", "u", "r", "install", "update", "uninstall"}, fields[0]) {
				fields = append(fields, m.checked...)
			}
		}
		return fields, true
	case ' ':
		if m.command != "" {
			if len(m.command) < 100 {
				m.command += " "
			}
			break
		}
		key := catalog[m.cursor].key
		if i := slices.Index(m.checked, key); i >= 0 {
			m.checked = slices.Delete(m.checked, i, i+1)
		} else {
			m.checked = append(m.checked, key)
		}
	default:
		if c >= 33 && c <= 126 && len(m.command) < 100 {
			m.command += string(c)
		}
	}
	return nil, false
}

func (m *packageMenu) footer(wide bool) []string {
	actions := []string{locale.T("安装"), locale.Pick("Update", "更新", "更新", "更新"), locale.T("卸载")}
	action := m.action
	if fields := strings.Fields(strings.ToLower(m.command)); len(fields) > 0 {
		switch fields[0] {
		case "i", "install":
			action = 0
		case "u", "update":
			action = 1
		case "r", "uninstall":
			action = 2
		}
	}
	for i, name := range actions {
		actions[i] = strings.ToUpper(menuActions[i]) + " " + name
		if i == action {
			actions[i] = "[" + actions[i] + "]"
		}
	}
	selected := locale.Pick("Selected", "已选", "已選", "已選")
	total := downloadLabel(m.checked)
	if action == 2 {
		total = locale.Pick("Download", "下载合计", "下載合計", "下載合計") + " 0 B"
	}
	nav := locale.Pick("↑↓ Move   Space Select   ←→ Action   Enter Review   Esc Back", "↑↓ 移动   空格 多选   ←→ 切换操作   回车 确认   Esc 返回", "↑↓ 移動   空白鍵 多選   ←→ 切換操作   Enter 確認   Esc 返回", "↑↓ 移動   空格 多選   ←→ 切換操作   Enter 確認   Esc 返回")
	prompt := locale.Pick("Command, e.g. i 1 7 or u disk > ", "也可输入 i 1 7 或 u disk > ", "也可輸入 i 1 7 或 u disk > ", "也可輸入 i 1 7 或 u disk > ")
	if !wide {
		nav = locale.Pick("↑↓ Move  Space Mark  ←→ Action  Enter OK  Esc Back", "↑↓ 移动  空格 多选  ←→ 操作  回车 确认  Esc 返回", "↑↓ 移動  空白鍵 多選  ←→ 操作  Enter 確認  Esc 返回", "↑↓ 移動  空格 多選  ←→ 操作  Enter 確認  Esc 返回")
		prompt = "i 1 7 / u disk > "
	}
	return []string{fmt.Sprintf("  %s %d    %s", selected, len(m.checked), total),
		"  " + strings.Join(actions, "   ") + "   A " + locale.Pick("Upgrade all", "整体升级", "全部升級", "全部升級"),
		"  " + nav, "  " + prompt}
}

func choosePackages(k *dialog.Keyboard, installed []string, cursor *int) []string {
	defer k.Close()
	m := packageMenu{cursor: *cursor}
	wide := k.Width >= 90
	rows := packageRows(installed, wide)
	color := os.Getenv("NO_COLOR") == ""
	first := true
	for {
		var b strings.Builder
		footer := m.footer(wide)
		if !first {
			fmt.Fprintf(&b, "\r\x1b[%dA", len(rows)+len(footer)+1)
		}
		first = false
		line := func(s string) { b.WriteString("\r\x1b[2K" + s + "\r\n") }
		line("  Rinb " + version + "  /  " + locale.T("包管理器") + "    ·    ZIP")
		line("")
		for i, row := range rows {
			prefix := "      "
			if i != 0 {
				mark := "[ ]"
				if slices.Contains(m.checked, catalog[i].key) {
					mark = "[x]"
				}
				prefix = "  " + mark + " "
				if i == m.cursor {
					prefix = "> " + mark + " "
				}
			}
			s := prefix + row
			if i == m.cursor && color {
				s = "\x1b[7m" + s + "\x1b[0m"
			}
			line(s)
		}
		for _, s := range footer[:len(footer)-1] {
			line(s)
		}
		command := m.command
		if n := k.Width - 40; len(command) > n {
			command = command[len(command)-n:]
		}
		b.WriteString("\r\x1b[2K" + footer[len(footer)-1] + command)
		if _, err := fmt.Fprint(os.Stderr, b.String()); err != nil {
			return nil
		}
		fields, done := m.key(k.Read())
		if done {
			fmt.Fprintln(os.Stderr)
			*cursor = m.cursor
			return fields
		}
	}
}
