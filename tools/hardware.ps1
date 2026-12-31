#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$a = ConvertFrom-Json -InputObject $env:RINB_ARGS -NoEnumerate
if ($a.Count -gt 2 -or ($a.Count -eq 2 -and $a[1] -ne '--json')) { throw 'lscpu | lsusb | lspci [--json]' }
if ($a[0] -eq 'lscpu') {
    $rows = Get-CimInstance Win32_Processor | Select-Object Name,NumberOfCores,NumberOfLogicalProcessors,MaxClockSpeed,AddressWidth
} elseif ($a[0] -in 'lsusb','lspci') {
    $bus = $a[0].Substring(2).ToUpperInvariant()
    $rows = Get-CimInstance Win32_PnPEntity | Where-Object { $_.Present -and $_.DeviceID.StartsWith("$bus\") } |
        Select-Object @{n='Bus';e={$bus}},PNPClass,Name,Status | Sort-Object Name
} else { throw 'lscpu | lsusb | lspci' }
if ($a -contains '--json') { ConvertTo-Json -InputObject @($rows) -Compress }
elseif (!$rows) { Write-Host "No $bus devices" }
elseif ($a[0] -eq 'lscpu') { $rows | Format-List }
else { $rows | Format-Table -AutoSize }
