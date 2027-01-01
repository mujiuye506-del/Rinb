package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"time"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

const version = "0.5.0"
const help = "Rinb · Rin Bash " + version + "\nrinb doctor | verify [--online] | mini | powershell | path [status | install | remove] | language | packages | shell | mcp --root ABSOLUTE_DIR | [-cwd DIR] [-timeout 30s] -lc 'command' [args...]\nrinb touch | mkdir | rm | rmdir | ps | pstree | pgrep | pkill | why | lsof | remove | service | startup | admin [args...]\nrinb lsblk | df | du | lscpu | lsusb | lspci | free | uptime | uname | top | which | path | env | compress | extract | open | clip | notify | update | settings | pkg [list|install|update|uninstall] [NAME...]"

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "rinb:", err)
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	firstLaunch := len(args) == 0
	if firstLaunch && dialog.Interactive() && dialog.StdoutTerminal() && fromExplorer() {
		autoPath()
		return launchPowerShell()
	}
	if firstLaunch {
		args = []string{"shell"}
	}
	if args[0] == "--version" {
		fmt.Println("Rinb", version)
		return 0, nil
	}
	if args[0] == "--help" {
		fmt.Println(help)
		return 0, nil
	}
	if args[0] == "_menu" {
		return settingsChoice(args[1:])
	}
	if args[0] == "path" && len(args) == 2 {
		return userPath(args[1])
	}
	if args[0] == "mini" && len(args) == 1 {
		return mini()
	}
	if args[0] == "powershell" && len(args) == 1 {
		return launchPowerShell()
	}
	if args[0] == "language" {
		switch {
		case len(args) == 1:
			fmt.Println(locale.Language())
		case len(args) == 2 && args[1] == "--preference":
			fmt.Println(locale.Preference())
		case len(args) == 3 && args[1] == "--set":
			if !dialog.Interactive() {
				return 1, fmt.Errorf("%s", locale.T("需要交互终端"))
			}
			if e := locale.SavePreference(args[2]); e != nil {
				return 1, e
			}
			fmt.Println(locale.Resolve(args[2]))
		default:
			return 2, fmt.Errorf("language [--preference | --set auto|en|zh-CN|zh-TW|zh-HK]")
		}
		return 0, nil
	}
	if args[0] == "pkg" {
		if err := packageCommand(args[1:]); err != nil {
			return 1, err
		}
		return 0, nil
	}
	if args[0] == "verify" {
		return verify(args[1:])
	}
	if args[0] == "update" {
		return update(args[1:])
	}
	if tool := scriptFor(args[0]); tool != "" {
		return runScript(tool, args)
	}
	if name := packageFor(args[0]); name != "" {
		return runPackage(name, args)
	}
	if args[0] == "packages" {
		packages()
		return 0, nil
	}
	s, err := discover()
	if err != nil {
		return 125, err
	}
	if len(args) == 3 && args[0] == "mcp" && args[1] == "--root" {
		if err = serve(s, args[2]); err != nil {
			return 125, err
		}
		return 0, nil
	}
	settings := len(args) == 1 && args[0] == "settings" || len(args) == 2 && args[0] == "set" && args[1] == "-rinb"
	if settings {
		args = []string{"shell"}
	}
	switch args[0] {
	case "du", "env", "which", "path":
		args = append([]string{"-lc", `"$@"`}, args...)
	}
	dir := ""
	timeout := 30 * time.Second
	for len(args) > 1 {
		switch args[0] {
		case "-cwd":
			dir = args[1]
		case "-timeout":
			timeout, err = time.ParseDuration(args[1])
			if err != nil || timeout <= 0 {
				return 2, fmt.Errorf("invalid duration")
			}
		default:
			goto execute
		}
		args = args[2:]
	}
execute:
	if len(args) == 1 && args[0] == "doctor" {
		fmt.Printf("powershell=%s\n", powerShellHost())
		fmt.Printf("runtime=%s\nenv=%s\n", s.bash, s.env)
		args = []string{"-c", `[[ $LET_USE_BASH == 1 ]] && rin_info && git --version && printf 'PATH=%s\n' "$PATH"`}
	}
	interactive := len(args) == 1 && args[0] == "shell"
	if interactive {
		args = []string{"shell", ""}
	} else if len(args) < 2 || (args[0] != "-lc" && args[0] != "-c") {
		return 2, fmt.Errorf("usage: %s", help)
	}
	if firstLaunch && dialog.Interactive() {
		autoPath()
	}
	cmd := s.command(dir, interactive, args[1], args[2:]...)
	if interactive {
		if settings {
			cmd.Env = append(cmd.Env, "RINB_SETTINGS=1")
		}
		fmt.Fprintln(os.Stderr, "Rinb · Rin Bash "+version+"  |  "+identityLabel()+"  |  set -rinb")
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if !interactive {
		parent, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		ctx, cancel := context.WithTimeout(parent, timeout)
		defer cancel()
		return execute(ctx, cmd)
	}
	if err = cmd.Start(); err != nil {
		return 125, err
	}
	signal.Ignore(os.Interrupt)
	err = cmd.Wait()
	if e, ok := err.(*exec.ExitError); ok {
		return e.ExitCode(), nil
	}
	if err != nil {
		return 125, err
	}
	return 0, nil
}
