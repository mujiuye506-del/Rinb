// Package manage shares argument parsing and output for the optional Windows tools.
package manage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

type Request struct {
	Action, Query string
	JSON          bool
}

func Parse(name string, args []string) (Request, error) {
	var r Request
	if len(args) > 0 && args[0] == name {
		args = args[1:]
	}
	if len(args) > 0 && args[len(args)-1] == "--json" {
		r.JSON = true
		args = args[:len(args)-1]
	}
	r.Action = "list"
	if name == "admin" {
		r.Action = "status"
	}
	if len(args) > 0 {
		r.Action = args[0]
		args = args[1:]
	}
	switch {
	case r.Action == "--help" && !r.JSON:
	case name == "admin" && (r.Action == "status" || (r.Action == "check" && !r.JSON)):
	case name != "admin" && (r.Action == "list" || (r.Action == "open" && !r.JSON)):
	case (name == "service" && r.Action == "status") || (name != "admin" && r.Action == "search"):
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" && !strings.HasPrefix(args[0], "-") {
			r.Query = args[0]
			return r, nil
		}
		return r, errors.New(locale.T("请输入一个名称，含空格时请加引号"))
	default:
		return r, errors.New(locale.T("不支持的操作或选项"))
	}
	if len(args) > 0 {
		return r, errors.New(locale.T("多余参数"))
	}
	return r, nil
}

func Main(name, usage string, run func(Request) error) {
	r, err := Parse(name, os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err, usage)
		os.Exit(2)
	}
	if r.Action == "--help" {
		fmt.Println(usage)
		return
	}
	if r.Action == "open" && !dialog.Interactive() {
		dialog.Exit(errors.New(locale.T("打开系统界面需要交互终端")))
	}
	dialog.Exit(run(r))
}

func JSON(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }

func (r Request) Match(name, other string) bool {
	if r.Action == "status" {
		return strings.EqualFold(name, r.Query)
	}
	q := strings.ToLower(r.Query)
	return strings.Contains(strings.ToLower(name), q) || strings.Contains(strings.ToLower(other), q)
}
