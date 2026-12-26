param([string]$Go = "go")
$ErrorActionPreference = "Stop"
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    & $Go test ./...
    if ($LASTEXITCODE -ne 0) { throw "Tests failed" }
    & $Go build -trimpath -ldflags="-s -w" -o Mojian.exe .
    if ($LASTEXITCODE -ne 0) { throw "Build failed" }
} finally {
    Pop-Location
}
