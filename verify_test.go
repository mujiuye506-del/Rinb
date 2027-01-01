package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestOfflineVerification(t *testing.T) {
	dir := t.TempDir()
	var pins []string
	for _, key := range []string{"base", "proc", "disk"} {
		for _, name := range components(key) {
			path := filepath.Join(dir, name)
			if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
				t.Fatal(e)
			}
			if e := os.WriteFile(path, []byte(name), 0600); e != nil {
				t.Fatal(e)
			}
			if name != "rinb.exe" {
				pins = append(pins, fmt.Sprintf("%s:%x", name, sha256.Sum256([]byte(name))))
			}
		}
	}
	var log bytes.Buffer
	t.Setenv("RINB_LANG", "en")
	check := func(_ string) (string, error) { return "Unsigned", nil }
	runCheck := func() error { log.Reset(); return verifyDirectory(&log, dir, strings.Join(pins, ","), check) }
	if runCheck() != nil || strings.Count(log.String(), "Unsigned") != 3 || strings.Count(log.String(), "matches") != 3 {
		t.Fatal(log.String())
	}
	check = func(string) (string, error) { return "Invalid", errors.New("untrusted") }
	if runCheck() == nil {
		t.Fatal("accepted a failed trust check")
	}
	check = func(string) (string, error) { return "Unsigned", nil }
	if e := os.WriteFile(filepath.Join(dir, "tools/disk.ps1"), []byte("modified"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(filepath.Join(dir, "rin-proc.exe")); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(filepath.Join(dir, "rin-files.exe")); e != nil {
		t.Fatal(e)
	}
	if runCheck() == nil {
		t.Fatal("accepted missing files")
	}
	for _, name := range []string{"tools/disk.ps1", "rin-proc.exe", "rin-files.exe"} {
		if !strings.Contains(log.String(), name) {
			t.Fatal(log.String())
		}
	}
	if verifyDirectory(&log, dir, "", check) == nil {
		t.Fatal("accepted an empty manifest")
	}
}

func TestMiniParser(t *testing.T) {
	got, e := miniArgs(`cd "C:\测试 folder" '' 'a b' a|b $HOME`)
	if e != nil || !slices.Equal(got, []string{"cd", `C:\测试 folder`, "", "a b", "a|b", "$HOME"}) {
		t.Fatal(got, e)
	}
	if _, e := miniArgs(`echo "broken`); e == nil {
		t.Fatal("missing end quote")
	}
	if _, e := miniCommand([]string{"powershell"}); e == nil {
		t.Fatal("recursive launch")
	}
	if packageFor("ps") != "rin-proc" {
		t.Fatal("ps must list processes")
	}
}
func TestHostFallback(t *testing.T) {
	for _, tc := range []struct{ working, order string }{{"7", "7"}, {"5", "75"}, {"", "75m"}} {
		order := ""
		code, e := chooseHost([]string{"7", "5"}, func(host string) (int, error) {
			order += host
			if tc.working == host {
				return 19, nil
			}
			return 1, errors.New("failed")
		}, func() (int, error) { order += "m"; return 19, nil })
		if code != 19 || e != nil || order != tc.order {
			t.Fatal(tc, order, code, e)
		}
	}
}
