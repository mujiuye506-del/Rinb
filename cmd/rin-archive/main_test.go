package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := os.MkdirAll("中文 folder/empty", 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile("中文 folder/data", []byte("rinb"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, ext := range []string{".zip", ".tar.gz"} {
		name := "test" + ext
		if e := run([]string{"compress", name, "中文 folder"}); e != nil {
			t.Fatal(e)
		}
		if run([]string{"compress", name, "中文 folder"}) == nil {
			t.Fatal("overwrite")
		}
		to := "out" + ext
		if e := run([]string{"extract", name, to}); e != nil {
			t.Fatal(e)
		}
		if b, e := os.ReadFile(filepath.Join(to, "中文 folder/data")); e != nil || string(b) != "rinb" {
			t.Fatal(e)
		}
		if _, e := os.Stat(filepath.Join(to, "中文 folder/empty")); e != nil {
			t.Fatal(e)
		}
		if run([]string{"extract", name, to}) == nil {
			t.Fatal("existing directory")
		}
	}
}

func TestInvalidEntry(t *testing.T) {
	t.Chdir(t.TempDir())
	f, e := os.Create("bad.zip")
	if e != nil {
		t.Fatal(e)
	}
	w := zip.NewWriter(f)
	if _, e = w.Create("../escape"); e != nil {
		t.Fatal(e)
	}
	w.Close()
	f.Close()
	if run([]string{"extract", "bad.zip"}) == nil {
		t.Fatal("accepted invalid path")
	}
	for _, p := range []string{"escape", "bad"} {
		if _, e = os.Stat(p); !os.IsNotExist(e) {
			t.Fatal(p)
		}
	}
}
