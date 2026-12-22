# STATUS.md — Estado del Proyecto y Bitácora de Handoff entre Agentes

> **Instrucción para cualquier Agente que tome este repositorio:**
> 1. Leé este archivo (`STATUS.md`), `AGENTS.md` y `SPEC.md` **antes** de escribir código o instalar dependencias.
> 2. **Actualizá siempre este archivo** al cerrar una tarea o hito (marcando ítems completados, comandos verificados, decisiones tomadas y el nuevo «Punto de retoma»).

---

## Punto de retoma actual

Preparación del repositorio público: README, AGENTS, configuración de ejemplo y guías actualizados. Se agregaron CONTRIBUTING y SECURITY; los documentos antiguos de iOS están señalados como históricos. Se generalizaron los nombres del servidor y las direcciones de red en la documentación actual. El historial Git conserva las referencias originales; no se reescribió.

El árbol de trabajo contiene cambios previos de Observación descriptiva en Go y Swift que todavía no están en `main` de GitHub. No confundir los tests locales con un despliegue: falta revisar y publicar ese incremento, desplegarlo y ejecutar la aceptación con iPhone y modelo real. La base funcional publicada antes de esta preparación es `7df2934` (continuidad de captura durante chat). El último cambio de operación registrado en esta conversación dejó GuideLocal, Perception, Caddy y Ollama detenidos y su inicio automático deshabilitado; SSH quedó activo. No se consultó el estado actual de la PC durante esta preparación.

Verificación de esta preparación: `go test ./...`, `go run ./cmd/smoke -mock=true`, cuatro tests de Python y cuatro de frontend pasaron. `git diff --check` y los enlaces relativos a archivos se verificaron. Una búsqueda por patrones sobre 204 blobs históricos de Git no encontró claves privadas, tokens GitHub, claves AWS ni los patrones de API buscados; tampoco archivos `.env`, bases `.db` o perfiles de firma versionados. Es una revisión acotada, no una garantía de ausencia de secretos. Se comprobó que `.env.example` sigue versionable y el proyecto Xcode generado, configuración privada y claves quedan ignorados.

Decisión del titular: publicar el repositorio sin agregar un aviso de derechos reservados ni elegir una licencia en esta entrega. Esta entrega prepara la documentación y configuración para publicación; no incluye los cambios de código pendientes de Observación ni altera el comportamiento de la app. La aceptación funcional sigue en [SPEC.md](SPEC.md#7-aceptación-para-el-siguiente-incremento).

Los registros de hitos y aceptación que siguen corresponden a la propuesta inicial y al desarrollo del cliente web.

## 2. Progreso histórico por hitos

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

### Hito 2 — Percepción ligera ✅ COMPLETADO
- [x] Proveedor de cambio de escena y calidad de imagen (`OpenCVProvider` en `perception/app/providers/opencv.py` con soporte `cv2` y fallback perceptual en CPU).
- [x] Filtrado y deduplicación de frames estáticos en `backend/internal/orchestrator/orchestrator.go` y `perception/app/pipeline.py` (`static_frames_skipped`), evitando almacenar o procesar escenas inmóviles repetidas.
- [x] Proveedor `YOLOXProvider` (`perception/app/providers/yolox.py`) invocado únicamente cuando `scene_changed == True`.
- [x] Proveedor `SigLIP2Provider` (`perception/app/providers/siglip2.py`) + interfaz `EmbeddingAdapter` (`CLIPAdapter` en espera) + catálogo dinámico de descripciones candidatas dependiente del objetivo y paso activo (`backend/internal/perception/catalog.go`).
- [x] Persistencia y visualización en tiempo real de eventos normalizados (`scene_changed`, `object_detected`, `semantic_match`, `visual_uncertain`) en `EventsPanel.tsx` manteniendo el VLM exclusivamente a demanda.

### Hito 3 — Intervención proactiva controlada ⏳ PENDIENTE (Próximo paso)
- [ ] Motor de correlación entre eventos de percepción ligera, objetivo de sesión y paso actual en `backend/internal/policy`.
- [ ] Activación automática controlada del VLM en modo `assisted` respetando el cooldown de 45 s e interruptor «No me interrumpas».
- [ ] Registro de motivos de activación/descarte y medición de falsos positivos.

### Hito 4 — Conversación por voz ⏳ PENDIENTE
- [ ] Push-to-talk en navegador + endpoint `POST /transcribe` en el worker Python con `faster-whisper` / `whisper.cpp` offline.
- [ ] TTS local en español (sin bloquear el flujo textual si falla el audio).

### Hito 5 — Guías y conocimiento externo local ⏳ PENDIENTE
- [ ] Carga de manuales/guías locales (PDF/texto/markdown), extracción e indexación local para consulta previa a recomendaciones técnicas.

---

## 3. Pruebas históricas de aceptación E2E

| # | Criterio de aceptación | Estado | Evidencia / Notas para el próximo agente |
|---|---|---|---|
| 1 | **Webcam:** autorizar, visualizar, capturar, detener y comprobar que al pausar no llegan frames | ✅ Verificado (código + test API) | `WebcamPanel.tsx` + `TestAPISmokeFlowWithoutRealModels` comprueba `409 Conflict` en modo `paused`. |
| 2 | **Pregunta visual:** mostrar objeto/imagen y recibir respuesta fundamentada en la imagen | ✅ Verificado | Probado con `tests/fixtures/sample_board.jpg` contra Ollama VLM local (`cmd/smoke`). |
| 3 | **Memoria:** definir objetivo, hacer 2 preguntas seguidas y verificar que recuerda objetivo y turno previo | ✅ Verificado | `cmd/smoke` ejecuta 2 turnos consecutivos verificando memoria operacional compacta + observaciones recientes. |
| 4 | **Ambigüedad:** ante vista lejana/ambigua pedir otra toma o acercamiento sin adivinar pinout | ✅ Verificado | Regla en `BuildSystemPrompt()`, detección de `visual_uncertain` en `parseModelOutput` y chequeo de calidad `quality_ok` en `opencv.py`. |
| 5 | **Sin conexión:** funcionar offline tras descargar dependencias y modelos | ✅ Verificado | Todo corre en `127.0.0.1`; tests corren en sandbox aislado sin red. |
| 6 | **Sin cámara:** feedback claro y subida de imagen JPEG de prueba | ✅ Verificado | Botón «📁 Subir JPEG / Fixture» en UI y soporte base64/multipart en backend. |
| 7 | **Sin Ollama/modelo:** UI no crashea y muestra error accionable con comando `ollama pull` | ✅ Verificado | Banner de advertencia en UI + mensaje accionable en `ollama/client.go` y `cmd/doctor`. |
| 8 | **Escena estática:** escena sin movimiento no repite VLM ni emite eventos repetitivos | ✅ Verificado (Hito 2) | `TestOrchestratorEndToEndFlowAndHito2StaticDeduplication`, `TestPerceptionWorkerHito2` y botón «🔄 Probar escena inmóvil (x3)» en UI. |
| 9 | **Recurso GPU:** 10 consultas consecutivas sin OOM en RTX 2060 12 GB; documentar VRAM/p95 | ⏳ Pendiente en PC Windows | Falta correr benchmark en la PC Windows con RTX 2060 12 GB y `qwen3-vl:4b`. |
| 10 | **Regresión automatizada:** unit tests Go, Python, Frontend y smoke test sin modelos | ✅ Verificado | `./scripts/smoke-test.sh` y `.\scripts\smoke-test.ps1` ejecutan todas las suites en < 5 s. |

---

## 4. Decisiones Técnicas Tomadas (Registro para futuros agentes)

1. **SQLite sin CGO (`modernc.org/sqlite`):**
   - *Motivo:* En Windows muchos entornos no tienen MinGW/`gcc` configurado. Usar `modernc.org/sqlite` permite que `go build` y `go test` funcionen de inmediato en Windows, macOS y Linux sin dependencias C externas.
2. **Tubería de percepción Hito 2 con soporte progresivo (`cv2`/`onnxruntime` + adaptador perceptual CPU):**
   - *Motivo:* Permite que la detección de cambios de escena (`scene_changed`), el filtrado de escena estática (`static_frames_skipped`), la ejecución condicional de YOLOX/SigLIP2 y el catálogo de descripciones candidatas funcionen de inmediato tanto con `opencv-python-headless`/`onnxruntime` instalados como en entornos livianos sin GPU dedicada.
3. **Doble entrega en Frontend (`frontend/src/` React+Vite + `frontend/dist/` bundle estático):**
   - *Motivo:* Permite tanto desarrollar con Vite HMR (`npm run dev` en `:5173`) como abrir directamente `http://127.0.0.1:8080` servido por el binario Go sin requerir un paso previo de `npm install`. **Importante:** si modificás la UI en `frontend/src/`, actualizá también `frontend/dist/`.
4. **Tests de API Go herméticos (`httptest.ResponseRecorder` y `RoundTripper`):**
   - *Motivo:* Permite que `go test ./...` pase incluso dentro de sandboxes de agentes que restringen la apertura de puertos TCP en loopback.

---

## 5. Bitácora de Sesiones de Agentes

| Fecha | Agente / Sesión | Hitos abordados | Resumen de trabajo y verificación |
|---|---|---|---|
| 2026-11-04 | Agente Inicial (Iteración 1) | Hito 0 y Hito 1 | Bootstrap completo del monorepo, backend Go con SQLite y ring buffer RAM, cliente Ollama + Mock, worker Python preparado, UI web con webcam y fixture, scripts Windows/POSIX, validación E2E con `sample_board.jpg` (mock y `qwen2.5vl:3b` real), creación de repo GitHub `jbianchini/guidance-app`. |
| 2026-11-04 | Agente Inicial (Iteración 2) | Hito 2 | Implementación de percepción ligera escalonada (OpenCV -> YOLOX -> SigLIP2), catálogo de descripciones candidatas según objetivo y paso actual (`catalog.go`), deduplicación de frames en escena estática sin llamadas repetitivas al VLM, panel `EventsPanel` en la UI y muestreo de 1 FPS en modo `assisted`. |
| 2026-11-04 | Agente Inicial (Hotfix UX + VLM) | Hito 1/2 | Corrección de sesión limpia sin objetivo impuesto, auto-scroll al final del chat, captura automática de webcam al enviar mensajes, bloqueo previo si no hay imagen cargada y envío de historial multi-turno real en `/api/chat` para evitar que modelos pequeños (`qwen2.5vl:3b`) repitan respuestas previas sin cámara por *in-context repetition*. |

## App nativa para iPhone

- Primera versión de la API móvil optativa con HTTPS, QR de un solo uso, identidad persistente y credenciales revocables. El acceso web existente conserva su configuración.
- Cliente SwiftUI con cámara trasera, consultas puntuales por chat, dictado local y lectura en voz alta. La instalación de iOS requiere Xcode y firma.
- Verificación local con `go test ./...`, compilación cruzada de Windows y análisis sintáctico de Swift. Pendientes la compilación con el SDK de iOS, prueba física, reconexión tras cambio de IP y observación continua.

- Xcode 26.6 y XcodeGen 2.46.0 instalados. Proyecto generado. La compilación con el SDK de iOS espera la aceptación de la licencia de Xcode. Ver [estado y próximos pasos](docs/estado-ios.md).

- 17 de noviembre: el cliente iOS compila para dispositivo y simulador. Se agregó chat de texto con cámara apagada por defecto y silencio persistente. El backend acepta `text_only` sin reutilizar capturas. La actualización del backend del servidor de pruebas espera que vuelva SSH.

- El control de cámara de iOS ahora inicia observación continua (hasta un cuadro por segundo) y muestra avisos automáticos en el chat. Pendiente prueba física con el servidor de pruebas.

- Observación secuencial: el iPhone toma muestras cada 500 ms en RAM en paralelo al envío y entrega cuatro cuadros en orden. Un aviso automático requiere el formato de evidencia y aviso. La visibilidad todavía se decide dentro de la consulta al VLM. Falta validar la tarea del mate con cámara real. El servidor de pruebas actualizado y verificado con Ollama disponible.
- Voz iOS: selector de voces del sistema en español, preferencia persistente y prueba de pronunciación.

- Filtro de visibilidad por referencia opcional en Perception del backend Go, con marcado desde el iPhone. Probado con cuadros sintéticos presentes, ausentes y parcialmente tapados. Backend verificado en el servidor de pruebas. Pendiente validación con el mate real y reconocimiento automático sin marcar.

- Secuencias de más de dos cuadros solicitan un contexto de 8192 tokens. Verificado en el servidor de pruebas con una consulta automática de cuatro imágenes, una respuesta correcta de la API y cero errores del modelo. La voz del iPhone tiene cuatro velocidades persistentes. Falta repetir la prueba con el mate.

- La vista previa y el recuadro de marcado se ampliaron al doble durante el encuadre. Se compiló e instaló en el iPhone.

### Diagnóstico de observación con referencia (2026-11-17)

- El endpoint de cuadros devuelve `reference_visible` cuando recibe una referencia. El iPhone muestra verde al detectarla, amarillo al perderla y gris mientras espera la primera evaluación.
- Los logs `reference_checked`, `proactive_frame_checked`, `proactive_skipped` y `proactive_evaluated` permiten correlacionar sesión, cuadro, condiciones de entrada, rechazos de política y avisos sin guardar imágenes.
- Verificado con `go test ./...`, compilación e instalación firmada en iPhone y health del backend actualizado en el servidor de pruebas. Pendiente validar con una referencia real al sacarla y volverla a encuadrar.

- Vista normal de cámara en iOS ampliada de 108 × 192 a 180 × 320 puntos. Compilación firmada e instalación en iPhone verificadas.

- Vista de cámara iOS adaptable al espacio disponible, con encuadre 9:16 y guía de marcado proporcional. El chat conserva una zona desplazable al haber mensajes. Compilación e instalación en iPhone verificadas.

- La comparación de referencia ahora promedia muestras, busca en más posiciones y cubre escalas de 50 a 200 % con un umbral de contraste menor. Pasó go test ./... y el health del backend actualizado en el servidor de pruebas. Pendiente comprobar la referencia real del mate.

### Referencias de múltiples ángulos (2026-11-17)

- La observación con referencia busca coincidencias cercanas entre cuadros consecutivos. Tras tres coincidencias seguidas puede guardar una vista suficientemente distinta, con hasta tres vistas adicionales por sesión y la referencia original. Al perder el seguimiento busca recuperar el objeto desde cualquiera de esas vistas.
- La galería guarda muestras de luminancia en RAM. Se reinicia al cambiar la referencia y se descarta tras cinco minutos sin uso al procesar la siguiente referencia. El evento `reference_checked` registra `learned_views`.
- Pasó `go test ./...`, incluida la prueba de aprendizaje, desaparición y recuperación con una transición sintética. El backend compilado se desplegó en el servidor de pruebas y pasó el chequeo de salud. Pendiente validar un giro real con la caja de auriculares y revisar `learned_views`.

- El backend emite `learned_new_view` al incorporar un ángulo, incluso cuando reemplaza uno de los tres guardados. iOS muestra «Aprendiendo…» en azul durante dos segundos. Pasó go test ./..., instalación en iPhone y health del servidor de pruebas. Pendiente ver el indicador durante un giro real.


### Estado y plan de retoma de Observación (2026-11-17)

- **Desplegado.** El servidor de pruebas usa `gemma4:12b` desde su configuración local. Después del reinicio, `/api/health` confirmó que Ollama estaba accesible y que Gemma era el modelo configurado e instalado. El iPhone ya tiene seguimiento por referencia, hasta tres vistas adicionales en RAM y el aviso breve «Aprendiendo…». El aprendizaje de vistas lo hace el rastreador por separado.
- **Prueba directa, fuera de la app.** Con tres fotos, Gemma y los dos Qwen reconocieron abierto y cerrado, pero los tres adivinaron o confundieron el objeto cuando una mano tapó la tapa. Con Gemma, una respuesta estructurada de estado y evidencia distinguió abierta, cerrada e indeterminada en las tres fotos, en 2,0–2,4 s por consulta en esa tanda. En la foto tapada Gemma dijo que el estuche no se veía, aunque una parte asomaba. Falta integrar el contrato y validarlo con secuencias reales.
- **Última prueba en vivo.** Dos consultas de chat tardaron 11–13 s y una evaluación automática se canceló a los 12 s. Cuando se consultó el estado, seguían llegando cuadros y no había inferencia activa. iOS pausa el seguimiento mientras espera el chat y la sesión quedó con «¿Y ahora?» como objetivo. La sesión no permitió verificar cuántos ángulos se incorporaron.
- **Plan.** (1) Desacoplar el seguimiento y la recepción de cuadros de las consultas al modelo. (2) Habilitar Observación sin objetivo y conservar la instrucción explícita ante preguntas de seguimiento. (3) Validar el formato de estado y evidencia, silenciar estados indeterminados y evitar avisos repetidos. (4) Exponer el contador de vistas y registrar incorporaciones y descartes. (5) Ejecutar la aceptación del spec en el iPhone con el servidor de pruebas.

### Recepción de cuadros durante consultas (2026-11-17)

- Implementado en el repositorio. El iPhone conserva la captura, el envío y el seguimiento durante el chat. Mientras espera, los cuadros no disparan inferencias automáticas nuevas. Si ya había una evaluación, el chat reintenta mientras se libera el único turno de inferencia de la sesión.
- El backend responde a los cuadros sin esperar a Ollama. Una evaluación iniciada continúa con el límite de tiempo del cliente de Ollama. Apagar la cámara detiene el envío y la lectura de avisos en el iPhone, pero la evaluación ya iniciada puede terminar en el backend.
- Pasó `cd backend && go test ./...`, incluida una prueba con Ollama simulado que bloquea la respuesta mientras se recibe otro cuadro. Pasó `xcodebuild -project ios/GuideLocal.xcodeproj -scheme GuideLocal -sdk iphonesimulator -configuration Debug -derivedDataPath /tmp/guidelocal-observation-build CODE_SIGNING_ALLOWED=NO -quiet build`.
- Punto de retoma: instalar y desplegar ambos cambios, verificar la continuidad con el estuche y una pregunta en el iPhone con el servidor de pruebas, y continuar con observación sin objetivo y cancelación de avisos pendientes.

### Despliegue en el servidor de pruebas e iPhone (2026-11-17)

- Pasó `cd backend && go test ./...`. Se compiló para Windows amd64 con `CGO_ENABLED=0`, se copió por SCP y se reinició la tarea GuideLocal. El binario anterior quedó en `backend/server.exe.backup-20261117-175326` en el servidor de pruebas. El chequeo `/api/health` devolvió `ok`, con SQLite y Perception disponibles y `gemma4:12b` configurado e instalado en Ollama.
- Pasó la compilación firmada para dispositivo con `xcodebuild` y `xcrun devicectl device install app` confirmó la instalación de `com.guidelocal.ios` en el iPhone de Juan.
- Punto de retoma: probar con el estuche y una pregunta en el iPhone real. Confirmar que sigue llegando evidencia de seguimiento durante la respuesta y registrar cadencia y latencia. Continúan pendientes la observación sin objetivo y la cancelación de avisos pendientes.

### Modo Observación descriptiva (2026-11-17)

- SPEC.md define un interruptor de Observación separado del botón de cámara. El modo funciona con el chat vacío y usa una sesión propia, sin objetivos ni pasos del chat. El backend evalúa la primera escena clara y solo publica avisos con evidencia visible. El iPhone deja de consultar los resultados de esa sesión al desactivar el modo.
- Pasaron `cd backend && go test ./...`, `git diff --check` y la compilación de GuideLocal para iOS Simulator con `xcodebuild`. La prueba con Ollama simulado cubre el aviso inicial, el silencio, el descarte de avisos idénticos consecutivos y la publicación de un estado que vuelve después de otra transición.
- Punto de retoma: desplegar el backend e instalar la nueva compilación en el iPhone. Validar con Gemma y cámara real los casos de caja, mate y desactivación de la sección 7.
