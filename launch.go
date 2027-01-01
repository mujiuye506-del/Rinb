package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

// Probe separately so an intentional "exit 1" from an interactive session
// never opens another shell. Do not load profiles in either process.
func tryHost(host string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	probe := exec.CommandContext(ctx, host, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "if ($PSVersionTable.PSVersion -lt [version]'5.1') { exit 1 }; exit 0")
	if err := probe.Run(); err != nil {
		return 1, err
	}
	cmd := exec.Command(host, "-NoLogo", "-NoProfile")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if exe, e := os.Executable(); e == nil {
		cmd.Env = append(os.Environ(), "PATH="+os.Getenv("PATH")+string(os.PathListSeparator)+filepath.Dir(exe))
	}
	if err := cmd.Start(); err != nil {
		return 1, err
	}
	signal.Ignore(os.Interrupt)
	defer signal.Reset(os.Interrupt)
	if err := cmd.Wait(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}

func chooseHost(hosts []string, launch func(string) (int, error), fallback func() (int, error)) (int, error) {
	for _, host := range hosts {
		if host != "" {
			if code, err := launch(host); err == nil {
				return code, nil
			}
		}
	}
	return fallback()
}

func launchPowerShell() (int, error) {
	if !dialog.Interactive() || !dialog.StdoutTerminal() {
		return 1, fmt.Errorf("%s", locale.T("需要交互终端"))
	}
	fmt.Fprintln(os.Stderr, "Rinb", version, " | ", identityLabel(), " | ", locale.T("输入 rinb 进入 Rin Bash，输入 rinb settings 打开设置。"))
	return chooseHost(powerShellHosts(), tryHost, func() (int, error) {
		fmt.Fprintln(os.Stderr, locale.T("无法启动 PowerShell，正在进入内置终端。"))
		return mini()
	})
}

func powerShellHost() string {
	for _, host := range powerShellHosts() {
		if host != "" {
			return host
		}
	}
	return ""
}
