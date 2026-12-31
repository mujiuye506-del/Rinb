#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$dir = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $dir $(if ($IsWindows) { 'rin-sh.exe' } else { 'rin-sh' })
[ordered]@{
    OS = [Environment]::OSVersion.VersionString
    PowerShell = $PSVersionTable.PSVersion.ToString()
    ConsoleCodePage = [Console]::OutputEncoding.CodePage
    CodexConfigPresent = Test-Path -LiteralPath (Join-Path $HOME '.codex/config.toml')
    ZCodeDirectoryPresent = Test-Path -LiteralPath (Join-Path $HOME '.zcode')
    GitRootOverride = $env:RIN_GIT_ROOT
} | Format-List | Out-Host
foreach ($name in 'bash','git','find','sort','where','rg','fd','jq','fzf','gh','codex','zcode') {
    $matchesFound = @(Get-Command -Name $name -All -CommandType Application -ErrorAction SilentlyContinue)
    if (!$matchesFound) { Write-Host "PATH  $name   (missing)"; continue }
    foreach ($app in $matchesFound) {
        Write-Host "PATH  $name   $($app.Source)   $($app.Version)"
    }
}
& $exe doctor
if ($LASTEXITCODE) { throw "Bash self-check exited with $LASTEXITCODE" }
& $exe -lc 'for tool in git grep find sort sed awk xargs; do type -P "$tool" || exit 1; done; printf "中文 UTF-8\n"'
if ($LASTEXITCODE) { throw 'Required CLI tool missing' }
