package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

// Set at packaging time. Only this launcher's matching extensions may be installed.
var packagePins string

var catalog = []struct{ key, commands string }{
	{"base", "rm rmdir touch mkdir which path env du"},
	{"proc", "ps pstree pgrep pkill why lsof"},
	{"apps", "remove"},
	{"service", "service"},
	{"startup", "startup"},
	{"admin", "admin"},
	{"archive", "compress extract"},
	{"disk", "lsblk df"},
	{"hardware", "lscpu lsusb lspci"},
	{"system", "free uptime uname top"},
	{"desktop", "open clip notify"},
}

func listPackages(dir string) {
	fmt.Println("\nRinb", version, " / ", locale.T("包管理器"), " · ZIP")
	for _, row := range packageRows(selected(dir), true) {
		fmt.Println(row)
	}

}

func resolveKeys(args []string) ([]string, error) {
	var keys []string
	for _, arg := range args {
		key := ""
		for i, p := range catalog[1:] {
			if arg == p.key || arg == strconv.Itoa(i+1) {
				key = p.key
				break
			}
		}
		if key == "" || slices.Contains(keys, key) {
			return nil, fmt.Errorf(locale.T("无效或重复的扩展包 %q"), arg)
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, errors.New(locale.T("请指定扩展包名称或编号"))
	}
	return keys, nil
}

func validateAction(dir, action string, keys []string) error {
	if action != "install" && action != "update" && action != "uninstall" {
		return errors.New("pkg install|update|uninstall NAME...")
	}
	current := selected(dir)
	for _, key := range keys {
		if slices.Contains(current, key) == (action == "install") {
			return fmt.Errorf(locale.T("操作与安装状态不符 %s"), key)
		}
	}
	return nil
}

func pinnedAsset(key string) (asset, error) {
	name := "Rinb-" + version + "-" + key + "-windows-x64.zip"
	for _, entry := range strings.Split(packagePins, ",") {
		fields := strings.Split(entry, ":")
		if len(fields) == 3 && fields[0] == key {
			size, err := strconv.ParseInt(fields[1], 10, 64)
			if err == nil && size > 0 && size <= 64<<20 && len(fields[2]) == 64 {
				return asset{Name: name, Digest: "sha256:" + fields[2], Size: size}, nil
			}
		}
	}
	return asset{}, fmt.Errorf(locale.T("缺少官方包或摘要 %s"), name)
}

func readPackage(a asset) ([]byte, error) {
	if from := os.Getenv("RINB_PACKAGE_DIR"); from != "" {
		f, e := os.Open(filepath.Join(from, a.Name))
		if e != nil {
			return nil, e
		}
		defer f.Close()
		return io.ReadAll(io.LimitReader(f, a.Size+1))
	}
	return fetch("https://github.com/"+repo+"/releases/download/v"+version+"/"+a.Name, a.Size)
}

func applyPackages(dir, action string, keys []string) error {
	stage := ""
	var names []string
	if action != "uninstall" {
		var e error
		stage, e = os.MkdirTemp(dir, ".rinb-stage-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(stage)
	}
	for _, key := range keys {
		if action == "uninstall" {
			names = append(names, components(key)...)
			continue
		}
		a, e := pinnedAsset(key)
		if e != nil {
			return e
		}
		data, e := readPackage(a)
		if e != nil {
			return e
		}
		files, e := unpack(key, a, data, stage)
		if e != nil {
			return e
		}
		fmt.Println("SHA-256 OK", a.Name)
		names = append(names, files...)
	}
	return commitPackages(dir, stage, names, keys, action)
}

func changePackages(dir string, args []string) error {
	action := strings.ToLower(args[0])
	switch action {
	case "i":
		action = "install"
	case "u":
		action = "update"
	case "r":
		action = "uninstall"
	case "a", "all":
		if len(args) != 1 {
			return errors.New("pkg all")
		}
		_, e := update(nil)
		return e
	}
	keys, e := resolveKeys(args[1:])
	if e != nil {
		return e
	}
	if e = validateAction(dir, action, keys); e != nil {
		return e
	}
	verb := map[string]string{"install": locale.T("安装"), "update": locale.T("更新至当前基础包版本"), "uninstall": locale.T("卸载")}[action]
	detail := locale.T("只修改所选扩展，原文件将备份到安装目录。")
	if action != "uninstall" {
		detail = downloadLabel(keys) + "\n" + detail
	}
	if !dialog.Ask(verb+" · "+strings.Join(keys, ", ")+" · Rinb "+version, detail) {
		return errors.New(locale.T("已取消"))
	}
	if e = applyPackages(dir, action, keys); e != nil {
		return e
	}
	fmt.Println(locale.T("完成"), strings.Join(keys, " "))
	return nil
}

func packageCommand(args []string) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	dir := filepath.Dir(exe)
	if len(args) == 1 && args[0] == "list" {
		listPackages(dir)
		return nil
	}
	if !dialog.Interactive() {
		return errors.New(locale.T("包管理需要交互终端"))
	}
	if len(args) > 0 {
		return changePackages(dir, args)
	}
	reader := bufio.NewReader(os.Stdin)
	cursor := 1
	for {
		var fields []string
		if keyboard := dialog.OpenKeyboard(); keyboard != nil {
			fields = choosePackages(keyboard, selected(dir), &cursor)
		} else {
			listPackages(dir)
			fmt.Print(locale.T("\n[I] 安装  [U] 更新至基础包版本  [R] 卸载  [A] 整体升级  [0] 返回\n输入操作和编号或包名，例如 i 1 7 或 u disk > "))
			line, err := reader.ReadString('\n')
			if err != nil {
				return nil
			}
			fields = strings.Fields(strings.ToLower(line))
		}
		if len(fields) == 0 || fields[0] == "0" || fields[0] == "q" {
			return nil
		}
		if len(fields) == 1 && slices.Contains([]string{"i", "u", "r", "install", "update", "uninstall"}, fields[0]) {
			fmt.Print(locale.T("包名或编号（空格分隔）> "))
			line, e := reader.ReadString('\n')
			if e != nil {
				return nil
			}
			fields = append(fields, strings.Fields(strings.ToLower(line))...)
		}
		if e = changePackages(dir, fields); e != nil {
			fmt.Fprintln(os.Stderr, "Rinb:", e)
		}
	}
}
