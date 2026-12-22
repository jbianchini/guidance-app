#!/usr/bin/env bash
set -euo pipefail

MODEL="${OLLAMA_MODEL:-qwen3-vl:4b}"
echo "Downloading local Ollama model: ${MODEL} ..."
ollama pull "${MODEL}"
ollama list
