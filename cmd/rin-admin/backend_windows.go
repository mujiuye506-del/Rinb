package main

import (
	"errors"
	"fmt"

	"rinb/internal/identity"
	"rinb/internal/locale"
	"rinb/internal/manage"
)

func run(r manage.Request) error {
	s, err := identity.Current()
	if err != nil {
		return err
	}
	if r.Action == "check" {
		if !s.Elevated || s.AdminGroup != "enabled" {
			return errors.New(locale.T("当前终端未取得有效管理员权限"))
		}
		return nil
	}
	if r.JSON {
		return manage.JSON(s)
	}
	fmt.Printf(locale.T("当前进程已提升权限 %t\nAdministrators 组 %s\n"), s.Elevated, s.AdminGroup)
	switch s.AdminGroup {
	case "deny-only":
		fmt.Println(locale.T("令牌中的管理员组只参与拒绝检查，不能授予访问权限。"))
	case "enabled":
		fmt.Println(locale.T("管理员组已启用，文件权限、占用和系统保护仍可能限制操作。"))
	default:
		fmt.Println(locale.T("当前令牌没有启用管理员组。"))
	}
	return nil
}
