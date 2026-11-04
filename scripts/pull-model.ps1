# GuideLocal — Descarga local del modelo VLM en Ollama (Windows PowerShell)
param(
    [string]$Model = $env:OLLAMA_MODEL
)
if ([string]::IsNullOrWhiteSpace($Model)) {
    $Model = "qwen3-vl:4b"
}

Write-Host "Descargando modelo local en Ollama: $Model ..." -ForegroundColor Cyan
ollama pull $Model
ollama list
