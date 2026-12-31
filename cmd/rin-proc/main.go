package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

type process struct {
	pid, parent uint32
	name        string
}

const usage = "rin-proc ps [aux] | pstree | pgrep [-x] NAME | pkill [--dry-run] [-x] NAME | pkill [--dry-run] --pid PID | why FILE | why --pid PID | lsof FILE"

func main() { dialog.Exit(run(os.Args[1:])) }
func run(a []string) error {
	if len(a) == 0 {
		return errors.New(usage)
	}
	if len(a) == 2 && (a[0] == "lsof" || a[0] == "why") {
		return inspect(a[1], a[0] == "why")
	}
	if len(a) == 3 && a[0] == "why" && a[1] == "--pid" {
		id, err := parsePID(a[2])
		if err != nil {
			return err
		}
		return explain(id)
	}
	list, err := snapshot()
	if err != nil {
		return err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].pid < list[j].pid })
	switch a[0] {
	case "ps":
		if len(a) > 2 || len(a) == 2 && a[1] != "aux" {
			return errors.New(usage)
		}
		show(list)
	case "pstree":
		if len(a) != 1 {
			return errors.New(usage)
		}
		tree(list)
	case "pgrep", "pkill":
		return selectProcesses(list, a, stop)
	default:
		return errors.New(usage)
	}
	return nil
}

func show(list []process) {
	fmt.Println("    PID    PPID  NAME")
	for _, p := range list {
		fmt.Printf("%7d %7d  %q\n", p.pid, p.parent, p.name)
	}
}

func tree(list []process) {
	children := map[uint32][]process{}
	present, seen := map[uint32]bool{}, map[uint32]bool{}
	for _, p := range list {
		children[p.parent] = append(children[p.parent], p)
		present[p.pid] = true
	}
	var walk func(process, string)
	walk = func(p process, prefix string) {
		if seen[p.pid] {
			return
		}
		seen[p.pid] = true
		fmt.Printf("%s%d %q\n", prefix, p.pid, p.name)
		for _, c := range children[p.pid] {
			walk(c, prefix+"  ")
		}
	}
	for _, p := range list {
		if !present[p.parent] || p.pid == p.parent {
			walk(p, "")
		}
	}
	for _, p := range list {
		walk(p, "")
	}
}

func parsePID(s string) (uint32, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil || n == 0 {
		return 0, errors.New(locale.T("PID 必须是正整数"))
	}
	return uint32(n), nil
}

func short(name string) string { return strings.TrimSuffix(strings.ToLower(name), ".exe") }

func selectProcesses(list []process, a []string, stopOne func(process) error) error {
	kill := a[0] == "pkill"
	args := a[1:]
	dry := kill && len(args) > 0 && args[0] == "--dry-run"
	if dry {
		args = args[1:]
	}
	exact := kill
	var pid uint32
	if len(args) == 2 {
		switch args[0] {
		case "-x":
			exact = true
		case "--pid":
			if !kill {
				return errors.New(usage)
			}
			id, err := parsePID(args[1])
			if err != nil {
				return err
			}
			pid = id
		default:
			return errors.New(usage)
		}
		args = args[1:]
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") || short(args[0]) == "" {
		return errors.New(usage)
	}
	query := short(args[0])
	var matched []process
	for _, p := range list {
		name := short(p.name)
		if (pid != 0 && p.pid == pid) || (pid == 0 && (name == query || (!exact && strings.Contains(name, query)))) {
			matched = append(matched, p)
		}
	}
	if len(matched) == 0 {
		return errors.New(locale.T("没有匹配进程"))
	}
	show(matched)
	if !kill || dry {
		return nil
	}
	if len(matched) != 1 {
		return errors.New(locale.T("有多个同名进程，请改用 pkill --pid PID"))
	}
	return stopOne(matched[0])
}
