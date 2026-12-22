# Contribuir a GuideLocal

Leé el [README](README.md), el [spec](SPEC.md) y [AGENTS.md](AGENTS.md). El proyecto es experimental. Antes de proponer un cambio, distinguí el comportamiento actual de los criterios todavía pendientes en [STATUS.md](STATUS.md).

Para reportar un problema, incluí sistema operativo, versión del cliente, modelo visual, pasos de reproducción y resultado esperado/observado. Adjuntá solo logs mínimos y anonimizados; nunca credenciales, QR de vinculación, bases de datos o imágenes privadas.

Para una contribución, describí el problema, el cambio y las verificaciones realizadas. Seguí los comandos de prueba del README y ejecutá `git diff --check`. Las modificaciones del frontend deben incluir el bundle actualizado. Las pruebas con mocks no sustituyen la aceptación visual en un iPhone real.

No agregar servicios cloud, dependencias pesadas ni nuevos permisos de cámara/micrófono como parte incidental de una corrección. Explicar los cambios de arquitectura en el spec. Las dependencias y modelos deben conservar sus licencias y atribuciones.
