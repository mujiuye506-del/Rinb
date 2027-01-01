package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"rinb/internal/locale"
)

// Use Windows' local Authenticode policy, without UI or network retrieval.
// This is not an online revocation or publisher identity check.
func signatureStatus(path string) (string, error) {
	p, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return "", e
	}
	info := windows.WinTrustFileInfo{FilePath: p}
	info.Size = uint32(unsafe.Sizeof(info))
	data := windows.WinTrustData{
		UIChoice: windows.WTD_UI_NONE, UnionChoice: windows.WTD_CHOICE_FILE,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&info),
		ProvFlags:                       windows.WTD_CACHE_ONLY_URL_RETRIEVAL | windows.WTD_REVOCATION_CHECK_NONE,
		StateAction:                     windows.WTD_STATEACTION_VERIFY,
	}
	data.Size = uint32(unsafe.Sizeof(data))
	action := windows.WINTRUST_ACTION_GENERIC_VERIFY_V2
	e = windows.WinVerifyTrustEx(^windows.HWND(0), &action, &data)
	data.StateAction = windows.WTD_STATEACTION_CLOSE
	windows.WinVerifyTrustEx(^windows.HWND(0), &action, &data)
	if e == nil {
		return locale.T("本机信任"), nil
	}
	if code, ok := e.(syscall.Errno); ok && uint32(code) == uint32(windows.TRUST_E_NOSIGNATURE) {
		return locale.T("未签名"), nil
	}
	return locale.T("无法验证签名"), e
}
