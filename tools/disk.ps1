#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$a = ConvertFrom-Json -InputObject $env:RINB_ARGS -NoEnumerate
if ($a.Count -gt 2 -or ($a.Count -eq 2 -and $a[1] -notin '-h','--json')) { throw 'lsblk | df [-h | --json]' }
switch ($a[0]) {
    'lsblk' {
        $parts = Get-CimInstance Win32_DiskPartition
        $rows = foreach ($disk in Get-CimInstance Win32_DiskDrive) {
            [pscustomobject]@{Name="disk$($disk.Index)"; Type='disk'; GiB=[math]::Round($disk.Size/1GB,2); Details=$disk.Model}
            foreach ($p in $parts | Where-Object DiskIndex -eq $disk.Index | Sort-Object Index) {
                $mounts = @(Get-CimAssociatedInstance -InputObject $p -ResultClassName Win32_LogicalDisk)
                [pscustomobject]@{Name="  part$($p.Index)"; Type='part'; GiB=[math]::Round($p.Size/1GB,2); Details=($mounts.DeviceID -join ' ')}
            }
        }
    }
    'df' {
        $rows = foreach ($v in Get-CimInstance Win32_LogicalDisk | Where-Object Size) {
            [pscustomobject]@{Drive=$v.DeviceID; FS=$v.FileSystem; GiB=[math]::Round($v.Size/1GB,2)
                UsedGiB=[math]::Round(($v.Size-$v.FreeSpace)/1GB,2); FreeGiB=[math]::Round($v.FreeSpace/1GB,2)
                UsedPct=[math]::Round(100*(1-$v.FreeSpace/$v.Size),1)}
        }
    }
    default { throw 'lsblk | df' }
}
if ($a -contains '--json') { ConvertTo-Json -InputObject @($rows) -Compress }
else { $rows | Format-Table -AutoSize }
