# Seguridad y datos privados

GuideLocal es un prototipo para uso local o en una LAN privada de confianza. No está preparado para exponer la API local, Ollama o Perception directamente a Internet. El acceso móvil usa un gateway HTTPS separado con vinculación y credenciales de dispositivo.

Las imágenes se mantienen en RAM; el historial textual y los eventos se persisten en SQLite. La configuración, la identidad TLS y las credenciales móviles pueden contener datos sensibles. No subir `.env`, directorios de datos, logs personales, QR, certificados privados ni perfiles de firma.

Si encontrás una vulnerabilidad, usá el canal privado de seguridad de GitHub si está habilitado. Evitá publicar detalles explotables o datos privados en un issue. Si no existe un canal privado configurado, contactá al mantenedor antes de compartir esos detalles. No hay una política de versiones soportadas ni un plazo de respuesta garantizado.

Los resultados del modelo pueden ser incorrectos. No deben tomarse como verificación de seguridad de una tarea física.
