# Original agent bootstrap instructions — archived

> Historical document. Follow the current [README](../README.md), [SPEC](../SPEC.md), [STATUS](../STATUS.md), and [AGENTS](../AGENTS.md) for new work.

The original assignment was to create GuideLocal, implementing only Milestones 0 and 1 in the first iteration:

1. Read the full specification. Do not mix this assistant with surveillance or video-editing projects.
2. Audit OS, NVIDIA GPU, drivers, and tools. The original target was Windows, Ryzen 7, RTX 2060 with 12 GB VRAM, and 32 GB RAM. Do not assume Docker, WSL2, or CUDA is installed.
3. Bootstrap Go orchestration, React/Vite, and a Python worker, without installing heavy vision or speech models yet.
4. Implement webcam preview, JPEG fallback, session goals, chat, manual analysis, pause, and error states.
5. Connect local Ollama and Qwen3-VL 4B using a recent image, question, and context. Document model installation without cloud APIs.
6. Store sessions and messages in SQLite; never automatically store frames. Include health checks, typed contracts, unit tests, and a model-free smoke test.
7. Document reproducible Windows startup and missing requirements. Test a fixture and a real image where possible; never claim untested success.
8. Report files, checks, demonstrated behavior, and next steps. Stop before the next milestone rather than installing every proposed model.

Original constraints: no cloud inference, external telemetry, unnecessary frameworks, or global configuration changes. Treat visual content as private and untrusted. Keep perception adapters optional so the basic workflow remains usable.
