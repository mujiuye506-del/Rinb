package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRollback(t *testing.T) {
	root, stage, backup := t.TempDir(), t.TempDir(), t.TempDir()
	for _, p := range []string{"rinb.exe", "rin-admin.exe"} {
		if err := os.WriteFile(filepath.Join(root, p), []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(selected(root), ",") != "base,admin" {
		t.Fatal(selected(root))
	}
	if err := os.WriteFile(filepath.Join(stage, "rinb.exe"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if replaceFiles(root, stage, backup, []string{"rinb.exe", "rin-admin.exe"}) == nil {
		t.Fatal("expected failure")
	}
	for _, p := range []string{"rinb.exe", "rin-admin.exe"} {
		if b, e := os.ReadFile(filepath.Join(root, p)); e != nil || string(b) != "old" {
			t.Fatal("rollback", p, e)
		}
	}
}

func TestUpdateValidation(t *testing.T) {
	if !newer("v0.10.1", "v0.9.5") || newer("v0.4.0", "v0.4.0") {
		t.Fatal("invalid ordering")
	}
	for _, key := range []string{"base", "desktop", "admin"} {
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		for _, name := range components(key) {
			f, e := w.Create("Rinb/" + name)
			if e != nil {
				t.Fatal(e)
			}
			f.Write([]byte("test"))
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		b := buf.Bytes()
		a := asset{Size: int64(len(b)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(b))}
		stage, dir := t.TempDir(), t.TempDir()
		files, e := unpack(key, a, b, stage)
		if e != nil {
			t.Fatal(e)
		}
		if e = replaceFiles(dir, stage, t.TempDir(), files); e != nil {
			t.Fatal(e)
		}
		if _, e = unpack("proc", a, b, stage); e == nil {
			t.Fatal("wrong package")
		}
		b[0] ^= 1
		if _, e = unpack(key, a, b, stage); e == nil {
			t.Fatal("wrong hash")
		}
	}
}

// Run only in a temporary copy of this test executable: the original must
// never be moved. Windows treats running executables differently from data.
func TestRunningReplacement(t *testing.T) {
	if os.Getenv("RINB_REPLACE_FIXTURE") == "yes" {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		root := filepath.Dir(exe)
		if filepath.Base(exe) != "rinb.exe" || !strings.HasPrefix(filepath.Base(root), "TestRunningReplacement") {
			t.Fatal("not a fixture")
		}
		stage := filepath.Join(root, "stage")
		backup := filepath.Join(root, "backup")
		for _, p := range []string{stage, backup} {
			if err = os.Mkdir(p, 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err = os.WriteFile(filepath.Join(stage, "rinb.exe"), []byte("new"), 0600); err != nil {
			t.Fatal(err)
		}
		if err = replaceFiles(root, stage, backup, []string{"rinb.exe"}); err != nil {
			t.Fatal(err)
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(t.TempDir(), "TestRunningReplacement")
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(dir, "rinb.exe")
	if err = os.WriteFile(fixture, b, 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fixture, "-test.run=^TestRunningReplacement$")
	cmd.Env = append(os.Environ(), "RINB_REPLACE_FIXTURE=yes")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	if b, e := os.ReadFile(fixture); e != nil || string(b) != "new" {
		t.Fatal("not replaced", e)
	}
}

// Opt-in offline integration test against the Windows distribution archives.
func TestPackagedUpdate(t *testing.T) {
	dir := os.Getenv("RINB_TEST_ZIPS")
	if dir == "" {
		t.Skip("set RINB_TEST_ZIPS to the release directory")
	}
	tmp, stage, backup := t.TempDir(), t.TempDir(), t.TempDir()
	keys := []string{"base"}
	for _, name := range nativePackages[1:] {
		keys = append(keys, strings.TrimPrefix(name, "rin-"))
	}
	keys = append(keys, scriptPackages...)
	var all []string
	for _, key := range keys {
		path := filepath.Join(dir, "Rinb-"+version+"-"+key+"-windows-x64.zip")
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		a := asset{Size: int64(len(b)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(b))}
		files, e := unpack(key, a, b, stage)
		if e != nil {
			t.Fatal(key, e)
		}
		all = append(all, files...)
	}
	if e := replaceFiles(tmp, stage, backup, all); e != nil {
		t.Fatal(e)
	}
	if strings.Join(selected(tmp), ",") != strings.Join(keys, ",") {
		t.Fatal("installed", selected(tmp))
	}
	full, err := zip.OpenReader(filepath.Join(dir, "Rinb-"+version+"-full-windows-x64.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer full.Close()
	for _, f := range full.File {
		b, err := os.ReadFile(filepath.Join(tmp, strings.TrimPrefix(f.Name, "Rinb/")))
		if err != nil {
			t.Fatal(err)
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		expected, err := io.ReadAll(r)
		r.Close()
		if err != nil || !bytes.Equal(expected, b) {
			t.Fatal(f.Name, err)
		}
	}
}
