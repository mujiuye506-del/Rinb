package main

import (
	"rinb/internal/dialog"
	"testing"
)

func TestSettingsKeys(t *testing.T) {
	for _, n := range []int{6, 8} {
		for _, c := range []struct {
			index int
			key   rune
			want  int
			done  bool
		}{
			{0, dialog.Up, n - 1, false}, {n - 1, dialog.Down, 0, false}, {1, '0', n - 1, false}, {1, '4', 3, false}, {0, '9', 0, false}, {2, 27, n - 1, true}, {2, '\r', 2, true}, {2, 3, n - 1, true},
		} {
			if i, done := stepChoice(c.index, n, c.key); i != c.want || done != c.done {
				t.Fatal(c, i, done)
			}
		}
	}
}
