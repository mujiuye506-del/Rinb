#requires -Version 7.0
# Cross-check installed extensions against Windows itself, without changing state.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$exe = Join-Path (Split-Path -Parent $PSScriptRoot) 'rin-sh.exe'
$installed = & $exe packages
if ($LASTEXITCODE) { throw 'packages failed' }
if ($installed -contains 'rin-service installed=true') {
    $reference = Get-Service -Name RpcSs
    $raw = & $exe service status rpcss --json
    if ($LASTEXITCODE) { throw 'Service query failed' }
    $rows = ConvertFrom-Json -InputObject $raw -NoEnumerate
    if ($rows.Count -ne 1 -or $rows[0].name -ne $reference.Name -or
        $rows[0].state -ne $reference.Status.ToString() -or $rows[0].displayName -ne $reference.DisplayName) {
        throw 'Service mismatch'
    }
    $found = & $exe -lc 'service search rpc --json'
    if ($LASTEXITCODE -or ($found | ConvertFrom-Json).name -notcontains 'RpcSs') { throw 'Bash service search failed' }
    & $exe service status __rin_no_such_service__ 2>$null
    if (!$LASTEXITCODE) { throw 'Expected absent service' }
    Write-Host "service matches Get-Service ($($reference.Status))"
}
if ($installed -contains 'rin-startup installed=true') {
    $raw = & $exe startup list --json
    if ($LASTEXITCODE) { throw 'Startup query failed' }
    $entries = ConvertFrom-Json -InputObject $raw -NoEnumerate
    if ($entries -isnot [array]) { throw 'Expected an array' }
    foreach ($item in $entries) {
        if (!$item.source -or !$item.name -or ($item.PSObject.Properties.Name -join ',') -ne 'source,name') {
            throw 'Unexpected startup fields'
        }
    }
    $run = Get-Item 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Run' -ErrorAction SilentlyContinue
    if ($run) {
        foreach ($name in $run.GetValueNames()) {
            if ($name -and ($entries | Where-Object source -eq 'machine:Run64').name -notcontains $name) {
                throw 'Missing machine Run entry'
            }
        }
    }
    $empty = & $exe -lc 'startup search __rin_no_such_entry__ --json'
    if ($LASTEXITCODE -or $empty -ne '[]') { throw 'Bash startup search failed' }
    Write-Host "startup inventory OK ($($entries.Count) entries)"
}
if ($installed -contains 'rin-admin installed=true') {
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    try {
        $principal = [Security.Principal.WindowsPrincipal]::new($identity)
        $isAdmin = $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
    } finally { $identity.Dispose() }
    $raw = & $exe -lc 'admin status --json'
    if ($LASTEXITCODE) { throw 'Bash admin status failed' }
    $status = $raw | ConvertFrom-Json
    if (($status.adminGroup -eq 'enabled') -ne $isAdmin) { throw 'WindowsPrincipal mismatch' }
    & $exe admin check 2>$null
    if (($LASTEXITCODE -eq 0) -ne ($isAdmin -and $status.elevated)) { throw 'admin check mismatch' }
    Write-Host "admin matches WindowsPrincipal ($($status.adminGroup))"
}
foreach ($tool in 'startup','service') {
    if ($installed -contains "rin-$tool installed=true") {
        'NO' | & $exe $tool open 2>$null
        if ($LASTEXITCODE -ne 1) { throw "$tool open accepted redirected input" }
    }
}
