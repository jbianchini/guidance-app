# STATUS.md — Estado del Proyecto y Bitácora de Handoff entre Agentes

> **Instrucción para cualquier Agente que tome este repositorio:**
> 1. Leé este archivo (`STATUS.md`), `AGENTS.md` y `SPEC.md` **antes** de escribir código o instalar dependencias.
> 2. **Actualizá siempre este archivo** al cerrar una tarea o hito (marcando ítems completados, comandos verificados, decisiones tomadas y el nuevo «Punto de retoma»).

---

## 1. Punto de Retoma Actual (Handoff Snapshot)

- **Última actualización:** 2026-11-04
- **Estado general:** **Hito 0 y Hito 1 COMPLETADOS y verificados.**
- **Hito actual en espera de inicio:** **Hito 2 — Percepción ligera (OpenCV, YOLOX, SigLIP2)** + validación física en PC Windows con RTX 2060 12 GB.
- **Qué funciona hoy:**
  - Monorepo completo (`backend/` en Go, `perception/` en Python preparado, `frontend/` en React + TypeScript + Vite + bundle estático en `frontend/dist/`).
  - Persistencia SQLite (`modernc.org/sqlite`, sin CGO) para sesiones, pasos, observaciones, mensajes y corridas de modelo.
  - Ring buffer de capturas JPEG **estrictamente en memoria RAM** (`persisted_to_disk = false`).
  - Integración real y mock (`OLLAMA_MOCK=true`) con Ollama local, memoria operacional compacta, sugerencia de pasos sin auto-confirmación y bloqueo de cuadros en modo `paused`.
- **Qué debe hacer el próximo agente:**
  1. Correr `./scripts/smoke-test.sh` (o `.\scripts\smoke-test.ps1` en Windows) para confirmar que el entorno base está en verde.
  2. Si está en la PC Windows (Ryzen 7 + RTX 2060 12 GB): correr `.\scripts\doctor.ps1`, descargar `qwen3-vl:4b` con `.\scripts\pull-model.ps1` y ejecutar las 10 consultas consecutivas para completar la tabla de VRAM/p95 en `docs/benchmarks.md`.
  3. Si la tarea es iniciar el **Hito 2**: implementar detección de cambio de escena con OpenCV en `perception/app/providers/opencv.py`, luego YOLOX en `yolox.py` y finalmente SigLIP2 en `siglip2.py`, conectando el filtro de deduplicación en `backend/internal/orchestrator/orchestrator.go`.

---

## 2. Progreso por Hitos (`SPEC.md` Sección 9)

### Hito 0 — Bootstrap reproducible ✅ COMPLETADO
- [x] Estructura de monorepo (`backend/`, `perception/`, `frontend/`, `scripts/`, `docs/`, `tests/fixtures/`).
- [x] `README.md` con instrucciones para Windows PowerShell y macOS/Linux.
- [x] `.env.example` con variables documentadas y valores por defecto seguros (`127.0.0.1`).
- [x] Doctor de hardware y dependencias (`backend/cmd/doctor`, `scripts/doctor.ps1`, `scripts/doctor.sh`) con soporte para `nvidia-smi` (Windows/Linux) y fallback en macOS.
- [x] Health checks en `GET /api/health` y `GET /health` (worker Python).
- [x] Logs estructurados JSON (`log/slog` en Go y `log_json` en Python).
- [x] Suite de tests unitarios (Go, Python, Frontend TS) y smoke test E2E sin modelos (`OLLAMA_MOCK=true`).

### Hito 1 — MVP: Asistente visual conversacional ✅ COMPLETADO
- [x] UI web con vista previa de webcam (`getUserMedia`), captura manual y fallback para subir JPEG desde archivo (`frontend/src/components/WebcamPanel.tsx`).
- [x] Creación y edición de sesión con objetivo en lenguaje natural y selector de modo (`on_demand`, `assisted`, `paused`).
- [x] Botón «Analizar ahora» y chat contextual con indicador de estado (`En espera`, `Viendo cámara`, `Pensando con VLM local`, `Observación pausada`, `Atención requerida`).
- [x] Conexión del backend Go con Ollama local (`POST /api/chat`) enviando captura JPEG en base64 + memoria operacional compacta.
- [x] Respuesta estructurada diferenciando evidencia observada, hipótesis y sugerencia; extracción de `PASO_SUGERIDO`.
- [x] Confirmación humana obligatoria para marcar pasos como `confirmed` (`POST /api/sessions/{id}/steps/{step_id}/confirm`).
- [x] Bloqueo de recepción de frames (`409 Conflict`) cuando la sesión está en modo `paused`.
- [x] WebSocket en tiempo real (`GET /ws/sessions/{id}`) para eventos `status`, `observation`, `assistant_final` y `error`.
- [x] Prueba E2E automatizada con fixture JPEG (`tests/fixtures/sample_board.jpg`) tanto en modo Mock como contra un modelo VLM real en Ollama (`qwen2.5vl:3b`).

### Hito 2 — Percepción ligera ⏳ PENDIENTE (Próximo paso)
- [ ] Activar proveedor real OpenCV en `perception/app/providers/opencv.py` (cálculo de score de cambio de escena y calidad/blur en CPU).
- [ ] Filtrado y deduplicación de frames en `backend/internal/orchestrator` para no procesar ni almacenar escenas inmóviles repetidas.
- [ ] Integrar YOLOX-nano/s en `perception/app/providers/yolox.py` (ejecutado solo tras superar filtro de cambios de OpenCV).
- [ ] Integrar SigLIP2 en `perception/app/providers/siglip2.py` con catálogo de descripciones candidatas dependiente del objetivo de la sesión.
- [ ] Visualizar eventos de percepción ligera (`scene_changed`, `object_detected`, `semantic_match`) en la UI manteniendo el VLM solo a demanda.

### Hito 3 — Intervención proactiva controlada ⏳ PENDIENTE
- [ ] Motor de correlación entre eventos de percepción ligera, objetivo de sesión y paso actual en `backend/internal/policy`.
- [ ] Activación automática controlada del VLM en modo `assisted` respetando el cooldown de 45 s e interruptor «No me interrumpas».
- [ ] Registro de motivos de activación/descarte y medición de falsos positivos.

### Hito 4 — Conversación por voz ⏳ PENDIENTE
- [ ] Push-to-talk en navegador + endpoint `POST /transcribe` en el worker Python con `faster-whisper` / `whisper.cpp` offline.
- [ ] TTS local en español (sin bloquear el flujo textual si falla el audio).

### Hito 5 — Guías y conocimiento externo local ⏳ PENDIENTE
- [ ] Carga de manuales/guías locales (PDF/texto/markdown), extracción e indexación local para consulta previa a recomendaciones técnicas.

---

## 3. Estado de Pruebas de Aceptación E2E (`SPEC.md` Sección 12)

| # | Criterio de aceptación | Estado | Evidencia / Notas para el próximo agente |
|---|---|---|---|
| 1 | **Webcam:** autorizar, visualizar, capturar, detener y comprobar que al pausar no llegan frames | ✅ Verificado (código + test API) | `WebcamPanel.tsx` + `TestAPISmokeFlowWithoutRealModels` comprueba `409 Conflict` en modo `paused`. Falta prueba interactiva manual con cámara en Windows. |
| 2 | **Pregunta visual:** mostrar objeto/imagen y recibir respuesta fundamentada en la imagen | ✅ Verificado | Probado con `tests/fixtures/sample_board.jpg` contra Ollama VLM local (`cmd/smoke`). |
| 3 | **Memoria:** definir objetivo, hacer 2 preguntas seguidas y verificar que recuerda objetivo y turno previo | ✅ Verificado | `cmd/smoke` ejecuta 2 turnos consecutivos verificando memoria operacional compacta. |
| 4 | **Ambigüedad:** ante vista lejana/ambigua pedir otra toma o acercamiento sin adivinar pinout | ✅ Parcial (Prompt + Parser) | Regla en `BuildSystemPrompt()` y detección de `visual_uncertain` en `parseModelOutput` (`client_test.go`). Pendiente prueba con foto borrosa real en Hito 2. |
| 5 | **Sin conexión:** funcionar offline tras descargar dependencias y modelos | ✅ Verificado | Todo corre en `127.0.0.1`; tests corren en sandbox aislado sin red. |
| 6 | **Sin cámara:** feedback claro y subida de imagen JPEG de prueba | ✅ Verificado | Botón «📁 Subir JPEG / Fixture» en UI y soporte base64/multipart en backend. |
| 7 | **Sin Ollama/modelo:** UI no crashea y muestra error accionable con comando `ollama pull` | ✅ Verificado | Banner de advertencia en UI + mensaje accionable en `ollama/client.go` y `cmd/doctor`. |
| 8 | **Escena estática:** 2 minutos sin movimiento sin repetir VLM ni mensajes proactivos | ⏳ Pendiente Hito 2/3 | En Hito 1 el modo predeterminado es `on_demand` (0 llamadas espontáneas). Se validará con OpenCV en Hito 2/3. |
| 9 | **Recurso GPU:** 10 consultas consecutivas sin OOM en RTX 2060 12 GB; documentar VRAM/p95 | ⏳ Pendiente en PC Windows | El bootstrap se ejecutó en Mac M2; falta correr benchmark en la PC Windows con RTX 2060 12 GB y `qwen3-vl:4b`. |
| 10 | **Regresión automatizada:** unit tests Go, Python, Frontend y smoke test sin modelos | ✅ Verificado | `./scripts/smoke-test.sh` y `.\scripts\smoke-test.ps1` ejecutan las 4 suites en < 5 s. |

---

## 4. Decisiones Técnicas Tomadas (Registro para futuros agentes)

1. **SQLite sin CGO (`modernc.org/sqlite`):**
   - *Motivo:* En Windows muchos entornos no tienen MinGW/`gcc` configurado. Usar `modernc.org/sqlite` permite que `go build` y `go test` funcionen de inmediato en Windows, macOS y Linux sin dependencias C externas.
2. **Worker Python sin dependencias externas en Hito 0/1 (`http.server` stdlib):**
   - *Motivo:* `SPEC.md` y `First instructions.md` prohíben instalar YOLOX/SigLIP2/Whisper antes del Hito 2 y piden evitar frameworks innecesarios. En Hito 2 se puede mantener `ThreadingHTTPServer` o agregar `opencv-python-headless` directamente sobre los proveedores en `perception/app/providers/`.
3. **Doble entrega en Frontend (`frontend/src/` React+Vite + `frontend/dist/` bundle estático):**
   - *Motivo:* Permite tanto desarrollar con Vite HMR (`npm run dev` en `:5173`) como abrir directamente `http://127.0.0.1:8080` servido por el binario Go sin requerir un paso previo de `npm install` si se clona en una máquina sin internet. **Importante:** si modificás la UI en `frontend/src/`, actualizá también `frontend/dist/` (o ejecutá `npm run build`).
4. **Tests de API Go herméticos (`httptest.ResponseRecorder` y `RoundTripper`):**
   - *Motivo:* Permite que `go test ./...` pase incluso dentro de sandboxes de agentes que restringen la apertura de puertos TCP en loopback.

---

## 5. Bitácora de Sesiones de Agentes

| Fecha | Agente / Sesión | Hitos abordados | Resumen de trabajo y verificación |
|---|---|---|---|
| 2026-11-04 | Agente Inicial (Iteración 1) | Hito 0 y Hito 1 | Bootstrap completo del monorepo, backend Go con SQLite y ring buffer RAM, cliente Ollama + Mock, worker Python preparado, UI web con webcam y fixture, scripts Windows/POSIX, validación E2E con `sample_board.jpg` (mock y `qwen2.5vl:3b` real), creación de repo GitHub `jbianchini/guidance-app`. |
