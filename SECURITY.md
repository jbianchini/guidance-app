# Security and private data

GuideLocal is a prototype for local use or a trusted private LAN. The local API, Ollama, and Perception are not intended for direct Internet exposure. Mobile access uses a separate HTTPS gateway with pairing and device credentials.

Images remain in RAM; text history and events persist in SQLite. Configuration, TLS identity, and mobile credentials may contain sensitive data. Never upload `.env`, data directories, personal logs, QR codes, private certificates, or signing profiles.

If you discover a vulnerability, use GitHub's private security reporting channel if enabled. Avoid publishing exploitable details or private data in an issue. If no private channel is configured, contact the maintainer before sharing those details. There is no supported-version policy or guaranteed response time.

Model output can be incorrect. It must not be treated as a safety verification for a physical task.
