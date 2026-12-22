# Windows startup

See the [README](../README.md) for current requirements: Go as specified by `backend/go.mod`, Python, Node.js, and Ollama with a downloaded vision model. SQLite needs no C compiler. A compatible GPU improves inference; Docker and WSL are not required.

From PowerShell at the repository root:

```powershell
Copy-Item .env.example .env
npm --prefix frontend ci
ollama pull qwen3-vl:4b
.\scripts\doctor.ps1
.\scripts\smoke-test.ps1
.\scripts\dev.ps1
```

Skip the copy if you already have personal configuration. With Ollama running, open <http://127.0.0.1:8080>. Check <http://127.0.0.1:8080/api/health> for model and Perception diagnostics. The development script needs ports 8080 and 8001 free: close the previous instance before restarting.

To use another vision model, download it through Ollama, edit `OLLAMA_MODEL` in `.env`, and restart the backend. The model must accept images and fit available memory.

iPhone access uses the optional HTTPS gateway: [mobile setup](../ios/README.md). Do not bind the local API to all interfaces to enable phone access.

The included scripts are for development; they do not create services or scheduled tasks. Automatic startup and remote administration depend on each user's deployment.
