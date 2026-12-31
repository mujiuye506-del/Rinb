#requires -Version 7.0
# Stdio check for offline machines without Python or an MCP desktop client.
$ErrorActionPreference = 'Stop'
$dir = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $dir $(if ($IsWindows) { 'rin-sh.exe' } else { 'rin-sh' })
$temp = [IO.Directory]::CreateTempSubdirectory('rin-mcp 中文-').FullName
$p = [Diagnostics.Process]::new()
$start = $p.StartInfo
$start.FileName = $exe
$start.UseShellExecute = $false
$start.RedirectStandardInput = $true
$start.RedirectStandardOutput = $true
$start.StandardInputEncoding = $start.StandardOutputEncoding = [Text.UTF8Encoding]::new($false)
foreach ($arg in 'mcp','--root',$temp) { $start.ArgumentList.Add($arg) }
function Send-Request($number, $method, $parameters) {
    $message = @{jsonrpc='2.0';method=$method;params=$parameters}
    if ($null -ne $number) { $message.id=$number }
    $p.StandardInput.WriteLine(($message | ConvertTo-Json -Depth 8 -Compress))
    $p.StandardInput.Flush()
    if ($null -eq $number) { return }
    do {
        $task = $p.StandardOutput.ReadLineAsync()
        if (!$task.Wait(12000) -or !$task.Result) { throw "No MCP reply to $method" }
        $reply = $task.Result | ConvertFrom-Json
    } while ($null -eq $reply.id)
    if ($reply.id -ne $number -or $reply.error) { throw "MCP error $($reply.error.message)" }
    $reply.result
}
$started = $false
try {
    $started = $p.Start()
    $hello = Send-Request 1 initialize @{protocolVersion='2025-06-18';capabilities=@{};clientInfo=@{name='smoke';version='1'}}
    Send-Request $null 'notifications/initialized' @{}
    $list = Send-Request 2 'tools/list' @{}
    if ($list.tools.Count -ne 1 -or $list.tools[0].name -ne 'bash') { throw 'Missing bash tool' }
    $result = Send-Request 3 'tools/call' @{name='bash';arguments=@{command='printf "铃-%s" "$LET_USE_BASH"; printf warn >&2; exit 9'}}
    $out = $result.structuredContent
    if (!$result.isError -or $out.exitCode -ne 9 -or $out.stdout -cne '铃-1' -or $out.stderr -cne 'warn') { throw "MCP result mismatch $out" }
    $outside = Send-Request 4 'tools/call' @{name='bash';arguments=@{command='pwd';cwd='..'}}
    if (!$outside.isError) { throw 'Unexpected cwd accepted' }
    $timeout = Send-Request 5 'tools/call' @{name='bash';arguments=@{command='sleep 10 & wait';timeout=1}}
    if (!$timeout.structuredContent.timedOut -or $timeout.structuredContent.exitCode -ne 124) { throw 'Timeout failed' }
    $clip = Send-Request 6 'tools/call' @{name='bash';arguments=@{command="printf '%1100000s' x"}}
    if (!$clip.structuredContent.truncated -or $clip.structuredContent.stdout.Length -ne 1048576) { throw 'Output cap failed' }
    $file = Join-Path $temp 'temporary.txt'
    [IO.File]::WriteAllText($file, 'original')
    $refusal = Send-Request 7 'tools/call' @{name='bash';arguments=@{command='rm temporary.txt'}}
    if (!$refusal.isError -or [IO.File]::ReadAllText($file) -cne 'original') { throw 'Unexpected deletion via MCP' }
    $work = @{id=8;jsonrpc='2.0';method='tools/call';params=@{name='bash';arguments=@{command='echo ready > ready; sleep 2; echo leaked > leaked'}}}
    $p.StandardInput.WriteLine(($work | ConvertTo-Json -Depth 8 -Compress))
    $p.StandardInput.Flush()
    $ready = Join-Path $temp 'ready'
    for ($i=0; $i -lt 100 -and !(Test-Path -LiteralPath $ready); $i++) { Start-Sleep -Milliseconds 50 }
    if (!(Test-Path -LiteralPath $ready)) { throw 'Cancellation probe failed to start' }
    Send-Request $null 'notifications/cancelled' @{requestId=8;reason='contract test'}
    Start-Sleep -Milliseconds 2500
    if ((Test-Path -LiteralPath (Join-Path $temp 'leaked')) -or $p.HasExited) { throw 'Cancellation failed' }
    $p.StandardInput.Close()
    if (!$p.WaitForExit(5000) -or $p.ExitCode -ne 0) { throw 'Server did not exit cleanly' }
    Write-Host "MCP $($hello.serverInfo.version) PASS (stdio, UTF-8, streams, exit, cwd, timeout, output cap, rm guard, cancel)"
} finally {
    if ($started -and !$p.HasExited) { $p.Kill($true); $p.WaitForExit() }
    $p.Dispose()
    [IO.Directory]::Delete($temp,$true)
}
