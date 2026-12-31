#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$dir = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $dir $(if ($IsWindows) { 'rin-sh.exe' } else { 'rin-sh' })
$temp = [IO.Directory]::CreateTempSubdirectory('rin-中文 & space-').FullName
$oldEncoding = [Console]::OutputEncoding
try {
    [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
    [IO.File]::WriteAllText((Join-Path $temp '中文.md'), 'ok')
    if ($IsWindows -and $env:RIN_GIT_ROOT) {
        $prefix = if (Test-Path -LiteralPath (Join-Path $env:RIN_GIT_ROOT 'ucrt64/bin/git.exe')) { 'ucrt64' } else { 'mingw64' }
        $expected = Join-Path $env:RIN_GIT_ROOT "$prefix/bin/git.exe"
        $runtime = & $exe -lc 'echo "$MSYSTEM"; cygpath -aw "$(type -P git.exe)"; git --version'
        if ($LASTEXITCODE -or $runtime.Count -ne 3 -or $runtime[0] -cne $prefix.ToUpperInvariant() -or $runtime[1] -ne $expected) {
            throw "Git runtime mismatch: $runtime, expected $expected"
        }
        Write-Host ($runtime -join ' | ')
    }
    $probe = & $exe -cwd $temp -lc 'printf "%s\n" "$LET_USE_BASH" "$1"; find . -name "*.md" | grep 中文; exit 19' 'a "quoted" $x'
    if ($LASTEXITCODE -ne 19 -or ($probe -join '|') -cne '1|a "quoted" $x|./中文.md') {
        throw "PowerShell to Bash failed ($LASTEXITCODE) $probe"
    }
    $output = 'hello' | & $exe -lc 'tr -d "\r" | grep hello'
    if ($LASTEXITCODE -or $output -cne 'hello') { throw 'stdin failed' }
    & $exe -cwd $temp -timeout 500ms -lc 'sleep 2; touch orphan' 2>$null
    if ($LASTEXITCODE -ne 124) { throw 'Timeout failed' }
    Start-Sleep -Milliseconds 2300
    if (Test-Path -LiteralPath (Join-Path $temp 'orphan')) { throw 'Surviving subprocess' }
    $packages = & $exe packages
    if ($packages -notcontains 'rin-files installed=true') { throw 'Missing base package' }
    $folder = Join-Path $temp '测试 files'
    $file = Join-Path $folder 'note.txt'
    & $exe mkdir -p $folder
    if ($LASTEXITCODE -or !(Test-Path -LiteralPath $folder -PathType Container)) { throw 'mkdir failed' }
    & $exe touch $file
    if ($LASTEXITCODE -or !(Test-Path -LiteralPath $file -PathType Leaf)) { throw 'touch failed' }
    $check = & $exe -cwd $folder -lc 'rm --dry-run note.txt'
    if ($LASTEXITCODE -or $check -notmatch 'note.txt') { throw 'Missing Bash rm preview' }
    'YES' | & $exe rm $file 2>$null
    if (!$LASTEXITCODE -or !(Test-Path -LiteralPath $file)) { throw 'rm accepted piped approval' }
    if ($IsWindows -and $packages -contains 'rin-proc installed=true') {
        & $exe pkill --dry-run --pid $PID
        if ($LASTEXITCODE) { throw 'Cannot find test shell PID' }
        & $exe why $file
        if ($LASTEXITCODE) { throw 'File inspection failed' }
    }
    if ($IsWindows) { & (Join-Path $PSScriptRoot 'management.ps1') }
    & (Join-Path $PSScriptRoot 'terminal.ps1')
    Write-Host 'PowerShell -> Bash smoke checks passed'
} finally {
    [Console]::OutputEncoding = $oldEncoding
    [IO.Directory]::Delete($temp,$true)
}
