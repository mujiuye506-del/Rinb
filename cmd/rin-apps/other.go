//go:build !windows

package main

import "errors"

var unsupported = errors.New("rin-apps 需要 Windows")

func inventory() ([]app, error) { return nil, unsupported }
func uninstall(app) error       { return unsupported }
func settings() error           { return unsupported }
