#requires -Version 7.0
param([Parameter(Mandatory)][string]$Zip)
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$oldLang = $env:RINB_LANG
$oldEncoding = [Console]::OutputEncoding
$temp = [IO.Directory]::CreateTempSubdirectory('rinb-verify-').FullName
try {
    [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
    Expand-Archive -LiteralPath $Zip -DestinationPath $temp
    $root = Join-Path $temp Rinb
    $exe = Join-Path $root rinb.exe
    $version = (& $exe --version).Split(' ')[1]
    $tools = @(Get-ChildItem -LiteralPath $root -Filter '*.exe')
    foreach ($tool in $tools) {
        $meta = $tool.VersionInfo
        if ($meta.ProductName -ne 'Rinb' -or $meta.ProductVersion -ne $version -or $meta.OriginalFilename -ne $tool.Name) {
            throw "Version resource mismatch on $tool"
        }
    }
    foreach ($lang in 'en','zh-CN','zh-TW','zh-HK') {
        $env:RINB_LANG = $lang
        $result = & $exe verify
        if ($LASTEXITCODE -or @($result -match 'Authenticode').Count -ne $tools.Count) {throw "verify $lang failed $result"}
        if ($lang -eq 'en' -and !($result -match 'Unsigned') -and !($result -match 'Trusted locally')) {throw "Missing signature status"}
        Write-Host "$lang $version $($tools.Count) EXE PASS"
    }
    $file = Join-Path $root dotfiles/env.sh
    Add-Content -LiteralPath $file -Value '# changed'
    $result = & $exe verify 2>&1
    if ($LASTEXITCODE -ne 1 -or !($result -match 'dotfiles/env.sh')) {throw 'Edit undetected'}
    Write-Host 'Modified file detected PASS'
} finally {
    $env:RINB_LANG = $oldLang
    [Console]::OutputEncoding = $oldEncoding
    Remove-Item -LiteralPath $temp -Recurse -Force
}
