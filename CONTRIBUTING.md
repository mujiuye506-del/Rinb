# Contributing · 参与开发

Use a focused branch. Describe what changed, include regression tests and check both English and Chinese output. Keep user paths and credentials out of fixtures. External contributions are reviewed by the maintainer. See [security reporting](SECURITY.md) for sensitive issues.

请使用独立分支，每次处理一项变更。说明行为差异，补充回归测试并核对中英文输出。测试样例不要包含私人路径或凭据。外部贡献由维护者审阅，安全问题请参考[报告说明](SECURITY.md)。

## Build and test · 构建与测试

Use Linux, Go 1.25+, Bash, Git, Python 3.10+, cpp and x86_64-w64-mingw32-windres (Debian package binutils-mingw-w64-x86-64). PowerShell 7 and pexpect 4.9 are used by integration tests. Run from a clean checkout. The packaging script regenerates PE resources, extension digests and the offline manifest. A plain go build lacks the release manifest.

在干净的 Linux 源码目录使用上列工具。打包脚本从源码重新生成 EXE 资源、分包摘要与离线清单。单独执行 go build 的开发版不含发行清单。

```sh
go mod verify
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
python3 bootstrap/package.py
(cd dist && sha256sum --check SHA256SUMS)
RINB_TEST_ZIPS="$PWD/dist" go test -race ./...
```

The [workflow](.github/workflows/test.yml) checks interactive commands on Linux and tests the resulting archives on Windows. It uploads test artifacts with read-only repository permissions. Publication remains a separate maintainer decision.

自动构建在 Linux 测试交互命令，并用 Windows 测试同一批压缩包。工作流对仓库只有读取权限。测试产物由维护者复核后另行发布。
