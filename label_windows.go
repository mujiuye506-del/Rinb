package main

import (
	"rinb/internal/identity"
	"rinb/internal/locale"
)

func identityLabel() string {
	s, err := identity.Current()
	if err != nil {
		return locale.T("无法确认当前身份")
	}
	if s.Elevated && s.AdminGroup == "enabled" {
		return locale.T("以管理员身份执行")
	}
	return locale.T("以用户身份执行")
}
