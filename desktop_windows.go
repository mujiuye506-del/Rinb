package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"

	"rinb/internal/locale"
)

var user32 = windows.NewLazySystemDLL("user32.dll")
var getConsoleWindow = kernel.NewProc("GetConsoleWindow")

// CF_UNICODETEXT only. Keep the clipboard open on one thread and copy the text
// before closing it. Windows owns the movable block after a successful write.
func clipboardText(write string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, _, _ := getConsoleWindow.Call()
	open := user32.NewProc("OpenClipboard")
	for i := 0; ; i++ {
		if ok, _, e := open.Call(hwnd); ok != 0 {
			break
		} else if i >= 20 {
			return "", e
		}
		time.Sleep(15 * time.Millisecond)
	}
	defer user32.NewProc("CloseClipboard").Call()
	const format = 13
	const limit = 1 << 20
	var block uintptr
	var text []uint16
	if write == "" {
		h, _, e := user32.NewProc("GetClipboardData").Call(format)
		if h == 0 {
			return "", e
		}
		block = h
		size, _, _ := kernel.NewProc("GlobalSize").Call(h)
		if size < 2 || size > 2*(limit+1) {
			return "", errors.New("clipboard text too large or empty")
		}
		text = make([]uint16, size/2)
	} else {
		data, e := windows.UTF16FromString(write)
		if e != nil || len(data) > limit+1 {
			return "", errors.New("expected up to 1048576 UTF-16 units")
		}
		text = data
		h, _, err := kernel.NewProc("GlobalAlloc").Call(2, uintptr(len(text))*2)
		if h == 0 {
			return "", err
		}
		block = h
		defer func() {
			if block != 0 {
				kernel.NewProc("GlobalFree").Call(block)
			}
		}()
	}
	ptr, _, e := kernel.NewProc("GlobalLock").Call(block)
	if ptr == 0 {
		return "", e
	}
	copyText := kernel.NewProc("lstrcpynW")
	var ok uintptr
	if write == "" {
		ok, _, e = copyText.Call(uintptr(unsafe.Pointer(&text[0])), ptr, uintptr(len(text)))
	} else {
		ok, _, e = copyText.Call(ptr, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
	}
	kernel.NewProc("GlobalUnlock").Call(block)
	if ok == 0 {
		return "", e
	}
	if write == "" {
		return windows.UTF16ToString(text), nil
	}
	if ok, _, e := user32.NewProc("EmptyClipboard").Call(); ok == 0 {
		return "", e
	}
	if h, _, e := user32.NewProc("SetClipboardData").Call(format, block); h == 0 {
		return "", e
	}
	block = 0
	return "", nil
}

func cleanText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) || (unicode.IsControl(r) && r != '\t' && r != '\n') {
			return '?'
		}
		return r
	}, strings.ReplaceAll(s, "\r\n", "\n"))
}

func clipHistory() error {
	in := bufio.NewReader(os.Stdin)
	var items []string
	for {
		fmt.Println(locale.Pick("Rinb clipboard · session only", "Rinb 剪贴板 · 仅本次会话", "Rinb 剪貼簿 · 僅限本次工作階段", "Rinb 剪貼板 · 僅限本次工作階段"))
		for i, v := range items {
			fmt.Printf("%2d  %.42s\n", i+1, strings.Join(strings.Fields(cleanText(v)), " "))
		}
		fmt.Print(locale.Pick("[S] Save  [number] Copy  [D number] Remove  [C] Clear  [Q] Quit > ", "[S] 收藏  [编号] 复制  [D 编号] 移除  [C] 清空  [Q] 退出 > ", "[S] 收藏  [編號] 複製  [D 編號] 移除  [C] 清空  [Q] 離開 > ", "[S] 收藏  [編號] 複製  [D 編號] 移除  [C] 清空  [Q] 退出 > "))
		line, e := in.ReadString('\n')
		if e != nil {
			return nil
		}
		action := strings.ToLower(strings.TrimSpace(line))
		switch action {
		case "q", "":
			return nil
		case "c":
			items = nil
		case "s":
			s, e := clipboardText("")
			if e != nil || len(s) == 0 || utf8.RuneCountInString(s) > 65536 {
				fmt.Fprintln(os.Stderr, "Expected 1–65536 characters")
				continue
			}
			if i := slices.Index(items, s); i >= 0 {
				items = slices.Delete(items, i, i+1)
			}
			items = append([]string{s}, items...)
			items = items[:min(20, len(items))]
		default:
			n, e := strconv.Atoi(strings.TrimPrefix(action, "d "))
			if e != nil || n < 1 || n > len(items) {
				continue
			}
			if strings.HasPrefix(action, "d ") {
				items = slices.Delete(items, n-1, n)
			} else if _, e = clipboardText(items[n-1]); e != nil {
				return e
			}
		}
	}
}

func notify(text string) error {
	// NOTIFYICONDATAW, x64.
	var data struct {
		Size                uint32
		Window              uintptr
		ID, Flags, Callback uint32
		Icon                uintptr
		Tip                 [128]uint16
		State, Mask         uint32
		Info                [256]uint16
		Timeout             uint32
		Title               [64]uint16
		InfoFlags           uint32
		GUID                windows.GUID
		Balloon             uintptr
	}
	data.Size = uint32(unsafe.Sizeof(data))
	data.Window, _, _ = getConsoleWindow.Call()
	data.ID = uint32(os.Getpid())
	data.Icon, _, _ = user32.NewProc("LoadIconW").Call(0, 32516)
	data.Flags = 2
	call := windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	if ok, _, e := call.Call(0, uintptr(unsafe.Pointer(&data))); ok == 0 {
		return fmt.Errorf("notification icon unavailable: %w", e)
	}
	defer call.Call(2, uintptr(unsafe.Pointer(&data)))
	data.Flags = 16
	data.InfoFlags = 1
	copy(data.Info[:255], windows.StringToUTF16(text))
	copy(data.Title[:], windows.StringToUTF16("Rinb"))
	if ok, _, e := call.Call(1, uintptr(unsafe.Pointer(&data))); ok == 0 {
		return fmt.Errorf("notification unavailable: %w", e)
	}
	time.Sleep(3 * time.Second)
	return nil
}

func desktop(args []string) error {
	if len(args) > 2 {
		return errors.New("open [path or URL] | clip [show|copy|history] | notify MESSAGE")
	}
	value := ""
	if len(args) == 2 {
		value = args[1]
	}
	switch args[0] {
	case "notify":
		if value == "" {
			return errors.New("notify MESSAGE")
		}
		return notify(value)
	case "open":
		if value == "" {
			value = "."
		}
		if u, e := url.Parse(value); e != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			path, e := filepath.Abs(value)
			if e != nil {
				return e
			}
			path, e = filepath.EvalSymlinks(path)
			if e != nil {
				return e
			}
			st, e := os.Stat(path)
			if e != nil {
				return e
			}
			if !st.IsDir() && !slices.Contains([]string{".txt", ".md", ".png", ".jpg", ".jpeg", ".pdf", ".webp", ".gif", ".csv", ".log"}, strings.ToLower(filepath.Ext(path))) {
				return errors.New("use a folder, a supported document or an HTTP(S) URL")
			}
			value = path
		}
		target, e := windows.UTF16PtrFromString(value)
		if e != nil {
			return e
		}
		return windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL)
	case "clip":
		switch value {
		case "", "show":
			text, e := clipboardText("")
			if e == nil {
				fmt.Println(cleanText(text))
			}
			return e
		case "history":
			return clipHistory()
		case "copy":
			b, e := io.ReadAll(io.LimitReader(os.Stdin, (4<<20)+1))
			if e != nil {
				return e
			}
			if len(b) == 0 || len(b) > 4<<20 || !utf8.Valid(b) {
				return errors.New("expected non-empty UTF-8 text")
			}
			_, e = clipboardText(string(b))
			return e
		}
	}
	return errors.New("clip [show|copy|history]")
}
