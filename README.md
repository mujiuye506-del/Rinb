![Rinb · 在同一个终端里使用 Git Bash 和 Windows 工具](assets/rinb-cover.jpg)

[English](README.en.md) · [下载 / Downloads](https://github.com/mujiuye506-del/Rinb/releases/tag/v0.5.0) · [快速开始](#快速开始) · [选择安装包](#选择安装包) · [更新记录](CHANGELOG.md) · [MIT](LICENSE)

# Rinb · Rin Bash for Windows 11 x64

在 PowerShell 输入 `rinb`，从当前目录进入 Git Bash。用 `lsblk` 查看 Windows 分区和盘符，用 `free` 查看内存，再输入 `exit` 回到 PowerShell。无需 WSL 或管理员权限。

![Win11 录屏：从 PowerShell 进入 Rin Bash，查看分区和内存，然后返回 PowerShell](assets/rinb-demo.gif)

*实录环境为 Windows 11 x64 虚拟机、Rinb 0.5.0 完整包和 Git for Windows x64。*

**v0.5.0 预发布版未签名 / Unsigned prerelease.** 请先[核对 ZIP 的 SHA-256](docs/verification.md)，再解压到可信目录。进入 Bash 需要安装 [Git for Windows x64](https://gitforwindows.org/)。

| 想做什么 | 选择哪个包 |
| --- | --- |
| 进入 Git Bash，使用基础文件工具和包管理器 | [下载 base 基础包](https://github.com/mujiuye506-del/Rinb/releases/download/v0.5.0/Rinb-0.5.0-base-windows-x64.zip) |
| 跟着动图试用，或一次装齐 10 个扩展 | [下载 full 完整包](https://github.com/mujiuye506-del/Rinb/releases/download/v0.5.0/Rinb-0.5.0-full-windows-x64.zip) |
| 已有 base，想试 `lsblk` 和 `free` | 在 PowerShell 运行 `rinb pkg install disk system` |
| 已有 base，想用 `rinb why build.log` 查文件占用 | 在 PowerShell 运行 `rinb pkg install proc` |

普通用户首次交互启动会尝试注册用户 PATH。想先试用且不注册路径，可在解压目录运行 `.\rinb.exe shell`。GitHub 自动生成的 Source code 压缩包需要自行编译。

[签名政策](CODE_SIGNING.md) · [安全](SECURITY.md) · [隐私](PRIVACY.md) · [参与开发](CONTRIBUTING.md) · [终端配置](#windows-terminal-菜单) · [Codex 与 ZCode](#codex-与-zcode)

<details>
<summary>English quick start and package management</summary>

Download the [Windows x64 base ZIP](https://github.com/mujiuye506-del/Rinb/releases/download/v0.5.0/Rinb-0.5.0-base-windows-x64.zip) and extract it to a fixed, trusted local folder. Install Git for Windows x64. Double-click `rinb.exe` as a normal user to register the folder on your user PATH and open PowerShell 7, Windows PowerShell 5.1 or the built-in Mini console, in that order. Type `rinb` in a terminal to open Rin Bash. Reopen your terminal before typing `rinb`. Use `.\rinb.exe shell` for portable mode. Use `rinb path status`, `rinb path remove` or `.\rinb.exe path install` to manage registration. Running from a temporary folder or an elevated window skips automatic registration.

`rinb powershell` opens PowerShell 7 when found, then tries Windows PowerShell 5.1 and finally Rinb Mini. Run `rinb mini` without Git or PowerShell. `rinb doctor` shows the first candidate. See [verification](docs/verification.md) for `rinb verify` and `rinb verify --online`. The disk, hardware, system and desktop commands now use Windows APIs directly. They no longer launch downloaded PowerShell scripts. Rinb leaves Windows trust labels and execution policies untouched. This prerelease is unsigned. Optional Terminal integration and test scripts still require PowerShell 7 and the appropriate local policy.

The main settings and language menus support ↑/↓, Enter, Esc and number keys followed by Enter.

Enter `set -rinb` and choose **4** or run `pkg`. Use ↑/↓ to move, Space to toggle multiple extensions, and ←/→ to select install, update or uninstall. Press Enter to review and Esc to go back. The catalog shows ZIP sizes and a running total, even offline. On small or limited terminals the text commands remain available. Install with `i 1 7`, update or repair with `u disk`, uninstall with `r proc`, or use `a` to upgrade the core and installed extensions together, including prereleases. Press Y then Enter to confirm. Enter alone cancels. Use `0` to go back. PowerShell equivalents include `.\rinb.exe pkg list` and `.\rinb.exe pkg install proc disk`.

The launcher checks the size, SHA-256 and file list of each extension for this core version. For offline installs set `$env:RINB_PACKAGE_DIR` to the folder containing matching release ZIPs. Replaced files stay in a backup folder. The [full ZIP](https://github.com/mujiuye506-del/Rinb/releases/download/v0.5.0/Rinb-0.5.0-full-windows-x64.zip) includes all ten extensions.

In `set -rinb` choose **7** for language settings. The default follows your Windows UI language. A manual choice takes effect immediately and persists in `%APPDATA%\rinb\language`. Choose **1** to follow the system again. Simplified Chinese and Traditional Chinese for Taiwan and Hong Kong have localized interfaces. All other locales use English. Set `$env:RINB_LANG = 'en'` before launching to override detection. Other choices are `zh-CN`, `zh-TW`, `zh-HK` and `auto`. Use `.\rinb.exe language` to check. The launch banner reports the current token. Rinb never elevates automatically.

</details>

## 快速开始

解压基础包或 [完整包](https://github.com/mujiuye506-del/Rinb/releases/download/v0.5.0/Rinb-0.5.0-full-windows-x64.zip)，将 Rinb 文件夹放到固定的本地可信位置。准备 Git for Windows x64。用普通用户身份从资源管理器双击 `rinb.exe`，依次尝试 PowerShell 7、Windows PowerShell 5.1 和内置的 Rinb Mini。终端里输入 `rinb` 仍然进入 Rin Bash。也可以在解压后的 Rinb 目录打开 PowerShell 执行以下命令。

```powershell
.\rinb.exe doctor
.\rinb.exe
```

首次无参数交互启动会将当前目录追加到用户 PATH。完全关闭并重新打开终端后，即可输入 `rinb`。已打开的父终端仍使用原有环境。不要把其他人可写的目录加入 PATH。临时目录、网络位置、提升会话和检测到其他同名程序时会跳过自动注册。脚本、MCP 和显式 `.\rinb.exe shell` 不触发注册。

- `rinb path status` 查看当前目录的注册状态。
- `rinb path remove` 撤销并关闭该目录的自动注册，移动或删除前先执行。
- `.\rinb.exe path install` 恢复注册。写入前备份到 `%LOCALAPPDATA%\Rinb`，保留环境变量引用，写完重新读取验证。
- `rinb powershell` 与双击使用同一启动顺序，跳过 PowerShell 配置文件。`rinb doctor` 显示检测到的首选路径。
- `rinb mini` 无需 Git 或 PowerShell。输入 `help` 查看命令，`exit` 退出。`rinb ps` 仍由进程包提供。
- `rinb verify` 离线检查随附文件与 EXE 签名。`rinb verify --online` 还会与 GitHub 同版本发行包比较主程序。详见[验证](docs/verification.md)、[安装与卸载](docs/installation.md)和[权限说明](docs/permissions.md)。

**从 GitHub 下载后**，核对发行页 SHA256SUMS 对应的 ZIP 摘要，解压后直接运行 exe。无需用 sudo，也无需运行路径安装脚本。日常命令不执行下载的 .ps1。Rinb 不清除下载来源标记，不更改 Windows 安全设置。此预发布版未签名，Windows 打开文件或 SmartScreen 仍可能提示。可选的 Terminal 配置和测试脚本仍要求 PowerShell 7 并受本机[脚本执行策略](https://learn.microsoft.com/zh-cn/powershell/module/microsoft.powershell.core/about/about_execution_policies)限制。

进入时显示“以用户身份执行”或“以管理员身份执行”，依据当前进程令牌判断，读取失败则提示无法确认。不会自动提升。退出输入 exit。脚本和 MCP 不打印启动提示。

从 0.3.x 迁移时，请将新版解压到新目录。启动器由 rin-sh.exe 改名为 rinb.exe。请更新已有快捷方式、别名、Terminal 片段与 MCP 的路径，旧版可独立保留。

## 选择安装包

| ZIP 名中的标记 | 提供的程序 | 功能 |
|---|---|---|
| base | rinb.exe、rin-files.exe | 启动器、文件与目录、Terminal 配置和 MCP |
| proc | rin-proc.exe | 进程、文件占用与删除权限诊断 |
| apps | rin-apps.exe | 软件搜索与交互卸载 |
| service | rin-service.exe | 查服务名、显示名、状态和 PID，打开服务管理器 |
| startup | rin-startup.exe | 查登录启动项，打开系统启动应用设置 |
| admin | rin-admin.exe | 检查当前令牌和管理员组是否生效 |
| disk | tools/disk.ps1 | lsblk、df |
| hardware | tools/hardware.ps1 | lscpu、lsusb、lspci |
| system | tools/system.ps1 | free、uptime、uname、top |
| archive | rin-archive.exe | compress、extract |
| desktop | tools/desktop.ps1 | open、clip、notify |
| full | 以上全部 | 一次解压即可使用 |

在交互 Bash 输入 `set -rinb`，选 `4` 打开包管理器，也可直接输入 `pkg`。列表随基础包提供，不必联网。用 ↑/↓ 移动，空格勾选或取消多个同类操作的扩展，←/→ 选择安装、更新或卸载。按回车核对清单，Esc 返回。每个扩展显示 ZIP 大小，已勾选项实时合计，卸载下载量为零。终端较小或无法处理方向键时仍可输入命令。

输入 `i 1 7` 同时安装 proc 和 disk，`u disk` 按当前基础包版本更新或修复 disk，`r 1` 卸载 proc。选择 `a` 检查并升级基础包及全部已安装扩展（含预发布版）。`0` 返回。确认默认选否，按 Y 再回车才会执行。包管理器不能卸载基础包。退出菜单后，当前 Bash 的短命令立即刷新。

在 PowerShell 可直接使用 `.\rinb.exe pkg list`、`.\rinb.exe pkg install proc disk`、`.\rinb.exe pkg update disk` 和 `.\rinb.exe pkg uninstall proc`。包管理器只处理 Rinb 自己的扩展，`remove` 用于卸载 Windows 应用。

发布版启动器内置各扩展 ZIP 的大小和 SHA-256。默认从同版本 GitHub Release 下载，也可在启动前将 `$env:RINB_PACKAGE_DIR` 设为存放对应 ZIP 的本地目录。单包安装和更新先验证整批文件再写入，旧文件备份在安装目录下。整体升级仍需联网。自行构建请运行 `python bootstrap/package.py`，普通 `go build` 不包含扩展校验值。请勿混用不同构建的扩展 ZIP。离线也可直接解压 full。

在 `set -rinb` 选择 `7` 可以设置界面语言。默认选项 `1` 跟随系统，手动选择立即生效，偏好保存在当前用户的 `%APPDATA%\rinb\language`。选择 `1` 可恢复自动检测。启动时 `RINB_LANG` 环境变量优先，菜单切换会清除当前 Bash 中的临时覆盖。

自动检测时，Rinb 根据 Windows 首选界面语言选择简体中文、繁体中文（台湾或香港），其余使用英文。运行 `.\rinb.exe language` 查看结果，也可在启动前用 `$env:RINB_LANG = 'zh-TW'` 临时指定 `zh-CN`、`zh-TW`、`zh-HK`、`en` 或 `auto`。命令名、JSON 字段和第三方工具的输出语言保持原样。

在 PowerShell 执行 `.\rinb.exe packages` 可以检查各分包是否存在。通过 `.\rinb.exe 命令 参数` 直接调用原生工具无需启动 Git Bash。不会替换 PowerShell 的 rm、ps 等命令。下文短命令示例在 `.\rinb.exe shell` 中运行。

## 详细自检

准备 Windows 11 x64、Git for Windows x64。脚本和示例使用 PowerShell 7，建议用 7.4 以上版本，以便验证含引号的原生参数传递。把整个 ZIP 解压到本地可信目录。保留 exe 旁边的 dotfiles 文件夹。打开 PowerShell，进入解压后的 Rinb 目录。

```powershell
.\rinb.exe doctor
.\rinb.exe -lc 'printf "你好，%s\n" "$BASH_VERSION"; pwd; ls -la | head'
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
# 按快速开始完成 PATH 配置后，在任意项目目录运行
rinb -lc 'find . -name "*.md" | head'
rinb -cwd 'D:\Code\示例 项目' -timeout 1m -lc 'git status --short'
rinb -lc 'printf "%s\n" "$1"' '中文 空格'
rinb shell
```

用 exit 退出交互 Bash。PowerShell 外层单引号保护 Bash 变量。把数据作为额外参数传给 $1、$2，避免拼进脚本文本。脚本模式透传标准输入、输出、错误和退出码，默认 30 秒，超时返回 124，启动失败返回 125。脚本模式结束会清理同组子进程，长驻程序请在交互终端启动。

- Windows 直接选择 Git 的 usr/bin/bash.exe，同时核对 msys-2.0.dll 和同目录树下的 ucrt64/bin/git.exe 或 mingw64/bin/git.exe。避免从 PATH 盲选 bash.exe。
- `-lc` 是本工具的兼容入口，与 `-c` 都跳过登录脚本。BASH_ENV 指向共享环境。交互入口使用独立 bashrc。两者保留调用方工作目录，均不加载用户的 .bashrc。不同父进程可能继承不同的 PATH，运行 `rin_info` 和 `echo "$PATH"` 进行对照。
- 自定义变量和公共函数写进 dotfiles/env.sh，保持 UTF-8、LF、无输出、兼容 POSIX sh。只在可信目录存放这些文件。可选工具 rg、fd、jq、fzf、gh 由用户按需准备。

## 设置与快捷命令

交互 Bash 输入 `set -rinb` 回车。主菜单和语言菜单用 ↑/↓ 移动、回车选择、Esc 返回，也支持数字加回车。也可以在 PowerShell 运行 `rinb settings`。菜单可查看、添加或移除命令，管理扩展包、查看 PATH，检查更新。仅在交互 Bash 通过 Readline 识别这一整行，普通 `set --` 和脚本内置命令保持原样。自定义键位冲突时可输入 `rinb_settings`。

例如选 2，名字填 `gs`，程序填 `git`，参数分两行输入 `status` 和 `-sb`，空行结束。选 0 后运行 `gs`。程序也可以填写类似 `C:\Program Files\Editor\editor.exe` 的绝对路径，不加引号。每次输入一个参数，空格保留，调用时还可追加参数。已有命令名不能覆盖。配置保存在 `~/.config/rinb/commands`，设置 XDG_CONFIG_HOME 后使用该目录下的 rinb/commands。每行对应一个参数，不解析命令串。只为可信程序创建快捷命令，请勿保存密码。

## 查询与实时监控

```bash
lsblk
df -h
du -sh .
lscpu
lsusb
lspci
free -h
uptime
uname -a
top
top --once
which git
path
env | grep '^LANG='
```

disk、hardware、system 和 desktop 由启动器通过 Windows API 和 WMI 实现。为兼容 0.4.x 更新器，对应的 tools/*.ps1 仍作为分包标识和直接调用入口保留，正常运行时只检查其是否安装。lsblk 列出物理磁盘、分区和关联盘符。df 以 GiB 显示逻辑盘，du 复用 Git Bash。lsusb 和 lspci 显示 Windows 可见的对应总线设备。lsblk、df、lscpu、lsusb、lspci 和 free 支持 --json。top 约每秒刷新一次，显示内存和前 12 个进程的 CPU 区间占比（整体算力为 100%），按 Q 退出。重定向或 --once 只采样一次。uname -a 显示 Windows 版本，uname -s 等其他选项保留 Git Bash 的行为。which 也能列出别名和函数，path 分行显示 Bash 搜索路径，env 继承原工具行为，输出可能含有隐私信息。

## 压缩、桌面与剪贴板

```bash
compress demo.zip README.md dotfiles
extract demo.zip unpacked
compress docs.tar.gz README.md
extract docs.tar.gz
open .
notify "编译完成"
printf 'hello' | clip copy
clip
clip history
```

compress 支持 ZIP、TAR.GZ 和 TGZ，输入为普通文件或目录。extract 默认解压到去除后缀的新目录，拒绝覆盖、链接及跨目录条目，单次上限 10 万项、8 GiB。仅用于普通数据文件，不保留 Unix 权限。open 支持目录、常用文档、图片及 HTTP(S) 链接，notify 是否可见取决于 Windows 通知设置。

clip 或 clip show 查看当前文本，clip copy 写入管道文本。clip history 打开本次会话的收藏列表，S 收藏当前文本，输入编号复制，D 加空格和编号移除一项，C 清空列表，Q 退出。最多 20 条，每条 65536 字符。无后台监听，不写历史文件，退出后系统剪贴板仍保留最后的内容。Windows 自身的历史与同步设置独立生效。避免在共享屏幕或终端日志里展示敏感内容。桌面工具面向交互用户，普通 MCP 调用被拒绝。

## 更新

```bash
update --check
update --verify
update
```

从 PowerShell 调用时加前缀 rinb。--check 查询 GitHub 发布版本，--verify 下载当前版本对应的官方分包核对本地文件。update 选择较新的数字版本（含预发布版），仅更新 base 和本目录中已安装的官方扩展。在终端确认后按 GitHub 资产 SHA-256 摘要、大小及文件清单校验。此校验依赖 GitHub 发布源，未使用独立代码签名。更新前关闭其他 Rinb 窗口。安装目录的发行文件会被替换，旧文件保留在 backup- 开头的目录中。中途替换失败会尝试回滚。请将自定义命令保存在设置菜单中，直接修改 dotfiles 的用户需自行合并更改。更新完重新打开终端。离线时可用完整 ZIP 手工安装。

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

Bash 和 Zsh 继续使用自带的 touch 和 mkdir。PowerShell 可直接用 `.\rinb.exe mkdir -p demo` 和 `.\rinb.exe touch demo\notes.txt`。已有文件只更新时间，不会清空内容。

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

在 Bash 中直接使用以下命令。在 PowerShell 中使用 `.\rinb.exe service status RpcSs` 等长形式。查询可以在末尾加 `--json`。服务和启动项返回数组，管理员状态返回对象。默认不改变任何服务、启动项或权限。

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
.\rinb.exe service list --json | ConvertFrom-Json | Where-Object state -eq 'running'
.\rinb.exe startup --json | ConvertFrom-Json | Group-Object source
.\rinb.exe admin status --json | ConvertFrom-Json
```

## Windows Terminal 菜单

将解压目录放在固定位置，在该目录打开 PowerShell 7。脚本为 Rinb 创建 [Windows Terminal 用户级 JSON 片段](https://learn.microsoft.com/en-us/windows/terminal/json-fragment-extensions)和同名 PNG 图标。已安装 0.4.0 菜单的用户，更新后再运行一次 Install 即可给原入口加上图标。仅升级同一路径下未经修改的旧版片段，保留自定义文件。完全关闭并重新打开 Terminal 后选择 Rinb。移动文件夹前先卸载菜单。

```powershell
.\bootstrap\terminal.ps1
.\bootstrap\terminal.ps1 Install
# 需要撤销时再运行下一条
.\bootstrap\terminal.ps1 Remove
```

可选的 Zsh 入口只供人使用。如果已有 MSYS2 Zsh，可用同样的 Preview、Install 和 Remove 操作并加上 `-ZshRoot 'C:\msys64'`。启动时识别用户目录下的 .oh-my-zsh，找不到就使用基础提示符。Zsh 读取同一份 env.sh，使用自己的 POSIX 工具，不保证与 Git Bash 逐个工具版本相同。脚本不会下载这些组件。

## Codex 与 ZCode

**MCP 能以当前用户权限执行任意 Bash 命令。** 只在可信项目中启用，保留每次调用的人工审批。root 仅校验进程初始目录，脚本仍可访问项目外文件、继承的环境变量及网络。需要内核、硬件直通或样本隔离的工作请使用专门的独立 Linux 环境。

1. 先在 PowerShell 用 `rinb -lc` 工作。需要 MCP 时参考 [Codex 配置项](https://developers.openai.com/codex/config-reference/) 和 agents/codex.toml。备份已有配置，填入 exe 与项目的绝对路径，核对审批选项后才将示例中的 enabled 设为 true。仅合并所需表。无法确认审批是否生效时保持关闭。
2. 网关命令为 `rinb.exe mcp --root D:\Code\my-project`。它通过 stdio 等待客户端请求，只提供 bash(command, cwd?, timeout?)。cwd 为 Windows 原生路径或相对项目根的路径，每次调用独立。timeout 单位为秒，默认 30，上限 600。结果包含 stdout、stderr、exitCode、timedOut、truncated。每路最多捕获 1 MiB。诊断元数据写到 stderr，不记录命令正文。适用于 UTF-8 文本。
3. ZCode 的 agents/zcode.json 为待验证的界面字段参考。单选 Git Bash 终端不能保证代理也走该入口或加载 env.sh。优先在客户端许可下调用启动器或 MCP。agents/AGENTS.md 可选用相关段落合并进项目规则，勿覆盖原文件。
4. 在每个客户端执行 `pwd; rin_info; uname -s; echo "$LET_USE_BASH"`，确认目录、运行时及值 1。若只有终端通过，单独检查代理实际使用的工具。撤销时移除添加的配置表或恢复备份。

## 开发与验证

源码使用 Go 1.25+，打包使用 Linux、Python 3.10+、cpp 和 MinGW x64 windres，详见[构建指南](CONTRIBUTING.md)。仅用 PowerShell 7 即可运行 tests/mcp.ps1。开发目录构建时将可执行文件放在 dotfiles 旁。Linux 仅供测试，会调用本地 Bash。Windows 冒烟测试按已安装的扩展包执行只读对照检查。

```powershell
go test ./...
go vet ./...
go build -o rinb.exe .
go build -o . ./cmd/...
.\tests\smoke.ps1
.\tests\mcp.ps1
python tests/mcp.py .\rinb.exe
.\tests\tools.ps1
```

Linux 下将 exe 名改为 ./rinb，使用 pwsh -NoProfile -File tests/smoke.ps1。发布脚本交叉编译到 dist，附 SHA-256 和第三方许可。ZIP 未签名。

Windows x64 构建自动链接仓库中的图标资源。更换 assets/Rinb.ico 时，同步更新 Terminal 使用的 assets/Rinb.png，并在项目根目录用 MinGW 重新生成资源。

```sh
x86_64-w64-mingw32-windres --preprocessor=cat -J rc -O coff -i assets/icon.rc -o rinb_windows_amd64.syso
```

### Windows 11 验证范围

在 Windows 11 Enterprise LTSC 2024 x64（Build 26100，KVM 虚拟机）和 PowerShell 7.7.1 下验证了两套 PortableGit。2.53.0.windows.1 选用 MINGW64，2.56.1.windows.2 选用 UCRT64。分别设置 RIN_GIT_ROOT 后运行 tests/smoke.ps1 与 tests/mcp.ps1，前者核验实际 Git 路径，后者使用本地 stdio 客户端。测试仓库包含中文目录、文件和标准流用例。

0.4.0 已验证用户 PATH 安装与恢复、菜单添加与删除快捷命令、实时 top、剪贴板手动收藏、通知、资源管理器和归档往返。此前已验证删除确认与取消、临时子进程退出、占用诊断及软件名称搜索。Windows Terminal 只验证独立配置片段。实际菜单、WinGet 卸载、MSYS2 Zsh 和桌面代理接入仍待验证。

在传统中文控制台，若直接显示中文正常但 PowerShell 捕获文本出现乱码，可在捕获外层临时指定 UTF-8，结束后还原。不会修改系统默认值。

```powershell
$previous = [Console]::OutputEncoding
try {
    [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
    $report = & .\rinb.exe why .\README.md
    $report
} finally {
    [Console]::OutputEncoding = $previous
}
```
