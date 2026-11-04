import React, { useState } from 'react';
import type { StepStatus, TaskStep } from '../api/types.ts';
import { countConfirmedSteps } from '../features/sessionLogic.ts';

interface StepsPanelProps {
  steps: TaskStep[];
  disabled: boolean;
  onConfirmStep: (stepId: string, status: StepStatus) => Promise<void>;
  onAddStep: (title: string) => Promise<void>;
}

export const StepsPanel: React.FC<StepsPanelProps> = ({
  steps,
  disabled,
  onConfirmStep,
  onAddStep,
}) => {
  const [newTitle, setNewTitle] = useState('');
  const { confirmed, total } = countConfirmedSteps(steps);

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = newTitle.trim();
    if (!trimmed || disabled) return;
    setNewTitle('');
    await onAddStep(trimmed);
  };

  return (
    <section className="panel steps-panel">
      <div className="panel-header">
        <h2>Pasos de la Tarea</h2>
        <span className="step-counter">
          {confirmed}/{total} confirmados por vos
        </span>
      </div>
      <p className="safety-note">
        🔒 <em>Ningún paso se marca como completado sin tu confirmación explícita.</em>
      </p>

      <ul className="steps-list">
        {steps.map((st) => (
          <li key={st.id} className={`step-item step-${st.status}`}>
            <div className="step-info">
              <span className="step-order">#{st.step_order}</span>
              <span className="step-title">{st.title}</span>
              <span className="step-origin">({st.source})</span>
            </div>
            <div className="step-actions">
              {st.status !== 'in_progress' && st.status !== 'confirmed' && (
                <button
                  type="button"
                  className="btn-small"
                  disabled={disabled}
                  onClick={() => onConfirmStep(st.id, 'in_progress')}
                >
                  ▶ En curso
                </button>
              )}
              {st.status !== 'confirmed' ? (
                <button
                  type="button"
                  className="btn-small btn-confirm"
                  disabled={disabled}
                  onClick={() => onConfirmStep(st.id, 'confirmed')}
                >
                  ✓ Confirmar
                </button>
              ) : (
                <span className="confirmed-label">✓ Confirmado</span>
              )}
            </div>
          </li>
        ))}
      </ul>

      <form className="step-form" onSubmit={handleAdd}>
        <input
          type="text"
          value={newTitle}
          onChange={(e) => setNewTitle(e.target.value)}
          placeholder="Agregar paso manual..."
          disabled={disabled}
        />
        <button type="submit" className="btn btn-secondary" disabled={disabled || !newTitle.trim()}>
          + Paso
        </button>
      </form>
    </section>
  );
};
