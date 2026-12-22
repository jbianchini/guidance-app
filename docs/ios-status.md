# iPhone implementation status — historical snapshot, November 16, 2026

> This snapshot is historical. Use [STATUS](../STATUS.md), [SPEC](../SPEC.md), and [the installation guide](../ios/README.md) for current work.

## Recorded completion

- Initial native client published at `4dda103`: SwiftUI, rear camera, per-question chat, local Spanish dictation where available, and fast speech that interrupts the previous answer.
- The Windows test server ran Go, Perception, and Ollama with `qwen3-vl:8b-instruct`. A deployment-specific scheduled task handled startup. Mobile HTTPS used the server's LAN address on port 8443 with a private-subnet firewall rule; Caddy served the separate web path.
- The backend generated persistent TLS identity and a temporary single-use pairing QR at `/mobile/setup`. The app pinned the fingerprint and stored credentials in Keychain, avoiding system CA installation.
- Go tests covered pairing expiry/reuse, identity persistence, and revocation. A Windows binary was deployed over SSH; pairing and unauthorized mobile rejection were verified.
- Xcode 26.6 and XcodeGen 2.46.0 were installed. The generated project and Swift syntax checks passed; the iOS SDK build was initially blocked by pending Xcode license acceptance.

## Next steps recorded then

Complete Xcode setup, trust and configure a development iPhone, build and sign, pair against the server, and test a dictated visual request with the Mac off. Record permissions, iOS version, local dictation support, response latency, and audio problems.

Further acceptance items were camera and dictation behavior, interrupted speech, reconnect/background handling, IP changes, continuous capture, sustained and brief motion, static scenes, and recovery from server sleep. Later progress supersedes this checklist; consult the root status file.
