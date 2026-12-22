# GuideLocal — Start all local services in Windows PowerShell
$ErrorActionPreference = "Stop"
$RootDir = Split-Path -Parent $PSScriptRoot

Write-Host "Starting GuideLocal on localhost..." -ForegroundColor Cyan

# 1. Start the Python perception worker (127.0.0.1:8001)
$PythonJob = Start-Process -FilePath "python" -ArgumentList "-m", "app.main" -WorkingDirectory "$RootDir\perception" -PassThru -NoNewWindow
Write-Host "  -> Python worker started (PID $($PythonJob.Id)) at http://127.0.0.1:8001"

# 2. Start the Go backend (127.0.0.1:8080)
Write-Host "  -> Starting the Go backend at http://127.0.0.1:8080 (static UI included and API ready for Vite on :5173)..."
try {
    Push-Location "$RootDir\backend"
    go run ./cmd/server
} finally {
    Pop-Location
    if ($PythonJob -and !$PythonJob.HasExited) {
        Stop-Process -Id $PythonJob.Id -Force -ErrorAction SilentlyContinue
    }
}
