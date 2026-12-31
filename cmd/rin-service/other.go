//go:build !windows

package main

import (
	"errors"

	"rinb/internal/locale"
	"rinb/internal/manage"
)

func run(manage.Request) error { return errors.New(locale.T("需要 Windows")) }
