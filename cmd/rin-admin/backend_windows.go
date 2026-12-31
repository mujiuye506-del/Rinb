package main

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
	"let-use-bash/internal/manage"
)

type status struct {
	Elevated   bool   `json:"elevated"`
	AdminGroup string `json:"adminGroup"`
}

func current() (status, error) {
	token := windows.GetCurrentProcessToken()
	var elevated, n uint32
	err := windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), 4, &n)
	if err != nil {
		return status{}, err
	}
	groups, err := token.GetTokenGroups()
	if err != nil {
		return status{}, err
	}
	admin, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return status{}, err
	}
	s := status{elevated != 0, "absent"}
	for _, g := range groups.AllGroups() {
		if !g.Sid.Equals(admin) {
			continue
		}
		switch {
		case g.Attributes&windows.SE_GROUP_USE_FOR_DENY_ONLY != 0:
			s.AdminGroup = "deny-only"
		case g.Attributes&windows.SE_GROUP_ENABLED != 0:
			s.AdminGroup = "enabled"
		default:
			s.AdminGroup = "disabled"
		}
		break
	}
	return s, nil
}

func run(r manage.Request) error {
	s, err := current()
	if err != nil {
		return err
	}
	if r.Action == "check" {
		if !s.Elevated || s.AdminGroup != "enabled" {
			return errors.New("当前终端未取得有效管理员权限")
		}
		return nil
	}
	if r.JSON {
		return manage.JSON(s)
	}
	fmt.Printf("当前进程已提升权限 %t\nAdministrators 组 %s\n", s.Elevated, s.AdminGroup)
	switch s.AdminGroup {
	case "deny-only":
		fmt.Println("令牌中的管理员组只参与拒绝检查，不能授予访问权限。")
	case "enabled":
		fmt.Println("管理员组已启用，文件权限、占用和系统保护仍可能限制操作。")
	default:
		fmt.Println("当前令牌没有启用管理员组。")
	}
	return nil
}
