# GuideLocal — Smoke Test sin modelos (Mock E2E) en Windows PowerShell
$ErrorActionPreference = "Stop"
$RootDir = Split-Path -Parent $PSScriptRoot

Write-Host "==> 1. Tests unitarios Backend (Go)..." -ForegroundColor Cyan
Push-Location "$RootDir\backend"
go test ./... -v
Write-Host "==> 2. Smoke Test E2E con fixture JPEG (Modo Mock)..." -ForegroundColor Cyan
go run ./cmd/smoke -mock=true
Pop-Location

Write-Host "==> 3. Tests unitarios Worker Percepcion (Python)..." -ForegroundColor Cyan
Push-Location "$RootDir\perception"
python -m unittest discover -s tests -v
Pop-Location

Write-Host "==> 4. Tests unitarios Frontend (Node/TS)..." -ForegroundColor Cyan
Push-Location "$RootDir\frontend"
npm test
Pop-Location
