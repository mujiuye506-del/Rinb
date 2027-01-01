package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"rinb/internal/dialog"
	"rinb/internal/identity"
	"rinb/internal/locale"
)

type pathValue struct {
	Path   string
	Kind   uint32
	Exists bool
}

func readUserPath() (pathValue, error) {
	k, e := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE)
	if e != nil {
		return pathValue{}, e
	}
	defer k.Close()
	s, kind, e := k.GetStringValue("Path")
	if errors.Is(e, registry.ErrNotExist) {
		return pathValue{Kind: registry.EXPAND_SZ}, nil
	}
	return pathValue{s, kind, true}, e
}

func pathMatch(entry, dir string) bool {
	entry = strings.Trim(entry, "\"")
	if strings.Contains(entry, "%") {
		if expanded, e := registry.ExpandString(entry); e == nil {
			entry = expanded
		}
	}
	return entry != "" && strings.EqualFold(filepath.Clean(entry), dir)
}

func editedPath(old, dir string, remove bool) (string, bool) {
	var parts []string
	found := false
	for _, part := range strings.Split(old, ";") {
		if pathMatch(part, dir) {
			found = true
			continue
		}
		parts = append(parts, part)
	}
	if remove {
		return strings.Join(parts, ";"), found
	}
	if found {
		return old, false
	}
	if old == "" {
		return dir, true
	}
	return old + ";" + dir, true
}

func notifyPath() {
	msg, _ := windows.UTF16PtrFromString("Environment")
	var result uintptr
	windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW").Call(0xffff, 26, 0, uintptr(unsafe.Pointer(msg)), 2, 1500, uintptr(unsafe.Pointer(&result)))
}

func savePath(old pathValue, next, root string) error {
	if len(windows.StringToUTF16(next)) >= 32767 {
		return errors.New("user PATH is too long")
	}
	backup, e := os.CreateTemp(root, "path-*.json")
	if e != nil {
		return e
	}
	e = json.NewEncoder(backup).Encode(old)
	if e = errors.Join(e, backup.Close()); e != nil {
		return e
	}
	previous, e := readUserPath()
	if e != nil || previous != old {
		return errors.New("user PATH changed concurrently")
	}
	k, e := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	switch old.Kind {
	case registry.SZ:
		e = k.SetStringValue("Path", next)
	case registry.EXPAND_SZ:
		e = k.SetExpandStringValue("Path", next)
	default:
		return errors.New("unsupported user PATH type")
	}
	if e != nil {
		return e
	}
	verified, e := readUserPath()
	if e != nil || verified != (pathValue{next, old.Kind, true}) {
		return fmt.Errorf("user PATH verification failed. Backup %q", backup.Name())
	}
	notifyPath()
	fmt.Fprintln(os.Stderr, locale.T("备份"), backup.Name())
	return nil
}

func safePathDir(dir string) error {
	if !filepath.IsAbs(dir) || strings.ContainsAny(dir, "%;\"\r\n") || strings.HasPrefix(dir, `\\`) {
		return errors.New("use a fixed local folder without %, quotes or semicolons")
	}
	drive, e := windows.UTF16PtrFromString(filepath.VolumeName(dir) + `\`)
	if e != nil || windows.GetDriveType(drive) != windows.DRIVE_FIXED {
		return errors.New("use a fixed local drive")
	}
	if pathMatch(dir, filepath.VolumeName(dir)+`\`) {
		return errors.New("choose an installation folder")
	}
	for _, temp := range []string{os.TempDir(), filepath.Join(os.Getenv("SystemRoot"), "Temp")} {
		if rel, e := filepath.Rel(temp, dir); e == nil && (rel == "." || filepath.IsLocal(rel)) {
			return errors.New("move Rinb out of the temporary folder")
		}
	}
	// Check the inherited search list explicitly. A launch from the installation
	// directory can otherwise make a current-directory match mask a conflict.
	for _, other := range filepath.SplitList(os.Getenv("Path")) {
		if !filepath.IsAbs(other) || pathMatch(other, dir) {
			continue
		}
		for _, name := range []string{"rinb.exe", "rinb.com", "rinb.cmd", "rinb.bat", "rinb.ps1"} {
			if exe := filepath.Join(other, name); file(exe) {
				return fmt.Errorf("another rinb command is on PATH: %q", exe)
			}
		}
	}
	return nil
}

func userPath(action string) (int, error) {
	switch action {
	case "status", "auto", "install", "remove":
	default:
		return 2, errors.New("rinb path status | install | remove")
	}
	exe, e := os.Executable()
	if e != nil {
		return 1, e
	}
	dir := filepath.Dir(exe)
	old, e := readUserPath()
	if e != nil {
		return 1, e
	}
	next, change := editedPath(old.Path, dir, action == "remove")
	if action == "status" {
		fmt.Printf("User PATH  %s  installed=%t\n", dir, !change)
		return 0, nil
	}
	if !dialog.Interactive() {
		return 1, errors.New(locale.T("需要交互终端"))
	}
	state, e := identity.Current()
	if e != nil || state.Elevated {
		return 1, errors.New(locale.Pick("Use a normal user terminal for PATH setup", "请用普通用户终端设置 PATH", "請用一般使用者終端機設定 PATH", "請用普通用户終端設定 PATH"))
	}
	local, e := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if e != nil {
		return 1, e
	}
	root := filepath.Join(local, "Rinb")
	marker := filepath.Join(root, fmt.Sprintf("path-%x.disabled", sha256.Sum256([]byte(strings.ToLower(dir)))))
	if action == "auto" && (!change || file(marker)) {
		return 0, nil
	}
	if action != "remove" && change {
		if e = safePathDir(dir); e != nil {
			return 1, e
		}
	}
	if e = os.MkdirAll(root, 0700); e != nil {
		return 1, e
	}
	if action == "remove" {
		f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			f.Close()
		} else if !errors.Is(err, os.ErrExist) {
			return 1, err
		}
	}
	if change {
		if action != "remove" {
			fmt.Fprintln(os.Stderr, locale.T("即将添加到用户 PATH，可用 rinb path remove 撤销"), dir)
		}
		if e = savePath(old, next, root); e != nil {
			return 1, e
		}
		fmt.Fprintln(os.Stderr, locale.Pick("User PATH updated. Reopen your terminal.", "已更新用户 PATH，请重新打开终端。", "已更新使用者 PATH，請重新開啟終端機。", "已更新用户 PATH，請重新開啟終端。"), dir)
	}
	if action == "install" {
		if e = os.Remove(marker); e != nil && !errors.Is(e, os.ErrNotExist) {
			return 1, e
		}
	}
	return 0, nil
}

func autoPath() {
	if !dialog.StdoutTerminal() {
		return
	}
	if _, e := userPath("auto"); e != nil {
		fmt.Fprintln(os.Stderr, "Rinb PATH:", e)
	}
}
