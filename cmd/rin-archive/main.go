package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

func main() { dialog.Exit(run(os.Args[1:])) }

func run(a []string) error {
	if len(a) >= 2 {
		name := a[1]
		ext := ""
		for _, e := range []string{".tar.gz", ".tgz", ".zip"} {
			if strings.HasSuffix(strings.ToLower(name), e) {
				ext = e
				break
			}
		}
		if ext == "" {
			return errors.New(locale.T("支持 .zip、.tar.gz 和 .tgz"))
		}
		if a[0] == "compress" && len(a) > 2 {
			return pack(name, a[2:], ext == ".zip")
		}
		if a[0] == "extract" && len(a) <= 3 {
			to := name[:len(name)-len(ext)]
			if len(a) == 3 {
				to = a[2]
			}
			return extract(name, to, ext == ".zip")
		}
	}
	return errors.New("compress OUTPUT INPUT... | extract ARCHIVE [NEW_DIR]")
}

func pack(name string, inputs []string, isZip bool) (err error) {
	out, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, out.Close())
		if err != nil {
			os.Remove(name)
		}
	}()
	self, err := out.Stat()
	if err != nil {
		return err
	}
	var z *zip.Writer
	var t *tar.Writer
	if isZip {
		z = zip.NewWriter(out)
		defer func() { err = errors.Join(err, z.Close()) }()
	} else {
		g := gzip.NewWriter(out)
		t = tar.NewWriter(g)
		defer func() { err = errors.Join(err, t.Close(), g.Close()) }()
	}
	used := map[string]bool{}
	for _, input := range inputs {
		root, e := filepath.Abs(input)
		if e != nil {
			return e
		}
		if filepath.Dir(root) == root {
			return errors.New(locale.T("请选择目录或文件，不能直接打包整个盘"))
		}
		base := filepath.Dir(root)
		e = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			if os.SameFile(info, self) {
				return nil
			}
			if !info.IsDir() && !info.Mode().IsRegular() {
				return fmt.Errorf(locale.T("不支持链接或特殊文件 %q"), path)
			}
			rel, e := filepath.Rel(base, path)
			if e != nil {
				return e
			}
			key := strings.ToLower(rel)
			if used[key] {
				return fmt.Errorf(locale.T("重复归档路径 %q"), rel)
			}
			used[key] = true
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				rel += "/"
			}
			var w io.Writer
			if isZip {
				h, e := zip.FileInfoHeader(info)
				if e != nil {
					return e
				}
				h.Name = rel
				if !d.IsDir() {
					h.Method = zip.Deflate
				}
				w, e = z.CreateHeader(h)
				if e != nil {
					return e
				}
			} else {
				h, e := tar.FileInfoHeader(info, "")
				if e != nil {
					return e
				}
				h.Name = rel
				if e = t.WriteHeader(h); e != nil {
					return e
				}
				w = t
			}
			if d.IsDir() {
				return nil
			}
			f, e := os.Open(path)
			if e != nil {
				return e
			}
			defer f.Close()
			_, e = io.Copy(w, f)
			return e
		})
		if e != nil {
			return e
		}
	}
	return nil
}

func extract(name, to string, isZip bool) error {
	if to == "" {
		return errors.New(locale.T("请指定解压目录"))
	}
	if _, e := os.Lstat(to); !errors.Is(e, os.ErrNotExist) {
		return fmt.Errorf(locale.T("请选择新的目录 %q"), to)
	}
	temp, err := os.MkdirTemp(filepath.Dir(filepath.Clean(to)), ".rinb-extract-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	root, err := os.OpenRoot(temp)
	if err != nil {
		return err
	}
	defer root.Close()
	left := int64(8 << 30)
	count := 0
	write := func(name string, info fs.FileInfo, src io.Reader) error {
		count++
		name = strings.TrimSuffix(name, "/")
		if info.IsDir() && name == "." {
			return nil
		}
		name = strings.TrimPrefix(name, "./")
		if count > 100000 || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") || name == "." || info.Size() < 0 || info.Size() > left {
			return fmt.Errorf(locale.T("非法路径或超出解压限制 %q"), name)
		}
		path, e := filepath.Localize(name)
		if e != nil {
			return e
		}
		if info.IsDir() {
			return root.MkdirAll(path, 0700)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf(locale.T("拒绝链接或特殊文件 %q"), name)
		}
		if e = root.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return e
		}
		f, e := root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		n, e := io.Copy(f, io.LimitReader(src, info.Size()+1))
		if err := errors.Join(e, f.Close()); err != nil {
			return err
		}
		if n != info.Size() {
			return errors.New(locale.T("文件大小不匹配"))
		}
		left -= n
		return nil
	}
	if isZip {
		z, e := zip.OpenReader(name)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, entry := range z.File {
			r, e := entry.Open()
			if e != nil {
				return e
			}
			e = write(entry.Name, entry.FileInfo(), r)
			if e = errors.Join(e, r.Close()); e != nil {
				return e
			}
		}
	} else {
		f, e := os.Open(name)
		if e != nil {
			return e
		}
		defer f.Close()
		g, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer g.Close()
		t := tar.NewReader(g)
		for {
			h, e := t.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				return e
			}
			if h.Typeflag != tar.TypeDir && h.Typeflag != tar.TypeReg {
				return errors.New(locale.T("不支持链接或特殊条目"))
			}
			if e = write(h.Name, h.FileInfo(), t); e != nil {
				return e
			}
		}
		if n, e := io.Copy(io.Discard, io.LimitReader(g, 1<<20)); e != nil || n >= 1<<20 {
			return errors.New(locale.T("gzip 尾部无效"))
		}
	}
	if err = root.Close(); err != nil {
		return err
	}
	return os.Rename(temp, to)
}
