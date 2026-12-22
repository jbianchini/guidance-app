# Original iPhone specification — archived

> Historical plan, not a statement that every item shipped. Current sources: [README](../README.md), [SPEC](../SPEC.md), and [STATUS](../STATUS.md).

## Goal and scope

Run the native iPhone client while the development Mac is off. The phone captures images, displays chat, and handles audio. The Windows GPU server maintains sessions, runs Perception, and answers through Ollama. Initial scope: one phone and one PC on a LAN. Remote Internet access, App Store distribution, and multiple servers were deferred.

## Intended experience

1. Display a temporary single-use QR on the PC, scan it on the iPhone, and confirm the server.
2. Type or dictate in Argentine Spanish; edit the draft and explicitly send it.
3. For a visual request, open the rear camera with permission and attach a recent frame. Show the sent message immediately with a thinking state.
4. Reply in one or two sentences and read them quickly. New responses interrupt previous speech; dictation stops playback.
5. Stop capture and microphone when the camera is disabled, the phone locks, or the app leaves the foreground. Show a resumable state when it returns.
6. During continuous guidance, keep the goal and give one instruction at a time. Wait while the user has not acted or is progressing. Correct or confirm only with sufficient visible evidence. Motion alone does not justify a notice. If required objects leave the frame, become occluded, or lack detail, preserve context and wait rather than inferring completion. Ask once for a clearer view if needed.

Show permission, connectivity, and server errors. Preserve a failed request's text for retry.

## Architecture and data

- SwiftUI in `ios/`; AVFoundation camera and speech playback, Speech dictation, and Keychain credentials. Prefer on-device dictation; unavailable local recognition must not silently switch to a cloud service.
- Reuse Go, Perception, and Ollama on Windows. The proposed mobile API used HTTPS and secure events; internal services stay on loopback.
- Pairing carries an address, server fingerprint, and temporary code exchanged for a revocable device credential. Local discovery, if added, must validate the same identity before accepting a new address.
- Build, sign, and install from the Mac. Native pairing avoids manually installing a root CA on the phone. Server startup is deployment-specific.
- Start uploads through user action. Keep images in RAM and text/metadata under the session policy. Show microphone activity during dictation.
- Measure before increasing capture rate. Bound resolution, cadence, and pending work. Drop old frames under backpressure. Prioritize direct questions and measure capture, upload, Perception, inference, and notice delivery separately.

## Acceptance proposed at the time

- Pair once and reconnect with the Mac off; test an IP change. Automatic IP discovery remains a separate requirement.
- Reject expired QR codes, revoked credentials, and mismatched server identities. Unauthenticated clients must not access sessions or events.
- Dictate, edit, send a rear-camera image, and hear a short response on a real iPhone. Verify speech interruption.
- Remove a mate cup from view and move a kettle: no pouring confirmation. Reintroduce the cup and require new evidence of water entering it. Text chat remains available.
- Test a static scene, sustained movement, and a brief gesture separately. Record correct/missed notices and latency with the available evidence.
- Verify upload stops when capture is disabled or the app backgrounds; verify reconnection after server sleep and preservation of pending text.
- Measure cold/warm time to the first audible notice and separate network, backend, and inference costs before setting a latency target.
