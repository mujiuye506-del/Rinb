package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"time"
)

const help = "rin-sh doctor | packages | shell | mcp --root ABSOLUTE_DIR | [-cwd DIR] [-timeout 30s] -lc 'command' [args...]\nrin-sh touch | mkdir | rm | rmdir | ps | pstree | pgrep | pkill | why | lsof | remove | service | startup | admin [args...]"

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "rin-sh:", err)
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	if len(args) == 0 || args[0] == "--help" {
		fmt.Println(help)
		return 0, nil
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
		fmt.Printf("runtime=%s\nenv=%s\n", s.bash, s.env)
		args = []string{"-c", `[[ $LET_USE_BASH == 1 ]] && rin_info && git --version && printf 'PATH=%s\n' "$PATH"`}
	}
	interactive := len(args) == 1 && args[0] == "shell"
	if interactive {
		args = []string{"shell", ""}
	} else if len(args) < 2 || (args[0] != "-lc" && args[0] != "-c") {
		return 2, fmt.Errorf("usage: %s", help)
	}
	cmd := s.command(dir, interactive, args[1], args[2:]...)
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
