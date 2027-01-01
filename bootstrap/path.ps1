#requires -Version 5.1
[CmdletBinding(SupportsShouldProcess)]
param([ValidateSet('Preview','Install','Remove')][string]$Action = 'Preview')
$ErrorActionPreference = 'Stop'
$dir = (Get-Item -LiteralPath (Split-Path -Parent $PSScriptRoot)).FullName
$exe = Join-Path $dir 'rinb.exe'
if ($Action -eq 'Preview') { & $exe path status; return }
if (!$PSCmdlet.ShouldProcess($dir,"$Action Rinb in user PATH")) { return }
& $exe path $Action.ToLowerInvariant()
if ($LASTEXITCODE) { throw "PATH operation failed ($LASTEXITCODE)" }
$current = $env:Path.Split(';')
if ($Action -eq 'Install' -and $current -notcontains $dir) { $env:Path += ";$dir" }
if ($Action -eq 'Remove') { $env:Path = ($current | Where-Object { $_ -ne $dir }) -join ';' }
