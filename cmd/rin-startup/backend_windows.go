package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"sort"
	"strings"

	"rinb/internal/locale"
	"rinb/internal/manage"
)

type entry struct {
	Source string `json:"source"`
	Name   string `json:"name"`
}

// Enumerate names only. Launch arguments may contain private data.
func inventory(r manage.Request) ([]entry, error) {
	rows := []entry{}
	add := func(source, name string) {
		if name != "" && r.Match(name, source) {
			rows = append(rows, entry{source, name})
		}
	}
	for _, src := range []struct {
		label string
		key   registry.Key
		view  uint32
	}{{"user:Run", registry.CURRENT_USER, 0}, {"machine:Run64", registry.LOCAL_MACHINE, registry.WOW64_64KEY}, {"machine:Run32", registry.LOCAL_MACHINE, registry.WOW64_32KEY}} {
		k, err := registry.OpenKey(src.key, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE|src.view)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", src.label, err)
		}
		names, err := k.ReadValueNames(-1)
		k.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", src.label, err)
		}
		for _, name := range names {
			add(src.label, name)
		}
	}
	for _, src := range []struct {
		label string
		id    *windows.KNOWNFOLDERID
	}{
		{"user:folder", windows.FOLDERID_Startup}, {"machine:folder", windows.FOLDERID_CommonStartup},
	} {
		dir, err := windows.KnownFolderPath(src.id, windows.KF_FLAG_DONT_VERIFY)
		if err != nil {
			return nil, err
		}
		files, err := os.ReadDir(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			if !f.IsDir() && !strings.EqualFold(f.Name(), "desktop.ini") {
				add(src.label, f.Name())
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Source == rows[j].Source {
			return rows[i].Name < rows[j].Name
		}
		return rows[i].Source < rows[j].Source
	})
	return rows, nil
}

func run(r manage.Request) error {
	if r.Action == "open" {
		uri, err := windows.UTF16PtrFromString("ms-settings:startupapps")
		if err != nil {
			return err
		}
		return windows.ShellExecute(0, nil, uri, nil, nil, windows.SW_SHOWNORMAL)
	}
	rows, err := inventory(r)
	if err != nil {
		return err
	}
	if r.JSON {
		return manage.JSON(rows)
	}
	fmt.Println(locale.T("登录启动登记（启用状态请用 startup open 核对）"))
	fmt.Printf("%-16s %s\n", "SOURCE", "NAME")
	for _, s := range rows {
		fmt.Printf("%-16s %q\n", s.Source, s.Name)
	}
	return nil
}
