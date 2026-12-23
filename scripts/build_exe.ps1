# INDUSTRIX AI - automatic setup + build script (Windows 11 / PowerShell)
# Installs Go via winget if missing, downloads nothing else (zero dependencies),
# builds INDUSTRIX-AI.exe, and optionally starts it.
param([switch]$Run)
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot -Parent)

function Test-Go { return [bool](Get-Command go -ErrorAction SilentlyContinue) }

if (-not (Test-Go)) {
    Write-Host "Go not found. Installing Go automatically via winget..." -ForegroundColor Cyan
    winget install --id GoLang.Go -e --accept-source-agreements --accept-package-agreements
    $env:Path = [System.Environment]::GetEnvironmentVariable("Path","Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path","User")
}
if (-not (Test-Go)) {
    Write-Host "Go was installed but is not on PATH yet. Close this window, reopen PowerShell, and run this script again." -ForegroundColor Yellow
    exit 1
}
Write-Host "Using $(go version)" -ForegroundColor Green
Write-Host "Building INDUSTRIX-AI.exe (single self-contained file, no other dependencies)..." -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w" -o INDUSTRIX-AI.exe .
if (Test-Path "INDUSTRIX-AI.exe") {
    Write-Host "Done: INDUSTRIX-AI.exe created. Double-click it (or START-INDUSTRIX-AI.bat) to run." -ForegroundColor Green
    if ($Run) { .\INDUSTRIX-AI.exe }
} else {
    Write-Host "Build failed." -ForegroundColor Red; exit 1
}
