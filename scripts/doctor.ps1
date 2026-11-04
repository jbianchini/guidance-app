# GuideLocal — Doctor de Entorno y Dependencias (Windows PowerShell)
$ErrorActionPreference = "Continue"

Write-Host "====================================================" -ForegroundColor Cyan
Write-Host " GuideLocal — Inspeccion de Sistema (Windows)" -ForegroundColor Cyan
Write-Host "====================================================" -ForegroundColor Cyan

Write-Host "`n[1/4] Verificando GPU NVIDIA (nvidia-smi)..."
if (Get-Command nvidia-smi -ErrorAction SilentlyContinue) {
    nvidia-smi --query-gpu=name,memory.total,memory.free,driver_version --format=csv
} else {
    Write-Warning "nvidia-smi no encontrado en PATH. Verifica la instalacion de drivers NVIDIA."
}

Write-Host "`n[2/4] Verificando herramientas de desarrollo..."
foreach ($tool in @("go", "node", "npm", "python", "ollama")) {
    if (Get-Command $tool -ErrorAction SilentlyContinue) {
        $ver = & $tool --version 2>&1
        Write-Host "  [OK] $tool : $ver" -ForegroundColor Green
    } else {
        Write-Warning "  [FALTA] $tool no esta en PATH"
    }
}

Write-Host "`n[3/4] Ejecutando Doctor del Backend Go..."
Push-Location "$PSScriptRoot\..\backend"
go run ./cmd/doctor
Pop-Location
