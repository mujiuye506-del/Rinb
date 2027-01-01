//go:build !windows

package main

import (
	"errors"
	"os/exec"
)

func userPath(action string) (int, error)     { return 1, errors.New("user PATH setup requires Windows") }
func autoPath()                               {}
func fromExplorer() bool                      { return false }
func powerShellHosts() []string               { path, _ := exec.LookPath("pwsh"); return []string{path} }
func nativeSystem(args []string) (int, error) { return 1, errors.New("system tools require Windows") }

func devices(args []string) error { return errors.New("device tools require Windows") }
func desktop(args []string) error { return errors.New("desktop tools require Windows") }

func signatureStatus(string) (string, error) {
	return "Windows only", errors.New("Authenticode requires Windows")
}
