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
        <h2>Automatic scene monitor (motion filter)</h2>
        <span className="status-caption">
          New scenes: <strong>{sceneChangesDetected}</strong> | Repeated frames skipped:{' '}
          <strong>{staticFramesSkipped}</strong>
        </span>
      </div>
      <p className="safety-note">
        💡{' '}
        <em>
          To reduce GPU work, the system compares frames on the CPU. If the image has not changed, it is
          skipped automatically without calling the larger model again.
        </em>
      </p>

      <details className="tech-details">
        <summary>View technical event log ({observations.length})</summary>
        {candidateCatalog.length > 0 && (
          <div className="catalog-box" style={{ marginTop: '8px' }}>
            <div className="catalog-title">
              Active candidate descriptions for this task:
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
            <p className="muted">No events recorded.</p>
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
