package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testShell(t *testing.T) shell {
	t.Helper()
	path, system, err := findBash()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs("dotfiles")
	if err != nil {
		t.Fatal(err)
	}
	return shell{path, filepath.Join(dir, "env.sh"), filepath.Join(dir, "bashrc"), system}
}

func TestBash(t *testing.T) {
	s := testShell(t)
	dir := filepath.Join(t.TempDir(), "中文 & space")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "中文.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BASH_ENV", "/does-not-exist")
	cmd := s.command(dir, false, `printf '%s\n' "$LET_USE_BASH" "$1"; find . -name '*.txt' | grep 中文; printf warn >&2; exit 17`, "a \"quoted\" $x")
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	code, err := execute(ctx, cmd)
	if err != nil || code != 17 || out.String() != "1\na \"quoted\" $x\n./中文.txt\n" || stderr.String() != "warn" {
		t.Fatalf("status %d %v, stdout %q stderr %q", code, err, out.String(), stderr.String())
	}
}

func TestTimeout(t *testing.T) {
	cmd := testShell(t).command(t.TempDir(), false, "sleep 20 & wait")
	var out bytes.Buffer
	cmd.Stdout = &out
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	before := time.Now()
	if code, err := execute(ctx, cmd); code != 124 || err != context.DeadlineExceeded || time.Since(before) > 4*time.Second {
		t.Fatalf("timeout failed: %d %v", code, err)
	}
}

func TestParity(t *testing.T) {
	s := testShell(t)
	const script = `printf '%s\n' "$BASH_VERSION" "$PATH"; type -P grep; rin_info`
	scriptOut, err := s.command("", false, script).Output()
	if err != nil {
		t.Fatal(err)
	}
	interactive := s.command("", true, "")
	interactive.Args = append(interactive.Args, "-c", script)
	terminalOut, err := interactive.Output()
	if err != nil || !strings.Contains(string(scriptOut), "grep") || !bytes.Equal(terminalOut, scriptOut) {
		t.Fatalf("interactive %q vs noninteractive %q: %v", terminalOut, scriptOut, err)
	}
}

func TestNativePath(t *testing.T) {
	got := nativePath(`C:\Windows\System32;;C:\msys64\usr\bin\;D:\Git\bin;C:\Git\cmd;D:/Git/mingw64/bin;D:/Git/UCRT64/bin/;C:\Scoop\shims`)
	if got != `C:\Windows\System32;C:\Git\cmd;C:\Scoop\shims` {
		t.Fatal(got)
	}
}

func TestGitLayouts(t *testing.T) {
	for _, prefix := range []string{"mingw64", "ucrt64"} {
		t.Run(prefix, func(t *testing.T) {
			root := t.TempDir()
			for _, rel := range []string{"usr/bin/bash.exe", "usr/bin/msys-2.0.dll", prefix + "/bin/git.exe"} {
				if b, _ := gitLayout(root); b != "" {
					t.Fatal("partial Git accepted")
				}
				path := filepath.Join(root, rel)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, nil, 0644); err != nil {
					t.Fatal(err)
				}
			}
			b, system := gitLayout(root)
			if b != filepath.Join(root, "usr", "bin", "bash.exe") || system != strings.ToUpper(prefix) {
				t.Fatalf("wrong pairing %q %q", b, system)
			}
			for _, bin := range []string{"cmd", "bin", prefix + "/bin"} {
				if got := gitRootFromExe(filepath.Join(root, bin, "git.exe")); got != root {
					t.Fatalf("root=%q", got)
				}
			}
		})
	}
}
