package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

func main() { dialog.Exit(run(os.Args[1:], dialog.Ask)) }

const usage = "rin-files touch FILE... | mkdir [-p] DIR... | rm [--dry-run] [--] FILE... | rmdir [--dry-run] DIR..."

func run(args []string, ask dialog.Confirm) error {
	if len(args) < 2 {
		return errors.New(usage)
	}
	op, paths := args[0], args[1:]
	dry, parents := false, false
	if paths[0] == "--dry-run" && (op == "rm" || op == "rmdir") {
		dry = true
		paths = paths[1:]
	}
	if len(paths) > 0 && paths[0] == "-p" && op == "mkdir" {
		parents = true
		paths = paths[1:]
	}
	if len(paths) > 0 && paths[0] == "--" {
		paths = paths[1:]
	} else {
		for _, p := range paths {
			if strings.HasPrefix(p, "-") {
				return fmt.Errorf(locale.T("不支持选项 %q。文件名以 - 开头时请用 --"), p)
			}
		}
	}
	if len(paths) == 0 {
		return errors.New(usage)
	}
	if op == "rm" || op == "rmdir" {
		return remove(paths, op == "rmdir", dry, ask)
	}
	for _, path := range paths {
		var err error
		switch op {
		case "mkdir":
			if parents {
				err = os.MkdirAll(path, 0755)
			} else {
				err = os.Mkdir(path, 0755)
			}
		case "touch":
			var f *os.File
			f, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
			if err == nil {
				err = f.Close()
			} else if errors.Is(err, os.ErrExist) {
				now := time.Now()
				err = os.Chtimes(path, now, now)
			}
		default:
			return errors.New(usage)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

type target struct {
	dir  *os.Root
	name string
	info os.FileInfo
}

func remove(paths []string, dirs, dry bool, ask dialog.Confirm) error {
	if len(paths) > 20 {
		return errors.New(locale.T("每次最多 20 项，请分批确认"))
	}
	var targets []target
	var preview strings.Builder
	var listing strings.Builder
	for _, p := range paths {
		base := filepath.Base(p)
		if p == "" || base == "." || base == ".." || base == filepath.VolumeName(p)+string(os.PathSeparator) {
			return fmt.Errorf(locale.T("拒绝目录根或相对占位符 %q"), p)
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		parent, err := filepath.EvalSymlinks(filepath.Dir(abs))
		if err != nil {
			return err
		}
		root, err := os.OpenRoot(parent)
		if err != nil {
			return err
		}
		defer root.Close()
		info, err := root.Lstat(base)
		if err != nil {
			return err
		}
		if (dirs && !info.IsDir()) || (!dirs && !info.Mode().IsRegular()) || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf(locale.T("类型不符，仅支持普通文件或用 rmdir 删除空目录 %q"), p)
		}
		if !os.SameFile(info, info) {
			return fmt.Errorf(locale.T("无法确定文件身份 %q"), p)
		}
		targets = append(targets, target{root, base, info})
		full := filepath.Join(parent, base)
		fmt.Fprintf(&preview, "%q\n", full)
		fmt.Fprintf(&listing, "  %d. %s\n", len(targets), dialog.Path(full))
	}
	if dry {
		fmt.Print(preview.String())
		return nil
	}
	kind := locale.T("个文件")
	if dirs {
		kind = locale.T("个空目录")
	}
	title := fmt.Sprintf(locale.T("是否确认删除以下 %d %s？"), len(targets), kind)
	if !ask(title, listing.String()+locale.T("删除后将无法找回，不经过回收站。")) {
		return errors.New(locale.T("已取消删除"))
	}
	for _, t := range targets {
		current, err := t.dir.Lstat(t.name)
		if err != nil || !os.SameFile(t.info, current) || t.info.Mode().Type() != current.Mode().Type() {
			return fmt.Errorf(locale.T("目标已变化，停止删除 %q"), t.name)
		}
		if err = t.dir.Remove(t.name); err != nil {
			return err
		}
		if _, err = t.dir.Lstat(t.name); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf(locale.T("无法复查删除结果 %q"), t.name)
		}
		fmt.Printf(locale.T("已删除 %s\n"), dialog.Path(filepath.Join(t.dir.Name(), t.name)))
	}
	return nil
}
