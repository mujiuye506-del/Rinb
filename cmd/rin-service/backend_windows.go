package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"path/filepath"
	"sort"
	"unsafe"

	"rinb/internal/locale"
	"rinb/internal/manage"
)

type service struct {
	Name    string `json:"name"`
	Display string `json:"displayName"`
	State   string `json:"state"`
	PID     uint32 `json:"pid"`
}

var states = map[uint32]string{
	windows.SERVICE_STOPPED: "stopped", windows.SERVICE_START_PENDING: "starting",
	windows.SERVICE_STOP_PENDING: "stopping", windows.SERVICE_RUNNING: "running",
	windows.SERVICE_CONTINUE_PENDING: "resuming", windows.SERVICE_PAUSE_PENDING: "pausing",
	windows.SERVICE_PAUSED: "paused",
}

func query(r manage.Request) ([]service, error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_ENUMERATE_SERVICE)
	if err != nil {
		return nil, err
	}
	defer windows.CloseServiceHandle(scm)
	// Fetch name, display name and status together, without opening individual services.
	buf := make([]byte, 256*1024)
	rows := []service{}
	var resume uint32
	for {
		var need, n uint32
		err = windows.EnumServicesStatusEx(scm, windows.SC_ENUM_PROCESS_INFO, windows.SERVICE_WIN32, windows.SERVICE_STATE_ALL, &buf[0], uint32(len(buf)), &need, &n, &resume, nil)
		if err != nil && !errors.Is(err, windows.ERROR_MORE_DATA) {
			return nil, err
		}
		for _, s := range unsafe.Slice((*windows.ENUM_SERVICE_STATUS_PROCESS)(unsafe.Pointer(&buf[0])), int(n)) {
			name, label := windows.UTF16PtrToString(s.ServiceName), windows.UTF16PtrToString(s.DisplayName)
			if !r.Match(name, label) {
				continue
			}
			state := states[s.ServiceStatusProcess.CurrentState]
			if state == "" {
				state = "unknown"
			}
			rows = append(rows, service{name, label, state, s.ServiceStatusProcess.ProcessId})
		}
		if err == nil {
			break
		}
		if n == 0 {
			return nil, err
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return rows, nil
}

func run(r manage.Request) error {
	if r.Action == "open" {
		dir, err := windows.GetSystemDirectory()
		if err != nil {
			return err
		}
		msc, err := windows.UTF16PtrFromString(filepath.Join(dir, "services.msc"))
		if err != nil {
			return err
		}
		return windows.ShellExecute(0, nil, msc, nil, nil, windows.SW_SHOWNORMAL)
	}
	rows, err := query(r)
	if err != nil {
		return err
	}
	if r.Action == "status" && len(rows) == 0 {
		return errors.New(locale.T("找不到可见的服务，请用 service search 查询服务名"))
	}
	if r.JSON {
		return manage.JSON(rows)
	}
	fmt.Printf("%-10s %7s  %-26s %s\n", "STATE", "PID", "SERVICE", "DISPLAY")
	for _, s := range rows {
		fmt.Printf("%-10s %7d  %-26q %q\n", s.State, s.PID, s.Name, s.Display)
	}
	return nil
}
