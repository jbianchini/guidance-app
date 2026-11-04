# Benchmarks y Observabilidad Inicial (Hito 0 & Hito 1)

> **Nota de integridad (`SPEC.md`):** No se inventan métricas sobre hardware no presente. Se registran únicamente las mediciones reales ejecutadas durante la validación del Hito 0 e Hito 1.

## 1. Entorno auditado durante el Bootstrap
- **Máquina de desarrollo/prueba actual:** MacBook Pro (`darwin/arm64`), Apple M2 (8 núcleos CPU, GPU integrada 10 núcleos con Metal 4, 24 GB de memoria unificada), macOS 26.5.2. *(Corresponde al cliente/equipo secundario previsto en `SPEC.md` sección 3; el script `doctor.ps1` y `DetectGPU()` quedan listos para reportar `nvidia-smi` en el equipo Windows con Ryzen 7 + RTX 2060 12 GB).*
- **Herramientas detectadas:**
  - Go: `go1.26.5 darwin/arm64`
  - Node.js: `v26.8.2` / npm `11.19.1`
  - Python: `3.9.6` (`/usr/bin/python3`) y `3.14.7` (`/opt/homebrew/bin/python3`)
  - Ollama: `0.33.3` activo en `http://127.0.0.1:11434`
  - Modelos de visión presentes en Ollama local: `qwen2.5vl:3b` (3.2 GB), `qwen2.5vl:7b` (6.0 GB), `moondream:latest` (1.7 GB).
  - Modelo objetivo por defecto (`qwen3-vl:4b`): configurable vía `OLLAMA_MODEL` y automatizada su descarga en `scripts/pull-model.ps1` y `scripts/pull-model.sh`.

## 2. Mediciones reales registradas en Hito 1
| Prueba | Modelo | Imagen / Tamaño | Latencia Turno 1 (con carga) | Latencia Turno 2 (en memoria) | Persistencia en Disco | Resultado |
|---|---|---|---|---|---|---|
| Smoke Test E2E (Mock) | `qwen3-vl:4b (mock)` | `tests/fixtures/sample_board.jpg` (48.5 KB) | 12 ms | 12 ms | `false` (Solo RAM) | PASS |
| Prueba Real VLM Local (Ollama) | `qwen2.5vl:3b` | `tests/fixtures/sample_board.jpg` (48.5 KB) | 21,305 ms (incluye carga fría en GPU) | 7,058 ms (modelo tibio en VRAM/RAM) | `false` (Solo RAM) | PASS |

## 3. Pendientes de medición en Windows (RTX 2060 12 GB)
- Ejecutar `ollama pull qwen3-vl:4b` en la PC Windows con RTX 2060 12 GB.
- Medir latencia p50/p95 y consumo de VRAM reportado por `nvidia-smi` en 10 consultas consecutivas (`SPEC.md` 12.9).
