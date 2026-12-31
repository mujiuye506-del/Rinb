package main

import (
	"slices"
	"testing"

	"rinb/internal/dialog"
)

func TestPackageKeys(t *testing.T) {
	m := packageMenu{cursor: 1}
	for _, c := range []rune{dialog.Up, ' ', dialog.Down, ' ', ' ', ' ', dialog.Left, dialog.Right, dialog.Right} {
		if _, done := m.key(c); done {
			t.Fatal("premature submit")
		}
	}
	if fields, done := m.key('\r'); !done || !slices.Equal(fields, []string{"u", "desktop", "proc"}) {
		t.Fatal(fields)
	}
	if fields, done := m.key(27); !done || len(fields) > 0 {
		t.Fatal("Esc")
	}
	for _, c := range "i 7 3x\b" {
		m.key(c)
	}
	if fields, _ := m.key('\n'); !slices.Equal(fields, []string{"i", "7", "3"}) {
		t.Fatal(fields)
	}
}

func TestPackageSizes(t *testing.T) {
	old := packagePins
	defer func() { packagePins = old }()
	const digest = "0000000000000000000000000000000000000000000000000000000000000000"
	packagePins = "disk:524288:" + digest + ",proc:1048576:" + digest
	if zipSize([]string{"proc", "disk"}) != "1.50 MiB" || zipSize([]string{"disk"}) != "512.0 KiB" || zipSize(nil) != "0 B" || zipSize([]string{"other"}) != "—" {
		t.Fatal("ZIP totals")
	}
	t.Setenv("RINB_LANG", "en")
	t.Setenv("RINB_PACKAGE_DIR", "")
	m := packageMenu{cursor: 1, checked: []string{"proc", "disk"}}
	if got := m.footer(true)[0]; got != "  Selected 2    Download 1.50 MiB" {
		t.Fatal(got)
	}
	m.key(dialog.Left)
	if got := m.footer(true)[0]; got != "  Selected 2    Download 0 B" {
		t.Fatal(got)
	}
}
