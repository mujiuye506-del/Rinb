# Install and remove · 安装与卸载

Use the [release page](https://github.com/mujiuye506-del/Rinb/releases). Verify the base or full ZIP, then extract to a fixed user-owned folder. Git for Windows x64 is required for Rin Bash. Mini and the verifier work independently. Launching via Explorer attempts PowerShell 7, 5.1 and Mini. To test without changing PATH run `.\rinb.exe mini` or `.\rinb.exe shell` explicitly. A normal interactive first launch adds the directory to user PATH, with exclusions for elevated sessions, temporary and network folders, and name conflicts. Reopen existing terminals.

Before moving or deleting Rinb, run `rinb path remove` from that copy and check `rinb path status`. Undo any optional [Terminal integration](../README.md) you installed, close all copies, then remove the extracted directory. Save any custom files and backups first. User preferences and PATH backups remain in the [documented folders](../PRIVACY.md). To re-enable registration run `.\rinb.exe path install`.

请核对发行包后解压到固定、仅可信账户可写的目录。Rin Bash 需要 Git for Windows x64，Mini 与校验器可单独使用。资源管理器启动依次尝试 PowerShell 7、5.1 和 Mini。试用时显式运行 `.\rinb.exe mini` 或 `.\rinb.exe shell` 可跳过 PATH 注册。普通用户首次交互启动自动注册用户 PATH。提升权限、临时目录、网络目录和命令冲突时会跳过。已有终端需重新打开。

移动或卸载前运行该副本的 `rinb path remove` 并用 `rinb path status` 确认。如曾安装 Terminal 入口，按主文档撤销。保存自定义文件及备份，退出后删除解压目录。偏好和 PATH 备份保留在[本机目录](../PRIVACY.md)。可用 `.\rinb.exe path install` 恢复注册。
