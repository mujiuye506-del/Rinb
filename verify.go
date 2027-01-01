package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"rinb/internal/locale"
)

// The release builder embeds digests of the payload. The launcher cannot
// contain its own final hash. Online verification compares it to GitHub.
var filePins string

func verify(args []string) (int, error) {
	if len(args) > 1 || len(args) == 1 && args[0] != "--online" {
		return 2, errors.New("rinb verify [--online]")
	}
	exe, e := os.Executable()
	if e != nil {
		return 1, e
	}
	fmt.Println("Rinb", version, "·", locale.T("离线校验"))
	if e = verifyDirectory(os.Stdout, filepath.Dir(exe), filePins, signatureStatus); e != nil {
		return 1, e
	}
	if len(args) > 0 {
		return update([]string{"--verify"})
	}
	fmt.Println(locale.T("主程序仅显示摘要，使用 rinb verify --online 对照 GitHub 发行包。"))
	return 0, nil
}

func digestFile(root *os.Root, rel string) (string, error) {
	const limit = 64 << 20
	rel = filepath.FromSlash(rel)
	for _, p := range []string{filepath.Dir(rel), rel} {
		info, e := root.Lstat(p)
		if e != nil {
			return "", e
		}
		if p != rel && !info.IsDir() || p == rel && (!info.Mode().IsRegular() || info.Size() > limit) {
			return "", fmt.Errorf("%s: %s", locale.T("文件异常"), p)
		}
	}
	f, e := root.Open(rel)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, limit+1))
	if e != nil {
		return "", e
	}
	if n > limit {
		return "", errors.New(locale.T("文件异常"))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type signatureCheck func(string) (string, error)

func verifyDirectory(out io.Writer, dir, pins string, check signatureCheck) error {
	expected := map[string]string{}
	for entry := range strings.SplitSeq(pins, ",") {
		path, digest, _ := strings.Cut(entry, ":")
		if len(digest) != 64 || expected[path] != "" {
			return errors.New(locale.T("缺少有效的发行清单，请使用官方发行包"))
		}
		expected[path] = digest
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer root.Close()
	keys := []string{"base"}
	for _, row := range catalog[1:] {
		key := row.key
		for _, rel := range components(key) {
			if _, err := root.Lstat(filepath.FromSlash(rel)); !errors.Is(err, os.ErrNotExist) {
				keys = append(keys, key)
				break
			}
		}
	}
	failed := false
	for _, key := range keys {
		ok := true
		for _, rel := range components(key) {
			hash, err := digestFile(root, rel)
			if err != nil || rel != "rinb.exe" && hash != expected[rel] {
				fmt.Fprintln(out, "  !", rel, locale.T("文件缺失或内容不符"), errText(err))
				ok = false
				continue
			}
			if rel == "rinb.exe" {
				fmt.Fprintln(out, rel, "SHA-256", hash)
			}
			if strings.HasSuffix(rel, ".exe") {
				status, err := check(filepath.Join(dir, rel))
				fmt.Fprintln(out, " ", rel, "Authenticode", status, errText(err))
				if err != nil {
					ok = false
				}
			}
		}
		if !ok {
			failed = true
			fmt.Fprintln(out, key, locale.T("校验失败"))
		} else {
			fmt.Fprintln(out, key, locale.T("随附文件 SHA-256 一致"))
		}
	}
	if failed {
		return errors.New(locale.T("校验失败"))
	}
	return nil
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
