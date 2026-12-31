#requires -Version 7.0
param([Parameter(Mandatory)][string]$ZshRoot)
$ErrorActionPreference = 'Stop'
if (!$IsWindows) { throw 'This launcher targets MSYS2 on Windows.' }
$binDir = Join-Path $ZshRoot 'usr/bin'
$zsh = Join-Path $binDir 'zsh.exe'
$cygpath = Join-Path $binDir 'cygpath.exe'
$dotfiles = Join-Path (Split-Path -Parent $PSScriptRoot) 'dotfiles'
# Windows Terminal launches a dedicated pwsh process. Do not persist these values.
$env:MSYSTEM = 'MSYS'
$env:PATH = (@($binDir) + @($env:PATH -split ';' | Where-Object {
    $_ -and $_ -notmatch '[/\\](usr|ucrt64|mingw64|mingw32)[/\\]bin[/\\]?$' -and
    $_ -notmatch '[/\\]Git[/\\]bin[/\\]?$'
})) -join ';'
$env:ZDOTDIR = & $cygpath -u $dotfiles
if ($LASTEXITCODE -or !$env:ZDOTDIR) { throw 'Could not convert dotfiles path.' }
$env:RIN_ENV = "$env:ZDOTDIR/env.sh"
$env:HOME = & $cygpath -u $env:USERPROFILE
if ($LASTEXITCODE -or !$env:HOME) { throw 'Could not convert home path.' }
& $zsh -i
exit $LASTEXITCODE
