package main

import "testing"

func TestMatch(t *testing.T) {
	rows := []process{{123, 1, "Node.exe"}, {124, 2, "node.exe"}, {125, 2, "node-worker.exe"}}
	var stopped []uint32
	stop := func(p process) error { stopped = append(stopped, p.pid); return nil }
	for _, a := range [][]string{{"pkill", "node"}, {"pkill", "no"}, {"pkill", "--pid", "0"}, {"pkill", "--pid", "-1"}, {"pkill", "--pid", "999"}, {"pkill", "-f", "node"}} {
		if selectProcesses(rows, a, stop) == nil {
			t.Fatal(a)
		}
	}
	for _, a := range [][]string{{"pgrep", "nod"}, {"pkill", "--dry-run", "node-worker"}, {"pkill", "--pid", "123"}, {"pkill", "-x", "NODE-worker"}} {
		if err := selectProcesses(rows, a, stop); err != nil {
			t.Fatal(err)
		}
	}
	if len(stopped) != 2 || stopped[0] != 123 || stopped[1] != 125 {
		t.Fatal(stopped)
	}
}
