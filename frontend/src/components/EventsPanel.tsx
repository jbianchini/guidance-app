import React from 'react';
import type { Observation } from '../api/types.ts';

interface EventsPanelProps {
  observations: Observation[];
  candidateCatalog: string[];
  staticFramesSkipped: number;
  sceneChangesDetected: number;
}

export const EventsPanel: React.FC<EventsPanelProps> = ({
  observations,
  candidateCatalog,
  staticFramesSkipped,
  sceneChangesDetected,
}) => {
  return (
    <section className="panel events-panel">
      <div className="panel-header">
        <h2>Monitor Automático de Escena (Filtro de movimiento)</h2>
        <span className="status-caption">
          Escenas nuevas: <strong>{sceneChangesDetected}</strong> | Cuadros repetidos ignorados:{' '}
          <strong>{staticFramesSkipped}</strong>
        </span>
      </div>
      <p className="safety-note">
        💡{' '}
        <em>
          Para no saturar tu GPU, el sistema compara cada cuadro en CPU: si la imagen no cambió, se
          ignora automáticamente sin volver a llamar al modelo pesado.
        </em>
      </p>

      <details className="tech-details">
        <summary>Ver registro técnico de eventos ({observations.length})</summary>
        {candidateCatalog.length > 0 && (
          <div className="catalog-box" style={{ marginTop: '8px' }}>
            <div className="catalog-title">
              Descripciones candidatas activas para esta tarea:
            </div>
            <div className="catalog-chips">
              {candidateCatalog.map((cand, idx) => (
                <span key={idx} className="catalog-chip">
                  {cand}
                </span>
              ))}
            </div>
          </div>
        )}
        <div className="events-list" style={{ marginTop: '8px' }}>
          {observations.length === 0 ? (
            <p className="muted">Sin eventos registrados.</p>
          ) : (
            observations.slice(0, 10).map((ev) => (
              <div key={ev.event_id} className={`event-row event-kind-${ev.kind}`}>
                <div className="event-meta">
                  <span className={`source-tag source-${ev.source}`}>{ev.source}</span>
                  <span className="kind-tag">{ev.kind}</span>
                  <span className="time-tag">{new Date(ev.timestamp).toLocaleTimeString()}</span>
                </div>
                <div className="event-summary">{ev.summary}</div>
              </div>
            ))
          )}
        </div>
      </details>
    </section>
  );
};
