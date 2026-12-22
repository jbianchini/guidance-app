# Initial benchmarks and observability — Milestones 0 and 1

Historical measurements only. These numbers are not current performance guarantees. See [STATUS](../STATUS.md) for later work.

## Audited bootstrap environment

- Development/test machine: MacBook Pro, `darwin/arm64`, Apple M2 (8 CPU cores, 10 GPU cores, Metal 4), 24 GB unified memory, macOS 26.5.2.
- Tools: Go 1.26.5, Node.js 26.8.2 / npm 11.19.1, Python 3.9.6 and 3.14.7, Ollama 0.33.3 at loopback port 11434.
- Installed vision models at the time: `qwen2.5vl:3b` (3.2 GB), `qwen2.5vl:7b` (6.0 GB), and `moondream:latest` (1.7 GB).
- Repository default: `qwen3-vl:4b`, configurable through `OLLAMA_MODEL`. Windows diagnostics use `nvidia-smi` where available.

## Recorded measurements

| Test | Model | Image | First turn | Warm second turn | Frames on disk | Result |
| --- | --- | --- | --- | --- | --- | --- |
| Mock E2E | `qwen3-vl:4b (mock)` | `tests/fixtures/sample_board.jpg`, 48.5 KB | 12 ms | 12 ms | No | PASS |
| Local VLM | `qwen2.5vl:3b` | Same fixture | 21,305 ms, including cold load | 7,058 ms | No | PASS |

## Pending Windows measurements

Run ten consecutive queries on the 12 GB RTX 2060, recording p50/p95 latency and VRAM from `nvidia-smi`. Do not infer those measurements from the Mac or mock results.
