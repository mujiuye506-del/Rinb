package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLifecycle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "中文 space", "dir")
	file := filepath.Join(dir, "-test")
	calls := 0
	confirm := func(_, body string) bool { calls++; return strings.Contains(body, "-test") }
	if err := run([]string{"mkdir", "-p", dir}, confirm); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"touch", file}, {"rm", "--dry-run", file}} {
		if err := run(args, confirm); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 0 {
		t.Fatal("unexpected prompt")
	}
	no := func(string, string) bool { return false }
	if run([]string{"rm", file}, no) == nil {
		t.Fatal("cancel")
	}
	for _, paths := range [][]string{{"rm", "-f", file}, {"rm", dir}, {"rm", file, file + "missing"}, {"rm", "-rf", "."}, {"rmdir", ".."}} {
		if run(paths, confirm) == nil {
			t.Fatal(paths)
		}
	}
	if b, _ := os.ReadFile(file); string(b) != "keep" || calls != 0 {
		t.Fatal("preflight changed file")
	}
	if err := run([]string{"rm", "--", file}, confirm); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) || calls != 1 {
		t.Fatal("deletion")
	}
	if err := run([]string{"rmdir", dir}, func(string, string) bool { return true }); err != nil {
		t.Fatal(err)
	}
}
func TestReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "target")
	os.WriteFile(path, nil, 0600)
	err := run([]string{"rm", path}, func(string, string) bool {
		if e := os.Rename(path, path+".old"); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(path, nil, 0600); e != nil {
			t.Fatal(e)
		}
		return true
	})
	if _, e := os.Stat(path); err == nil || e != nil {
		t.Fatal("replacement deleted")
	}
}
