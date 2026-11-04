import React, { useState } from 'react';
import type { ConversationMessage } from '../api/types.ts';
import type { AssistantVisualState } from '../features/sessionLogic.ts';

interface ChatPanelProps {
  messages: ConversationMessage[];
  visualState: AssistantVisualState;
  disabled: boolean;
  onSendQuestion: (question: string) => Promise<void>;
}

const STATE_LABELS: Record<AssistantVisualState, { text: string; className: string }> = {
  idle: { text: 'En espera (A demanda)', className: 'state-idle' },
  watching: { text: '👁 Viendo cámara', className: 'state-watching' },
  thinking: { text: '🧠 Pensando con VLM local...', className: 'state-thinking' },
  paused: { text: '⏸ Observación pausada', className: 'state-paused' },
  error: { text: '⚠ Atención requerida', className: 'state-error' },
};

export const ChatPanel: React.FC<ChatPanelProps> = ({
  messages,
  visualState,
  disabled,
  onSendQuestion,
}) => {
  const [input, setInput] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = input.trim();
    if (!trimmed || disabled) return;
    setInput('');
    await onSendQuestion(trimmed);
  };

  const badge = STATE_LABELS[visualState];

  return (
    <section className="panel chat-panel">
      <div className="panel-header">
        <h2>Conversación Contextual</h2>
        <span className={`state-pill ${badge.className}`}>{badge.text}</span>
      </div>

      <div className="messages-list">
        {messages.length === 0 ? (
          <p className="muted">No hay mensajes en esta sesión todavía.</p>
        ) : (
          messages.map((m) => (
            <div key={m.id} className={`msg-bubble msg-${m.role}`}>
              <div className="msg-meta">
                <strong>
                  {m.role === 'user'
                    ? 'Vos'
                    : m.role === 'assistant'
                      ? 'GuideLocal (Qwen-VL)'
                      : 'Sistema'}
                </strong>
                <span>{new Date(m.created_at).toLocaleTimeString()}</span>
                {m.frame_id && <span className="frame-tag">📷 con captura</span>}
              </div>
              <div className="msg-content">{m.content}</div>
            </div>
          ))
        )}
      </div>

      <form className="chat-form" onSubmit={handleSubmit}>
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Preguntá sobre lo que muestra la cámara (ej. «¿Qué ves?», «¿Cuál es el slot A2?»)..."
          disabled={disabled}
        />
        <button type="submit" className="btn btn-primary" disabled={disabled || !input.trim()}>
          Enviar
        </button>
      </form>
    </section>
  );
};
