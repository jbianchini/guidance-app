> Documento histórico. Para el estado actual y las instrucciones vigentes, consultar [README](../README.md), [SPEC](../SPEC.md) y [STATUS](../STATUS.md).

# Plan de implementación de GuideLocal para iPhone

La referencia funcional es [GuideLocal para iPhone](SPEC-ios.md). El avance verificado y el próximo paso están en [Estado de la implementación](estado-ios.md).

## 1. Contrato y entorno

- Inventariar la API de sesiones, preguntas, capturas y eventos. Registrar los contratos que puede reutilizar iOS y cubrirlos con fixtures.
- Confirmar Xcode, versión de iOS del equipo de prueba, firma e instalación física. Medir el flujo actual hacia el servidor de pruebas para tener una referencia.
- Mantener el despliegue actual disponible durante el desarrollo.

**Salida:** conexión al backend de prueba desde el iPhone y una compilación instalada en el dispositivo.

## 2. Emparejamiento y reconexión

- Incorporar un punto de emparejamiento en Windows. Generar identidad persistente, QR temporal y credenciales revocables.
- Implementar autorización para REST y WebSocket, validación del servidor en iOS y almacenamiento de credenciales. Probar vencimiento, reuso y servidor incorrecto.
- Implementar reencuentro por descubrimiento local y validar cambios de IP.

**Salida:** emparejar una vez y reconectar en la LAN sin configuración manual de IP ni certificados en iOS.

## 3. Consulta visual y voz

- Implementar chat, borrador, permisos y captura de cámara trasera. Reutilizar la sesión Go y el envío de una imagen por consulta.
- Integrar dictado editable en español y voz rápida con interrupción. Probar permisos, auriculares, altavoz y que el dictado arranque con la lectura detenida.
- Verificar el recorrido completo con la PC y el iPhone antes de incorporar captura continua.

**Salida:** dictar, enviar una captura y escuchar la respuesta con la Mac apagada.

## 4. Observación continua

- Integrar eventos, pausa y reanudación y límites de captura. Conservar la prioridad de la consulta manual.
- Separar en las métricas los cuadros enviados, los cambios detectados, las consultas al modelo y los avisos publicados. Medir movimiento persistente, gesto breve y escena sin cambios.
- Identificar qué elementos deben verse para evaluar el paso actual. Comprobar visibilidad con Perception cuando sea fiable, esperar si falta evidencia y volver a evaluar al recuperar el encuadre. Probar que sacar el mate de cuadro y mover la pava no dispare inferencia de progreso.
- Ajustar Perception y la ventana de cuadros si la prueba muestra que se pierden acciones. Validar que una corrección se publique una sola vez cuando agrega información.

**Salida:** pruebas reproducibles de detección, latencia y ausencia de avisos repetidos durante una tarea real.

## 5. Despliegue y prueba de recuperación

- Compilar el backend para Windows y desplegarlo en el servidor de pruebas por SSH. Mantener la versión anterior disponible para volver atrás.
- Verificar el inicio de sesión de Windows, los servicios locales, el acceso HTTPS y la recuperación después de suspensión. Firmar e instalar la build de iOS.
- Registrar pasos de instalación y resultados de las pruebas del iPhone. Revisar latencia, errores y permisos antes de ampliar el alcance.

**Salida:** build instalada, backend operativo en el servidor de pruebas y resultados de aceptación documentados.
