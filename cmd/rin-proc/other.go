//go:build !windows

package main

import "errors"

var unsupported = errors.New("rin-proc 需要 Windows")

func snapshot() ([]process, error) { return nil, unsupported }
func stop(process) error           { return unsupported }
func explain(uint32) error         { return unsupported }
func inspect(string, bool) error   { return unsupported }
