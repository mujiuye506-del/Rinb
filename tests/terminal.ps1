#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$script = Join-Path $PSScriptRoot '../bootstrap/terminal.ps1'
$temp = [IO.Directory]::CreateTempSubdirectory('rin-中文 space-').FullName
try {
    $target = Join-Path $temp 'Microsoft/Windows Terminal/Fragments/let-use-bash/bash.json'
    $preview = & $script -FragmentRoot $temp | ConvertFrom-Json
    if ($preview.profiles.Count -ne 1 -or (Test-Path -LiteralPath $target)) { throw 'Preview wrote a file' }
    & $script Install -FragmentRoot $temp -WhatIf
    if (Test-Path -LiteralPath $target) { throw 'WhatIf wrote a file' }
    & $script Install -FragmentRoot $temp
    & $script Install -FragmentRoot $temp
    if ((Get-Content -Raw -LiteralPath $target | ConvertFrom-Json).profiles[0].commandline -notmatch '" shell$') {
        throw 'Invalid profile'
    }
    & $script Remove -FragmentRoot $temp
    & $script Remove -FragmentRoot $temp
    if (Test-Path -LiteralPath $target) { throw 'Stale fragment' }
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
