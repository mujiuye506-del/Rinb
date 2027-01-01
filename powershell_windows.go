package main

import (
	"os"
	"path/filepath"
	"rinb/internal/identity"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Read version metadata without running candidate programs or user profiles.
func modernPS(exe string) bool {
	if !filepath.IsAbs(exe) || !file(exe) {
		return false
	}
	dll := filepath.Join(filepath.Dir(exe), "pwsh.dll")
	if !file(dll) {
		dll = exe
	}
	size, e := windows.GetFileVersionInfoSize(dll, nil)
	if e != nil || size == 0 || size > 16<<20 {
		return false
	}
	buf := make([]byte, size)
	base := unsafe.Pointer(&buf[0])
	if windows.GetFileVersionInfo(dll, 0, size, base) != nil {
		return false
	}
	var info *windows.VS_FIXEDFILEINFO
	if windows.VerQueryValue(base, `\`, unsafe.Pointer(&info), &size) != nil || info == nil || uintptr(size) < unsafe.Sizeof(*info) {
		return false
	}
	return info.ProductVersionMS>>16 >= 7
}

func powerShellHosts() []string {
	var candidates []string
	var store string
	if program, e := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0); e == nil {
		candidates = append(candidates, filepath.Join(program, "PowerShell", "7", "pwsh.exe"))
	}
	const sub = `SOFTWARE\Microsoft\PowerShellCore\InstalledVersions\{83AEF9CF-B44F-4917-A2CE-6A7E35052217}`
	if key, e := registry.OpenKey(registry.LOCAL_MACHINE, sub, registry.QUERY_VALUE); e == nil {
		if loc, _, err := key.GetStringValue("InstallLocation"); err == nil && filepath.IsAbs(loc) {
			candidates = append(candidates, filepath.Join(loc, "pwsh.exe"))
		}
		key.Close()
	}
	// An elevated launch must not auto-select a user-writable PATH entry.
	state, err := identity.Current()
	if err == nil && !state.Elevated {
		cwd, _ := os.Getwd()
		for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
			if filepath.IsAbs(entry) && !pathMatch(entry, cwd) {
				candidates = append(candidates, filepath.Join(entry, "pwsh.exe"))
			}
		}
		if local, e := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0); e == nil {
			candidates = append(candidates, filepath.Join(local, "Programs", "PowerShell", "7", "pwsh.exe"))
			// Store aliases need not expose version metadata on the alias itself.
			store = filepath.Join(local, "Microsoft", "WindowsApps", "Microsoft.PowerShell_8wekyb3d8bbwe", "pwsh.exe")

		}
		if home := os.Getenv("USERPROFILE"); home != "" {
			candidates = append(candidates, filepath.Join(home, "scoop", "apps", "pwsh", "current", "pwsh.exe"))
		}
	}
	var hosts []string
	for _, exe := range candidates {
		if modernPS(exe) {
			hosts = append(hosts, exe)
			break
		}
	}
	if len(hosts) == 0 && store != "" {
		if _, err := os.Lstat(store); err == nil {
			hosts = append(hosts, store)
		}
	}
	if root, e := windows.GetSystemDirectory(); e == nil {
		exe := filepath.Join(root, "WindowsPowerShell", "v1.0", "powershell.exe")
		if file(exe) {
			hosts = append(hosts, exe)
		}
	}
	return hosts
}

// Explorer launches the executable directly. A command typed in cmd, pwsh,
// or an existing Bash session must keep its original Rin Bash behavior.
func fromExplorer() bool {
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(os.Getppid()))
	if e != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var buf [windows.MAX_PATH]uint16
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return false
	}
	root, e := windows.GetWindowsDirectory()
	return e == nil && strings.EqualFold(windows.UTF16ToString(buf[:n]), filepath.Join(root, "explorer.exe"))
}
