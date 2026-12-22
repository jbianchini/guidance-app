> Documento histórico. Para el estado actual y las instrucciones vigentes, consultar [README](../README.md), [SPEC](../SPEC.md) y [STATUS](../STATUS.md).

# GuideLocal para iPhone — estado al 16 de noviembre de 2026

El [spec](SPEC-ios.md) define el alcance y los criterios de aceptación. El [plan](plan-ios.md) ordena la implementación. La [guía de instalación](../ios/README.md) documenta el entorno de desarrollo.

## Completado

- La versión nativa inicial está en `main` desde el commit `4dda103`. Incluye el cliente SwiftUI, cámara trasera, chat por consulta, dictado local en español cuando iOS lo admite y lectura rápida que corta la respuesta anterior.
- El servidor de pruebas ejecuta el backend Go, Perception y Ollama con `qwen3-vl:8b-instruct`. GuideLocal se inicia al iniciar sesión en Windows. El backend móvil escucha por HTTPS en `IP_LAN_DE_LA_PC:8443` y el firewall lo limita a la red privada local. La versión web sigue disponible por Caddy.
- El backend genera su identidad TLS y muestra un QR temporal de un solo uso en [Emparejar iPhone](http://127.0.0.1:8080/mobile/setup), desde el navegador de Windows. La app verifica la huella del certificado y guarda la credencial en Keychain. El flujo nativo evita instalar certificados de confianza en el sistema. El certificado de la prueba web era para Safari.
- Pasaron los tests de Go, incluidos vencimiento y reuso del QR, persistencia de identidad y revocación. Se compiló el binario de Windows, se desplegó por SSH y se verificó el endpoint local de emparejamiento. Desde la Mac, la API móvil devolvió 401 sin credenciales y la web siguió respondiendo con acceso a Ollama.
- La Mac tiene Xcode 26.6 y XcodeGen 2.46.0. Se generó `ios/GuideLocal.xcodeproj` a partir de `ios/project.yml`. El análisis sintáctico de Swift pasó. La compilación con el SDK de iOS quedó bloqueada por la licencia de Xcode.

## Próxima sesión

1. Abrir Xcode en la Mac, revisar y aceptar la licencia, y completar la configuración inicial. Después conectar el iPhone por USB, desbloquearlo y confirmar la confianza del equipo si iOS la solicita.
2. Compilar GuideLocal con el SDK de iOS. Corregir cualquier error de compilación antes de pasar a la firma.
3. En Xcode, elegir el equipo de firma y el iPhone como destino. Si Xcode indica que hace falta habilitar el modo Desarrollador en el iPhone, completar ese paso en el dispositivo. Instalar y abrir GuideLocal.
4. Generar el QR en el servidor de pruebas y emparejar. Dictar «¿Qué ves?», corregir el texto si hace falta, enviarlo con una captura y escuchar la respuesta. Reabrir la app y repetir con la Mac apagada.
5. Anotar el resultado en este documento, incluida la versión de iOS, los permisos que pidió, si el dictado local estuvo disponible, la latencia y cualquier problema de audio.

## Pendientes después de la primera prueba

- Verificar en el iPhone la cámara, el dictado, la interrupción de voz, la reconexión y la pausa de cámara y micrófono al pasar a segundo plano.
- Implementar el descubrimiento del servidor de pruebas si cambia su IP. La app actual guarda la dirección del QR y requiere volver a emparejar después de un cambio.
- Integrar captura continua y avisos automáticos en iOS. Probar un movimiento sostenido, un gesto breve y una escena quieta para medir detección, latencia y avisos repetidos.
- Verificar recuperación tras suspensión del servidor de pruebas y registrar los resultados de aceptación.
