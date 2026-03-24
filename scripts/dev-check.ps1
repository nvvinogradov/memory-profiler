$ErrorActionPreference = "Stop"

$root = git rev-parse --show-toplevel
Set-Location $root

Write-Host "Running go test ./..."
go test ./...

Write-Host "Running golangci-lint run ./..."
golangci-lint run ./...

Write-Host "Running govulncheck ./..."
govulncheck ./...