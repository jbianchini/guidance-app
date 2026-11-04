#!/usr/bin/env bash
set -euo pipefail

MODEL="${OLLAMA_MODEL:-qwen3-vl:4b}"
echo "Descargando modelo local en Ollama: ${MODEL} ..."
ollama pull "${MODEL}"
ollama list
