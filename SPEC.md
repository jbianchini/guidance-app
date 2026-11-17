# GuideLocal — Especificación de producto y técnica (v0.1)

**Estado:** propuesta inicial para implementación con Agente.  
**Fecha:** 2026-11-04  
**Nombre de trabajo:** GuideLocal (provisorio).  
**Principio rector:** *No describir solamente lo que la cámara ve: comprender lo que la persona intenta hacer y ayudarla a lograrlo.*

## 1. Visión

Crear un **asistente multimodal local** que observe por cámara lo que una persona está haciendo, comprenda el objetivo de su tarea, mantenga memoria de los pasos, converse por voz y ofrezca sugerencias útiles en el momento oportuno. Inspiración de experiencia: la demostración de Griffin guiando una reparación electrónica; **no** se pretende reproducir sus modelos ni su generación de un avatar en video.

Ejemplos de uso: ayudar a conectar componentes de una PC, montar un objeto, realizar tareas manuales, seguir un tutorial, revisar una configuración en pantalla, orientar una tarea de producción audiovisual.

**Diferenciador:** percepción visual frecuente y de bajo costo computacional; razonamiento multimodal más costoso **solo cuando haga falta**. Todo debe funcionar localmente, sin API paga por imagen/minuto.

## 2. Objetivos y no objetivos

### Objetivos
- Iniciar una sesión con un objetivo en lenguaje natural: «Quiero instalar una RAM».
- Ver la webcam en vivo, preguntar «¿qué ves?» y obtener una respuesta basada en una captura reciente.
- Conservar el historial de conversación, el objetivo y los pasos de trabajo durante la sesión.
- Detectar cambios visuales y eventos candidatos sin llamar continuamente a un modelo de lenguaje visual (VLM).
- Ofrecer intervenciones breves, pertinentes y explicables, con opción de silenciar la proactividad.
- Contar con entrada y salida de voz, preferentemente offline.
- Mostrar qué modelo intervino, cuántas invocaciones VLM ocurrieron, latencias y uso aproximado de recursos.

### No objetivos del MVP
- Replicar Griffin en latencia o comprensión audiovisual continua.
- Reconocer con fiabilidad absoluta componentes pequeños, conexiones o acciones ocultas.
- Ejecutar instrucciones físicas por cuenta propia, controlar herramientas o intervenir en sistemas eléctricos.
- Generar video de un avatar conversacional.
- Procesar cámaras IP, NVR, vigilancia masiva, múltiples usuarios o despliegue cloud.
- Entrenar modelos propios desde cero.
- Integrar Premiere, Ableton u otros programas por automatización en la primera etapa.

## 3. Hardware y restricciones

Equipo de desarrollo principal: **PC Windows con AMD Ryzen 7, NVIDIA RTX 2060 12 GB VRAM y 32 GB RAM**. Mac M2 como cliente de prueba opcional en la red local. La versión exacta de Windows, drivers y CUDA se detecta durante bootstrap: no asumir que ya están configurados.

Restricciones:
- La GPU es compartida entre procesos de visión y Ollama; evitar cargar modelos grandes simultáneamente si hay riesgo de OOM.
- No enviar imágenes, audio ni transcripciones a servicios externos. Descargas iniciales de modelos y dependencias son la única excepción, previa indicación en la documentación.
- Las capturas pueden procesarse en memoria sin persistir video por defecto.
- Ejecutar primero sobre `localhost`; acceso desde otras máquinas requiere autenticación y HTTPS por permisos de webcam del navegador.

## 4. Arquitectura propuesta

```text
Navegador (React/Vite)
  ├─ Webcam + vista previa y captura periódica de JPEG
  ├─ Micrófono: push-to-talk inicialmente
  ├─ Chat, pasos, estado y avisos
  └─ Audio de respuesta (TTS, en etapas)
          │ REST + WebSocket (localhost)
          ▼
Backend Go (orquestador)
  ├─ Gestión de sesiones y tareas
  ├─ Memoria breve + SQLite
  ├─ Motor de eventos y política de intervenciones
  ├─ API del frontend y cola de trabajos con backpressure
  ├─ Cliente de Ollama
  └─ Cliente del worker Python
          │                          │
          ▼                          ▼
Worker Python de percepción        Ollama local
  ├─ OpenCV (cambio de escena)       └─ Qwen3-VL 4B (VLM inicial)
  ├─ YOLOX-nano/s (objetos)
  ├─ SigLIP2 (imagen↔descripción)
  └─ faster-whisper o whisper.cpp (STT)
```

**Decisión:** separar Go (orquestación, política, persistencia) de Python (ecosistema ML). Usar una interfaz interna HTTP/JSON en localhost, con timeouts, health checks y contratos tipados. Cada modelo debe poder deshabilitarse independientemente. No implementar microservicios distribuidos ni colas externas.

### 4.1 Modelos y roles

| Componente | Rol | Momento de invocación |
|---|---|---|
| OpenCV | Variaciones entre cuadros, movimiento aproximado y calidad de imagen | Frecuente; CPU |
| YOLOX-nano/s | Detectar categorías conocidas de objetos/personas; **no** reconocer cualquier componente electrónico | Después del filtro de cambios |
| SigLIP2 | Comparar una imagen con **descripciones candidatas**: «mano sosteniendo una placa», «herramienta sobre la mesa» | Al cambiar la escena o la tarea |
| Qwen3-VL 4B (Ollama) | Razonamiento sobre imagen + contexto + pregunta; proponer siguiente paso | Pregunta del usuario o evento relevante |
| Whisper (implementación local) | Transcribir voz | Push-to-talk; posteriormente VAD |
| TTS local | Responder en voz alta | Etapa posterior al MVP textual |

**Aclaración importante:** YOLOX y SigLIP2 **no gastan tokens de un LLM**, pero sí tiempo de CPU/GPU. SigLIP2 no narra ni interpreta por sí mismo la secuencia temporal: compara imágenes/textos. Qwen3-VL local sí procesa tokens internamente, pero no genera cargos por API. La calidad de las inferencias debe validarse experimentalmente.

**CLIP:** no obligatorio en el MVP porque SigLIP2 cubre búsqueda semántica y comparación imagen-texto. Dejar un adaptador de embeddings para evaluar CLIP después, sin cargar ambos modelos desde el principio.

## 5. Experiencia de usuario

### Pantalla principal
- Vista de la webcam y controles: iniciar/detener cámara, captura manual, pausar observación.
- Campo para definir/modificar el objetivo de la sesión.
- Panel de chat con texto e indicador «viendo / pensando / escuchando / hablando».
- Lista de pasos: pendiente, en curso, confirmado por usuario; nunca marcar completado solo por una inferencia incierta.
- Selector de modo: `A demanda`, `Asistido` y `Observación pausada`.
- Indicador de privacidad: cámara/micrófono activos, y si se conservan capturas.
- Telemetría local: VLM llamadas, tiempo de respuesta, FPS procesados, memoria/VRAM estimada.

### Modos
1. **A demanda (predeterminado):** la webcam está disponible; el VLM ve una captura al recibir una pregunta o pulsar «Analizar ahora». No interrumpe espontáneamente.
2. **Asistido:** la percepción ligera funciona periódicamente. El motor evalúa eventos e interviene solamente con evidencia suficiente y respetando un cooldown configurable.
3. **Pausado:** no se envían nuevos cuadros ni audio al backend; el usuario puede revisar su sesión.

### Ejemplo de flujo
1. Persona: «Quiero instalar un SSD en mi PC».
2. Asistente solicita un plano donde se vea la placa y, si hace falta, el manual/modelo exacto.
3. Persona pregunta «¿Este conector es el adecuado?» mientras muestra la pieza.
4. El VLM responde con una evaluación condicionada a lo visible; pide acercamiento si no tiene detalle.
5. Se registra que el usuario está en el paso «identificar conector».
6. El usuario confirma el paso completado; la memoria se actualiza.
7. En modo asistido, si hay un cambio significativo, se puede proponer una intervención, sin asumir por sí sola que una instalación fue correcta.

## 6. Contrato de percepción y eventos

### Captura
- Frontend obtiene permiso explícito mediante `getUserMedia`.
- Procesa localmente JPEG a una resolución configurable (inicio: hasta 640 px de ancho para percepción ligera; captura puntual de mayor detalle, hasta ~1280 px, para VLM).
- Muestreo inicial: **1 cuadro/segundo máximo** en modo asistido (configurable); si el worker está ocupado, descartar cuadros viejos y conservar solo el más reciente.
- Nunca guardar video completo por defecto; un ring buffer acotado de cuadros recientes solo en RAM, con retención configurable.

### Eventos normalizados
```json
{
  "event_id": "uuid",
  "session_id": "uuid",
  "timestamp": "2026-11-04T00:00:00Z",
  "kind": "scene_changed",
  "source": "opencv",
  "confidence": 0.83,
  "summary": "Cambio visual relevante",
  "evidence_frame_id": "uuid",
  "metadata": {"change_score": 0.72}
}
```

Kinds previstos: `frame_observed`, `scene_changed`, `object_detected`, `semantic_match`, `user_question`, `step_candidate`, `visual_uncertain`, `assistant_message`. Especificar en código tipos estrictos y documentación del significado de `confidence`; no mezclar scores de modelos como si fueran probabilidades calibradas.

### Política de activación del VLM
Activadores iniciales:
- Pregunta o pedido explícito del usuario -> invocación inmediata con captura reciente.
- Botón «Analizar ahora» -> invocación inmediata.
- En modo asistido: cambio de escena persistente + correlación con objetivo/paso + superación de umbral **experimental** -> candidato a invocación.

Barreras:
- Limitar a una inferencia VLM activa por sesión; encolar/cancelar de forma controlada.
- Cooldown inicial proactivo de 45 segundos; no repetir observaciones equivalentes.
- No activar VLM solo porque «algo se movió».
- Diferenciar evidencia observada, hipótesis y sugerencia. Si hay poca certeza, pedir otra vista.
- Prohibido decir «ya conectaste bien X» sin evidencia visual suficiente o confirmación explícita.

## 7. Estado y memoria

Persistencia SQLite local para:
- `sessions`: id, objetivo, modo, comienzo/fin, estado.
- `task_steps`: session_id, orden, texto, estado, procedencia (usuario/asistente/manual), confirmación.
- `observations`: timestamp, tipo, resumen, score, frame_id opcional, referencia a evento.
- `conversation_messages`: role, texto, time, inferencia vinculada, referencias.
- `model_runs`: modelo, motivo, duración, tokens si están disponibles, resultado/error.

**No** guardar imágenes binarias por defecto. Permitir «Guardar captura de referencia» solo mediante decisión explícita. Mantener una memoria operacional compacta en cada consulta al VLM: objetivo, paso actual, resumen del historial, observaciones recientes, pregunta, y 1-2 capturas significativas. Resumir contexto antiguo sin perder confirmaciones del usuario. El objetivo es no reenviar toda la conversación ni todos los frames.

## 8. API y contratos mínimos

**Go** (`localhost:8080`, configurable):
- `GET /api/health` -> dependencias y estado.
- `POST /api/sessions` -> crear sesión con `goal` y `mode`.
- `GET /api/sessions/{id}` -> sesión, pasos y mensajes.
- `PATCH /api/sessions/{id}` -> cambiar objetivo/modo, pausar/reanudar.
- `POST /api/sessions/{id}/frames` -> JPEG con `capture_timestamp`; retornar `frame_id` (in-memory por defecto).
- `POST /api/sessions/{id}/ask` -> pregunta del usuario y análisis visual con imagen más reciente.
- `POST /api/sessions/{id}/steps/{step_id}/confirm` -> confirmar avance.
- `GET /api/sessions/{id}/events` -> historial paginado.
- `GET /ws/sessions/{id}` -> mensajes asíncronos (`status`, `observation`, `assistant_delta`, `assistant_final`, `error`).

**Python** (`127.0.0.1:8001`, interno):
- `GET /health`
- `POST /analyze/frame` -> score de cambio, detecciones y descripciones candidatas habilitadas.
- `POST /transcribe` -> texto a partir de audio, cuando esté implementado.

Definir esquemas JSON, tamaños máximos de payload, códigos de error y timeouts. El frontend **nunca** llama directamente a Ollama o al worker Python.

## 9. Plan de implementación por hitos

### Hito 0 — Bootstrap reproducible
**Entregables:** repositorio nuevo, README Windows, scripts `dev`, `.env.example`, doctor de dependencias, health checks, tests base, logs estructurados. Detectar NVIDIA GPU, VRAM, Ollama y disponibilidad de modelos. No asumir WSL2 ni Docker obligatorios. Registrar incompatibilidades y fallbacks en el README.

**Terminado cuando:** cualquier desarrollador puede iniciar frontend y backend, ver estados de dependencias y correr tests con instrucciones claras.

### Hito 1 — MVP: asistente visual conversacional
**Implementar primero.** Webcam en browser; sesión + objetivo; botón «Analizar ahora»; pregunta textual; backend Go envía una captura a Qwen3-VL 4B vía Ollama; respuesta en chat; memoria de la sesión; pausas y errores visibles. Probar respuesta sin cámara y con archivo de imagen de fixture.

**Terminado cuando:** se puede mostrar físicamente un objeto ante la cámara, preguntar algo sobre él, recibir una respuesta contextual y hacer una pregunta de seguimiento que recuerde el objetivo y la respuesta anterior. No debe utilizar ninguna API cloud.

### Hito 2 — Percepción ligera
Integrar OpenCV (cambios), luego YOLOX y finalmente SigLIP2 como módulos enchufables. Crear catálogo de descripciones candidatas dependiente del objetivo; guardar eventos y visualizarlos. Activar filtrado/deduplicación de frames. Mantener inicialmente el VLM solo a demanda.

**Terminado cuando:** el panel muestra cambios/eventos, y al dejar la escena inmóvil no dispara consultas repetitivas al VLM.

### Hito 3 — Intervención proactiva controlada
Crear motor de políticas, correlación con paso actual, modo `Asistido`, cooldown, interruptor «No me interrumpas», registro de motivos de cada intervención. Requerir confirmación humana para marcar pasos como completados.

**Terminado cuando:** al cambiar objetos en una tarea simple el asistente propone **a lo sumo** intervenciones útiles y no habla repetidamente en una escena estática. Medir falsos positivos.

### Hito 4 — Conversación por voz
Agregar push-to-talk + STT offline (Whisper local) y TTS offline (elegir motor/voz tras prueba en español). Posteriormente evaluar VAD y manejo de interrupciones/turn-taking. No bloquear el flujo textual si fallan micrófono o TTS.

**Terminado cuando:** se puede formular una pregunta hablada, recibir respuesta escrita y escuchada, y seguir la misma tarea. Sin subir audio a terceros.

### Hito 5 — Guías y conocimiento externo local
Adjuntar manuales/procedimientos del usuario, extraer texto, guardar fuentes, buscar pasajes relevantes antes de recomendar conexiones o pasos precisos; citar el documento o advertir cuando no se dispone de él. Considerar RAG pequeño **solo** si el corpus y las pruebas lo justifican.

## 10. Rendimiento y observabilidad

Métricas por sesión:
- Frames recibidos/procesados/descartados.
- FPS real; latencia p50/p95 de percepción y VLM.
- Llamadas a VLM por minuto y razón de activación.
- Uso estimado/medido de VRAM (cuando exista API disponible).
- Tasa de intervenciones descartadas por cooldown; retroalimentación útil/no útil.
- Errores, timeouts, cancelaciones, reinicios del worker.

**Presupuesto inicial a medir, no promesa:** 1 FPS de capturas ligeras, un único trabajo VLM concurrente; intentar primera respuesta dentro de ~10-15 s en RTX 2060 con Qwen3-VL 4B, ajustar luego con benchmarks y reducir resolución/contexto si es necesario. Evitar comparar latencias con Griffin. Si la GPU no alcanza, ejecutar solo bajo demanda o con percepción en CPU.

## 11. Seguridad, privacidad y límites

- Local-only por defecto, endpoints internos limitados a loopback, sin telemetría remota.
- Consentimiento visible de webcam/micrófono; controles inequívocos de pausa y cierre.
- No persistir fotografías/audio automáticamente; política explícita de retención y borrado de sesiones.
- Sanitizar nombres/rutas de archivos y aplicar límites de tamaño para imágenes/audio.
- Protección contra instrucciones adversariales incrustadas en imágenes/documentos; son datos no confiables.
- Para electricidad, soldadura, herramientas cortantes, reparación crítica: precauciones y negativa a afirmar seguridad o corrección técnica cuando no se puede verificar; solicitar manual y confirmación humana.
- No abrir acceso LAN sin autenticación, TLS y endurecimiento de permisos del navegador.

## 12. Pruebas de aceptación de extremo a extremo

1. **Webcam:** autorizar, visualizar, capturar y detener; comprobar que al pausar no llegan nuevos frames.
2. **Pregunta visual:** enseñar un objeto común y preguntar «¿qué tengo en la mano?»; respuesta fundamentada en la imagen, no una descripción inventada.
3. **Memoria:** definir «estoy armando una computadora»; hacer dos preguntas; verificar que recuerda objetivo y estado sin reintroducirlos.
4. **Ambigüedad:** mostrar de lejos conectores similares; debe pedir otra toma, no afirmar un pinout determinado.
5. **Sin conexión:** desconectar Internet después de instalar dependencias/modelos; funcionalidad básica intacta.
6. **Sin cámara:** feedback claro y posibilidad de subir una imagen de prueba.
7. **Sin Ollama/modelo:** interfaz no crashea, se muestra error accionable; percepción puede seguir funcionando.
8. **Escena estática:** 2 minutos sin movimiento; no repetir VLM ni emitir mensajes proactivos.
9. **Recurso GPU:** ejecutar 10 consultas consecutivas; sin OOM ni caída; documentar VRAM/p95 medidos.
10. **Regresión automatizada:** unit tests Go (policy, memory), Python (con fixtures, mocks), frontend (componentes), y smoke test E2E sin descargar modelos.

### Observación continua en iPhone

- El botón de cámara activa y desactiva Observación. El chat está disponible en ambos estados. Con Observación desactivada se detienen la captura continua y los avisos pendientes.
- La observación puede empezar sin un objetivo previo. Una instrucción explícita, como «Avisame cuando se abra», delimita qué cambio interesa. Preguntas de seguimiento como «¿Y ahora?» conservan el objetivo vigente.
- La captura y el seguimiento de la referencia continúan mientras el modelo procesa una consulta de chat o una evaluación automática.
- Un cambio de ángulo, encuadre o iluminación no genera un aviso. Un cambio visible y relevante en el objeto o la tarea genera un aviso breve, una sola vez por transición. Si falta evidencia porque el objeto está tapado, fuera de cuadro o borroso, la observación espera.
- Para evaluar un estado visual, devolver un estado y una evidencia visible en un formato estructurado. En la prueba del estuche, los estados son ABIERTA, CERRADA e INDETERMINADA. La tapa levantada o el interior expuesto indica apertura. La unión visible con la tapa encajada indica cierre. Si el estado es indeterminado, no se publica una confirmación automática. En una pregunta directa se puede pedir el ángulo que falta para confirmarlo.
- Las capturas y referencias se mantienen en RAM. Registrar las incorporaciones de ángulos y los motivos de evaluación o descarte sin guardar imágenes. Un contador visible de ángulos aprendidos debe seguir disponible después de desaparecer el aviso «Aprendiendo…».

**Aceptación en iPhone.** Activar Observación sin escribir, girar el estuche cerrado, cubrir la tapa con la mano y después abrirlo a la vista. Esperar silencio al girar y al tapar, y un solo aviso al abrir. Repetir con «Avisame cuando se abra» y enviar «¿Y ahora?» durante el giro. Verificar que el seguimiento sigue actualizándose y que la pregunta no reemplaza el objetivo. Desactivar Observación y comprobar que deja de recibir avisos y permite seguir usando el chat.

## 13. Estructura sugerida del repositorio

```text
guide-local/
  README.md
  SPEC.md
  AGENTS.md
  .env.example
  Makefile / scripts/
  backend/
    cmd/server/
    internal/api/
    internal/session/
    internal/orchestrator/
    internal/policy/
    internal/ollama/
    internal/perception/
    internal/store/
  perception/
    app/
      main.py
      pipeline.py
      providers/{opencv, yolox, siglip2, whisper}.py
    tests/
    requirements.txt
  frontend/
    src/{components,features,api}/
  docs/
    architecture.md
    setup-windows.md
    benchmarks.md
  tests/fixtures/
```

`AGENTS.md`: decisiones del spec, reglas de ejecución local, rutas de tests y obligación de no introducir servicios cloud sin aprobación.

## 14. Decisiones explícitas y riesgos

- **Primero validar valor, después sofisticar percepción.** El Hito 1 debe funcionar sin YOLOX/SigLIP2/Whisper.
- **YOLOX** no reconoce cada objeto especializado: el detector genérico puede no identificar piezas de PC. La tarea específica puede requerir capturas de detalle, manual, nuevo catálogo o modelos especializados.
- **SigLIP2** necesita descripciones candidatas; no convierte automáticamente una imagen en acciones correctas. Usar thresholds calibrados con ejemplos reales.
- **Seguimiento temporal** de acciones y calidad de intervenciones son problemas abiertos: medir y ajustar, no presentarlos como resueltos.
- **GPU de 12 GB:** comprobar que Qwen3-VL 4B y los demás modelos caben; preferir carga secuencial, CPU para OpenCV/Whisper o descarga de modelos según benchmarks.
- **Voz:** priorizar fiabilidad antes que comunicación full-duplex continua.
- **Licencias:** revisar licencias de código, pesos y voces antes de distribuir una versión comercial.

## 15. Fuentes técnicas de referencia (verificadas en noviembre de 2026)

- Ollama Qwen3-VL: https://ollama.com/library/qwen3-vl
- Ollama REST API (visión, streaming y salida estructurada): https://github.com/ollama/ollama/blob/main/docs/api.md
- SigLIP2 (visión + texto, zero-shot): https://huggingface.co/docs/transformers/model_doc/siglip2
- YOLOX: https://github.com/Megvii-BaseDetection/YOLOX
- faster-whisper: https://github.com/SYSTRAN/faster-whisper
- Permisos webcam navegador: https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia

---

### Orden de trabajo para Agente
1. Leer `SPEC.md` completo; no saltar directamente a instalar todos los modelos.
2. Auditar sistema operativo, GPU/drivers/CUDA/Ollama disponibles, sin cambiar configuración global innecesariamente.
3. Implementar **solo Hito 0 y Hito 1** en primera iteración; tests y README reproducible incluidos.
4. Ejecutar los tests y al menos una prueba real con imagen; documentar resultados y bloqueos.
5. Detenerse antes de Hito 2, reportar estado y decisiones pendientes. No integrar servicios pagos.
