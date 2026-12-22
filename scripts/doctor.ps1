# GuideLocal — Environment and Dependency Diagnostics (Windows PowerShell)
$ErrorActionPreference = "Continue"

Write-Host "====================================================" -ForegroundColor Cyan
Write-Host " GuideLocal — System inspection (Windows)" -ForegroundColor Cyan
Write-Host "====================================================" -ForegroundColor Cyan

Write-Host "`n[1/4] Checking NVIDIA GPU (nvidia-smi)..."
if (Get-Command nvidia-smi -ErrorAction SilentlyContinue) {
    nvidia-smi --query-gpu=name,memory.total,memory.free,driver_version --format=csv
} else {
    Write-Warning "nvidia-smi not found on PATH. Check NVIDIA driver installation."
}

Write-Host "`n[2/4] Checking development tools..."
foreach ($tool in @("go", "node", "npm", "python", "ollama")) {
    if (Get-Command $tool -ErrorAction SilentlyContinue) {
        $ver = & $tool --version 2>&1
        Write-Host "  [OK] $tool : $ver" -ForegroundColor Green
    } else {
        Write-Warning "  [MISSING] $tool is not on PATH"
    }
}

Write-Host "`n[3/4] Running Go backend diagnostics..."
Push-Location "$PSScriptRoot\..\backend"
go run ./cmd/doctor
Pop-Location
