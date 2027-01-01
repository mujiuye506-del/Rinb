package main

import (
	"strings"
	"testing"
)

func TestUserPathEditing(t *testing.T) {
	t.Setenv("RINB_PATH_TEST", `C:\Users\LabUser`)
	dir := `C:\Users\LabUser\工具\Rinb`
	orig := `%SystemRoot%\System32;C:\Local Bin;;`
	added, change := editedPath(orig, dir, false)
	if !change || added != orig+";"+dir {
		t.Fatal(added)
	}
	if got, change := editedPath(added, strings.ToLower(dir), false); change || got != added {
		t.Fatal("duplicated")
	}
	if got, change := editedPath(added, dir, true); !change || got != orig {
		t.Fatal("restore", got)
	}
	if _, change := editedPath(`"%RINB_PATH_TEST%\工具\Rinb\"`, dir, false); change {
		t.Fatal("expanded PATH duplicate")
	}
	if got, _ := editedPath("", dir, false); got != dir {
		t.Fatal(got)
	}
	for _, bad := range []string{`\\server\share`, `C:\a;b`, `C:\bad%`, `C:\`} {
		if safePathDir(bad) == nil {
			t.Fatal("accepted", bad)
		}
	}
}
