#requires -Version 7.0
[CmdletBinding(SupportsShouldProcess)]
param([ValidateSet('Preview','Install','Remove')][string]$Action = 'Preview')
$ErrorActionPreference='Stop'
if (!$IsWindows) {throw 'Windows only'}
$dir = (Get-Item -LiteralPath (Split-Path -Parent $PSScriptRoot)).FullName
if ($dir -match '[;%"]' -or $dir.StartsWith('\\')) {throw 'Use a local directory without semicolons or percent signs'}
$exe = Join-Path $dir 'rinb.exe'
if ($Action -eq 'Install' -and !(Test-Path -LiteralPath $exe -PathType Leaf)) {throw 'Missing rinb.exe'}
$key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment',$Action -ne 'Preview')
try {
    $raw = [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames
    $old = $key.GetValue('Path',$null,$raw)
    $kind = if ($null -eq $old) {[Microsoft.Win32.RegistryValueKind]::ExpandString} else {$key.GetValueKind('Path')}
    if ($kind -notin 'String','ExpandString') {throw 'Unexpected PATH value type'}
    $parts = if ($old) { @($old.Split(';')) }
    $present = @($parts | Where-Object { $_ -and $_.TrimEnd('\') -eq $dir }).Count -gt 0
    if ($Action -eq 'Preview') { "User PATH  $dir  installed=$present";return }
    if ($Action -eq 'Install') {
        $existing = Get-Command rinb -ErrorAction SilentlyContinue
        if ($existing -and $existing.Source -ne $exe) {throw 'Another rinb command already exists'}
        $new = if ($present) { $old } elseif ($old) { "$old;$dir" } else { $dir }
    } else {
        if (!$present) { return }
        $new = ($parts | Where-Object { $_.TrimEnd('\') -ne $dir }) -join ';'
    }
    if ($new -cne $old) {
        if (!$PSCmdlet.ShouldProcess($dir,"$Action Rinb in user PATH")) {return}
        $backup = Join-Path $env:LOCALAPPDATA "Rinb\path-$([guid]::NewGuid()).json"
        [void][IO.Directory]::CreateDirectory((Split-Path $backup))
        @{path=$old;kind="$kind"} | ConvertTo-Json | Set-Content -LiteralPath $backup -Encoding utf8
        if ($key.GetValue('Path',$null,$raw) -cne $old) {throw 'PATH changed concurrently'}
        $key.SetValue('Path',$new,$kind)
        $verify = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment')
        try { if ($verify.GetValue('Path',$null,$raw) -cne $new) {throw "Check failed. Backup $backup"} } finally {$verify.Dispose()}
        Write-Host "Backup $backup"
        if (!('Rinb.EnvironmentChange' -as [type])) {
            Add-Type -Namespace Rinb -Name EnvironmentChange -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("user32.dll", CharSet=System.Runtime.InteropServices.CharSet.Unicode)]
public static extern System.IntPtr SendMessageTimeout(System.IntPtr h, uint m, System.IntPtr w, string s, uint f, uint t, out System.IntPtr result);
'@
        }
        $result=[IntPtr]::Zero
        [void][Rinb.EnvironmentChange]::SendMessageTimeout([IntPtr]65535,26,[IntPtr]::Zero,'Environment',2,1500,[ref]$result)
    }
    if (!$WhatIfPreference) {
        $current = $env:Path.Split(';')
        if ($Action -eq 'Install' -and $current -notcontains $dir) { $env:Path += ";$dir" }
        if ($Action -eq 'Remove') { $env:Path = ($current | Where-Object { $_ -ne $dir }) -join ';' }
    }
    Write-Host "$Action complete. Reopen other terminals to refresh PATH."
} finally { $key.Dispose() }
