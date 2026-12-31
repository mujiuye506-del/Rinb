package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"rinb/internal/locale"
)

const uninstallKey = "SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Uninstall"

func inventory() ([]app, error) {
	var result []app
	for _, source := range []struct {
		key   registry.Key
		view  uint32
		scope string
	}{
		{registry.CURRENT_USER, 0, "user"},
		{registry.LOCAL_MACHINE, registry.WOW64_64KEY, "machine64"},
		{registry.LOCAL_MACHINE, registry.WOW64_32KEY, "machine32"},
	} {
		root, err := registry.OpenKey(source.key, uninstallKey, registry.READ|source.view)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		defer root.Close()
		names, err := root.ReadSubKeyNames(-1)
		if err != nil {
			return nil, err
		}
		for _, code := range names {
			entry, e := registry.OpenKey(root, code, registry.QUERY_VALUE|source.view)
			if errors.Is(e, registry.ErrNotExist) {
				continue
			}
			if e != nil {
				return nil, e
			}
			get := func(k string) string { v, _, _ := entry.GetStringValue(k); return v }
			hidden, _, _ := entry.GetIntegerValue("SystemComponent")
			blocked, _, _ := entry.GetIntegerValue("NoRemove")
			a := app{get("DisplayName"), get("DisplayVersion"), get("Publisher"), source.scope, code}
			entry.Close()
			if hidden == 0 && blocked == 0 && strings.TrimSpace(a.Name) != "" {
				result = append(result, a)
			}
		}
	}
	return result, nil
}

// Do not read or execute arbitrary registry UninstallString values.
func uninstall(a app) error {
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New(locale.T("请在非管理员终端中操作，按需由系统请求 UAC"))
	}
	if strings.HasPrefix(a.Code, "-") || strings.HasPrefix(a.Name, "-") {
		return errors.New(locale.T("无法安全传递应用标识"))
	}
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return err
	}
	exe := filepath.Join(local, "Microsoft", "WindowsApps", "winget.exe")
	if _, err = os.Stat(exe); err != nil {
		return fmt.Errorf(locale.T("找不到 WinGet 执行别名: %w"), err)
	}
	cmd := exec.Command(exe, "uninstall", "--name", a.Name, "--product-code", a.Code, "--exact", "--interactive")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func settings() error {
	uri, err := windows.UTF16PtrFromString("ms-settings:appsfeatures")
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, uri, nil, nil, windows.SW_SHOWNORMAL)
}
