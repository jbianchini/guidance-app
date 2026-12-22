# Contributing to GuideLocal

Read the [README](README.md), [specification](SPEC.md), and [AGENTS.md](AGENTS.md). This is an experimental project. Distinguish current behavior from pending acceptance criteria in [STATUS.md](STATUS.md).

When reporting an issue, include the operating system, client version, vision model, reproduction steps, and expected versus actual behavior. Share only minimal, anonymized logs; never include credentials, pairing QR codes, databases, or private images.

For a contribution, explain the problem, the change, and the checks performed. Follow the README's test commands and run `git diff --check`. Check both web implementations when changing shared text or behavior. The standalone `frontend/dist/` client is maintained independently of React/Vite; build React to a separate output directory. Mock tests do not replace visual acceptance on a real iPhone.

Do not add cloud services, heavy dependencies, or camera/microphone permissions as incidental parts of a fix. Explain architecture changes in the specification. Preserve third-party license and attribution requirements for dependencies and models.

Use English for repository documentation, comments, UI text, and developer-facing messages. Keep documented compatibility markers and multilingual test cases when required.
