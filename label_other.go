//go:build !windows

package main

import (
	"os"

	"rinb/internal/locale"
)

func identityLabel() string {
	if os.Geteuid() == 0 {
		return locale.T("以管理员身份执行")
	}
	return locale.T("以用户身份执行")
}
