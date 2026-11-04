# Guía de Instalación y Arranque en Windows (Hito 0 y Hito 1)

Esta guía describe cómo iniciar **GuideLocal** de forma nativa en Windows (hardware objetivo: **AMD Ryzen 7 + NVIDIA RTX 2060 12 GB VRAM + 32 GB RAM**), **sin requerir Docker ni WSL2**.

## 1. Requisitos previos en Windows
1. **Drivers NVIDIA:** Instalá el driver Game Ready o Studio actualizado para la RTX 2060 12 GB y verificá en PowerShell:
   ```powershell
   nvidia-smi
   ```
2. **Go (>= 1.24):** https://go.dev/dl/ (no requiere MinGW ni CGO porque SQLite usa `modernc.org/sqlite`).
3. **Node.js (>= 20 LTS):** https://nodejs.org/
4. **Python (>= 3.9):** https://www.python.org/downloads/windows/ (en Hito 0/1 el worker usa únicamente la biblioteca estándar).
5. **Ollama para Windows:** https://ollama.com/download/windows

## 2. Paso a paso en PowerShell

### Paso 1: Inspeccionar el entorno con el Doctor
Desde la raíz del repositorio en PowerShell:
```powershell
.\scripts\doctor.ps1
```
El doctor verifica `nvidia-smi` (modelo de GPU, VRAM total/libre y driver), `go`, `node`, `python`, `ollama`, el estado de SQLite y si el modelo `qwen3-vl:4b` está descargado.

### Paso 2: Descargar el modelo VLM local en Ollama
Si `qwen3-vl:4b` no figura en `ollama list`, descargalo ejecutando:
```powershell
.\scripts\pull-model.ps1
# Equivalente manual:
ollama pull qwen3-vl:4b
```
*(Opcional: si ya tenés otro modelo visual en Ollama como `qwen2.5vl:3b` o `qwen2.5vl:7b`, podés definir `$env:OLLAMA_MODEL="qwen2.5vl:3b"` sin descargar nada adicional).*

### Paso 3: Ejecutar tests y Smoke Test sin modelos (Mock)
Para verificar que todo el código compila y pasa las pruebas sin depender de la GPU:
```powershell
.\scripts\smoke-test.ps1
```

### Paso 4: Iniciar el sistema completo
Para levantar el Worker Python (`127.0.0.1:8001`) y el Backend Go (`127.0.0.1:8080`, que también sirve la interfaz web lista para usar):
```powershell
.\scripts\dev.ps1
```
Luego abrí en tu navegador:
- **UI servida directamente por el Backend Go:** `http://127.0.0.1:8080`
- **Opcional (modo desarrollo Vite con HMR):** en otra terminal ejecutá:
  ```powershell
  cd frontend
  npm install
  npm run dev
  ```
  y abrí `http://127.0.0.1:5173`.
