package main

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"testing"
	"time"
	"unsafe"
)

func TestOwnedChild(t *testing.T) {
	if os.Getenv("RIN_TEST_CHILD") == "1" {
		time.Sleep(20 * time.Second)
		return
	}
	if unsafe.Sizeof(rmInfo{}) != 668 {
		t.Fatal("invalid RM_PROCESS_INFO layout")
	}
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("elevated session")
	}
	child := exec.Command(os.Args[0], "-test.run=^TestOwnedChild$")
	child.Env = append(os.Environ(), "RIN_TEST_CHILD=1")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	list, err := snapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list {
		if int(p.pid) == child.Process.Pid {
			if err := terminate(p, func(string, string) bool { return true }); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("child absent")
}
