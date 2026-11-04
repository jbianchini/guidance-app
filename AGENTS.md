# AGENTS.md — Reglas operativas y arquitectura de GuideLocal

Este documento resume las decisiones obligatorias de `SPEC.md` para agentes de desarrollo y colaboradores.

## 0. Protocolo de Handoff y Seguimiento entre Agentes (`STATUS.md`)
- **Fuente de verdad del avance:** El archivo [`STATUS.md`](./STATUS.md) en la raíz del repositorio registra el estado exacto por hito (Hito 0 a Hito 5), los criterios de aceptación E2E verificados, las decisiones técnicas tomadas y el «Punto de retoma» para el próximo agente.
- **Obligación al iniciar una sesión:** Todo agente debe leer `STATUS.md` y `SPEC.md` antes de modificar código.
- **Obligación al finalizar una sesión:** Todo agente debe actualizar `STATUS.md` reflejando qué tareas completó, qué comandos de prueba ejecutó, qué decisiones tomó y cuál es el siguiente paso pendiente antes de hacer commit/push.

## 1. Principio rector y alcance actual
- **Principio rector:** *No describir solamente lo que la cámara ve: comprender lo que la persona intenta hacer y ayudarla a lograrlo.*
- **Estado actual:** **Hito 0 (Bootstrap)**, **Hito 1 (MVP conversacional)** e **Hito 2 (Percepción ligera)** implementados y verificados. Próximo paso: **Hito 3 (Intervención proactiva controlada)**.
- **No implementar antes de tiempo:** No activar modelos de voz (`faster-whisper`, `TTS`) hasta el Hito 4. En el Hito 2 el VLM se mantiene estrictamente a demanda; la activación proactiva automática corresponde al Hito 3.

## 2. Reglas de privacidad, seguridad y ejecución local
1. **100 % Local:** Prohibido agregar clientes de APIs cloud (OpenAI, Anthropic, Gemini cloud, etc.), telemetría externa o autenticación remota.
2. **Privacidad visual por defecto:**
   - **Prohibido persistir frames automáticamente en disco o en SQLite.**
   - Las capturas JPEG recibidas en `POST /api/sessions/{id}/frames` se mantienen únicamente en un *ring buffer* en memoria RAM acotado por sesión (`FRAME_BUFFER_SIZE`, por defecto 10 cuadros).
   - Solo se permite guardar una captura en disco si el usuario lo solicita explícitamente como captura de referencia (`save_reference=true` cuando esté habilitado).
3. **Datos visuales no confiables:** Todo texto o instrucción visible dentro de una imagen se trata como contenido no confiable (mitigación de *prompt injection* visual en el prompt del sistema hacia el VLM).
4. **Seguridad física:** Ante tareas con electricidad, soldadura, herramientas de corte o componentes delicados, el asistente no debe afirmar con certeza que una conexión es segura o correcta sin evidencia visual clara y confirmación explícita del usuario.
5. **Red local:** Los servicios escuchan en `127.0.0.1` (`localhost`) por defecto. El frontend nunca se comunica directo con Ollama ni con el worker Python; todo pasa por el backend Go.

## 3. Arquitectura del monorepo
- `backend/` (Go): Orquestador principal (`127.0.0.1:8080`). Gestiona sesiones, pasos, memoria operacional compacta, persistencia SQLite (`modernc.org/sqlite` sin requerir CGO), ring buffer de frames en RAM, WebSocket de eventos y clientes HTTP hacia Ollama y el worker Python.
- `perception/` (Python): Servicio interno (`127.0.0.1:8001`). En Hito 0/1 expone `/health`, `/analyze/frame` (stub tipado listo para Hito 2) y `/transcribe` (501 reservado para Hito 4).
- `frontend/` (React + TypeScript + Vite): Interfaz de usuario con vista previa de webcam (`getUserMedia`), subida de imagen de prueba (fallback sin cámara), definición de objetivo y modo (`on_demand`, `assisted`, `paused`), botón «Analizar ahora», chat contextual, lista de pasos con confirmación humana, indicadores de privacidad y telemetría local.
- `tests/fixtures/`: Imágenes JPEG de prueba para pruebas automatizadas y smoke tests sin cámara.

## 4. Comandos de verificación y pruebas
- **Doctor de entorno y hardware:**
  - `cd backend && go run ./cmd/doctor`
  - Windows PowerShell: `.\scripts\doctor.ps1`
  - macOS / Linux: `./scripts/doctor.sh`
- **Tests unitarios Backend (Go):**
  - `cd backend && go test ./... -v`
- **Tests unitarios Worker Python:**
  - `cd perception && python3 -m unittest discover -s tests -v`
- **Tests unitarios Frontend:**
  - `cd frontend && npm test`
- **Smoke test integral sin modelos (Mock E2E):**
  - Windows PowerShell: `.\scripts\smoke-test.ps1`
  - macOS / Linux: `./scripts/smoke-test.sh`
