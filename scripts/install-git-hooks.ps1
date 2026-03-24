$ErrorActionPreference = "Stop"

$root = git rev-parse --show-toplevel
Set-Location $root

git config core.hooksPath .githooks
Write-Host "Configured Git hooks path: .githooks"