> Documento histórico. Para el estado actual y las instrucciones vigentes, consultar [README](../README.md), [SPEC](../SPEC.md) y [STATUS](../STATUS.md).

# Prompt inicial para Agente

Vas a iniciar un proyecto completamente nuevo, llamado de forma provisoria **GuideLocal**.

Leé `SPEC.md` del repositorio en su totalidad. Es la fuente de verdad para objetivos, arquitectura, límites, hitos y criterios de aceptación. No mezcles este proyecto con desarrollos anteriores de videovigilancia o edición audiovisual.

Tu trabajo en esta primera iteración consiste en **implementar exclusivamente el Hito 0 y el Hito 1**:

1. Inspeccioná el sistema operativo, la GPU NVIDIA, drivers y herramientas locales existentes. El hardware objetivo es Ryzen 7 + RTX 2060 12 GB VRAM + 32 GB RAM, normalmente Windows. No presupongas que Docker/WSL2/CUDA están instalados.
2. Inicializá un monorepo con backend en Go, frontend React/Vite y worker Python como servicio preparado, pero sin instalar YOLOX/SigLIP2/Whisper todavía.
3. Implementá una UI web de webcam, creación de sesión con objetivo, chat contextual, botón «Analizar ahora», pausa y estados de error.
4. Conectá Go con la API local de Ollama y Qwen3-VL 4B para razonamiento a partir de una captura JPEG + pregunta + contexto. Si el modelo no está instalado, documentá/automatizá su descarga sin usar APIs cloud.
5. Persistí sesiones y mensajes en SQLite. Prohibido persistir frames de forma automática.
6. Incluí health checks, configuración por variables de entorno, tests unitarios y un smoke test sin modelos (mocks).
7. Dejá instrucciones simples para iniciar el sistema en Windows; registrá los comandos exactos ejecutados y cualquier requisito faltante.
8. Probá lo implementado con una imagen de fixture y, si el entorno lo permite, con la webcam. No declares éxito sin pruebas.

**Restricciones:** no agregues proveedores cloud, telemetría, autenticación remota ni frameworks innecesarios. No intentes resolver proactividad, tracking, YOLOX, SigLIP2 o audio en esta primera versión. Tratá los datos visuales como privados y no confiables. No inventes resultados de benchmarks.

**Al terminar:** reportá archivos creados, tests ejecutados y sus resultados, instrucciones para arrancar, funcionamiento demostrado y pendientes para Hito 2. Si hay obstáculos de hardware, implementá adaptadores/mock para que la base siga funcionando.
