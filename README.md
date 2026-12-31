# let-use-bash 0.3.0 · Windows x64 试用版

让 PowerShell、Windows Terminal 和经批准的 AI 工具调用同一套 Git Bash。无需 WSL。启动器只设置子进程环境。首次试用无需管理员权限，不安装依赖，不改系统 PATH、用户启动文件或代理设置。

[下载 Windows x64 预发布版](https://github.com/mujiuye506-del/let-use-bash/releases/tag/v0.3.0) · [MIT 许可](LICENSE)

第一次使用建议下载文件名含 full 的 ZIP。GitHub 自动生成的 Source code 需要自行编译。可用 PowerShell 的 Get-FileHash 核对发行页 SHA256SUMS 中对应的文件。

## 选择安装包

| ZIP 名中的标记 | 提供的程序 | 功能 |
|---|---|---|
| base | rin-sh.exe、rin-files.exe | 启动器、文件与目录、Terminal 配置和 MCP |
| proc | rin-proc.exe | 进程、文件占用与删除权限诊断 |
| apps | rin-apps.exe | 软件搜索与交互卸载 |
| service | rin-service.exe | 查服务名、显示名、状态和 PID，打开服务管理器 |
| startup | rin-startup.exe | 查登录启动项，打开系统启动应用设置 |
| admin | rin-admin.exe | 检查当前令牌和管理员组是否生效 |
| full | 以上全部 | 一次解压即可使用 |

解压 full，或先解压 base，再将需要的扩展包解压到**同一个父目录**。所有 exe 最终应在同一个 let-use-bash 文件夹。重新打开 shell 后生效。移除对应扩展的 exe 即可停用它。不要把不可信程序放进这个目录。

在 PowerShell 执行 `.\rin-sh.exe packages` 可以检查各程序是否存在。通过 `.\rin-sh.exe 命令 参数` 直接调用原生工具无需启动 Git Bash。不会替换 PowerShell 的 rm、ps 等命令。下文短命令示例在 `.\rin-sh.exe shell` 中运行。

## 第一次运行

准备 Windows 11 x64、Git for Windows x64。脚本和示例使用 PowerShell 7，建议用 7.4 以上版本，以便验证含引号的原生参数传递。把整个 ZIP 解压到本地可信目录。保留 exe 旁边的 dotfiles 文件夹。打开 PowerShell，进入解压后的 let-use-bash 目录。

```powershell
.\rin-sh.exe doctor
.\rin-sh.exe -lc 'printf "你好，%s\n" "$BASH_VERSION"; pwd; ls -la | head'
.\bootstrap\doctor.ps1
.\tests\smoke.ps1
```

第一条应显示实际 Bash 路径、版本、工作目录、工具路径和 PATH。详细体检只检查可见程序和配置文件是否存在，不启动桌面程序。对外分享输出前隐藏个人路径。测试在临时目录验证中文、引号、管道、退出码、超时及 Terminal 安装回滚。脚本受本机执行策略限制时，先直接试 exe。

找不到 Git 时，在当前 PowerShell 会话指定包含 usr 和 ucrt64 或 mingw64 的安装根目录，再重试体检。独立启动的 Terminal 或代理也需要能找到该目录。

```powershell
$env:RIN_GIT_ROOT = 'D:\Apps\Git'
```

## 日常用法

```powershell
# 当前 PowerShell 会话内可从其他目录调用
Set-Alias rin-sh (Resolve-Path .\rin-sh.exe).Path
rin-sh -lc 'find . -name "*.md" | head'
rin-sh -cwd 'D:\Code\示例 项目' -timeout 1m -lc 'git status --short'
rin-sh -lc 'printf "%s\n" "$1"' '中文 空格'
rin-sh shell
```

用 exit 退出交互 Bash。PowerShell 外层单引号保护 Bash 变量。把数据作为额外参数传给 $1、$2，避免拼进脚本文本。脚本模式透传标准输入、输出、错误和退出码，默认 30 秒，超时返回 124，启动失败返回 125。脚本模式结束会清理同组子进程，长驻程序请在交互终端启动。

- Windows 直接选择 Git 的 usr/bin/bash.exe，同时核对 msys-2.0.dll 和同目录树下的 ucrt64/bin/git.exe 或 mingw64/bin/git.exe。避免从 PATH 盲选 bash.exe。
- `-lc` 是本工具的兼容入口，与 `-c` 都跳过登录脚本。BASH_ENV 指向共享环境。交互入口使用独立 bashrc。两者保留调用方工作目录，均不加载用户的 .bashrc。不同父进程可能继承不同的 PATH，运行 `rin_info` 和 `echo "$PATH"` 进行对照。
- 自定义变量和公共函数写进 dotfiles/env.sh，保持 UTF-8、LF、无输出、兼容 POSIX sh。只在可信目录存放这些文件。可选工具 rg、fd、jq、fzf、gh 由用户按需准备。

## 终端内确认

rm、rmdir、pkill 和 remove 共用终端内的确认提示，无需切换窗口。例如一次删除两个文件时会看到下面的提示。

```text
是否确认删除以下 2 个文件？
  1. "D:\demo\文件 1.txt"
  2. "D:\demo\文件 2.txt"
删除后将无法找回，不经过回收站。
左右键或 Y/N 选择，回车确认，Esc 取消
  [ 是 ]    > [ 否 ]（默认）
```

每次开始都选中“否”。按 ← 或 Y 选“是”，按 → 或 N 选“否”，回车执行当前选项。Esc 立即取消。选项前的 > 表示当前选择。只输入 Y 不会执行操作。提示写入标准错误流。Windows 控制台连续 60 秒没有输入事件时自动取消。Windows 卸载器自己的界面和 UAC 请求保持原样。

## 文件与目录

```bash
mkdir -p 'demo/文档'
touch 'demo/文档/笔记.txt'
rm --dry-run 'demo/文档/笔记.txt'
rm 'demo/文档/笔记.txt'
rmdir 'demo/文档'
```

Bash 和 Zsh 继续使用自带的 touch 和 mkdir。PowerShell 可直接用 `.\rin-sh.exe mkdir -p demo` 和 `.\rin-sh.exe touch demo\notes.txt`。已有文件只更新时间，不会清空内容。

**rm 直接永久删除文件，不进回收站。** 在终端中列出完整路径，默认选“否”。每次至多 20 项，先检查整批，确认后逐项检查身份、删除和复查。中途出错时已完成项不会自动恢复。仅接受普通文件，rmdir 仅处理空目录。可用 -- 分隔以短横线开头的文件名。不支持递归删除、强制跳过确认或通过管道输入确认。

## 进程包

```bash
ps aux
pstree
pgrep node
pgrep -x node.exe
pkill --dry-run node
why --pid 1234
why ./build/demo.exe
lsof ./build/demo.exe
```

- ps 和 ps aux 均显示 PID、父 PID 和名称。pstree 按父 PID 展示快照。pgrep 默认按名称子串查询，-x 要求精确命中。名称忽略大小写和 .exe 后缀。
- pkill 只精确匹配。例如 `pkill -x demo.exe`，重名时停止并提示改用 `pkill --pid 1234`。只允许当前用户、同一交互会话的普通进程。跳过关键进程、已提升进程、自身和直接父进程。确认后强制结束，未保存数据可能丢失。对同一进程句柄等待最多 5 秒。不会阻止其他程序重启它。
- why FILE 只请求 DELETE 访问权限进行检查，不删除文件。lsof 和 why 均使用 [Restart Manager](https://learn.microsoft.com/en-us/windows/win32/api/restartmanager/nf-restartmanager-rmgetlist) 查询单个文件的相关进程，结果可能不完整。why --pid PID 查看路径与本工具的限制，无法据此推断全部权限。

## 应用管理包

```bash
remove --search code
remove --search VSC
remove --search firefx
remove --search 微信
remove "Visual Studio Code"
remove --settings
```

读取当前用户和本机的桌面应用卸载登记，忽略隐藏和禁止移除的条目。支持名称片段、发布者、字符顺序缩写和少量拼写错误。结果按名称匹配程度排序。--search 只查询。直接运行 remove 加应用名会列出候选，多项时先输入一个编号，单项也须核对终端中的名称、版本、发布者和产品标识。按 Esc 或默认回车取消，不启动卸载器。

确认后复查登记，按原名称和产品标识调用 [WinGet 交互卸载](https://learn.microsoft.com/en-us/windows/package-manager/winget/uninstall)，再读登记核对。不会把注册表命令字符串交给 shell，不会直接删除安装目录。登记消失不代表用户数据已清理。卸载可能删除本地数据，应先备份。使用普通终端，由卸载程序自行请求所需的 Windows 授权。标识冲突、WinGet 不可用、商店应用或卸载器无法匹配时，使用 remove --settings 打开“已安装的应用”手动核对。

终端确认要求输入和错误输出连接到交互式控制台，支持传统 Windows 控制台和 Windows Terminal。重定向输入或错误流、普通 MCP 调用以及部分 mintty 窗口无法确认。确认机制只覆盖这里的命令入口，无法限制任意脚本、外部程序或拥有主机权限的 MCP 客户端。依赖 GNU rm 参数的脚本需注意兼容性。

## 服务、启动项和管理员权限

在 Bash 中直接使用以下命令。在 PowerShell 中使用 `.\rin-sh.exe service status RpcSs` 等长形式。查询可以在末尾加 `--json`。服务和启动项返回数组，管理员状态返回对象。默认不改变任何服务、启动项或权限。

```bash
service list
service search print
service status RpcSs
service open

startup list
startup search edge
startup open

admin status
admin check && echo "已取得管理员权限"
```

- **service** 只列出当前用户可见的 Win32 服务。search 按服务名或显示名查片段，status 按服务名精确匹配，均忽略大小写。PID 为 0 表示没有可用的进程号。同一个进程可以承载多个服务。使用 open 进入 Windows 服务管理器操作。
- **startup** 列出当前用户和计算机的 Run 登记及两个启动文件夹中的文件。search 按名称或来源查片段。只展示名称和来源，已禁用的登记也可能出现。任务计划、RunOnce 和商店应用的启动任务不在扫描范围。使用 open 进入 Windows 启动应用设置核对开关。
- **admin** 报告进程是否已提升，以及令牌中的管理员组状态。deny-only 表示只用于拒绝检查，enabled 表示已启用。admin check 仅在已提升且管理员组生效时返回 0。它不会请求提升，也无法保证某个具体文件可写。可配合 why 检查文件占用与权限。
- 两个 open 入口要求交互式终端。服务和启动项的变更由用户在系统界面完成。搜索没有匹配项会返回空列表，精确查询不存在的服务返回非零退出码。

```powershell
.\rin-sh.exe service list --json | ConvertFrom-Json | Where-Object state -eq 'running'
.\rin-sh.exe startup --json | ConvertFrom-Json | Group-Object source
.\rin-sh.exe admin status --json | ConvertFrom-Json
```

## Windows Terminal 菜单

将解压目录放在固定位置。脚本遵循 [Windows Terminal 用户级 JSON 片段](https://learn.microsoft.com/en-us/windows/terminal/json-fragment-extensions)，只新建自己的文件。已有同名文件若内容不同则停止，不覆盖。重开 Terminal 后选择 let-use-bash。移动文件夹前先卸载菜单。

```powershell
.\bootstrap\terminal.ps1
.\bootstrap\terminal.ps1 Install
# 需要撤销时再运行下一条
.\bootstrap\terminal.ps1 Remove
```

可选的 Zsh 入口只供人使用。如果已有 MSYS2 Zsh，可用同样的 Preview、Install 和 Remove 操作并加上 `-ZshRoot 'C:\msys64'`。启动时识别用户目录下的 .oh-my-zsh，找不到就使用基础提示符。Zsh 读取同一份 env.sh，使用自己的 POSIX 工具，不保证与 Git Bash 逐个工具版本相同。脚本不会下载这些组件。

## Codex 与 ZCode

**MCP 能以当前用户权限执行任意 Bash 命令。** 只在可信项目中启用，保留每次调用的人工审批。root 仅校验进程初始目录，脚本仍可访问项目外文件、继承的环境变量及网络。需要内核、硬件直通或样本隔离的工作请使用专门的独立 Linux 环境。

1. 先在 PowerShell 用 `rin-sh -lc` 工作。需要 MCP 时参考 [Codex 配置项](https://developers.openai.com/codex/config-reference/) 和 agents/codex.toml。备份已有配置，填入 exe 与项目的绝对路径，核对审批选项后才将示例中的 enabled 设为 true。仅合并所需表。无法确认审批是否生效时保持关闭。
2. 网关命令为 `rin-sh.exe mcp --root D:\Code\my-project`。它通过 stdio 等待客户端请求，只提供 bash(command, cwd?, timeout?)。cwd 为 Windows 原生路径或相对项目根的路径，每次调用独立。timeout 单位为秒，默认 30，上限 600。结果包含 stdout、stderr、exitCode、timedOut、truncated。每路最多捕获 1 MiB。诊断元数据写到 stderr，不记录命令正文。适用于 UTF-8 文本。
3. ZCode 的 agents/zcode.json 为待验证的界面字段参考。单选 Git Bash 终端不能保证代理也走该入口或加载 env.sh。优先在客户端许可下调用启动器或 MCP。agents/AGENTS.md 可选用相关段落合并进项目规则，勿覆盖原文件。
4. 在每个客户端执行 `pwd; rin_info; uname -s; echo "$LET_USE_BASH"`，确认目录、运行时及值 1。若只有终端通过，单独检查代理实际使用的工具。撤销时移除添加的配置表或恢复备份。

## 开发与验证

源码使用 Go 1.25+，打包和可选的 Python 测试另需 Python 3。仅用 PowerShell 7 即可运行 tests/mcp.ps1。开发目录构建时将可执行文件放在 dotfiles 旁。Linux 仅供测试，会调用本地 Bash。Windows 冒烟测试按已安装的扩展包执行只读对照检查。

```powershell
go test ./...
go vet ./...
go build -o rin-sh.exe .
go build -o . ./cmd/...
.\tests\smoke.ps1
.\tests\mcp.ps1
python tests/mcp.py .\rin-sh.exe
python bootstrap/package.py
```

Linux 下将 exe 名改为 ./rin-sh，使用 pwsh -NoProfile -File tests/smoke.ps1。发布脚本交叉编译到 dist，附 SHA-256 和第三方许可。ZIP 未签名。

### Windows 11 验证范围

0.2.x 在 Windows 11 Enterprise LTSC 2024 x64（Build 26100，KVM 虚拟机）和 PowerShell 7.7.1 下验证了两套 PortableGit。2.53.0.windows.1 选用 MINGW64，2.56.1.windows.2 选用 UCRT64。分别设置 RIN_GIT_ROOT 后运行 tests/smoke.ps1 与 tests/mcp.ps1，前者核验实际 Git 路径，后者使用本地 stdio 客户端。测试仓库包含中文目录、文件和标准流用例。

已验证删除确认与取消、临时子进程退出、占用诊断及软件名称搜索。Windows Terminal 只验证独立配置片段。实际菜单、WinGet 卸载、MSYS2 Zsh 和桌面代理接入仍待验证。

在传统中文控制台，若直接显示中文正常但 PowerShell 捕获文本出现乱码，可在捕获外层临时指定 UTF-8，结束后还原。不会修改系统默认值。

```powershell
$previous = [Console]::OutputEncoding
try {
    [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
    $report = & .\rin-sh.exe why .\README.md
    $report
} finally {
    [Console]::OutputEncoding = $previous
}
```
