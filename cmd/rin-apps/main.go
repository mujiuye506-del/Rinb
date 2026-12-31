package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

const usage = "rin-apps remove [--search] NAME | remove --settings"

type backend struct {
	list      func() ([]app, error)
	uninstall func(app) error
	confirm   dialog.Confirm
}

func main() {
	args := os.Args[1:]
	if len(args) < 2 || args[0] != "remove" {
		dialog.Exit(errors.New(usage))
		return
	}
	if len(args) == 2 && args[1] == "--settings" {
		if !dialog.Interactive() {
			dialog.Exit(errors.New(locale.T("需要交互终端")))
			return
		}
		dialog.Exit(settings())
		return
	}
	query := args[1:]
	only := query[0] == "--search"
	if only {
		query = query[1:]
	}
	if len(query) == 0 || strings.HasPrefix(query[0], "-") {
		dialog.Exit(errors.New(usage))
		return
	}
	b := backend{inventory, uninstall, dialog.Ask}
	dialog.Exit(b.run(strings.Join(query, " "), only))
}

func (b backend) run(query string, only bool) error {
	all, err := b.list()
	if err != nil {
		return err
	}
	matches := search(all, query)
	if len(matches) == 0 {
		return errors.New(locale.T("未找到桌面应用，可用 remove --settings 查看 Windows 已安装的应用"))
	}
	for i, x := range matches {
		fmt.Printf("%3d  %q  %q  %q  [%s] %q\n", i+1, x.Name, x.Version, x.Publisher, x.Scope, x.Code)
	}
	if only {
		return nil
	}
	if !dialog.Interactive() {
		return errors.New(locale.T("仅列出候选，卸载需要交互终端"))
	}
	pick := 1
	if len(matches) > 1 {
		fmt.Fprint(os.Stderr, locale.T("请输入一个应用编号，回车取消 > "))
		line, e := bufio.NewReader(os.Stdin).ReadString('\n')
		if e != nil {
			return errors.New(locale.T("已取消卸载"))
		}
		pick, e = strconv.Atoi(strings.TrimSpace(line))
		if e != nil || pick < 1 || pick > len(matches) {
			return errors.New(locale.T("已取消卸载"))
		}
	}
	return b.remove(matches[pick-1])
}

func (b backend) remove(chosen app) error {
	detail := fmt.Sprintf(locale.T("应用 %q\n版本 %q\n发布者 %q\n范围 %s\n产品标识 %q"), chosen.Name, chosen.Version, chosen.Publisher, chosen.Scope, chosen.Code)
	if !b.confirm(locale.T("Rinb · 卸载应用"), detail+locale.T("\n\n将启动 Windows 卸载程序，可能删除应用数据。确认继续？")) {
		return errors.New(locale.T("已取消卸载"))
	}
	// Selection is tied to the inventory entry, never to the search query.
	fresh, err := b.list()
	if err != nil {
		return err
	}
	count := 0
	for _, x := range fresh {
		if strings.EqualFold(x.Code, chosen.Code) {
			if x != chosen {
				return errors.New(locale.T("标识有歧义或清单已变化，请重新搜索或使用 remove --settings"))
			}
			count++
		}
	}
	if count != 1 || chosen.Code == "" {
		return errors.New(locale.T("无法唯一定位应用，已停止"))
	}
	if err = b.uninstall(chosen); err != nil {
		return fmt.Errorf(locale.T("卸载未确认，请用 remove --settings 核对。%w"), err)
	}
	fresh, err = b.list()
	if err != nil {
		return fmt.Errorf(locale.T("无法复查应用清单: %w"), err)
	}
	for _, x := range fresh {
		if strings.EqualFold(x.Code, chosen.Code) {
			return errors.New(locale.T("卸载程序已返回，但应用登记仍在，请检查是否需要重启或手动完成"))
		}
	}
	fmt.Printf(locale.T("已复查，原应用登记已消失 %q\n"), chosen.Name)
	return nil
}
