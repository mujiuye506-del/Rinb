package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"rinb/internal/locale"
)

type shell struct{ bash, env, rc, msystem string }

// Pair Bash and the native Git tools from a single complete installation.
func gitLayout(root string) (string, string) {
	bash := filepath.Join(root, "usr", "bin", "bash.exe")
	if !filepath.IsAbs(root) || !file(bash) || !file(filepath.Join(root, "usr", "bin", "msys-2.0.dll")) {
		return "", ""
	}
	for _, prefix := range []string{"ucrt64", "mingw64"} {
		if file(filepath.Join(root, prefix, "bin", "git.exe")) {
			return bash, strings.ToUpper(prefix)
		}
	}
	return "", ""
}

func gitRootFromExe(path string) string {
	bin := filepath.Dir(path)
	parent := filepath.Dir(bin)
	if strings.EqualFold(filepath.Base(bin), "bin") {
		switch strings.ToLower(filepath.Base(parent)) {
		case "mingw64", "ucrt64":
			return filepath.Dir(parent)
		}
	}
	return parent
}

func file(name string) bool {
	st, err := os.Stat(name)
	return err == nil && st.Mode().IsRegular()
}

// Only consider complete Git for Windows installations. Never resolve bare bash.
func findBash() (string, string, error) {
	if runtime.GOOS != "windows" {
		path, err := exec.LookPath("bash")
		return path, "", err
	}
	var roots []string
	if root := os.Getenv("RIN_GIT_ROOT"); root != "" {
		roots = []string{root}
	} else {
		for _, key := range []string{"ProgramW6432", "ProgramFiles", "LOCALAPPDATA", "USERPROFILE"} {
			base := os.Getenv(key)
			if base == "" {
				continue
			}
			switch key {
			case "LOCALAPPDATA":
				base = filepath.Join(base, "Programs")
			case "USERPROFILE":
				base = filepath.Join(base, "scoop", "apps", "git", "current")
			}
			if key != "USERPROFILE" {
				base = filepath.Join(base, "Git")
			}
			roots = append(roots, base)
		}
		if git, err := exec.LookPath("git.exe"); err == nil {
			roots = append(roots, gitRootFromExe(git))
		}
	}
	for _, root := range roots {
		if bash, system := gitLayout(root); bash != "" {
			return bash, system, nil
		}
	}
	return "", "", fmt.Errorf("Git Bash x64 unavailable. Set RIN_GIT_ROOT to the Git for Windows installation directory")
}

func discover() (shell, error) {
	exe, err := os.Executable()
	if err != nil {
		return shell{}, err
	}
	dir := filepath.Join(filepath.Dir(exe), "dotfiles")
	bash, system, err := findBash()
	if err != nil {
		return shell{}, err
	}
	s := shell{bash, filepath.Join(dir, "env.sh"), filepath.Join(dir, "bashrc"), system}
	if !file(s.env) || !file(s.rc) {
		return shell{}, fmt.Errorf("missing dotfiles under %s", dir)
	}
	return s, nil
}

func posix(p string) string {
	p = filepath.ToSlash(p)
	if len(p) > 2 && p[1:3] == ":/" {
		return "/" + strings.ToLower(p[:1]) + p[2:]
	}
	return p
}

func (s shell) command(dir string, interactive bool, script string, args ...string) *exec.Cmd {
	flags := append([]string{"--noprofile", "--norc", "-c", script, "rinb"}, args...)
	if interactive {
		flags = []string{"--noprofile", "--rcfile", posix(s.rc), "-i"}
	}
	cmd := exec.Command(s.bash, flags...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "RINB_UI="+locale.Language(), "RIN_ENV="+posix(s.env), "BASH_ENV=$RIN_ENV", "ENV=", "LET_USE_BASH=")
	if runtime.GOOS == "windows" {
		cmd.Env = append(cmd.Env, "PATH="+nativePath(os.Getenv("PATH")), "MSYSTEM="+s.msystem, "CHERE_INVOKING=1", "SHELL=/usr/bin/bash")
		if os.Getenv("HOME") == "" {
			cmd.Env = append(cmd.Env, "HOME="+posix(os.Getenv("USERPROFILE")))
		}
	}
	return cmd
}

// Keep native tool directories (including Git/cmd), but remove inherited
// POSIX tool trees. env.sh prepends the selected runtime's own directories.
func nativePath(path string) string {
	var keep []string
	for _, entry := range strings.Split(path, ";") {
		p := strings.TrimRight(strings.ToLower(strings.ReplaceAll(strings.Trim(entry, "\""), "\\", "/")), "/")
		if p == "" || p == "." || strings.HasSuffix(p, "/usr/bin") ||
			strings.HasSuffix(p, "/ucrt64/bin") || strings.HasSuffix(p, "/mingw64/bin") || strings.HasSuffix(p, "/mingw32/bin") ||
			strings.HasSuffix(p, "/git/bin") || strings.HasSuffix(p, "/cygwin64/bin") {
			continue
		}
		keep = append(keep, entry)
	}
	return strings.Join(keep, ";")
}
