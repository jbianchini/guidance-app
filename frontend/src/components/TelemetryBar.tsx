import React from 'react';
import type { HealthReport, SessionTelemetry } from '../api/types.ts';

interface TelemetryBarProps {
  health: HealthReport | null;
  telemetry: SessionTelemetry | null;
  onRefreshHealth: () => void;
}

export const TelemetryBar: React.FC<TelemetryBarProps> = ({
  health,
  telemetry,
  onRefreshHealth,
}) => {
  const ollamaOk = health?.ollama.reachable && health?.ollama.model_installed;
  return (
    <div className="telemetry-bar">
      <div className="telemetry-group">
        <span className="telemetry-item">
          <strong>VLM (Ollama):</strong>{' '}
          {health ? (
            <span className={ollamaOk ? 'badge-ok' : 'badge-warn'}>
              {health.ollama.configured_model}{' '}
              {health.ollama.mock_mode
                ? '(Mock)'
                : ollamaOk
                  ? '✓ Listo'
                  : '⚠ No instalado / Offline'}
            </span>
          ) : (
            'Verificando...'
          )}
        </span>

        <span className="telemetry-item">
          <strong>GPU:</strong>{' '}
          {health?.gpu.detected
            ? `${health.gpu.name}${health.gpu.vram_total ? ` (${health.gpu.vram_total})` : ''}`
            : 'CPU / No detectada'}
        </span>

        <span className="telemetry-item">
          <strong>Worker Python:</strong>{' '}
          {health?.perception.reachable ? 'Activo (Hito 1 stub)' : 'En espera (Hito 2)'}
        </span>
      </div>

      <div className="telemetry-group">
        <span className="telemetry-item">
          <strong>Llamadas VLM:</strong> {telemetry?.vlm_calls_total ?? 0}
        </span>
        <span className="telemetry-item">
          <strong>Latencia med/p95:</strong> {telemetry?.vlm_avg_latency_ms ?? 0} ms /{' '}
          {telemetry?.vlm_p95_latency_ms ?? 0} ms
        </span>
        <span className="telemetry-item">
          <strong>Frames recibidos/descartados:</strong>{' '}
          {telemetry?.frame_buffer.frames_received ?? 0} /{' '}
          {telemetry?.frame_buffer.frames_discarded ?? 0}
        </span>
        <button type="button" className="btn-small" onClick={onRefreshHealth}>
          ↻ Estado
        </button>
      </div>
    </div>
  );
};
