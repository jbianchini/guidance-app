# GuideLocal — Asistente Multimodal Local (Hito 0 & Hito 1)

> **Principio rector:** *No describir solamente lo que la cámara ve: comprender lo que la persona intenta hacer y ayudarla a lograrlo.*

**GuideLocal** es un asistente multimodal **100 % local** que observa por webcam (o mediante imágenes de referencia) una tarea práctica, conserva memoria del objetivo y los pasos de la sesión en SQLite, y consulta a un modelo de lenguaje visual (VLM) local vía **Ollama** únicamente cuando hace falta, **sin enviar imágenes ni datos a ninguna API cloud** y **sin persistir capturas en disco automáticamente**.

---

## Estado Actual de Implementación
> 📋 **Seguimiento detallado y handoff para agentes:** Ver [`STATUS.md`](./STATUS.md).

- **Hito 0 — Bootstrap reproducible:** Completado (monorepo Go + React/Vite + Worker Python, doctor de hardware/GPU/dependencias, `.env.example`, scripts nativos para Windows PowerShell y macOS/Linux, logs estructurados JSON, tests unitarios y smoke test).
- **Hito 1 — MVP: Asistente visual conversacional:** Completado (UI web con webcam `getUserMedia` y fallback de carga de archivo JPEG, creación de sesión con objetivo, modos `on_demand` / `assisted` / `paused`, botón «Analizar ahora», chat contextual con memoria operacional compacta, confirmación humana de pasos, persistencia SQLite sin frames en disco y conexión con Ollama).
- **Hito 2 — Percepción ligera:** Completado (detección de cambio de escena y calidad de imagen con OpenCV, filtrado y deduplicación de cuadros en escena estática sin llamadas repetitivas al VLM, ejecución condicional de YOLOX y SigLIP2, catálogo de descripciones candidatas según el objetivo y panel de eventos en tiempo real en la UI).
- **Hito 3, 4 y 5:** Pendientes por diseño (próximo paso: Hito 3 — motor de intervención proactiva controlada).

---

## 1. Inicio Rápido en Windows (Ryzen 7 + RTX 2060 12 GB)

No se requiere Docker ni WSL2.

### 1.1 Verificar hardware, GPU NVIDIA y dependencias
En PowerShell desde la raíz del proyecto:
```powershell
.\scripts\doctor.ps1
```
Detecta automáticamente la GPU NVIDIA mediante `nvidia-smi` (nombre, VRAM total/libre y driver), el estado de SQLite, el servicio local de Ollama y si el modelo configurado (`qwen3-vl:4b`) está instalado.

### 1.2 Descargar el modelo VLM local en Ollama (si no está instalado)
```powershell
.\scripts\pull-model.ps1
# O manualmente:
ollama pull qwen3-vl:4b
```
*(Si ya contás con otro modelo VLM local en Ollama, por ejemplo `qwen2.5vl:3b` o `qwen2.5vl:7b`, podés usar `$env:OLLAMA_MODEL="qwen2.5vl:3b"`).*

### 1.3 Ejecutar pruebas y Smoke Test sin modelos (Mock E2E)
```powershell
.\scripts\smoke-test.ps1
```

### 1.4 Iniciar GuideLocal
```powershell
.\scripts\dev.ps1
```
Esto inicia:
- **Worker Python de percepción (stub Hito 1):** `http://127.0.0.1:8001`
- **Backend Go + UI Web integrada:** `http://127.0.0.1:8080`

Abrí **`http://127.0.0.1:8080`** en tu navegador.
*(Opcional: para desarrollo frontend con Vite HMR en `:5173`, ejecutá `cd frontend && npm install && npm run dev`).*

---

## 2. Inicio Rápido en macOS / Linux

```bash
# 1. Doctor de entorno y hardware
./scripts/doctor.sh

# 2. Descargar modelo objetivo en Ollama (opcional si ya tenés un VLM local)
./scripts/pull-model.sh

# 3. Correr todos los tests unitarios + Smoke Test Mock E2E
./scripts/smoke-test.sh

# 4. Iniciar Worker Python (:8001) + Backend Go y UI (:8080)
./scripts/dev.sh
```

---

## 3. Estructura del Monorepo

```text
guidance-app/
  README.md                 # Esta guía
  SPEC.md                   # Especificación de producto y técnica (fuente de verdad)
  AGENTS.md                 # Reglas operativas, privacidad y arquitectura
  .env.example              # Variables de entorno configurables
  Makefile                  # Atajos para doctor, test, smoke y dev
  scripts/
    doctor.ps1 / doctor.sh          # Diagnóstico de OS, GPU (nvidia-smi / Metal), Ollama y SQLite
    pull-model.ps1 / pull-model.sh  # Descarga local de qwen3-vl:4b en Ollama
    smoke-test.ps1 / smoke-test.sh  # Suite completa de tests unitarios + smoke test E2E con mocks
    dev.ps1 / dev.sh                # Arranque conjunto de Worker Python y Backend Go
  backend/
    cmd/server/main.go      # Servidor HTTP + WebSocket (127.0.0.1:8080)
    cmd/doctor/main.go      # CLI de diagnóstico de hardware y dependencias
    cmd/smoke/main.go       # Ejecutor E2E con imagen fixture (soporta -mock=true y -mock=false)
    internal/
      api/                  # Endpoints REST, WebSocket y tests de API
      config/               # Carga de .env y variables de entorno
      doctor/               # Detección de GPU NVIDIA (nvidia-smi) / Apple Silicon y health checks
      ollama/               # Cliente Ollama local, prompt operacional seguro y modo Mock
      orchestrator/         # Coordinador de sesiones, ring buffer RAM, memoria y eventos
      perception/           # Cliente HTTP hacia el worker Python con timeouts
      policy/               # Concurrencia VLM (máx 1 por sesión), modo pausa y cooldown (45s)
      session/              # Tipos estrictos de dominio, modos, estados y eventos normalizados
      store/                # Persistencia SQLite (sin CGO) y ring buffer de frames solo en RAM
  perception/
    app/
      main.py               # Servidor HTTP interno (127.0.0.1:8001) sin dependencias pesadas en Hito 1
      pipeline.py           # Coordinador de análisis de cuadros
      providers/            # Módulos enchufables preparados: opencv.py, yolox.py, siglip2.py, whisper.py
    tests/test_worker.py    # Tests unitarios del worker Python
    requirements.txt        # Documentación de dependencias futuras para Hito 2 y Hito 4
  frontend/
    src/                    # Aplicación React + TypeScript + Vite (Webcam, Chat, Pasos, Telemetría)
    dist/                   # Bundle local listo para servir directamente desde el backend Go
  docs/
    First instructions.md   # Instrucciones iniciales del agente
    SPEC.md                 # Especificación completa
    architecture.md         # Diagrama y decisiones técnicas
    setup-windows.md        # Guía detallada para Windows
    benchmarks.md           # Registro de auditoría de hardware y tiempos medidos
  tests/fixtures/
    sample_board.jpg        # Imagen JPEG de prueba (esquemático de placa madre ATX + slots RAM/M.2)
```

---

## 4. Fallbacks e Incompatibilidades Registradas
- **Sin cámara web disponible o permisos denegados:** La interfaz muestra un aviso claro y permite subir cualquier imagen JPEG/PNG desde disco mediante el botón **«📁 Subir JPEG / Fixture»** (por ejemplo `tests/fixtures/sample_board.jpg`).
- **Sin `qwen3-vl:4b` descargado aún:** `/api/health`, el Doctor y la barra superior de la UI informan el comando exacto (`ollama pull qwen3-vl:4b`) y listan cualquier otro modelo de visión que ya esté instalado en Ollama (p. ej. `qwen2.5vl:3b`), permitiendo cambiar `OLLAMA_MODEL` sin bloqueo.
- **Sin Ollama o sin GPU (entorno CI / pruebas rápidas):** Definir `OLLAMA_MOCK=true` activa el adaptador determinista en `backend/internal/ollama` para validar todo el flujo extremo a extremo sin requerir modelos cargados.
- **SQLite en Windows sin compilador C:** Se eligió `modernc.org/sqlite` (Go puro) para evitar fallos de compilación por falta de `gcc`/MinGW en Windows.
