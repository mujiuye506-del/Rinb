#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$a = ConvertFrom-Json -InputObject $env:RINB_ARGS -NoEnumerate
$os = Get-CimInstance Win32_OperatingSystem
function Get-MemoryRow {
    param($Info)
    [pscustomobject]@{TotalMiB=[math]::Round($Info.TotalVisibleMemorySize/1024)
        UsedMiB=[math]::Round(($Info.TotalVisibleMemorySize-$Info.FreePhysicalMemory)/1024)
        AvailableMiB=[math]::Round($Info.FreePhysicalMemory/1024)}
}
if ($a.Count -gt 2) { throw 'Unexpected arguments' }
switch ($a[0]) {
    'free' {
        if ($a.Count -gt 1 -and $a[1] -notin '-h','--json') {throw 'free [-h|--json]'}
        $row = Get-MemoryRow $os
        if ($a -contains '--json') { $row | ConvertTo-Json -Compress } else { $row | Format-Table }
    }
    'uptime' {
        if ($a.Count -gt 1) {throw 'uptime'}
        'up {0:d\.hh\:mm\:ss}  boot {1:yyyy-MM-dd HH:mm:ss}' -f ((Get-Date)-$os.LastBootUpTime),$os.LastBootUpTime
    }
    'uname' {
        if ($a.Count -eq 1) { 'Windows' }
        elseif ($a[1] -eq '-a') { "$($os.Caption) $($os.Version) $([Runtime.InteropServices.RuntimeInformation]::OSArchitecture)" }
        else { throw 'uname [-a]' }
    }
    'top' {
        if ($a.Count -gt 1 -and $a[1] -ne '--once') { throw 'top [--once]' }
        $once = $a -contains '--once' -or [Console]::IsOutputRedirected -or [Console]::IsInputRedirected
        $timer = [Diagnostics.Stopwatch]::StartNew()
        $old = @{}
        $last = 0
        $cores = [Environment]::ProcessorCount
        while ($true) {
            $now = $timer.Elapsed.TotalSeconds
            $new = @{}
            $rows = foreach ($p in Get-Process) {
                if (!$p.Id -or $null -eq $p.CPU) {continue}
                $cpu = $p.CPU
                $new[$p.Id] = $cpu
                if ($old.ContainsKey($p.Id)) {
                    $pct = 100*($cpu-$old[$p.Id])/(($now-$last)*$cores)
                    [pscustomobject]@{PID=$p.Id; CPU=[math]::Round([math]::Clamp([double]$pct,0.0,100.0),1)
                        MiB=[math]::Round($p.WorkingSet64/1MB,1); Name=$p.ProcessName}
                }
            }
            if ($last -gt 0) {
                $mem = Get-MemoryRow (Get-CimInstance Win32_OperatingSystem)
                if (!$once) { [Console]::Clear() }
                "Rinb top  $(Get-Date -Format HH:mm:ss)  RAM $($mem.UsedMiB)/$($mem.TotalMiB) MiB  CPU % of machine  [Q] quit"
                $rows | Sort-Object CPU,MiB -Descending | Select-Object -First 12 | Format-Table -AutoSize | Out-Host
                if ($once) { break }
            }
            $last=$now
            $old=$new
            for ($i=0; $i -lt 10; $i++) {
                if (!$once -and [Console]::KeyAvailable -and [Console]::ReadKey($true).Key -eq 'Q') { return }
                Start-Sleep -Milliseconds 100
            }
        }
    }
    default {throw 'free | uptime | uname | top'}
}
