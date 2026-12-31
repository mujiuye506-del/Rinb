#requires -Version 7.0
[CmdletBinding(SupportsShouldProcess)]
param(
    [ValidateSet('Preview','Install','Remove')][string]$Action = 'Preview',
    [string]$FragmentRoot = $env:LOCALAPPDATA,
    [string]$ZshRoot
)
$ErrorActionPreference = 'Stop'
$homeDir = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $homeDir $(if ($IsWindows) { 'rinb.exe' } else { 'rinb' })
if (!$FragmentRoot -or ![IO.Path]::IsPathFullyQualified($FragmentRoot)) {
    throw 'Set an absolute FragmentRoot. On Windows the default is LOCALAPPDATA.'
}
$folder = Join-Path $FragmentRoot 'Microsoft/Windows Terminal/Fragments/Rinb'
$target = Join-Path $folder 'bash.json'
$profileData = [ordered]@{
    name = 'Rinb'
    commandline = '"{0}" shell' -f $exe
    startingDirectory = '%USERPROFILE%'
}
if ($ZshRoot) {
    if (![IO.Path]::IsPathFullyQualified($ZshRoot)) { throw 'Use an absolute MSYS2 root.' }
    $target = Join-Path $folder 'zsh.json'
    $profileData.name = 'Rinb (Zsh)'
    $profileData.commandline = '"{0}" -NoLogo -NoProfile -File "{1}" -ZshRoot "{2}"' -f (
        Join-Path $PSHOME 'pwsh.exe'), (Join-Path $PSScriptRoot 'zsh.ps1'), $ZshRoot.TrimEnd('\','/')
}
$legacy = ConvertTo-Json -Depth 5 -InputObject @{ profiles = @($profileData) }
$iconPath = [IO.Path]::ChangeExtension($target, 'png')
$profileData.icon = $iconPath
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
$exists = Test-Path -LiteralPath $target
$upgrade = $false
if ($exists) {
    $item = Get-Item -LiteralPath $target -Force
    if ($item.LinkType -or $item.PSIsContainer) { throw "Fragment differs. Preserving $target" }
    $current = [IO.File]::ReadAllText($target)
    $upgrade = $current -ceq $legacy
    if (!$upgrade -and $current -cne $json) {
        throw "Fragment differs from this package. Preserving $target"
    }
}
if ($Action -eq 'Remove' -and !$exists) { return }

# package.py embeds the same PNG for portable installs without the source tree.
$embeddedIcon = ''
if (!$embeddedIcon) {
    $embeddedIcon = [Convert]::ToBase64String([IO.File]::ReadAllBytes((Join-Path $homeDir 'assets/Rinb.png')))
}
$hasIcon = Test-Path -LiteralPath $iconPath
if ($hasIcon -and !($Action -eq 'Remove' -and $upgrade)) {
    $item = Get-Item -LiteralPath $iconPath -Force
    if ($item.LinkType -or $item.PSIsContainer -or
        $item.Length -gt $embeddedIcon.Length -or
        [Convert]::ToBase64String([IO.File]::ReadAllBytes($iconPath)) -cne $embeddedIcon) {
        throw "Icon differs from this package. Preserving $iconPath"
    }
}
if ($Action -eq 'Remove') {
    if ($PSCmdlet.ShouldProcess($target,'Remove matching Terminal fragment and icon')) {
        [IO.File]::Delete($target)
        if ($hasIcon -and !$upgrade) { [IO.File]::Delete($iconPath) }
        if (Test-Path -LiteralPath $target) { throw 'Removal verification failed.' }
        Write-Host "Removed $target"
    }
    return
}
if ($exists -and !$upgrade -and $hasIcon) { Write-Host 'Already installed.'; return }
if (!$PSCmdlet.ShouldProcess($target,'Install Terminal fragment and icon')) { return }
[void][IO.Directory]::CreateDirectory($folder)
$staging = Join-Path $folder ([guid]::NewGuid().ToString('N') + '.tmp')
$createdIcon = $false
try {
    if (!$hasIcon) {
        [IO.File]::WriteAllBytes($staging,[Convert]::FromBase64String($embeddedIcon))
        [IO.File]::Move($staging,$iconPath)
        $createdIcon = $true
    }
    if (!$exists -or $upgrade) {
        [IO.File]::WriteAllText($staging,$json)
        if ($upgrade -and [IO.File]::ReadAllText($target) -cne $legacy) {
            throw "Fragment differs. Preserving $target"
        }
        [IO.File]::Move($staging,$target,$upgrade)
    }
} catch {
    if ($createdIcon) { [IO.File]::Delete($iconPath) }
    throw
} finally {
    [IO.File]::Delete($staging)
}
if ([IO.File]::ReadAllText($target) -cne $json -or
    [Convert]::ToBase64String([IO.File]::ReadAllBytes($iconPath)) -cne $embeddedIcon) {
    throw 'Terminal installation verification failed.'
}
Write-Host "Installed $target"
