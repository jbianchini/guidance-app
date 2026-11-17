# GuideLocal — Especificación de producto y técnica

**Vigente al 17 de noviembre de 2026.** El cliente principal es la app nativa para iPhone. GuideLocal ayuda a realizar una tarea con indicaciones breves en el chat y, cuando el usuario activa la cámara, con evidencia de lo que está pasando. El despliegue, las mediciones y el plan de retoma están en [STATUS.md](STATUS.md).

## 1. Experiencia en iPhone

- El chat es la interfaz principal. El usuario escribe o dicta qué necesita y recibe una respuesta breve. Los pasos se indican en el chat.
- Con la cámara apagada, las preguntas se envían en modo texto. El control de cámara inicia o detiene la captura continua. Mientras está activa, una pregunta directa incluye una imagen reciente.
- El dictado usa reconocimiento de voz en el dispositivo en español rioplatense, cuando está disponible. La app lee las respuestas con la voz de iOS. El usuario puede silenciarla y elegir voz y velocidad. Una respuesta nueva interrumpe la lectura anterior.
- La vista previa aprovecha el espacio disponible y deja accesible el chat. El usuario puede marcar un objeto con el recuadro central. El indicador muestra búsqueda, detección o pérdida de referencia. «Aprendiendo…» aparece brevemente al incorporar una vista.

## 2. Componentes y despliegue

- **iPhone:** cliente SwiftUI con cámara trasera, captura JPEG, dictado y síntesis de voz. Se compila en la Mac y se instala en el iPhone emparejado mediante Xcode. Ya se verificó una reinstalación por Wi-Fi.
- **Rectosaurio:** PC Windows con RTX 2060 de 12 GB. Ejecuta el backend Go, Perception Python y Ollama. El servicio se inicia mediante una tarea programada. Ollama usa actualmente `gemma4:12b` en este despliegue. El modelo es configurable.
- **Backend Go:** administra sesiones, mensajes, política de inferencia, seguimiento de referencias y acceso a Ollama. Usa SQLite para el historial y la telemetría y un búfer acotado en RAM para los cuadros.
- **Perception Python:** servicio interno de análisis visual ligero. Distinguir las señales de cambio y los adaptadores heurísticos de una identificación confirmada por evidencia visual.
- **Web:** cliente React/Vite disponible para uso local y diagnóstico. Sus paneles y controles de pasos no definen la experiencia del iPhone.

## 3. Conexión y privacidad

- El iPhone accede al backend móvil por HTTPS en la LAN, en el puerto 8443 del despliegue actual. Se vincula con un QR temporal de un solo uso, generado desde `/mobile/setup` en Windows. La app verifica la huella TLS y almacena su credencial en Keychain. El flujo nativo funciona sin agregar una autoridad de certificación al teléfono.
- Ollama y Perception se consumen desde el backend en loopback. El contenido de las sesiones se procesa localmente. Los cuadros y las referencias quedan en RAM y se pierden al reiniciar el backend. El historial textual queda en SQLite.
- La app detiene la captura y el dictado al pasar a segundo plano. El texto visible dentro de una imagen se trata como dato. Una imagen ambigua no justifica una afirmación de seguridad o corrección en tareas físicas delicadas.

## 4. Captura, seguimiento y avisos que ya funcionan

- El iPhone toma una muestra cada 500 ms y conserva una ventana acotada. El envío intenta una actualización por segundo cuando el servidor responde a tiempo. La evaluación automática puede recibir cuatro imágenes ordenadas temporalmente.
- Si se marcó una referencia, el rastreador busca una coincidencia local entre cuadros, puede aprender hasta tres vistas adicionales y usa esas vistas para recuperar el objeto. La galería pertenece a la sesión y se conserva en RAM. El seguimiento puede fallar al perder continuidad, girar rápido u ocultar el objeto.
- El backend combina señales de cambio, calidad del cuadro, modo de sesión y límites de inferencia para decidir si consulta al modelo. En el flujo actual, la evaluación proactiva también requiere un objetivo específico o un paso pendiente. Una consulta aceptada devuelve evidencia y aviso en texto o indica silencio.
- El iPhone espera la respuesta del envío antes de enviar el siguiente cuadro y pausa el flujo de observación durante una pregunta de chat. Eso puede cortar el seguimiento. El objetivo inicial puede quedar mal definido si la primera pregunta visual es «¿Y ahora?».
- Gemma acertó los tres estados del estuche en una prueba directa con salida estructurada. La app desplegada todavía usa el contrato anterior. La prueba con fotos no cubre el comportamiento continuo ni sus latencias.

## 5. Observación continua en iPhone

Este es el siguiente incremento. Los criterios de esta sección están pendientes de implementación o validación.

- El botón de cámara activa y desactiva Observación. Al desactivarla se detienen la captura continua y los avisos pendientes. El chat sigue disponible en ambos estados.
- La observación empieza sin un objetivo previo. Una instrucción explícita como «Avisame cuando se abra» delimita qué cambio importa. Preguntas de seguimiento como «¿Y ahora?» conservan el objetivo vigente.
- La captura y el seguimiento de la referencia se mantienen activos mientras el modelo procesa consultas de chat o evalúa cambios. El análisis visual usa cuadros recientes y limita el trabajo concurrente.
- Cambiar el ángulo, el encuadre o la luz sin cambiar el estado del objeto no genera un aviso. Un cambio relevante y observable genera una frase breve una sola vez por transición. Si una mano, el encuadre o el desenfoque ocultan la evidencia, el modo automático espera. Ante una pregunta directa puede pedir la toma necesaria.
- El contrato de evaluación devuelve un estado y una evidencia visible. Para el estuche, los estados son ABIERTA, CERRADA e INDETERMINADA. Tapa levantada o interior expuesto respaldan apertura. Unión visible con la tapa encajada respalda cierre. Un resultado indeterminado no produce una confirmación automática. La pantalla encendida no sirve como evidencia del estado de la tapa.
- Mostrar un contador de vistas aprendidas que siga visible después de «Aprendiendo…». Registrar adquisiciones, pérdidas, reincorporaciones de la referencia y causas de descarte o publicación de avisos, sin guardar imágenes.

## 6. Interfaces y observabilidad

- La API Go permite consultar salud (`GET /api/health`), listar y crear sesiones (`/api/sessions`), consultar y actualizar una sesión, enviar cuadros (`/frames`) y hacer preguntas (`/ask`). Los endpoints de pasos y WebSocket siguen disponibles para los clientes que los usan.
- Para cuadros asistidos, el envío puede incluir los JPEG anteriores y una referencia. La respuesta incluye `reference_visible` y `learned_new_view` cuando se suministra una referencia.
- El detalle de sesión registra las consultas al modelo, duración y resultado. Los eventos estructurados de referencia informan de visibilidad y vistas aprendidas. En el despliegue actual esos eventos no están disponibles como historial recuperable por sesión.
- Para evaluar el modo continuo, medir por separado la cadencia de cuadros, el tiempo de inferencia, las pérdidas de seguimiento, los falsos avisos, los cambios omitidos y las repeticiones. Las consultas aisladas con una foto no representan el tiempo de respuesta de una secuencia.

## 7. Aceptación para el siguiente incremento

1. Activar Observación sin escribir. Girar el estuche cerrado, cubrir la tapa y luego abrirlo dejando la tapa y el interior a la vista. Esperar **silencio, silencio, un aviso**.
2. Repetir con «Avisame cuando se abra». Mandar «¿Y ahora?» durante el giro. Verificar que el objetivo se conserva y que el seguimiento sigue actualizándose mientras llega la respuesta.
3. Con el estuche marcado, girarlo despacio desde una vista conocida. Si aprende una vista, comprobar que el contador cambia y que puede recuperar el objeto si vuelve a mostrarlo desde ese ángulo.
4. Desactivar Observación. Comprobar que se detienen la captura y los avisos y que sigue funcionando el chat por texto.
5. Registrar resultados y latencias en [STATUS.md](STATUS.md). La prueba se ejecuta en el iPhone con el backend de Rectosaurio.

## 8. Documentación relacionada

- [Estado y retoma](STATUS.md)
- [Instalación y firma en iPhone](ios/README.md)
- [Propuesta original de noviembre de 2026](docs/SPEC.md)
