# GuideLocal

Asistente visual experimental que procesa conversaciones e imágenes con un modelo local mediante Ollama. El cliente principal es una app nativa para iPhone; una PC ejecuta el backend y la inferencia. También incluye un cliente web para desarrollo y diagnóstico.

El objetivo es ayudar con tareas prácticas mediante indicaciones breves, conservando el contexto de la conversación y usando evidencia visual cuando se habilita la cámara.

## Estado

Prototipo en desarrollo, sin una versión estable publicada. Incluye chat con y sin cámara, dictado en iOS, lectura con voz y velocidad seleccionables, captura continua y seguimiento opcional de un objeto marcado. El modo de Observación descriptiva está en desarrollo; sus criterios de aceptación con cámara real siguen pendientes. Consultá [SPEC.md](SPEC.md) y [STATUS.md](STATUS.md) para distinguir implementación, pruebas y despliegue.

La interpretación visual puede equivocarse o inventar detalles. El rastreador usa referencias visuales y puede perder el objeto al girarlo u ocultarlo. Los proveedores denominados YOLOX y SigLIP2 incluyen adaptadores heurísticos: actualmente no realizan detección YOLOX ni embeddings SigLIP2 reales. Sus puntuaciones no demuestran que un objeto esté presente.

## Arquitectura

```mermaid
flowchart LR
    iPhone[App iPhone / SwiftUI] -->|HTTPS + credencial de dispositivo| Backend[Backend Go]
    Web[Web / React] -->|HTTP local + WebSocket| Backend
    Backend --> Ollama[Ollama / modelo de visión]
    Backend --> Perception[Perception / Python]
    Backend --> SQLite[SQLite / texto y eventos]
    Backend --> RAM[RAM / imágenes y referencias]
```

Las imágenes y referencias se mantienen en RAM. SQLite conserva mensajes, observaciones textuales y registros de ejecución. La identidad TLS y las credenciales de dispositivos se guardan en el directorio de datos. La inferencia usa el servidor Ollama configurado; para mantener los datos en tu equipo o LAN, usá un servidor bajo tu control. El dictado depende de la disponibilidad de reconocimiento en el dispositivo de iOS.

## Requisitos

- Go **1.26 o posterior**, según [go.mod](backend/go.mod).
- Python **3.9 o posterior**. El worker básico funciona con la biblioteca estándar.
- Node.js **26** (versión usada en la verificación), con ejecución nativa de TypeScript para los tests; npm para el cliente web.
- Ollama con un modelo que acepte imágenes. El valor predeterminado del repo es `qwen3-vl:4b`; se puede cambiar con `OLLAMA_MODEL`. Los modelos se descargan por separado y tienen sus propias licencias y requisitos de memoria.
- Para compilar iOS: macOS, Xcode con SDK compatible con iOS 17+ y XcodeGen. La instalación en un iPhone requiere configurar la firma.

La velocidad y la memoria necesarias dependen del modelo y el hardware. Los tests con mocks no miden la calidad visual ni el rendimiento de la GPU.

## Inicio rápido: navegador local

Desde un clon del repo, instalá las dependencias web:

```sh
git clone https://github.com/jbianchini/guidance-app.git
cd guidance-app
npm --prefix frontend ci
```

Copiá `.env.example` a `.env` para personalizar la configuración (`cp .env.example .env` en macOS/Linux o `Copy-Item .env.example .env` en PowerShell). El backend lee `backend/.env` primero y luego `.env` de la raíz; las variables ya definidas en el entorno tienen prioridad. Los scripts de descarga leen la variable de entorno `OLLAMA_MODEL`, no el archivo `.env`.

Con Ollama ejecutándose, descargá el modelo predeterminado:

```sh
ollama pull qwen3-vl:4b
```

Iniciá los servicios desde la raíz:

| Entorno | Diagnóstico | Arranque |
| --- | --- | --- |
| macOS | `./scripts/doctor.sh` | `./scripts/dev.sh` |
| Windows PowerShell | `.\scripts\doctor.ps1` | `.\scripts\dev.ps1` |

Abrí <http://127.0.0.1:8080>. El backend sirve el bundle web versionado; si modificás el frontend, ejecutá `npm --prefix frontend run build`. Para Vite con recarga automática: `npm --prefix frontend run dev` y <http://127.0.0.1:5173>.

El script POSIX de arranque requiere `lsof`. En Windows, cerrá la instancia anterior antes de volver a ejecutar el script. Para Linux u otro arranque manual, iniciá `python3 -m app.main` desde `perception/` y `go run ./cmd/server` desde `backend/`, en terminales separadas.

## App para iPhone

Seguí [ios/README.md](ios/README.md) para generar el proyecto Xcode, configurar el acceso HTTPS en la LAN y vincular el teléfono mediante un QR de un solo uso. La app valida la huella TLS dentro del flujo de vinculación; no requiere instalar una autoridad certificadora en el teléfono. El descubrimiento automático de cambios de IP sigue pendiente.

El puerto web/API 8080 es local y no está pensado para exposición pública. Habilitá el acceso móvil solo en una red privada de confianza. Consultá [SECURITY.md](SECURITY.md).

## Verificación

```sh
cd backend
go test ./...
go run ./cmd/smoke -mock=true
cd ../perception
python3 -m unittest discover -s tests -v
cd ../frontend
npm test
npm run build
```

También están disponibles `./scripts/smoke-test.sh` y `.\scripts\smoke-test.ps1` desde la raíz. El smoke test usa un fixture y Ollama simulado; no requiere un modelo descargado. Los tests de API pueden requerir permiso para abrir puertos de loopback.

## Documentación y contribuciones

- [SPEC.md](SPEC.md): comportamiento esperado y aceptación.
- [STATUS.md](STATUS.md): estado y evidencia de verificación; incluye una bitácora histórica.
- [AGENTS.md](AGENTS.md): instrucciones para agentes que trabajen en el código.
- [CONTRIBUTING.md](CONTRIBUTING.md): contribuciones y comprobaciones.
- [docs/architecture.md](docs/architecture.md): componentes y límites actuales.
- [docs/setup-windows.md](docs/setup-windows.md): arranque en Windows.
