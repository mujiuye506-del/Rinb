//go:build !windows

package main

import (
	"errors"
	"rinb/internal/manage"
)

func run(manage.Request) error { return errors.New("需要 Windows") }
