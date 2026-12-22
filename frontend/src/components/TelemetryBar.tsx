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
  const fb = telemetry?.frame_buffer;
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
                  ? '✓ Ready'
                  : '⚠ Not installed / Offline'}
            </span>
          ) : (
            'Checking...'
          )}
        </span>

        <span className="telemetry-item">
          <strong>GPU:</strong>{' '}
          {health?.gpu.detected
            ? `${health.gpu.name}${health.gpu.vram_total ? ` (${health.gpu.vram_total})` : ''}`
            : 'CPU / Not detected'}
        </span>

        <span className="telemetry-item">
          <strong>Perception (Milestone 2):</strong>{' '}
          <span className="badge-ok">
            {health?.perception.reachable
              ? 'Worker Python (OpenCV+YOLOX+SigLIP2)'
              : 'Local Milestone 2 adapter active'}
          </span>
        </span>
      </div>

      <div className="telemetry-group">
        <span className="telemetry-item">
          <strong>VLM calls:</strong> {telemetry?.vlm_calls_total ?? 0}
        </span>
        <span className="telemetry-item">
          <strong>Latency avg/p95:</strong> {telemetry?.vlm_avg_latency_ms ?? 0} ms /{' '}
          {telemetry?.vlm_p95_latency_ms ?? 0} ms
        </span>
        <span className="telemetry-item">
          <strong>Changes / Static frames skipped:</strong> {fb?.scene_changes_detected ?? 0} /{' '}
          {fb?.static_frames_skipped ?? 0}
        </span>
        <button type="button" className="btn-small" onClick={onRefreshHealth}>
          ↻ Status
        </button>
      </div>
    </div>
  );
};
