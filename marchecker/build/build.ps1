param(
    [string]$LicensePublicKey = "",
    [string]$LicenseServerURL = "",
    [string]$PurchaseURL = ""
)

$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $PSScriptRoot
Push-Location $Root

Write-Host "==> 1/3 Building frontend (React + TypeScript + Tailwind)..." -ForegroundColor Cyan
npm --prefix frontend run build
if ($LASTEXITCODE -ne 0) { throw "Frontend build failed" }

Write-Host "==> 2/3 Running Go tests..." -ForegroundColor Cyan
go test ./...
if ($LASTEXITCODE -ne 0) { throw "Go tests failed" }

Write-Host "==> 3/3 Building Windows desktop executable (CGO_ENABLED=0)..." -ForegroundColor Cyan
New-Item -ItemType Directory -Force -Path "build\bin" | Out-Null

$ldflags = "-s -w -H windowsgui"
if ($LicensePublicKey -ne "") {
    $ldflags += " -X marchecker/internal/license.DefaultPublicKeyB64=$LicensePublicKey"
}
if ($LicenseServerURL -ne "") {
    $ldflags += " -X marchecker/internal/license.DefaultServerURL=$LicenseServerURL"
}
if ($PurchaseURL -ne "") {
    $ldflags += " -X marchecker/internal/license.DefaultPurchaseURL=$PurchaseURL"
}

$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -tags "desktop,production" -trimpath -ldflags $ldflags -o "build\bin\marchecker.exe" ./cmd/app
if ($LASTEXITCODE -ne 0) { throw "Windows build failed" }

Write-Host "Done: $Root\build\bin\marchecker.exe" -ForegroundColor Green
Pop-Location
