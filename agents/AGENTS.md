# Windows 项目的 Bash 约定

在 Windows 11 上用 Git Bash 处理 POSIX 命令。先确认工具的工作目录与当前项目一致。使用已获准的 let_use_bash MCP 的 bash 工具，cwd 填项目内相对路径。首次运行先执行 `pwd; rin_info; uname -s` 并核对输出。每次调用均为全新进程。

如没有 MCP，使用 PowerShell 7 调用 `& 'C:\Tools\let-use-bash\rin-sh.exe' -lc 'pwd; rin_info'`，按实际位置修改路径。保留现有审批要求。不要为了避开拒绝或权限限制而更换入口。涉及系统设置、安装、删除或对外发送前先征得同意。

文件用 UTF-8 和 LF。Bash 脚本内用 /c/... 路径。保留 PowerShell 处理 Windows 管理操作。不要调用 WSL。需要 Linux 内核、硬件直通或不可信样本隔离时停止，说明另需独立 Linux 环境。
