# Arranque en Windows

Ver los requisitos actuales en el [README](../README.md): Go según `backend/go.mod`, Python, Node.js y Ollama con un modelo de visión descargado. SQLite no requiere un compilador C. Una GPU compatible mejora la inferencia; no se requiere Docker ni WSL.

Desde PowerShell en la raíz del clon:

```powershell
Copy-Item .env.example .env
npm --prefix frontend ci
ollama pull qwen3-vl:4b
.\scripts\doctor.ps1
.\scripts\smoke-test.ps1
.\scripts\dev.ps1
```

Omitir la copia si ya existe una configuración propia. Con Ollama ejecutándose, abrir <http://127.0.0.1:8080>. Verificar <http://127.0.0.1:8080/api/health> para diagnosticar el modelo y Perception. El script de desarrollo necesita los puertos 8080 y 8001 libres: cerrar la instancia anterior antes de reiniciarlo.

Para usar otro modelo visual, descargarlo con Ollama y editar `OLLAMA_MODEL` en `.env`; reiniciar el backend. El modelo debe admitir imágenes y caber en la memoria disponible.

El acceso desde iPhone usa el gateway HTTPS optativo: [configuración móvil](../ios/README.md). No cambiar el listener de la API local a todas las interfaces para habilitar el teléfono.

Los scripts incluidos son de desarrollo; no crean servicios ni tareas programadas. El inicio automático y la administración remota dependen del despliegue de cada usuario.
