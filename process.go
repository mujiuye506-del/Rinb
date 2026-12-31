package main

import (
	"context"
	"errors"
	"os/exec"
	"time"
)

func execute(ctx context.Context, cmd *exec.Cmd) (int, error) {
	if err := ctx.Err(); err != nil {
		return 124, err
	}
	// Limit the wait for output pipes inherited by a background process.
	cmd.WaitDelay = 500 * time.Millisecond
	cleanup, err := startTree(cmd)
	if err != nil {
		return 125, err
	}
	defer cleanup()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-ctx.Done():
		cleanup()
		<-done
		return 124, ctx.Err()
	case err := <-done:
		if err == nil || errors.Is(err, exec.ErrWaitDelay) {
			return 0, nil
		}
		if e, ok := err.(*exec.ExitError); ok {
			return e.ExitCode(), nil
		}
		return 125, err
	}
}
