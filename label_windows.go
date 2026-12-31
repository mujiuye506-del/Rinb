package main

import "rinb/internal/identity"

func identityLabel() string {
	s, err := identity.Current()
	if err != nil {
		return "无法确认当前身份"
	}
	if s.Elevated && s.AdminGroup == "enabled" {
		return "以管理员身份执行"
	}
	return "以用户身份执行"
}
