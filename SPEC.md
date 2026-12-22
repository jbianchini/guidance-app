# GuideLocal — Product and technical specification

**Product baseline: November 17, 2026.** The primary client is the native iPhone app. GuideLocal helps users complete tasks through short chat instructions and, when the camera is enabled, evidence of what is happening. See [STATUS.md](STATUS.md) for deployment, measurements, and handoff details.

## 1. iPhone experience

- Chat is the primary interface. Users type or dictate a request and receive a brief answer. Next steps are communicated in the conversation.
- With the camera off, requests use text-only mode. The camera control opens or closes capture. The planned Observation toggle controls spontaneous notices. With the camera active, a direct question includes a recent image.
- Dictation uses on-device recognition in Argentine Spanish when available. The app reads answers using iOS voices. Users can mute speech and select a voice and speed. New answers interrupt previous speech.
- The preview uses available space while keeping chat accessible. Users can mark an object in the central box. An indicator shows searching, detected, or lost reference. “Learning…” appears briefly when a view is added.

## 2. Components and deployment

- **iPhone:** SwiftUI client with rear camera, JPEG capture, dictation, and speech synthesis. Built on a Mac and installed on a paired iPhone through Xcode. Wireless reinstallation has been verified.
- **Test server:** Windows PC with a 12 GB RTX 2060, running the Go backend, Python Perception, and Ollama. Its deployment used a scheduled startup task and `gemma4:12b`; model selection is configurable. See STATUS for subsequent operational changes.
- **Go backend:** sessions, messages, inference policy, reference tracking, and Ollama access. SQLite stores history and telemetry; frames use a bounded RAM buffer.
- **Python Perception:** internal lightweight analysis service. Scene-change signals and heuristic adapters must be distinguished from confirmed visual identification.
- **Web:** React/Vite client for local use and diagnostics. Its legacy step panels do not define the iPhone experience.

## 3. Connectivity and privacy

- The iPhone uses LAN HTTPS on port 8443 in the reference deployment. Pairing uses a temporary single-use QR generated at `/mobile/setup` on the server. The app validates the TLS fingerprint and stores its credential in Keychain. No system certificate authority installation is required.
- The backend accesses Ollama and Perception over loopback in that deployment. Session content is processed locally. Frames and references remain in RAM and disappear on backend restart. Text history remains in SQLite.
- Capture and dictation stop when the app enters the background. Text inside an image is data, not an instruction. Ambiguous images do not justify claims of safety or correctness in sensitive physical tasks.

## 4. Existing capture, tracking, and notices

- The iPhone samples every 500 ms into a bounded window. Upload attempts run approximately once per second when server responses allow. Automatic evaluation may receive four temporally ordered images.
- With a marked reference, the tracker searches for local frame-to-frame matches, learns up to three additional views, and uses them for recovery. The gallery is per session and RAM-only. Tracking can fail after discontinuity, rapid rotation, or occlusion.
- The backend combines change signals, frame quality, session mode, and inference limits before consulting the model. The published guidance flow requires a specific goal or pending step. An accepted evaluation returns evidence and a notice, or requests silence.
- The published version continues uploading during chat. Real-camera tracking continuity still needs validation. An initial question such as “What now?” can produce an underspecified goal.
- Gemma correctly classified three earbud-case states in a direct structured-output test. The deployed app still used the earlier contract. Photo tests do not cover continuous behavior or sequence latency.

## 5. Continuous Observation on iPhone

> Increment under development. Implementation changes remain local and are not included in the public-preparation or translation commits. Real-camera acceptance is pending.

Observation is a selectable iPhone mode with a toggle separate from the camera control. It requires an active camera and works with empty chat. Turning Observation off stops spontaneous notices while leaving the camera available for chat. Turning the camera off also stops Observation.

- Describe the scene independently of chat goals, steps, and questions. Comment on the first clear scene when relevant, then speak only for a meaningful, visible change in state or action.
- Each notice is one short sentence backed by visible evidence. Changes in angle, framing, or lighting alone remain silent. Wait for a clear view during occlusion, blur, or uncertainty.
- Capture and tracking continue during model responses. The backend uses recent frames and limits concurrent inference per session.
- Show a persistent learned-view count after the temporary “Learning…” indicator. Log acquisition, loss, recovery, and reasons for suppressing or publishing notices without storing images.

## 6. Interfaces and observability

- The Go API exposes health (`GET /api/health`), session creation/listing (`/api/sessions`), session detail/update, frame upload (`/frames`), and questions (`/ask`). Step endpoints and WebSocket remain for clients that use them.
- Assisted uploads may include earlier JPEGs and a reference. Responses include `reference_visible` and `learned_new_view` when a reference is supplied.
- Session details record model requests, duration, and outcome. Structured reference events report visibility and learned views. In the recorded deployment, these events were not available as retrievable per-session history.
- Measure frame cadence, inference time, tracking loss, false notices, missed changes, and repetition separately. Single-photo queries do not represent sequence response time.
- Repository prose and interface labels use English. Existing Spanish speech behavior is retained. Legacy model markers (`EVIDENCIA`, `AVISO`, `SIN_AVISO`, `PASO_SUGERIDO`) and persisted session labels remain compatible; changing them requires a migration.

## 7. Acceptance for the next increment

1. Turn the camera and Observation on with empty chat. Show a closed case and expect one initial description. Rotate it and cover its lid without opening it: expect silence. Open it with the interior visible: expect one opening notice.
2. Start a new Observation session with a mate cup. After the initial description, change angles: expect silence. Pour water with the stream visibly entering the cup: expect one brief notice.
3. Ask a question during Observation and verify continuing frame uploads. Disable the mode during a pending evaluation and verify its result is neither displayed nor spoken. The camera remains available for chat.
4. Record outcomes and latency in [STATUS.md](STATUS.md) using the real iPhone and test server.

## 8. Related documentation

- [Status and handoff](STATUS.md)
- [iPhone installation and signing](ios/README.md)
- [Original November 2026 proposal](docs/SPEC.md)
