#requires -Version 7.0
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$false
if (!$IsWindows) {throw 'Requires Windows'}
$exe=Join-Path $PSScriptRoot '..\rinb.exe'
$installed=& $exe packages
function Test-Rinb([string]$Command,[string]$Pattern) {
    $response=& $exe -lc $Command 2>&1
    if ($LASTEXITCODE -or ($response -join ' ') -notmatch $Pattern) {
        throw "$Command failed ($LASTEXITCODE) $response"
    }
    Write-Host "PASS $Command"
}
$prev=[Console]::OutputEncoding
try {
    [Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
    Test-Rinb 'which git' 'git'
    Test-Rinb 'path' '/usr/bin'
    Test-Rinb 'env | grep ^LET_USE_BASH=' 'LET_USE_BASH=1'
    Test-Rinb 'du -sh .' '\d'
    if ($installed -contains 'rin-disk installed=true') {
        Test-Rinb 'lsblk --json' 'disk\d+'
        Test-Rinb 'df -h' 'GiB'
    }
    if ($installed -contains 'rin-hardware installed=true') {
        Test-Rinb 'lscpu --json' 'NumberOfCores'
        Test-Rinb 'lsusb --json' '^\['
        Test-Rinb 'lspci --json' '^\['
    }
    if ($installed -contains 'rin-system installed=true') {
        Test-Rinb 'free -h' 'AvailableMiB'
        Test-Rinb 'uptime' 'boot'
        Test-Rinb 'uname -a' 'Windows'
        Test-Rinb 'top --once' 'PID'
    }
    if ($installed -contains 'rin-archive installed=true') {
        $temp=[IO.Directory]::CreateTempSubdirectory('rinb-').FullName
        try {
            [IO.File]::WriteAllText("$temp\中文 1.txt",'Rinb')
            foreach ($ext in 'zip','tar.gz') {
                & $exe -cwd $temp -lc "compress x.$ext '中文 1.txt' && extract x.$ext out-$ext"
                if ($LASTEXITCODE -or [IO.File]::ReadAllText("$temp\out-$ext\中文 1.txt") -cne 'Rinb') {
                    throw "Archive failed $ext"
                }
                Write-Host "PASS $ext"
            }
        } finally { [IO.Directory]::Delete($temp,$true) }
    }
    if ($installed -contains 'rin-desktop installed=true') {
        'NO' | & $exe clip show 2>$null
        if ($LASTEXITCODE -ne 1) {throw 'Unexpected noninteractive clipboard access'}
        Write-Host 'PASS clipboard noninteractive guard'
    }
} finally {[Console]::OutputEncoding=$prev}
