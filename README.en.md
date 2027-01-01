# Rinb · Rin Bash for Windows 11 x64

[简体中文](README.md) · [Downloads](https://github.com/mujiuye506-del/Rinb/releases) · [Code signing policy](CODE_SIGNING.md) · [MIT](LICENSE)

Rinb adds a Git Bash environment, small Windows utilities and a package manager to your terminal. It also has a standalone rescue console. No WSL, administrator account or permanent background service is required.

## First run

1. Download the **base** ZIP for daily use or **full** for all ten extensions. The GitHub source archives require compilation. This prerelease is unsigned. [Check the ZIP](docs/verification.md) before opening it.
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
