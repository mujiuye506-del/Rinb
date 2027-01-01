package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

var kernel = windows.NewLazySystemDLL("kernel32.dll")
var memoryStatus = kernel.NewProc("GlobalMemoryStatusEx")
var processMemory = kernel.NewProc("K32GetProcessMemoryInfo")

type memoryRow struct{ TotalMiB, UsedMiB, AvailableMiB uint64 }

func systemMemory() (memoryRow, error) {
	var status struct {
		Length, Load     uint32
		Total, Available uint64
		Other            [5]uint64
	}
	status.Length = uint32(unsafe.Sizeof(status))
	if ok, _, e := memoryStatus.Call(uintptr(unsafe.Pointer(&status))); ok == 0 {
		return memoryRow{}, e
	}
	total := (status.Total + 1<<19) >> 20
	free := (status.Available + 1<<19) >> 20
	return memoryRow{total, total - free, free}, nil
}

type procUsage struct {
	id           uint32
	start, ticks uint64
	name         string
	mib, cpu     float64
}

func ticks(t windows.Filetime) uint64 { return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime) }

func sample(entry *windows.ProcessEntry32) (procUsage, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, entry.ProcessID)
	if err != nil {
		return procUsage{}, false
	}
	defer windows.CloseHandle(h)
	var start, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(h, &start, &exit, &kernel, &user) != nil {
		return procUsage{}, false
	}
	var counters struct {
		Size, Faults     uint32
		Peak, WorkingSet uintptr
		Rest             [6]uintptr
	}
	counters.Size = uint32(unsafe.Sizeof(counters))
	if ok, _, _ := processMemory.Call(uintptr(h), uintptr(unsafe.Pointer(&counters)), uintptr(counters.Size)); ok == 0 {
		return procUsage{}, false
	}
	name := windows.UTF16ToString(entry.ExeFile[:])
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '?'
		}
		return r
	}, name)
	return procUsage{entry.ProcessID, ticks(start), ticks(kernel) + ticks(user), name, float64(counters.WorkingSet) / (1 << 20), 0}, true
}

func samples() (map[uint32]procUsage, error) {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return nil, e
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	rows := map[uint32]procUsage{}
	for e = windows.Process32First(h, &p); e == nil; e = windows.Process32Next(h, &p) {
		if row, ok := sample(&p); ok {
			rows[row.id] = row
		}
	}
	if !errors.Is(e, windows.ERROR_NO_MORE_FILES) {
		return nil, e
	}
	return rows, nil
}

func top(once bool) error {
	var k *dialog.Keyboard
	if !once && dialog.StdoutTerminal() {
		k = dialog.OpenKeyboard()
	}
	if k != nil {
		defer k.Close()
	}
	last := time.Now()
	before, e := samples()
	if e != nil {
		return e
	}
	for {
		for i := 0; i < 10; i++ {
			if k != nil && k.StopRequested() {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
		now := time.Now()
		after, e := samples()
		if e != nil {
			return e
		}
		var rows []procUsage
		scale := 1e7 * now.Sub(last).Seconds() * float64(runtime.NumCPU())
		for id, row := range after {
			prev, ok := before[id]
			if !ok || prev.start != row.start || row.ticks < prev.ticks {
				continue
			}
			row.cpu = min(100, 100*float64(row.ticks-prev.ticks)/scale)
			rows = append(rows, row)
		}
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].cpu == rows[j].cpu {
				return rows[i].mib > rows[j].mib
			}
			return rows[i].cpu > rows[j].cpu
		})
		mem, e := systemMemory()
		if e != nil {
			return e
		}
		var b strings.Builder
		hint := ""
		if k != nil {
			b.WriteString("\x1b[H\x1b[2J")
			hint = locale.Pick("  [Q] quit", "  [Q] 退出", "  [Q] 離開", "  [Q] 退出")
		}
		fmt.Fprintf(&b, "Rinb top  %s  RAM %d/%d MiB%s\n", now.Format("15:04:05"), mem.UsedMiB, mem.TotalMiB, hint)
		fmt.Fprintln(&b, "     PID    CPU %        MiB  Name")
		for _, p := range rows[:min(len(rows), 12)] {
			fmt.Fprintf(&b, "%8d  %7.1f  %9.1f  %.40s\n", p.id, p.cpu, p.mib, p.name)
		}
		if _, e = fmt.Print(b.String()); e != nil {
			return e
		}
		if k == nil {
			return nil
		}
		before, last = after, now
	}
}

func nativeSystem(args []string) (int, error) {
	usage := errors.New("free [-h|--json] | uptime | uname [-a] | top [--once]")
	if len(args) > 2 || len(args) == 0 {
		return 2, usage
	}
	opt := ""
	if len(args) == 2 {
		opt = args[1]
		if opt == "" {
			return 2, usage
		}
	}
	var err error
	switch args[0] {
	case "free":
		if opt != "" && opt != "--json" && opt != "-h" {
			return 2, usage
		}
		m, e := systemMemory()
		if e != nil {
			return 1, e
		}
		if opt == "--json" {
			err = json.NewEncoder(os.Stdout).Encode(m)
		} else {
			_, err = fmt.Printf("TotalMiB  UsedMiB  AvailableMiB\n%8d %8d %13d\n", m.TotalMiB, m.UsedMiB, m.AvailableMiB)
		}
	case "uptime":
		if opt != "" {
			return 2, usage
		}
		d := windows.DurationSinceBoot()
		_, err = fmt.Printf("up %d.%02d:%02d:%02d  boot %s\n", d/(24*time.Hour), d/time.Hour%24, d/time.Minute%60, d/time.Second%60, time.Now().Add(-d).Format("2006-01-02 15:04:05"))
	case "uname":
		if opt == "" {
			fmt.Println("Windows")
			break
		}
		if opt != "-a" {
			return 2, usage
		}
		major, minor, build := windows.RtlGetNtVersionNumbers()
		name := "Windows"
		if key, e := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE); e == nil {
			if product, _, e := key.GetStringValue("ProductName"); e == nil {
				name = product
			}
			key.Close()
		}
		if build >= 22000 {
			name = strings.Replace(name, "Windows 10", "Windows 11", 1)
		}
		_, err = fmt.Printf("%s %d.%d.%d x64\n", name, major, minor, build)
	case "top":
		if opt != "" && opt != "--once" {
			return 2, usage
		}
		err = top(opt == "--once")
	default:
		return 2, usage
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}
