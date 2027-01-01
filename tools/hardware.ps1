# Compatibility entry point for direct PowerShell users and 0.4.x updaters.
# Rinb itself uses native Windows APIs and never executes this file.
param([ValidateSet('lscpu','lsusb','lspci')][string]$Command='lscpu')
& (Join-Path $PSScriptRoot '..\rinb.exe') $Command @args
exit $LASTEXITCODE
