#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$script = Join-Path $PSScriptRoot '../bootstrap/terminal.ps1'
$temp = [IO.Directory]::CreateTempSubdirectory('rin-中文 space-').FullName
try {
    $target = Join-Path $temp 'Microsoft/Windows Terminal/Fragments/Rinb/bash.json'
    $icon = [IO.Path]::ChangeExtension($target, 'png')
    $preview = & $script -FragmentRoot $temp | ConvertFrom-Json
    if ($preview.profiles.Count -ne 1 -or $preview.profiles[0].icon -cne $icon -or
        ((Test-Path -LiteralPath $target,$icon) -contains $true)) { throw 'Invalid preview' }
    & $script Install -FragmentRoot $temp -WhatIf
    if ((Test-Path -LiteralPath $target,$icon) -contains $true) { throw 'WhatIf wrote a file' }
    & $script Install -FragmentRoot $temp
    & $script Install -FragmentRoot $temp
    if ((Get-Content -Raw -LiteralPath $target | ConvertFrom-Json).profiles[0].commandline -notmatch '" shell$') {
        throw 'Invalid profile'
    }
    $png = [IO.File]::ReadAllBytes($icon)
    if ([BitConverter]::ToString($png,0,8) -ne '89-50-4E-47-0D-0A-1A-0A') { throw 'Invalid PNG' }
    $preview.profiles[0].PSObject.Properties.Remove('icon')
    [IO.File]::WriteAllText($target,(ConvertTo-Json -Depth 5 -InputObject $preview))
    [IO.File]::Delete($icon)
    & $script Install -FragmentRoot $temp
    if ((Get-Content -Raw -LiteralPath $target | ConvertFrom-Json).profiles[0].icon -cne $icon -or
        !(Test-Path -LiteralPath $icon)) { throw 'Legacy migration failed' }
    [IO.File]::WriteAllText($icon,'custom')
    foreach ($action in 'Install','Remove') {
        try { & $script $action -FragmentRoot $temp; throw 'Expected conflict' }
        catch { if ($_.Exception.Message -notlike 'Icon differs*') { throw } }
        if ([IO.File]::ReadAllText($icon) -cne 'custom' -or !(Test-Path -LiteralPath $target)) {
            throw 'Custom icon conflict changed files'
        }
    }
    [IO.File]::Delete($icon)
    & $script Install -FragmentRoot $temp
    if (!(Test-Path -LiteralPath $icon)) { throw 'Missing icon not restored' }
    $zsh = Join-Path $temp 'msys'
    [void][IO.Directory]::CreateDirectory((Join-Path $zsh 'usr/bin'))
    [IO.File]::WriteAllText((Join-Path $zsh 'usr/bin/zsh.exe'),'fixture')
    & $script Install -FragmentRoot $temp -ZshRoot $zsh
    $zshIcon = Join-Path (Split-Path $target) 'zsh.png'
    if (!(Test-Path -LiteralPath $zshIcon)) { throw 'Missing Zsh icon' }
    & $script Remove -FragmentRoot $temp -ZshRoot $zsh
    if ((Test-Path -LiteralPath $zshIcon) -or !(Test-Path -LiteralPath $icon)) { throw 'Icon collision' }
    & $script Remove -FragmentRoot $temp
    & $script Remove -FragmentRoot $temp
    if ((Test-Path -LiteralPath $target,$icon) -contains $true) { throw 'Stale fragment or icon' }
    [IO.File]::WriteAllText($target,'custom')
    foreach ($action in 'Install','Remove') {
        try { & $script $action -FragmentRoot $temp; throw 'Expected conflict' }
        catch { if ($_.Exception.Message -notlike 'Fragment differs*') { throw } }
        if ([IO.File]::ReadAllText($target) -cne 'custom') { throw 'Override detected' }
    }
    Write-Host 'Terminal tests passed'
} finally {
    [IO.Directory]::Delete($temp,$true)
}
