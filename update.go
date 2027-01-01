package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	goversion "go/version"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"rinb/internal/dialog"
	"rinb/internal/locale"
)

const repo = "mujiuye506-del/Rinb"

type asset struct {
	Name, Digest string
	Size         int64
}
type release struct {
	Tag    string `json:"tag_name"`
	Draft  bool
	Assets []asset
}

var tagPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
var client = &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if r.URL.Scheme != "https" || len(via) > 5 {
		return errors.New("invalid release redirect")
	}
	return nil
}}

func fetch(url string, limit int64) ([]byte, error) {
	resp, e := client.Get(url)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub %s", resp.Status)
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New(locale.T("下载超出大小限制"))
	}
	return b, e
}

func selected(dir string) []string {
	keys := []string{"base"}
	for _, name := range nativePackages {
		if name != "rin-files" && file(filepath.Join(dir, name+".exe")) {
			keys = append(keys, strings.TrimPrefix(name, "rin-"))
		}
	}
	for _, name := range scriptPackages {
		if file(filepath.Join(dir, "tools", name+".ps1")) {
			keys = append(keys, name)
		}
	}
	return keys
}

func components(key string) []string {
	if key == "base" {
		return strings.Fields("rinb.exe rin-files.exe LICENSE README.md THIRD_PARTY.txt NOTICE dotfiles/bashrc dotfiles/env.sh dotfiles/.zshrc dotfiles/settings.bash bootstrap/terminal.ps1 bootstrap/path.ps1 bootstrap/doctor.ps1 bootstrap/zsh.ps1 agents/AGENTS.md agents/codex.toml agents/zcode.json tests/management.ps1 tests/terminal.ps1 tests/smoke.ps1 tests/mcp.ps1 tests/mcp.py tests/tools.ps1")
	}
	path := "rin-" + key + ".exe"
	for _, name := range scriptPackages {
		if key == name {
			path = "tools/" + name + ".ps1"
		}
	}
	return []string{path, "notices/" + key + ".txt"}
}

// Only distribution-owned relative paths may be written.
func unpack(key string, a asset, b []byte, stage string) ([]string, error) {
	if int64(len(b)) != a.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(b)) != a.Digest {
		return nil, errors.New(locale.T("SHA-256 校验失败"))
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		return nil, e
	}
	allow := map[string]bool{}
	for _, name := range components(key) {
		allow["Rinb/"+name] = true
	}
	var names []string
	for _, f := range z.File {
		if !allow[f.Name] || !f.Mode().IsRegular() || f.UncompressedSize64 > 64<<20 {
			return nil, fmt.Errorf(locale.T("包内容不匹配 %q"), f.Name)
		}
		delete(allow, f.Name)
		rel := filepath.FromSlash(strings.TrimPrefix(f.Name, "Rinb/"))
		path := filepath.Join(stage, rel)
		if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return nil, e
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		data, e := io.ReadAll(io.LimitReader(r, (64<<20)+1))
		r.Close()
		if e != nil || uint64(len(data)) != f.UncompressedSize64 {
			return nil, errors.New(locale.T("解压校验失败"))
		}
		if e = os.WriteFile(path, data, 0700); e != nil {
			return nil, e
		}
		names = append(names, rel)
	}
	if len(allow) > 0 {
		return nil, errors.New(locale.T("更新包不完整，请手动下载新版"))
	}
	return names, nil
}

func replaceFiles(dir, stage, backup string, names []string) (err error) {
	var saved, changed []string
	defer func() {
		if err == nil {
			return
		}
		for _, rel := range changed {
			err = errors.Join(err, os.Remove(filepath.Join(dir, rel)))
		}
		for _, rel := range saved {
			err = errors.Join(err, os.Rename(filepath.Join(backup, rel), filepath.Join(dir, rel)))
		}
	}()
	for _, rel := range names {
		dest := filepath.Join(dir, rel)
		parent := filepath.Dir(dest)
		if e := os.MkdirAll(parent, 0700); e != nil {
			return e
		}
		info, e := os.Lstat(parent)
		if e != nil || !info.IsDir() {
			return fmt.Errorf(locale.T("不是普通目录 %q"), parent)
		}
		if stat, e := os.Lstat(dest); e == nil {
			if !stat.Mode().IsRegular() {
				return fmt.Errorf(locale.T("拒绝替换非普通文件 %q"), dest)
			}
			prev := filepath.Join(backup, rel)
			if e = os.MkdirAll(filepath.Dir(prev), 0700); e != nil {
				return e
			}
			if e = os.Rename(dest, prev); e != nil {
				return e
			}
			saved = append(saved, rel)
		} else if !errors.Is(e, fs.ErrNotExist) {
			return e
		}
		if stage == "" { // uninstall keeps the originals in the backup
			continue
		}
		if e = os.Rename(filepath.Join(stage, rel), dest); e != nil {
			return e
		}
		changed = append(changed, rel)
	}
	return nil
}

func update(args []string) (int, error) {
	if len(args) > 1 || len(args) == 1 && args[0] != "--check" && args[0] != "--verify" {
		return 2, errors.New("update [--check | --verify]")
	}
	exe, e := os.Executable()
	if e != nil {
		return 1, e
	}
	dir := filepath.Dir(exe)
	keys := selected(dir)
	fmt.Println("Rinb", version, strings.Join(keys, " "))
	verify := len(args) == 1 && args[0] == "--verify"
	url := "https://api.github.com/repos/" + repo + "/releases"
	if verify {
		url += "/tags/v" + version
	}
	data, e := fetch(url, 8<<20)
	if e != nil {
		return 1, e
	}
	var versions []release
	if verify {
		var current release
		e = json.Unmarshal(data, &current)
		versions = []release{current}
	} else {
		e = json.Unmarshal(data, &versions)
	}
	if e != nil {
		return 1, e
	}
	best := release{}
	for _, v := range versions {
		if v.Draft || !tagPattern.MatchString(v.Tag) || verify && v.Tag != "v"+version {
			continue
		}
		if best.Tag == "" || newer(v.Tag, best.Tag) {
			best = v
		}
	}
	if best.Tag == "" {
		return 1, errors.New(locale.T("没有对应的公开版本"))
	}
	if !verify && !newer(best.Tag, "v"+version) {
		fmt.Println(locale.T("已是最新版本"))
		return 0, nil
	}
	fmt.Println("GitHub", best.Tag)
	if len(args) == 1 && !verify {
		return 0, nil
	}
	if !verify && !dialog.Ask(locale.T("更新 Rinb 至 ")+best.Tag, locale.T("将备份并替换安装目录中的官方文件（含预发布版本）。请先保存工作，更新后重开终端。")) {
		return 1, errors.New(locale.T("已取消更新"))
	}
	tempDir := dir
	if verify {
		tempDir = ""
	}
	stage, e := os.MkdirTemp(tempDir, ".rinb-stage-")
	if e != nil {
		return 1, e
	}
	defer os.RemoveAll(stage)
	var names []string
	for _, key := range keys {
		name := "Rinb-" + best.Tag[1:] + "-" + key + "-windows-x64.zip"
		var a asset
		for _, f := range best.Assets {
			if f.Name == name {
				a = f
			}
		}
		if a.Size <= 0 || a.Size > 64<<20 || !strings.HasPrefix(a.Digest, "sha256:") {
			return 1, fmt.Errorf(locale.T("缺少官方包或摘要 %s"), name)
		}
		b, e := fetch("https://github.com/"+repo+"/releases/download/"+best.Tag+"/"+name, a.Size)
		if e != nil {
			return 1, e
		}
		list, e := unpack(key, a, b, stage)
		if e != nil {
			return 1, e
		}
		names = append(names, list...)
		fmt.Println("SHA-256 OK", name)
	}
	if verify {
		for _, rel := range names {
			if filepath.Dir(rel) == "notices" {
				continue
			}
			expected, e := os.ReadFile(filepath.Join(stage, rel))
			if e != nil {
				return 1, e
			}
			got, e := os.ReadFile(filepath.Join(dir, rel))
			if e != nil || !bytes.Equal(expected, got) {
				return 1, fmt.Errorf(locale.T("本地文件与发行包不同 %q"), rel)
			}
		}
		fmt.Println(locale.T("已安装文件校验通过"))
		return 0, nil
	}
	if e = commitPackages(dir, stage, names, keys, "upgrade"); e != nil {
		return 1, e
	}
	fmt.Println(locale.T("已更新，请重新打开 Rinb"))
	return 0, nil
}

func commitPackages(dir, stage string, names, keys []string, action string) error {
	lock, e := os.OpenFile(filepath.Join(dir, ".rinb-update.lock"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	defer os.Remove(lock.Name())
	defer lock.Close()
	if action == "upgrade" {
		if !slices.Equal(keys, selected(dir)) {
			return errors.New(locale.T("包列表已变化，请重试"))
		}
	} else if e = validateAction(dir, action, keys); e != nil {
		return e
	}
	backup, e := os.MkdirTemp(dir, "backup-"+version+"-")
	if e != nil {
		return e
	}
	fmt.Println(locale.T("备份"), backup)
	sort.Strings(names)
	if e = replaceFiles(dir, stage, backup, names); e != nil {
		return fmt.Errorf(locale.T("替换失败，已尝试回滚 %w"), e)
	}
	return nil
}

func newer(a, b string) bool { return goversion.Compare("go"+a[1:], "go"+b[1:]) > 0 }
