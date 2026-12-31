//go:build !windows

package main

import (
	"errors"

	"rinb/internal/locale"
)

var unsupported = errors.New(locale.T("rin-proc 需要 Windows"))

func snapshot() ([]process, error) { return nil, unsupported }
func stop(process) error           { return unsupported }
func explain(uint32) error         { return unsupported }
func inspect(string, bool) error   { return unsupported }
