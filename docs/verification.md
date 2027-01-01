# Verify a release · 验证发行包

Before running a download, compare its hash with the corresponding line in SHA256SUMS on the [release page](https://github.com/mujiuye506-del/Rinb/releases). Use a trusted copy of PowerShell. 首次运行前，在可信的 PowerShell 中计算 ZIP 摘要，与对应发行页 SHA256SUMS 逐字符核对。

```powershell
Get-FileHash .\Rinb-0.5.0-base-windows-x64.zip -Algorithm SHA256
```

After extraction / 解压后

```powershell
.\rinb.exe verify
.\rinb.exe verify --online
Get-AuthenticodeSignature .\rinb.exe
```

- Offline checks compare base files and present extensions against SHA-256 digests embedded in the launcher. Extra user files and entirely absent extensions are outside the check. The launcher's own digest is displayed only. Windows checks each EXE's Authenticode status locally without online revocation checks. An unsigned file is labeled **Unsigned** and can match its expected digest. v0.5.0 is unsigned.
- Online mode also downloads the matching base and installed extensions to temporary storage, checks GitHub asset digests and compares files including the launcher. No installed files are replaced. Both the checksums and the downloads rely on GitHub. A compromised launcher cannot verify itself independently.
- Exit 0 means the requested checks completed without mismatches. Exit 1 indicates failure, including unavailable release data, and 2 indicates invalid usage. On failure stop using that copy, preserve your own files and obtain a fresh archive from a trusted source.

- 离线检查将基础包和检测到的扩展与主程序内置的 SHA-256 清单比较。额外的个人文件和完全不存在的扩展不在范围内。主程序自身只展示摘要。Windows 在本机检查各 EXE 的 Authenticode 状态，不联网查验吊销情况。本版未签名，文件摘要一致时仍明确显示“未签名”。
- 在线模式另将同版本基础包与已装扩展下载到临时目录，核对 GitHub 附件摘要并比对包含主程序的文件，不替换本地文件。摘要和下载都依赖 GitHub。被篡改的主程序无法独立证明自身安全。
- 退出码 0 表示所请求的检查完成且未发现不一致，1 表示校验或下载失败，2 表示参数错误。发现异常请暂停使用该副本，备份个人文件并从可信渠道重新下载。
