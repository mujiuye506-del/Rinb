package identity

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

type Status struct {
	Elevated   bool   `json:"elevated"`
	AdminGroup string `json:"adminGroup"`
}

func Current() (Status, error) {
	token := windows.GetCurrentProcessToken()
	var elevated, n uint32
	err := windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), 4, &n)
	if err != nil {
		return Status{}, err
	}
	groups, err := token.GetTokenGroups()
	if err != nil {
		return Status{}, err
	}
	admin, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return Status{}, err
	}
	s := Status{elevated != 0, "absent"}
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
