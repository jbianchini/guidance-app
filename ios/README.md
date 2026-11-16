# GuideLocal para iPhone

## Instalar durante el desarrollo

1. En la Mac, instalá Xcode y XcodeGen.
2. Desde esta carpeta, ejecutá `xcodegen generate` y abrí `GuideLocal.xcodeproj`.
3. En Signing & Capabilities, seleccioná tu equipo y un identificador de bundle disponible. Elegí el iPhone real como destino y ejecutá la app.

## Habilitar el acceso móvil en la PC

En el archivo `.env` que carga el backend, agregá estos valores para Rectosaurio y reiniciá GuideLocal.

```dotenv
GUIDELOCAL_MOBILE_LISTEN=192.168.1.35:8443
GUIDELOCAL_MOBILE_ORIGIN=https://192.168.1.35:8443
```

Permití TCP 8443 en el firewall para la subred local privada. Abrí [Emparejar iPhone](http://127.0.0.1:8080/mobile/setup) en el navegador de la PC, generá el QR y escanealo desde la app. El backend genera y conserva su identidad en la carpeta de datos. El iPhone verifica la huella del certificado del QR dentro de la app.

La primera versión ofrece consultas por chat con cámara trasera, dictado local cuando iOS lo admite y lectura en voz alta. Conserva la dirección emparejada. Si cambia la dirección de la PC, actualizá el origen y volvé a emparejar. El descubrimiento automático, la observación continua en iOS y las pruebas con un dispositivo físico quedan pendientes.
