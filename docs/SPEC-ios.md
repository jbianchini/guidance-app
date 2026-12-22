> Documento histórico. Para el estado actual y las instrucciones vigentes, consultar [README](../README.md), [SPEC](../SPEC.md) y [STATUS](../STATUS.md).

# GuideLocal para iPhone

## Objetivo

Usar GuideLocal desde una app nativa de iPhone con la Mac apagada. El iPhone captura imágenes, presenta el chat y maneja el audio. La PC con la RTX mantiene la sesión, ejecuta Perception y genera respuestas con Ollama.

El primer alcance es una PC y un iPhone en la misma red local. El usuario empareja los dispositivos una vez y puede volver a usar la app sin ingresar la IP. El acceso fuera de casa, la publicación en App Store y el soporte para varias PC quedan para entregas posteriores.

## Experiencia

1. En la PC, el usuario abre el emparejamiento y muestra un QR de un solo uso y duración limitada. En el iPhone, escanea el QR y confirma la PC.
2. Dentro del chat, puede escribir o tocar el micrófono. El dictado en español de Argentina queda editable y se envía al confirmar.
3. Al enviar una pregunta visual, la app abre la cámara trasera si hace falta, solicita permiso y adjunta una captura. La pregunta aparece enseguida en el chat con el estado «Pensando».
4. El asistente responde en una o dos frases. El iPhone lee la respuesta a voz rápida. Una respuesta nueva interrumpe la anterior. Al iniciar el dictado, se corta la lectura.
5. El control de cámara queda a mano. Si se apaga la cámara, se bloquea el teléfono o la app pierde el primer plano, se detiene la captura y el micrófono. Al volver, la app informa el estado y permite reanudar.
6. En observación continua, el asistente mantiene el objetivo y da una indicación por vez por chat. Si el usuario todavía no intentó la acción o sigue avanzando, espera. Si hay evidencia suficiente, da una corrección breve o confirma el resultado. Una escena con movimiento por sí sola no justifica un aviso. Para evaluar una acción visual, tienen que estar visibles los elementos que aportan evidencia para el paso actual. Si salen de cuadro, se tapan o la imagen es insuficiente, la app mantiene el objetivo, espera y evita evaluar el progreso. Puede pedir una vez que vuelvan a mostrarlos si hace falta para continuar.

La interfaz muestra permisos denegados, PC no disponible y conexión perdida. Si una consulta falla, mantiene el texto para que se pueda reintentar.

## Arquitectura y datos

- **iPhone.** App SwiftUI en `ios/`. AVFoundation para cámara y reproducción de voz, Speech para dictado y Keychain para credenciales. Preferir dictado en el dispositivo cuando esté disponible. Si falta soporte local, mantener el chat de texto y ofrecer dictado en línea solo con una decisión explícita del usuario.
- **Windows.** Reutilizar el backend Go, Perception y Ollama. El iPhone consume la API versionada de GuideLocal sobre HTTPS y recibe eventos por WebSocket seguro. Ollama y Perception siguen comunicándose por loopback en la PC.
- **Identidad.** El QR contiene la dirección inicial, la referencia criptográfica del servidor y un código temporal. La app verifica la identidad del servidor antes de enviar el código. El backend canjea el código por una credencial revocable por dispositivo. La credencial protege consultas y eventos. El descubrimiento local propone una dirección, que se acepta solo si corresponde a la misma identidad emparejada.
- **Despliegue.** Windows conserva el arranque al iniciar sesión. La Mac se usa para compilar, firmar e instalar la app durante desarrollo. El emparejamiento de la app evita instalar manualmente una autoridad raíz en el iPhone.
- **Privacidad.** El envío de cuadros comienza con una acción del usuario. Mantener capturas en RAM por defecto. El backend conserva el texto y metadatos según la política de sesiones existente. El micrófono se usa durante el dictado y la app indica cuándo está activo.
- **Flujo continuo.** Medir antes de subir la frecuencia de captura. Limitar resolución, frecuencia y solicitudes pendientes. Si el envío se atrasa, descartar cuadros viejos y evitar acumular trabajo. Las preguntas explícitas tienen prioridad. Instrumentar por separado captura, envío, Perception, inferencia y entrega del aviso.

## Criterios de aceptación

- Con la Mac apagada, emparejar iPhone y Windows una vez. Reabrir la app y volver a conectar sin escribir la IP ni instalar un certificado a mano. Probar también un cambio de IP.
- Rechazar un QR vencido, una credencial revocada y un servidor con identidad distinta. Probar que una conexión sin credencial no pueda abrir sesiones ni leer eventos.
- Desde un iPhone real, dictar «¿Qué ves?», editar el texto, mandarlo con una captura de la cámara trasera y escuchar una respuesta breve. Una respuesta nueva debe cortar la lectura previa.
- Durante la tarea de cebar mate, sacar el mate de cuadro y mover la pava. GuideLocal espera sin evaluar ni confirmar el cebado. Al volver a mostrar el mate, reanuda la observación y exige evidencia nueva antes de confirmar que se vertió agua. El chat de texto sigue disponible.
- Durante una tarea, mantener la cámara quieta sin recibir indicaciones repetidas. Hacer un movimiento persistente y un gesto breve en pruebas separadas. Registrar si cada acción produjo el aviso correcto y cuánto tardó. Los fallos de detección se anotan con el escenario y la evidencia disponible.
- Al apagar la cámara, salir de la app o perder conexión, verificar que no se sigan subiendo cuadros. Al despertar la PC, volver a conectar y conservar el texto pendiente.
- Registrar latencia de envío a primer aviso audible en varias consultas frías y calientes, y separar tiempos de red, backend e inferencia. Fijar un objetivo de latencia con esas mediciones.
