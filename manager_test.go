package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	want := []string{"base"}
	for _, name := range nativePackages[1:] {
		want = append(want, strings.TrimPrefix(name, "rin-"))
	}
	want = append(want, scriptPackages...)
	var got []string
	for _, p := range catalog {
		got = append(got, p.key)
	}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
	for _, a := range []string{"base", "0", "11", "full", "../proc", "1 proc", ""} {
		if _, e := resolveKeys(strings.Fields(a)); e == nil {
			t.Fatal(a)
		}
	}
	if keys, e := resolveKeys([]string{"1", "disk", "10"}); e != nil || !slices.Equal(keys, []string{"proc", "disk", "desktop"}) {
		t.Fatal(keys, e)
	}
	t.Setenv("RIN_MCP", "1")
	if packageCommand([]string{"install", "proc"}) == nil {
		t.Fatal("MCP accepted")
	}
}

func TestExtensionLifecycle(t *testing.T) {
	dir := t.TempDir()
	source := os.Getenv("RINB_TEST_ZIPS")
	if source == "" {
		t.Skip("set RINB_TEST_ZIPS to the release directory")
	}
	old := packagePins
	defer func() { packagePins = old }()
	packagePins = ""
	keys := []string{"admin", "disk"}
	for _, key := range keys {
		b, e := os.ReadFile(filepath.Join(source, "Rinb-"+version+"-"+key+"-windows-x64.zip"))
		if e != nil {
			t.Fatal(e)
		}
		packagePins += fmt.Sprintf("%s:%d:%x,", key, len(b), sha256.Sum256(b))
	}
	t.Setenv("RINB_PACKAGE_DIR", source)
	good := packagePins
	packagePins = strings.Replace(packagePins, "disk:", "other:", 1)
	if e := applyPackages(dir, "install", keys); e == nil || len(selected(dir)) != 1 {
		t.Fatal("partial install", e)
	}
	packagePins = good
	for _, action := range []string{"install", "update", "uninstall"} {
		if e := applyPackages(dir, action, keys); e != nil {
			t.Fatal(e)
		}
		if action != "update" && validateAction(dir, action, keys) == nil {
			t.Fatal("repeated", action)
		}
		if action == "install" {
			if e := os.WriteFile(filepath.Join(dir, "tools", "disk.ps1"), nil, 0600); e != nil {
				t.Fatal(e)
			}
		}
		if action == "update" {
			if info, e := os.Stat(filepath.Join(dir, "tools", "disk.ps1")); e != nil || info.Size() == 0 {
				t.Fatal("not repaired")
			}
		}
	}
	if !slices.Equal(selected(dir), []string{"base"}) {
		t.Fatal("uninstall")
	}
}

func TestUninstallRollback(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "rin-admin.exe")
	if e := os.WriteFile(name, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(filepath.Join(dir, "notices"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(filepath.Join(dir, "notices", "admin.txt"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := applyPackages(dir, "uninstall", []string{"admin"}); e == nil {
		t.Fatal("expected error")
	}
	if b, e := os.ReadFile(name); e != nil || string(b) != "keep" {
		t.Fatal("lost original", e)
	}
}
