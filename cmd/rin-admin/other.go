//go:build !windows

package main

import (
	"errors"
	"let-use-bash/internal/manage"
)

func run(manage.Request) error { return errors.New("需要 Windows") }
