# GuideLocal — Download the local Ollama VLM (Windows PowerShell)
param(
    [string]$Model = $env:OLLAMA_MODEL
)
if ([string]::IsNullOrWhiteSpace($Model)) {
    $Model = "qwen3-vl:4b"
}

Write-Host "Downloading local Ollama model: $Model ..." -ForegroundColor Cyan
ollama pull $Model
ollama list
