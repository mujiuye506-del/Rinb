//go:build !windows

package main

import "os"

func identityLabel() string {
	if os.Geteuid() == 0 {
		return "以管理员身份执行"
	}
	return "以用户身份执行"
}
