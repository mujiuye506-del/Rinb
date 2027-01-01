package main

import (
	"golang.org/x/sys/windows"
	"strings"
	"testing"
)

func TestNativeMonitoring(t *testing.T) {
	m, e := systemMemory()
	if e != nil || m.TotalMiB == 0 || m.TotalMiB != m.AvailableMiB+m.UsedMiB {
		t.Fatal(m, e)
	}
	rows, e := samples()
	if e != nil || len(rows) == 0 {
		t.Fatal("samples", e)
	}
	if p, ok := rows[windows.GetCurrentProcessId()]; !ok || p.mib <= 0 {
		t.Fatal("missing own process", p)
	}
	if code, _ := nativeSystem([]string{"top", "--invalid"}); code != 2 {
		t.Fatal(code)
	}
	if text := cleanText("first\r\nnext\x1b"); text != "first\nnext?" {
		t.Fatal(text)
	}
	if host := powerShellHost(); !strings.HasSuffix(strings.ToLower(host), "powershell.exe") && !strings.HasSuffix(strings.ToLower(host), "pwsh.exe") {
		t.Fatal(host)
	}
}
