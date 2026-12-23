# Run the automated tests (requires Go; installs it via winget if missing)
Set-Location (Split-Path $PSScriptRoot -Parent)
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    winget install --id GoLang.Go -e --accept-source-agreements --accept-package-agreements
    $env:Path = [System.Environment]::GetEnvironmentVariable("Path","Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path","User")
}
go vet ./...
go test ./... -v
