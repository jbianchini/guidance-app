# GuideLocal — Iniciar todos los servicios locales en Windows PowerShell
$ErrorActionPreference = "Stop"
$RootDir = Split-Path -Parent $PSScriptRoot

Write-Host "Iniciando GuideLocal en localhost..." -ForegroundColor Cyan

# 1. Iniciar Worker Python de percepcion (127.0.0.1:8001)
$PythonJob = Start-Process -FilePath "python" -ArgumentList "-m", "app.main" -WorkingDirectory "$RootDir\perception" -PassThru -NoNewWindow
Write-Host "  -> Worker Python iniciado (PID $($PythonJob.Id)) en http://127.0.0.1:8001"

# 2. Iniciar Backend Go (127.0.0.1:8080)
Write-Host "  -> Iniciando Backend Go en http://127.0.0.1:8080 (UI estatica incluida y API lista para Vite en :5173)..."
try {
    Push-Location "$RootDir\backend"
    go run ./cmd/server
} finally {
    Pop-Location
    if ($PythonJob -and !$PythonJob.HasExited) {
        Stop-Process -Id $PythonJob.Id -Force -ErrorAction SilentlyContinue
    }
}
