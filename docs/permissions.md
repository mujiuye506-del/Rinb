# Permissions · 权限

| Component / 组件 | Behavior / 行为 |
| --- | --- |
| Base, Mini / 基础包和 Mini | Uses the current token. Normal interactive first launch may update user PATH after a notice. File deletion is permanent after confirmation. / 继承当前令牌，首次交互启动可能在提示后更新用户 PATH。确认删除后不进回收站。 |
| Proc, admin / 进程、管理 | Inspects processes, file use and effective privileges. Process termination requires sufficient rights. / 查看进程、文件占用及实际权限。结束进程需要相应权限。 |
| Apps, service, startup / 应用、服务、启动项 | Reads Windows registrations and invokes Windows management tools. Follow any UAC prompts yourself. / 读取系统登记并调用 Windows 管理工具，系统提权提示由用户处理。 |
| Disk, hardware, system / 磁盘、硬件、系统 | Reports system information and performance counters. / 读取硬件信息和性能指标。 |
| Archive, desktop / 压缩、桌面 | Reads or writes files, opens apps and handles clipboard or notifications at your request. / 按需读写文件、打开程序、访问剪贴板或显示通知。 |
| Packages, updates / 分包、更新 | Downloads selected ZIPs, checks digests and backs up replaced files. / 下载选中的包、核验摘要并备份被替换的文件。 |

Rinb leaves execution policy and download origin labels intact. The Mini console is a command dispatcher, not a security boundary. Rinb 保留执行策略与下载来源标记。Mini 负责命令分发，不提供进程隔离。
