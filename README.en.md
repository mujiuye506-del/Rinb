![Rinb · Git Bash and Windows tools in one terminal](assets/rinb-cover.jpg)

[简体中文](README.md) · [Downloads](https://github.com/mujiuye506-del/Rinb/releases/tag/v0.5.0) · [First run](#first-run) · [Code signing policy](CODE_SIGNING.md) · [MIT](LICENSE)

# Rinb · Rin Bash for Windows 11 x64

Type `rinb` in PowerShell to enter Git Bash in the same directory. Use `lsblk` to see Windows partitions and drive letters, run `free` to check memory, then type `exit` to return to PowerShell. No WSL, administrator account or background service required.

![PowerShell to Rin Bash and back, showing Windows disk partitions and memory usage](assets/rinb-demo.gif)

*Recorded in a Windows 11 x64 VM with Rinb 0.5.0 full and Git for Windows x64.*

**v0.5.0 is an unsigned prerelease.** [Verify the ZIP](docs/verification.md) before extracting it. Bash requires [Git for Windows x64](https://gitforwindows.org/).

| Goal | Download or command |
| --- | --- |
| Start Git Bash and use the file tools and package manager | [Download base](https://github.com/mujiuye506-del/Rinb/releases/download/v0.5.0/Rinb-0.5.0-base-windows-x64.zip) |
| Follow the demo with all ten extensions installed | [Download full](https://github.com/mujiuye506-del/Rinb/releases/download/v0.5.0/Rinb-0.5.0-full-windows-x64.zip) |
| Add `lsblk` and `free` to base | `rinb pkg install disk system` |
| Check which apps may be using a file | Install with `rinb pkg install proc`, then run `rinb why build.log` |

## First run

1. Choose a release ZIP above. The automatically generated source archives require compilation.
2. Extract to a permanent directory that only trusted accounts can change. Double-click `rinb.exe` in Explorer. A normal first launch adds the directory to your user PATH. PowerShell 7 is tried first, then Windows PowerShell 5.1, then Rinb Mini.
3. Install Git for Windows x64 for Bash and its settings menu. Type `rinb` in a new terminal to enter Bash. Type `exit` to leave. For portable use, run `.\rinb.exe shell` from the extracted folder.

| From a terminal | What it does |
| --- | --- |
| `rinb powershell` | Start the same host selection as Explorer, without profiles |
| `rinb mini` | Use help, ls, cd, pwd, echo, verify or installed Rinb commands without Git or PowerShell |
| `rinb settings` | Open the Bash settings menu, also available as `set -rinb` inside Rin Bash |
| `rinb pkg list` | Show installed packages and download sizes |
| `rinb pkg install proc system` | Review and install process and system tools |
| `rinb ps` and `rinb top --once` | Inspect processes and resource use |
| `rinb verify` | Check the local payload and report EXE signature status |
| `rinb verify --online` | Also compare the launcher and installed components with the matching GitHub release |
| `rinb update --check` | Check for newer versions, including prereleases |
| `rinb path remove` | Remove the current folder from user PATH and disable automatic registration here |

In settings choose **4** for packages or **7** for language. Use arrows or numbers, Enter to confirm, Esc to return and Space for multiple packages. The UI follows the Windows display language by default. Select English, simplified Chinese, or traditional Chinese for Taiwan or Hong Kong. Use `RINB_LANG=en` to override this for a process.

Mini accepts quoted paths, for example `cd "C:\My Projects"`. It does not interpret redirects, pipes, variables or arbitrary scripts. Use Bash or PowerShell for those features.

Read [installation and removal](docs/installation.md), [permissions](docs/permissions.md), [verification](docs/verification.md), [privacy](PRIVACY.md), [security](SECURITY.md), [contributing](CONTRIBUTING.md) and [release notes](CHANGELOG.md).
