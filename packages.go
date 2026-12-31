package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func packageFor(name string) string {
	switch name {
	case "rm", "touch", "mkdir", "rmdir":
		return "rin-files"
	case "why", "lsof", "pgrep", "ps", "pstree", "pkill":
		return "rin-proc"
	case "service", "startup", "admin":
		return "rin-" + name
	case "remove":
		return "rin-apps"
	}
	return ""
}

func packagePath(name string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(filepath.Dir(exe), name), nil
}

func runPackage(name string, args []string) (int, error) {
	path, err := packagePath(name)
	if err != nil {
		return 125, err
	}
	if !file(path) {
		return 127, fmt.Errorf("未安装 %s，请将相应包解压至 rin-sh 所在目录", name)
	}
	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if e := cmd.Run(); e != nil {
		if ex, ok := e.(*exec.ExitError); ok {
			return ex.ExitCode(), nil
		}
		return 125, e
	}
	return 0, nil
}

func packages() {
	for _, name := range []string{"rin-files", "rin-proc", "rin-apps", "rin-service", "rin-startup", "rin-admin"} {
		path, err := packagePath(name)
		fmt.Printf("%s installed=%t\n", name, err == nil && file(path))
	}
}
