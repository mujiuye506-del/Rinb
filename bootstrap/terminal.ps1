#requires -Version 7.0
[CmdletBinding(SupportsShouldProcess)]
param(
    [ValidateSet('Preview','Install','Remove')][string]$Action = 'Preview',
    [string]$FragmentRoot = $env:LOCALAPPDATA,
    [string]$ZshRoot
)
$ErrorActionPreference = 'Stop'
$homeDir = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $homeDir $(if ($IsWindows) { 'rin-sh.exe' } else { 'rin-sh' })
if (!$FragmentRoot -or ![IO.Path]::IsPathFullyQualified($FragmentRoot)) {
    throw 'Set an absolute FragmentRoot. On Windows the default is LOCALAPPDATA.'
}
$folder = Join-Path $FragmentRoot 'Microsoft/Windows Terminal/Fragments/let-use-bash'
$target = Join-Path $folder 'bash.json'
$profileData = [ordered]@{
    name = 'let-use-bash'
    commandline = '"{0}" shell' -f $exe
    startingDirectory = '%USERPROFILE%'
}
if ($ZshRoot) {
    if (![IO.Path]::IsPathFullyQualified($ZshRoot)) { throw 'Use an absolute MSYS2 root.' }
    $target = Join-Path $folder 'zsh.json'
    $profileData.name = 'let-use-bash (Zsh)'
    $profileData.commandline = '"{0}" -NoLogo -NoProfile -File "{1}" -ZshRoot "{2}"' -f (
        Join-Path $PSHOME 'pwsh.exe'), (Join-Path $PSScriptRoot 'zsh.ps1'), $ZshRoot.TrimEnd('\','/')
}
$json = ConvertTo-Json -Depth 5 -InputObject @{ profiles = @($profileData) }
if ($Action -eq 'Preview') {
    Write-Host $target
    $json
    return
}
if ($Action -eq 'Install' -and $ZshRoot -and
    !(Test-Path -LiteralPath (Join-Path $ZshRoot 'usr/bin/zsh.exe') -PathType Leaf)) {
    throw 'Could not find MSYS2 Zsh.'
}
if ($Action -eq 'Install' -and !(Test-Path -LiteralPath $exe -PathType Leaf)) {
    throw "Missing $exe"
}
if (Test-Path -LiteralPath $target) {
    $item = Get-Item -LiteralPath $target -Force
    if ($item.LinkType -or $item.PSIsContainer -or [IO.File]::ReadAllText($target) -cne $json) {
        throw "Fragment differs from this package. Preserving $target"
    }
    if ($Action -eq 'Install') { Write-Host 'Already installed.'; return }
    if ($PSCmdlet.ShouldProcess($target,'Remove matching Terminal fragment')) {
        [IO.File]::Delete($target)
        if (Test-Path -LiteralPath $target) { throw 'Removal verification failed.' }
        Write-Host "Removed $target"
    }
} elseif ($Action -eq 'Install' -and $PSCmdlet.ShouldProcess($target,'Create Terminal fragment')) {
    [void][IO.Directory]::CreateDirectory($folder)
    $stream = [IO.File]::Open($target, 'CreateNew', 'Write', 'None')
    try {
        $bytes = [Text.Encoding]::UTF8.GetBytes($json)
        $stream.Write($bytes,0,$bytes.Length)
    } finally { $stream.Dispose() }
    if ([IO.File]::ReadAllText($target) -cne $json) { throw 'Fragment verification failed.' }
    Write-Host "Installed $target"
}
