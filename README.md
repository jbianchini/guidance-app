# GuideLocal

An experimental visual assistant that processes conversations and images through a local model served by Ollama. The main client is a native iPhone app; a PC runs the backend and inference. A web client is also available for development and diagnostics.

GuideLocal aims to help with practical tasks through short instructions, conversation context, and visual evidence when the camera is enabled.

## Status

Development prototype, with no stable release. Features include chat with or without a camera, iOS dictation, selectable speech voices and rates, continuous capture, and optional tracking of a marked object. Descriptive Observation mode is under development; acceptance testing with a real camera remains pending. See [SPEC.md](SPEC.md) and [STATUS.md](STATUS.md) to distinguish implementation, verification, and deployment.

Visual interpretation can be wrong or hallucinate details. Reference tracking can lose an object when it rotates or becomes occluded. The providers named YOLOX and SigLIP2 currently contain heuristic adapters, not actual YOLOX detection or SigLIP2 embeddings. Their scores do not establish that an object is present.

## Architecture

```mermaid
flowchart LR
    iPhone[iPhone app / SwiftUI] -->|HTTPS + device credential| Backend[Go backend]
    Web[Web / React] -->|Local HTTP + WebSocket| Backend
    Backend --> Ollama[Ollama / vision model]
    Backend --> Perception[Perception / Python]
    Backend --> SQLite[SQLite / text and events]
    Backend --> RAM[RAM / images and references]
```

Images and references stay in RAM. SQLite stores messages, text observations, and execution records. TLS identity and device credentials are stored in the data directory. Inference uses the configured Ollama server; use a server you control to keep data on your own machine or LAN. Dictation depends on iOS on-device recognition availability.

## Requirements

- Go **1.26 or later**, as specified in [go.mod](backend/go.mod).
- Python **3.9 or later**. The basic worker uses only the standard library.
- Node.js **26** (the version used for verification), with native TypeScript execution for tests; npm for the web client.
- Ollama with an image-capable model. The repository default is `qwen3-vl:4b`, configurable with `OLLAMA_MODEL`. Models are downloaded separately and have their own licenses and memory requirements.
- For iOS builds: macOS, Xcode with an iOS 17+ compatible SDK, and XcodeGen. Installing on an iPhone requires signing configuration.

Speed and memory requirements depend on the model and hardware. Mock tests do not measure visual accuracy or GPU performance.

## Quick start: local browser

Clone the repository and install web dependencies:

```sh
git clone https://github.com/jbianchini/guidance-app.git
cd guidance-app
npm --prefix frontend ci
```

Copy `.env.example` to `.env` to customize settings (`cp .env.example .env` on macOS/Linux or `Copy-Item .env.example .env` in PowerShell). The backend reads `backend/.env` first, then the root `.env`; existing environment variables take precedence. Model download scripts read the `OLLAMA_MODEL` environment variable, not `.env`.

With Ollama running, download the default model:

```sh
ollama pull qwen3-vl:4b
```

Start services from the repository root:

| Environment | Diagnostics | Start |
| --- | --- | --- |
| macOS | `./scripts/doctor.sh` | `./scripts/dev.sh` |
| Windows PowerShell | `.\scripts\doctor.ps1` | `.\scripts\dev.ps1` |

Open <http://127.0.0.1:8080>. The backend serves the standalone client in `frontend/dist/`. The React/Vite development client in `frontend/src/` is a separate implementation and does not currently generate that standalone client. For Vite live reload, run `npm --prefix frontend run dev` and open <http://127.0.0.1:5173>. Build React into a separate directory to avoid replacing the standalone client.

The POSIX startup script requires `lsof`. On Windows, close the previous instance before starting again. For Linux or manual startup, run `python3 -m app.main` from `perception/` and `go run ./cmd/server` from `backend/` in separate terminals.

## iPhone app

Follow [ios/README.md](ios/README.md) to generate the Xcode project, enable LAN HTTPS access, and pair the phone using a single-use QR code. The app checks the TLS fingerprint during pairing; no certificate authority needs to be installed on the phone. Automatic discovery after an IP change is still pending.

The web/API listener on port 8080 is local and is not intended for public exposure. Enable mobile access only on a trusted private network. See [SECURITY.md](SECURITY.md).

The interface and repository documentation are in English. The existing iOS speech features target Spanish; model instructions preserve Spanish conversational responses. Legacy persisted session labels and model-output markers remain supported for compatibility.

## Verification

```sh
cd backend
go test ./...
go run ./cmd/smoke -mock=true
cd ../perception
python3 -m unittest discover -s tests -v
cd ../frontend
npm test
npm run build -- --outDir /tmp/guidelocal-react-build
```

The root scripts `./scripts/smoke-test.sh` and `.\scripts\smoke-test.ps1` run the test suites and mock smoke test. The smoke test uses a fixture and simulated Ollama, so no downloaded model is required. API tests may require permission to open loopback ports.

## Documentation and contributions

- [SPEC.md](SPEC.md): expected behavior and acceptance criteria.
- [STATUS.md](STATUS.md): implementation status and verification evidence, including historical records.
- [AGENTS.md](AGENTS.md): instructions for coding agents.
- [CONTRIBUTING.md](CONTRIBUTING.md): contributions and checks.
- [docs/architecture.md](docs/architecture.md): current components and limitations.
- [docs/setup-windows.md](docs/setup-windows.md): Windows setup.
