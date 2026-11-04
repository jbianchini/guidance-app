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
        <h2>Percepción Ligera y Eventos (Hito 2)</h2>
        <span className="status-caption">
          Cambios: <strong>{sceneChangesDetected}</strong> | Estáticos filtrados:{' '}
          <strong>{staticFramesSkipped}</strong>
        </span>
      </div>

      <div className="catalog-box">
        <div className="catalog-title">
          🎯 <strong>Catálogo de descripciones candidatas (SigLIP2, según objetivo):</strong>
        </div>
        <div className="catalog-chips">
          {candidateCatalog.map((cand, idx) => (
            <span key={idx} className="catalog-chip">
              {cand}
            </span>
          ))}
        </div>
      </div>

      <div className="events-list">
        {observations.length === 0 ? (
          <p className="muted">Todavía no se registraron eventos de percepción en esta sesión.</p>
        ) : (
          observations.slice(0, 12).map((ev) => (
            <div key={ev.event_id} className={`event-row event-kind-${ev.kind}`}>
              <div className="event-meta">
                <span className={`source-tag source-${ev.source}`}>{ev.source}</span>
                <span className="kind-tag">{ev.kind}</span>
                <span className="conf-tag">score: {ev.confidence.toFixed(2)}</span>
                <span className="time-tag">{new Date(ev.timestamp).toLocaleTimeString()}</span>
              </div>
              <div className="event-summary">{ev.summary}</div>
            </div>
          ))
        )}
      </div>
    </section>
  );
};
