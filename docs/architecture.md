# GuideLocal — Arquitectura (Hito 0 & Hito 1)

## 1. Diagrama General

```mermaid
flowchart TD
    Browser["Navegador Web (React / Vite / UI Local)\nWebcam getUserMedia + Subida JPEG Fixture\nChat Contextual + Pasos + Pausa"]
    GoOrch["Backend Go (127.0.0.1:8080)\nOrquestador + Política + Ring Buffer RAM\nSQLite (modernc.org/sqlite sin CGO)"]
    Ollama["Ollama Local (127.0.0.1:11434)\nQwen3-VL 4B (configurable vía OLLAMA_MODEL)"]
    PyWorker["Worker Python Percepción (127.0.0.1:8001)\nServicio preparado para Hito 2/4\nStubs enchufables: OpenCV, YOLOX, SigLIP2, Whisper"]

    Browser <-->|"REST + WebSocket (localhost)"| GoOrch
    GoOrch -->|"POST /api/chat (JPEG base64 + memoria compacta)"| Ollama
    GoOrch -->|"GET /health, POST /analyze/frame"| PyWorker
```

## 2. Decisiones Clave Implementadas
1. **Privacidad de cuadros en RAM (`backend/internal/store/ringbuffer.go`):**
   - Las capturas JPEG recibidas en `POST /api/sessions/{id}/frames` se validan (cabecera `0xFFD8` y tamaño máximo `MAX_FRAME_BYTES`) y se guardan exclusivamente en un ring buffer en memoria RAM (`FRAME_BUFFER_SIZE=10` por sesión).
   - **Prohibido persistir frames automáticamente en disco o en SQLite.**
2. **Persistencia SQLite sin CGO (`backend/internal/store/sqlite.go`):**
   - Implementada con `modernc.org/sqlite` (Go puro) para que en Windows no requiera instalar `gcc`/MinGW.
   - Tablas: `sessions`, `task_steps`, `observations`, `conversation_messages`, `model_runs`.
3. **Política y Barreras (`backend/internal/policy/policy.go`):**
   - Límite de 1 inferencia VLM concurrente activa por sesión (`TryAcquireVLM` / `ReleaseVLM`).
   - En modo `paused`, el backend rechaza nuevos cuadros con `409 Conflict` (`ErrSessionPaused`).
   - Ningún paso sugerido por el asistente se marca como `confirmed` automáticamente; requiere acción explícita en `POST /api/sessions/{id}/steps/{step_id}/confirm`.
4. **Memoria Operacional Compacta (`backend/internal/ollama/client.go`):**
   - En cada consulta al VLM se envía: prompt de sistema (con reglas de diferenciación evidencia/hipótesis/sugerencia y mitigación de *prompt injection* visual), objetivo de la sesión, pasos actuales con estado de confirmación, resumen acotado de los últimos mensajes, pregunta del usuario y la captura JPEG más reciente en RAM.
