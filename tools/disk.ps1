# Compatibility entry point for direct PowerShell users and 0.4.x updaters.
# Rinb itself uses native Windows APIs and never executes this file.
param([ValidateSet('lsblk','df')][string]$Command='lsblk')
& (Join-Path $PSScriptRoot '..\rinb.exe') $Command @args
exit $LASTEXITCODE
