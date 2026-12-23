# Start INDUSTRIX AI (builds the exe first if it does not exist)
Set-Location (Split-Path $PSScriptRoot -Parent)
if (-not (Test-Path "INDUSTRIX-AI.exe")) { & "$PSScriptRoot\build_exe.ps1" }
.\INDUSTRIX-AI.exe
