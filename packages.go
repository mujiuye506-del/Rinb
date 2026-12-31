package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"rinb/internal/locale"
)

func packageFor(name string) string {
	switch name {
	case "rm", "touch", "mkdir", "rmdir":
		return "rin-files"
	case "why", "lsof", "pgrep", "ps", "pstree", "pkill":
		return "rin-proc"
	case "service", "startup", "admin":
		return "rin-" + name
	case "compress", "extract":
		return "rin-archive"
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
		return 127, fmt.Errorf(locale.T("未安装 %s，请将相应包解压至 rinb 所在目录"), name)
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
	for _, name := range nativePackages {
		path, err := packagePath(name)
		fmt.Printf("%s installed=%t\n", name, err == nil && file(path))
	}
	for _, name := range scriptPackages {
		fmt.Printf("rin-%s installed=%t\n", name, file(scriptPath(name)))
	}
}
