# GuideLocal — Project status and agent handoff

> Read this file, AGENTS.md, and SPEC.md before changing code or installing dependencies. Update this handoff with completed work, verification, decisions, and next steps before committing.

## Current handoff

The repository is public. Public documentation preparation was published as `c0204df`; its application baseline is `7df2934` (keep iPhone frame uploads running during chat). The owner requested no reserved-rights notice and no license selection in this delivery.

English translation covers documentation, agent instructions, source comments, UI labels, diagnostics, model instructions, test examples, and both web clients. Model prompts still request Spanish replies and iOS speech support remains Spanish. Legacy session labels, model-output markers, telemetry identifiers, saved voice-speed values, and Spanish command/keyword support remain for compatibility. The voice-speed UI uses English display names without changing stored preference values.

Important repository finding: `frontend/dist/` is an independently maintained standalone client served by Go, including the visual level tool. It is not the output of the current React sources. Validate Vite builds in a separate output directory; do not overwrite the standalone client.

Pre-existing descriptive Observation changes in Go and Swift remain local and are excluded from the translation commit. Review/publish that increment separately, deploy it, and run the real-camera acceptance in [SPEC.md](SPEC.md#7-acceptance-for-the-next-increment). A local passing test is not evidence of deployment or real-model accuracy.

The last recorded operational change stopped GuideLocal, Perception, Caddy, and Ollama and disabled their startup on the test PC. SSH remained enabled. The current PC state was not queried for repository preparation or translation.

## Public preparation verification

- Go unit tests and `go run ./cmd/smoke -mock=true` passed.
- Four Python worker tests and four frontend tests passed.
- `git diff --check` and relative file links passed.
- A bounded pattern scan of 204 historical Git blobs found no private-key blocks, GitHub tokens, AWS access-key IDs, or the API-key patterns checked. It also found no committed `.env`, `.db`, or signing-profile filenames. This is not a guarantee that every possible secret is absent.
- `.env.example` remains versionable. Personal configuration, runtime data, keys, and the generated Xcode project are ignored.
- Historical machine names and LAN addresses were generalized in current documentation. Git history was not rewritten.

## Original milestone history

The following records concern the original web prototype and must not be mistaken for current native-client delivery status.

| Milestone | Historical status | Delivered or proposed scope |
| --- | --- | --- |
| 0 — Bootstrap | Completed | Go/React/Python monorepo, diagnostics, safe defaults, health, structured logs, fixtures, tests, mock E2E |
| 1 — Conversational MVP | Completed | Camera/JPEG fallback, session goals and modes, Ollama questions, compact memory, explicit step confirmation, SQLite text history, WebSocket events |
| 2 — Lightweight perception | Completed as an event pipeline | Change/quality signals, static deduplication, candidate catalog, provider interfaces, event UI; YOLOX/SigLIP2 adapters are heuristic, not real semantic inference |
| 3 — Controlled proactivity | Originally pending | Event/task correlation, automatic model policy, trigger/discard metrics; later native work supersedes this original plan |
| 4 — Voice | Originally pending | Worker Whisper transcription and local TTS were proposed; native iOS later added platform dictation/speech separately |
| 5 — Local knowledge | Pending | Local manual/guide ingestion and retrieval |

The original proposal's 45-second cooldown is historical. Current code and `.env.example` use a configurable three-second default; inference and upload latency remain additional constraints.

## Historical E2E acceptance

| Criterion | Recorded evidence or limitation |
| --- | --- |
| Camera start/capture/pause | Web implementation and API tests reject frames while paused |
| Visual question | JPEG fixture tested with mocks and `qwen2.5vl:3b` |
| Memory | Two-turn smoke flow retains goal and prior turn |
| Ambiguity | Prompt/parser and quality checks request detail rather than assume certainty |
| Offline runtime | Local processing after dependencies and models are installed |
| No camera | Web JPEG fixture fallback and actionable feedback |
| No Ollama/model | Health/doctor provide model download guidance |
| Static scenes | Go/Python tests and three-identical-frame web diagnostic |
| GPU stress | Ten-query Windows VRAM/p95 measurement still pending |
| Automated regression | Go, Python, frontend, and model-free smoke tests |

## Technical decisions retained

1. SQLite uses `modernc.org/sqlite` to avoid CGO/MinGW requirements on Windows.
2. Lightweight perception has progressive optional integrations and CPU fallbacks. Heuristic output must not be described as confirmed object recognition.
3. The committed standalone web client and React/Vite source client are separate implementations. Preserve both until an explicit consolidation task.
4. Tests use HTTP recorders/custom transports where appropriate, but some current tests still open loopback sockets and need environment permission.
5. JPEG frames, reference templates, and learned views remain RAM-only. SQLite stores textual session data and telemetry.

## Development records

### November 4, 2026 — Bootstrap and first web iterations

Created the repository, Go orchestration and SQLite storage, RAM frame buffer, Ollama/mock client, worker scaffold, web client, Windows/POSIX scripts, fixtures, and mock/real-image smoke checks. Added change/quality filtering, static deduplication, provider interfaces, task candidates, and one-FPS assisted web sampling.

Fixed empty session goals, auto-scroll, camera capture when sending a message, missing-image feedback, and actual multi-turn Ollama history to reduce repetition with small vision models.

### Native iPhone foundation

Added optional mobile HTTPS, persistent identity, single-use pairing QR, and revocable device credentials. Built SwiftUI rear-camera chat, on-device dictation where supported, and interruptible speech. Verified Go tests, Windows cross-compilation, and Swift parsing, then installed Xcode 26.6 and XcodeGen 2.46.0. Initial SDK verification waited for Xcode setup/license completion.

### November 17, 2026 — Camera, speech, and sequences

- Device and simulator builds succeeded. Added text-only chat with camera off and persistent mute; text-only requests do not reuse old images.
- Camera control enabled continuous frame uploads and automatic chat notices. The iPhone samples every 500 ms in RAM and can upload four ordered frames.
- Multi-frame requests use an 8192-token context when needed. A four-image evaluation succeeded on the test server with no model error; real-task validation remained pending.
- Added selectable Spanish voices and four persistent speech speeds.
- Iteratively enlarged normal and reference-marking previews, then made the 9:16 layout adapt to available space. Signed device builds and installation were verified.

### November 17, 2026 — Reference visibility and learned angles

- Added optional reference matching in the Go backend with iPhone marking. Synthetic present/absent/partially occluded tests passed; real mate-cup acceptance remained pending.
- Frame responses include `reference_visible`. iPhone indicators show detected, lost, or searching. Logs `reference_checked`, `proactive_frame_checked`, `proactive_skipped`, and `proactive_evaluated` correlate decisions without storing images.
- Matching averages samples, searches more positions, covers 50–200% scales, and tolerates lower contrast. Go tests and deployed health checks passed.
- After three consecutive matches, tracking can learn a sufficiently different view, retaining the original plus up to three additional RAM views. Recovery searches all stored views. Changing references resets the gallery; five-minute inactivity expiry is checked on subsequent use. `reference_checked` logs `learned_views`.
- Synthetic learning/loss/recovery tests, Windows deployment, and health passed. A slow physical rotation with an earbud case remained pending.
- Added `learned_new_view` even when replacing an old learned view. The iPhone shows a blue Learning indicator for two seconds. Go tests, signed installation, and server health passed.

### November 17, 2026 — Model and observation diagnosis

The reference deployment switched to `gemma4:12b`; health confirmed configured/installed model and reachable Ollama. View learning belongs to the tracker and does not train Gemma.

The original client waited for upload responses and paused observation during chat, causing tracking gaps. Initial vague questions could produce a weak goal. A three-photo structured-output Gemma test correctly separated open, closed, and occluded earbud-case states, but did not establish continuous accuracy or latency. The deployed flow still used its earlier output contract.

Plan: decouple frame/tracking work from inference; support observation without a prior task goal; validate state/evidence and suppress indeterminate/repeated notices; expose persistent learned-view counts and recoverable decision logs; run physical acceptance.

### November 17, 2026 — Tracking during chat, published

Published `7df2934`: iPhone uploads continue during a chat query while the request can remain observation-only. Backend model evaluation is decoupled from frame ingestion. Go tests, Windows cross-build, and simulator build passed.

Deployed the Windows executable with a rollback backup at `backend/server.exe.backup-20261117-175326`. Health reported SQLite, Perception, Ollama, and configured/installed Gemma. Signed iPhone installation succeeded. Real-camera continuity, cadence, and latency still needed measurement.

### November 17, 2026 — Descriptive Observation, local unpublished work

Local changes define a separate Observation toggle and an independent session without chat goals or task steps. The backend can evaluate the first clear scene and publish evidence-backed notices. The iPhone stops polling that session when disabled.

At that time, Go tests, whitespace checks, and simulator compilation passed. A simulated Ollama test covered the initial notice, silence, duplicate suppression, and a state returning after another transition. These pre-existing Go/Swift changes are excluded from public preparation and English translation commits. They still require separate review, deployment, installation, and Gemma/camera acceptance for the case, mate cup, and cancellation scenarios.

## English translation verification

- Verified the exact staged application snapshot separately from the pre-existing local Observation work.
- Go tests and the seven-step mock smoke test passed. Python worker tests (4) and frontend tests (4) passed. The local unpublished orchestrator tests also passed after translation.
- React TypeScript/Vite production build passed into a temporary output directory, preserving the standalone served client. Added the missing Node test type declarations and npm lockfile needed for the documented clean install.
- XcodeGen and an unsigned iOS Simulator build passed. Xcode emitted CoreDevice plugin diagnostics and Camera Sendable warnings; these were not addressed by this translation. No device installation or live-camera validation was performed.
- Standalone JavaScript syntax, relative documentation links, and whitespace checks passed. Renamed the iOS historical documents to English filenames and updated their links.
- No speech-language migration, deployment, reserved-rights notice, or license was added.

## Next steps

1. Review the remaining local Observation implementation independently of the English translation.
2. Deploy only after its tests/builds pass and an explicit deployment request.
3. Run the real-device acceptance in the specification; record cadence, model latency, tracking losses, hallucinations, missed changes, and repeated notices.
4. Keep hardware/deployment claims separate from mock and compile checks.
