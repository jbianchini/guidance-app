# Current GuideLocal architecture

The [README](../README.md) covers startup; the [specification](../SPEC.md) defines the experience and acceptance criteria.

```mermaid
flowchart TD
    Phone[SwiftUI / iPhone] -->|Authenticated HTTPS / LAN| Mobile[Go mobile gateway]
    Browser[React / local browser] -->|HTTP + WebSocket / loopback| API[Go API]
    Mobile --> API
    API --> Orchestrator[Orchestrator / per-session policy]
    Orchestrator -->|Text or image queries| Ollama[Configurable Ollama]
    Orchestrator --> Worker[Python Perception]
    Orchestrator --> Tracker[References and frames / RAM]
    Orchestrator --> Store[SQLite / text and events]
```

## Components and limitations

- The backend uses SQLite without CGO, keeps a bounded per-session frame buffer, and coordinates model queries. Policy limits concurrency per session and applies a configurable proactive evaluation interval.
- The optional mobile gateway generates a temporary QR through loopback and uses persistent TLS identity plus revocable credentials. The iPhone stores pairing in Keychain.
- Reference tracking uses visual samples in RAM and can learn additional views. It is not robust object recognition across arbitrary angles or occlusions.
- Perception exposes change and quality signals. Current YOLOX/SigLIP2 providers contain heuristic logic, not real semantic inference. Even with a configured ONNX session, `detect()` still returns its heuristic result.
- The iOS client captures and uploads image sequences; model processing adds latency. Continuous behavior requires real-camera and real-hardware validation.
- The standalone web client in `frontend/dist/` is served by Go and includes a visual level tool. The React/Vite development client in `frontend/src/` is a separate implementation with older step controls. A Vite build would replace the standalone client if written into `dist/`; use another output directory. Neither web client defines the native iOS experience.

## Data

Frames, references, and learned views stay in RAM. Conversations, text observations, and execution records are stored in SQLite. Mobile identity and credentials persist in data files. Never include those files in the repository or public reports.
