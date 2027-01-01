package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

var nativePackages = []string{"rin-files", "rin-proc", "rin-apps", "rin-service", "rin-startup", "rin-admin", "rin-archive"}
var scriptPackages = []string{"disk", "hardware", "system", "desktop"}

func scriptFor(command string) string {
	switch command {
	case "lsblk", "df":
		return "disk"
	case "lscpu", "lsusb", "lspci":
		return "hardware"
	case "free", "uptime", "uname", "top":
		return "system"
	case "open", "clip", "notify":
		return "desktop"
	}
	return ""
}

func scriptPath(tool string) string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "tools", tool+".ps1")
}

func runScript(tool string, args []string) (int, error) {
	path := scriptPath(tool)
	if !file(path) {
		return 127, fmt.Errorf(locale.T("请安装 Rinb %s 包"), tool)
	}
	if tool == "system" {
		return nativeSystem(args)
	}
	pipedCopy := args[0] == "clip" && len(args) == 2 && args[1] == "copy" && dialog.OutputTerminal()
	if tool == "desktop" && (os.Getenv("RIN_MCP") == "1" || !dialog.Interactive() && !pipedCopy) {
		return 1, errors.New(locale.T("桌面工具需要交互终端"))
	}
	var err error
	if tool == "desktop" {
		if args[0] == "clip" && len(args) == 2 && args[1] == "history" && !dialog.StdoutTerminal() {
			return 1, errors.New(locale.T("桌面工具需要交互终端"))
		}
		if args[0] == "clip" && len(args) == 2 && args[1] == "copy" && dialog.Interactive() {
			return 2, errors.New("printf TEXT | clip copy")
		}
		err = desktop(args)
	} else {
		err = devices(args)
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}
