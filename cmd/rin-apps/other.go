//go:build !windows

package main

import (
	"errors"

	"rinb/internal/locale"
)

var unsupported = errors.New(locale.T("rin-apps 需要 Windows"))

func inventory() ([]app, error) { return nil, unsupported }
func uninstall(app) error       { return unsupported }
func settings() error           { return unsupported }
