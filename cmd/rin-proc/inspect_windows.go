package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"rinb/internal/locale"
)

var (
	rm           = windows.NewLazySystemDLL("rstrtmgr.dll")
	startSession = rm.NewProc("RmStartSession")
	endSession   = rm.NewProc("RmEndSession")
	register     = rm.NewProc("RmRegisterResources")
	getList      = rm.NewProc("RmGetList")
)

// RM_PROCESS_INFO from restartmanager.h. The FILETIME in RM_UNIQUE_PROCESS
// is aligned to 4 bytes, including on Win64.
type rmInfo struct {
	PID                                uint32
	Started                            windows.Filetime
	App                                [256]uint16
	Service                            [64]uint16
	Kind, Status, Session, Restartable uint32
}

func inspect(path string, why bool) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New(locale.T("请指定普通文件"))
	}
	name, err := windows.UTF16PtrFromString(abs)
	if err != nil {
		return err
	}
	fmt.Printf(locale.T("文件 %q\n"), abs)
	if why {
		fmt.Printf(locale.T("当前进程已提升权限 %t\n"), windows.GetCurrentProcessToken().IsElevated())
		// Request access only, never set FILE_FLAG_DELETE_ON_CLOSE.
		h, e := windows.CreateFile(name, windows.DELETE, windows.FILE_SHARE_DELETE|windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
		switch {
		case e == nil:
			windows.CloseHandle(h)
			fmt.Println(locale.T("DELETE 访问检查通过，不保证可实际删除。"))
		case errors.Is(e, windows.ERROR_SHARING_VIOLATION):
			fmt.Println(locale.T("共享冲突，其他句柄可能未允许共享删除。"))
		case errors.Is(e, windows.ERROR_ACCESS_DENIED):
			fmt.Println(locale.T("DELETE 访问被拒，具体原因尚未确定。"))
		default:
			fmt.Println(locale.T("访问检查失败"), e)
		}
	}
	rows, err := holders(name)
	if err != nil {
		return fmt.Errorf(locale.T("Restart Manager 查询失败: %w"), err)
	}
	if len(rows) == 0 {
		fmt.Println(locale.T("Restart Manager 未报告占用者，仍可能存在其他句柄。"))
	}
	for _, p := range rows {
		fmt.Printf(locale.T("PID %d  应用 %q  服务 %q\n"), p.PID, windows.UTF16ToString(p.App[:]), windows.UTF16ToString(p.Service[:]))
	}
	return nil
}

func holders(name *uint16) ([]rmInfo, error) {
	var session uint32
	var key [33]uint16
	code, _, _ := startSession.Call(uintptr(unsafe.Pointer(&session)), 0, uintptr(unsafe.Pointer(&key[0])))
	if code != 0 {
		return nil, syscall.Errno(code)
	}
	defer endSession.Call(uintptr(session))
	code, _, _ = register.Call(uintptr(session), 1, uintptr(unsafe.Pointer(&name)), 0, 0, 0, 0)
	runtime.KeepAlive(name)
	if code != 0 {
		return nil, syscall.Errno(code)
	}
	rows := make([]rmInfo, 8)
	for try := 0; try < 5; try++ {
		var needed, reason uint32
		count := uint32(len(rows))
		code, _, _ = getList.Call(uintptr(session), uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&rows[0])), uintptr(unsafe.Pointer(&reason)))
		if code == 0 {
			return rows[:count], nil
		}
		if syscall.Errno(code) != windows.ERROR_MORE_DATA || needed == 0 || needed > 65536 {
			return nil, syscall.Errno(code)
		}
		rows = make([]rmInfo, needed)
	}
	return nil, errors.New(locale.T("占用者频繁变化，请重试"))
}
