# GuideLocal para iPhone

Cliente SwiftUI para iOS 17 o posterior. Incluye chat con y sin cámara, dictado cuando iOS permite reconocimiento local, voces en español, silencio y velocidad de lectura. La observación y el seguimiento visual son experimentales; ver [spec](../SPEC.md) y [estado](../STATUS.md).

## Compilar

1. En una Mac, instalar Xcode, sus componentes para iOS y XcodeGen. Completar la configuración inicial de Xcode.
2. Desde `ios/`, ejecutar `xcodegen generate` y abrir `GuideLocal.xcodeproj`.
3. Para un dispositivo real, configurar el equipo de firma y un identificador de bundle disponible en Signing & Capabilities. Elegir el iPhone y ejecutar. La firma y el emparejamiento son personales y no se incluyen en el repo.

Para verificar la compilación sin firma:

```sh
xcodegen generate
xcodebuild -project GuideLocal.xcodeproj -scheme GuideLocal \
  -sdk iphonesimulator -configuration Debug \
  -derivedDataPath /tmp/guidelocal-build CODE_SIGNING_ALLOWED=NO build
```

El simulador sirve para compilar y revisar UI; la cámara, el dictado y el seguimiento necesitan aceptación en un dispositivo real.

## Conectar el backend en la LAN

En el `.env` leído por el backend, agregar las variables siguientes. Reemplazar `IP_LAN_DE_LA_PC` por la dirección real del servidor antes de iniciar:

```dotenv
GUIDELOCAL_MOBILE_LISTEN=IP_LAN_DE_LA_PC:8443
GUIDELOCAL_MOBILE_ORIGIN=https://IP_LAN_DE_LA_PC:8443
```

Mantener `BACKEND_HOST=127.0.0.1`. Permitir TCP 8443 en el firewall solo para la subred privada de confianza. Iniciar Perception, Ollama y el backend como explica el [README](../README.md).

En el navegador del servidor abrir <http://127.0.0.1:8080/mobile/setup>, generar el QR temporal y escanearlo desde la app. El QR contiene material de vinculación: no publicarlo ni incluirlo en reportes. El backend conserva su identidad en el directorio de datos; la app verifica la huella TLS y guarda su credencial en Keychain.

Si cambia la IP, actualizar el origen y volver a vincular. El backend debe estar encendido y accesible desde el teléfono. El proyecto no instala automáticamente servicios ni tareas de inicio en Windows.
