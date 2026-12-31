package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

func snapshot() ([]process, error) {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(h)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var list []process
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		list = append(list, process{e.ProcessID, e.ParentProcessID, windows.UTF16ToString(e.ExeFile[:])})
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, err
	}
	return list, nil
}

func image(h windows.Handle) (string, error) {
	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return "", err
	}
	return windows.UTF16ToString(buf[:size]), nil
}

func explain(id uint32) error {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return fmt.Errorf(locale.T("PID %d 无法读取进程信息: %w"), id, err)
	}
	defer windows.CloseHandle(h)
	path, err := image(h)
	if err != nil {
		return err
	}
	fmt.Printf(locale.T("PID %d  程序 %q\n"), id, path)
	if err := eligible(h, id); err != nil {
		fmt.Println(locale.T("pkill 限制或查询失败:"), err)
		return nil
	}
	fmt.Println(locale.T("当前用户和会话的普通进程，系统仍可能拒绝结束请求。"))
	return nil
}

var critical = windows.NewLazySystemDLL("kernel32.dll").NewProc("IsProcessCritical")

func eligible(h windows.Handle, id uint32) error {
	if id <= 4 || id == uint32(os.Getpid()) || id == uint32(os.Getppid()) {
		return errors.New(locale.T("跳过系统进程、自身和父进程"))
	}
	var session, own uint32
	if err := windows.ProcessIdToSessionId(id, &session); err != nil {
		return err
	}
	if err := windows.ProcessIdToSessionId(uint32(os.Getpid()), &own); err != nil {
		return err
	}
	if session == 0 || session != own {
		return errors.New(locale.T("跳过服务与其他会话"))
	}
	var token windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token); err != nil {
		return err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	if !user.User.Sid.Equals(me.User.Sid) || token.IsElevated() {
		return errors.New(locale.T("跳过其他用户或已提升权限的进程"))
	}
	var flag int32
	ok, _, e := critical.Call(uintptr(h), uintptr(unsafe.Pointer(&flag)))
	if ok == 0 {
		return e
	}
	if flag != 0 {
		return errors.New(locale.T("跳过关键进程"))
	}
	return nil
}

func stop(p process) error { return terminate(p, dialog.Ask) }

// Retain the same kernel handle across preview, approval, termination and wait.
// A PID can be reused while waiting for terminal confirmation.
func terminate(p process, ask dialog.Confirm) error {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, p.pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	path, err := image(h)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Base(path), p.name) {
		return errors.New(locale.T("进程已变化，请重新查询"))
	}
	if err = eligible(h, p.pid); err != nil {
		return err
	}
	if !ask(locale.T("Rinb · 结束进程"), fmt.Sprintf(locale.T("强制结束 PID %d\n%s\n未保存的内容可能丢失。是否继续？"), p.pid, dialog.Path(path))) {
		return errors.New(locale.T("已取消"))
	}
	if err = windows.TerminateProcess(h, 1); err != nil {
		return err
	}
	status, err := windows.WaitForSingleObject(h, 5000)
	if err != nil {
		return err
	}
	if status != windows.WAIT_OBJECT_0 {
		return fmt.Errorf(locale.T("PID %d 尚未确认退出"), p.pid)
	}
	fmt.Printf(locale.T("PID %d 已退出\n"), p.pid)
	return nil
}
