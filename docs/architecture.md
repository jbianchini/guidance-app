# Arquitectura actual de GuideLocal

El [README](../README.md) presenta el arranque y el [spec](../SPEC.md) define la experiencia y aceptación.

```mermaid
flowchart TD
    Phone[SwiftUI / iPhone] -->|HTTPS autenticado / LAN| Mobile[Gateway móvil Go]
    Browser[React / navegador local] -->|HTTP + WebSocket / loopback| API[API Go]
    Mobile --> API
    API --> Orchestrator[Orquestador / política por sesión]
    Orchestrator -->|consultas de texto o imágenes| Ollama[Ollama configurable]
    Orchestrator --> Worker[Perception Python]
    Orchestrator --> Tracker[Referencias y cuadros / RAM]
    Orchestrator --> Store[SQLite / texto y eventos]
```

## Componentes y límites

- El backend usa SQLite sin CGO, mantiene un búfer acotado de cuadros por sesión y coordina las consultas al modelo. La política limita concurrencia por sesión y aplica un intervalo configurable entre evaluaciones proactivas.
- El gateway móvil es optativo. Emite un QR temporal desde loopback y usa identidad TLS persistente más credenciales revocables. El iPhone guarda la vinculación en Keychain.
- El seguimiento de referencia usa muestras visuales en RAM y puede aprender vistas adicionales. No equivale a reconocimiento robusto del objeto bajo cualquier ángulo u oclusión.
- Perception expone señales de cambio y calidad. Los proveedores YOLOX/SigLIP2 actuales contienen lógica heurística, no inferencia semántica real. Incluso si se configura una sesión ONNX, `detect()` todavía usa el resultado heurístico.
- El cliente iOS captura y envía secuencias de imágenes; el procesamiento del modelo tiene latencia. El comportamiento continuo requiere pruebas con cámara y hardware reales.
- El cliente web mantiene controles del prototipo original. No define por sí solo la experiencia de la app iOS.

## Datos

Cuadros, referencias y vistas aprendidas quedan en RAM. Conversaciones, observaciones textuales y registros de ejecución se guardan en SQLite. La identidad móvil y las credenciales se conservan en archivos de datos. No incluir esos archivos en el repo ni en reportes públicos.
