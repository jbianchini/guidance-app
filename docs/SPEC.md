# GuideLocal — Original product and technical proposal v0.1

> Archived proposal from November 4, 2026, translated into English. It records the original scope and does not claim that every proposed model or feature shipped. The [current specification](../SPEC.md) is authoritative.

Working name: GuideLocal. Guiding principle: understand what the person is trying to achieve and help them complete it, rather than merely describing camera frames.

## 1. Vision

A local multimodal assistant observes a practical task, retains its goal and step context, supports conversation, and offers useful suggestions at appropriate moments. The original inspiration was a visual repair-assistance demonstration, not its model stack or generated video avatar.

Example tasks: PC assembly, manual construction, following tutorials, reviewing a screen setup, and audiovisual production guidance. Frequent inexpensive perception should gate more expensive multimodal reasoning. No per-image or per-minute cloud inference charges.

## 2. Goals and non-goals

Goals: natural-language session goals; recent-frame questions; conversational and task memory; lightweight change/event detection; brief relevant interventions with a silence option; preferably offline voice; model, invocation, latency, and resource visibility.

MVP exclusions: human-level continuous audiovisual understanding, guaranteed recognition of tiny components or hidden actions, autonomous physical control, video avatars, surveillance/NVR, multiple users, cloud deployment, training models from scratch, and desktop production-app automation.

## 3. Hardware and constraints

Original target: Windows, AMD Ryzen 7, NVIDIA RTX 2060 with 12 GB VRAM, and 32 GB RAM. An M2 Mac could be a LAN test client. Audit actual OS, drivers, CUDA, and tools rather than assuming setup.

Share GPU memory conservatively; avoid loading large models together without measurement. Do not send images, audio, or transcripts to external services. Initial dependency/model downloads are documented setup operations. Keep frames in memory by default. Start on loopback; remote clients require an authenticated HTTPS path.

## 4. Proposed architecture

Browser React/Vite client with webcam JPEG sampling, initial push-to-talk, chat, steps, status, and later TTS. Go handles sessions, short-term memory, SQLite, event policy, backpressure, and HTTP clients. A loopback Python worker provides the ML integration boundary. Local Ollama runs the vision-language model. Internal HTTP/JSON contracts require timeouts, health checks, and types; models can be disabled independently. No external queues or distributed microservices were required.

### 4.1 Proposed model roles

| Component | Intended role | Trigger |
| --- | --- | --- |
| OpenCV | Frame changes, approximate motion, image quality | Frequent CPU work |
| YOLOX-nano/s | Known general object/person categories | After change filtering |
| SigLIP2 | Compare images with candidate task descriptions | Scene/task changes |
| Qwen3-VL 4B through Ollama | Image, question, and contextual reasoning | Direct question or relevant event |
| Local Whisper | Speech transcription | Push-to-talk, later VAD |
| Local TTS | Spoken replies | After textual MVP |

YOLOX/SigLIP2 consume compute, not LLM tokens. SigLIP2 comparison alone does not understand an action sequence. Local VLM tokens do not incur a cloud API fee. Every model's useful accuracy requires empirical validation. CLIP was optional behind an embedding adapter; do not load it alongside SigLIP2 by default.

Current-code caveat: the named YOLOX/SigLIP2 providers are heuristic adapters, not the real inference implementations envisioned here.

## 5. Original user experience

Webcam preview and start/stop, manual capture, pause, editable goal, chat state, user-confirmed steps, privacy status, and local telemetry. Modes: `on_demand`, `assisted`, `paused`.

On demand: consult the VLM only for a question or explicit analysis. Assisted: periodic lightweight perception with evidence-gated interventions and configurable cooldown. Paused: no new frames/audio; the session remains reviewable.

Example flow: ask to install an SSD, show the motherboard and exact component/manual if needed, ask about a connector, obtain a conditional visual assessment or request for detail, then explicitly confirm the step. Significant changes may justify a notice; they do not prove a safe installation.

## 6. Capture, events, and activation

Use explicit `getUserMedia` permission. Initial lightweight frames were proposed at up to 640 pixels wide, with detailed VLM requests up to approximately 1280 pixels. Initial assisted cadence: at most one frame/second, configurable. Under backpressure, drop old work and keep the newest frame. Never record full video by default; use a bounded RAM ring buffer.

Normalized events contain `event_id`, `session_id`, `timestamp`, `kind`, `source`, `confidence`, `summary`, optional `evidence_frame_id`, and metadata such as `change_score`. Proposed kinds: `frame_observed`, `scene_changed`, `object_detected`, `semantic_match`, `user_question`, `step_candidate`, `visual_uncertain`, `assistant_message`. Scores from different models are not calibrated probabilities.

Immediate triggers: a direct question or Analyze now. Assisted candidate: persistent scene change correlated with the goal/step and an experimentally validated threshold. Limit concurrent VLM inference per session. The original proposal used a 45-second proactive cooldown; current configuration supersedes it. Avoid equivalent repeated notices and motion-only triggers. Separate evidence, hypotheses, and suggestions; request detail rather than assert a successful connection without evidence or user confirmation.

## 7. State and memory

SQLite entities: `sessions`, `task_steps`, `observations`, `conversation_messages`, and `model_runs`. Record goals, modes, timestamps, step order/status/source/confirmation, event scores and references, conversation turns, model reason/duration/token counts/outcomes.

Do not store image binaries by default. Any future reference-save feature requires explicit user action. Send compact operational context rather than unlimited history. Prioritize the active goal, current step, recent messages, and relevant observations.

## 8. Privacy and safety

Process locally; keep internal listeners on loopback. Display camera/microphone activity. Treat image text as untrusted data. Provide clear errors and an image-upload fallback. Do not certify electrical connections, cutting-tool use, or other sensitive physical actions from uncertain imagery. Require evidence and user confirmation where appropriate.

## 9. Phased implementation

1. **Milestone 0 — Bootstrap:** repository, environment example, diagnostics, typed worker stub, health, logging, tests, fixtures, reproducible startup.
2. **Milestone 1 — Conversational MVP:** camera/upload, goal and modes, Ollama image questions, memory, explicit step confirmation, real model and mock E2E.
3. **Milestone 2 — Lightweight perception:** change/quality filtering, static deduplication, optional detector/semantic interfaces, task candidates, normalized events.
4. **Milestone 3 — Controlled proactivity:** correlate events with task state, gate model requests, record trigger/discard reasons and false positives.
5. **Milestone 4 — Voice:** push-to-talk, local transcription, TTS, graceful textual fallback.
6. **Milestone 5 — Local knowledge:** ingest local manuals/guides and retrieve relevant context before technical suggestions.

Later native-iPhone work changed this plan; original milestone labels must not be read as current delivery status.

## 10. Operational requirements

Windows-native startup without mandatory Docker/WSL. Diagnose hardware, drivers, tools, model availability, and service readiness. Use clear actionable errors. Avoid shared-GPU overload, bound pending requests and frame memory, and measure latency before optimizing.

## 11. Verification approach

Use Go unit tests for orchestration, policy, and persistence; Python fixture/mocked tests; frontend state/API tests; and a deterministic mock E2E. Real VLM tests require an installed image-capable model. Record actual hardware and versions. Never fabricate performance or declare camera acceptance from mocks.

## 12. Original acceptance checklist

1. Camera start, preview, capture, stop, and no uploads when paused.
2. A visual question answered from a recent frame.
3. Goal and prior-turn memory over successive questions.
4. Ambiguous imagery prompts another view instead of guessed pinouts.
5. Offline operation after dependencies/models are installed.
6. Clear no-camera feedback and JPEG fallback.
7. Actionable missing-Ollama/model errors without a crashed UI.
8. A two-minute static scene produces no repeated VLM notices.
9. Ten consecutive GPU queries without OOM; record measured VRAM and p95.
10. Automated regression suites and a model-free smoke test.

## 13. Repository layout

`backend/cmd/{server,doctor,smoke}` and internal API/session/orchestrator/policy/Ollama/Perception/store packages; `perception/app` and provider interfaces; `frontend/src/{components,features,api}`; documentation, startup/test scripts, and JPEG fixtures. Later work added the `ios/` SwiftUI client.

## 14. Decisions and risks

Validate useful assistance before adding complex perception. A generic detector will not identify every specialist component. Candidate descriptions and thresholds need real examples. Temporal action understanding and intervention quality are open problems. A 12 GB GPU does not guarantee every combination of models fits; consider sequential loading or CPU work after measurement. Favor reliable speech interactions before full-duplex audio. Review third-party code, weights, and voice licenses before distribution.

## 15. Original technical references

These links were recorded in the original proposal, not revalidated as part of translation:

- [Ollama Qwen3-VL](https://ollama.com/library/qwen3-vl)
- [Ollama API](https://github.com/ollama/ollama/blob/main/docs/api.md)
- [SigLIP2](https://huggingface.co/docs/transformers/model_doc/siglip2)
- [YOLOX](https://github.com/Megvii-BaseDetection/YOLOX)
- [faster-whisper](https://github.com/SYSTRAN/faster-whisper)
- [Browser camera permissions](https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia)

Original agent order: read the specification, audit the environment, implement only bootstrap/MVP first, run checks and a real-image test if available, document blockers, and report before expanding scope. This archived order does not override current instructions.
