# GuideLocal — Model-free smoke test (Mock E2E) in Windows PowerShell
$ErrorActionPreference = "Stop"
$RootDir = Split-Path -Parent $PSScriptRoot

Write-Host "==> 1. Backend unit tests (Go)..." -ForegroundColor Cyan
Push-Location "$RootDir\backend"
go test ./... -v
Write-Host "==> 2. E2E smoke test with a JPEG fixture (Mock mode)..." -ForegroundColor Cyan
go run ./cmd/smoke -mock=true
Pop-Location

Write-Host "==> 3. Perception worker unit tests (Python)..." -ForegroundColor Cyan
Push-Location "$RootDir\perception"
python -m unittest discover -s tests -v
Pop-Location

Write-Host "==> 4. Frontend unit tests (Node/TS)..." -ForegroundColor Cyan
Push-Location "$RootDir\frontend"
npm test
Pop-Location
