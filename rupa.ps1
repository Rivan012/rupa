$ErrorActionPreference = "Stop"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "Go belum terpasang atau tidak ada di PATH. Pasang Go 1.22+ terlebih dahulu (mis. winget install GoLang.Go)."
    exit 1
}

Push-Location $PSScriptRoot
try {
    & go run ./cmd/rupa @args
    exit $LASTEXITCODE
} finally {
    Pop-Location
}
