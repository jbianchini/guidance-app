import React, { useEffect, useRef, useState } from 'react';
import type { ConversationMessage } from '../api/types.ts';
import type { AssistantVisualState } from '../features/sessionLogic.ts';

interface ChatPanelProps {
  messages: ConversationMessage[];
  visualState: AssistantVisualState;
  disabled: boolean;
  onSendQuestion: (question: string) => Promise<void>;
}

const STATE_LABELS: Record<AssistantVisualState, { text: string; className: string }> = {
  idle: { text: 'Idle', className: 'state-idle' },
  watching: { text: '👁 Watching camera', className: 'state-watching' },
  thinking: { text: '🧠 Analyzing image...', className: 'state-thinking' },
  paused: { text: '⏸ Observation paused', className: 'state-paused' },
  error: { text: '⚠ Attention required', className: 'state-error' },
};

export const ChatPanel: React.FC<ChatPanelProps> = ({
  messages,
  visualState,
  disabled,
  onSendQuestion,
}) => {
  const [input, setInput] = useState('');
  const listRef = useRef<HTMLDivElement | null>(null);

  // Always auto-scroll to the bottom when messages change or when thinking state changes
  useEffect(() => {
    if (listRef.current) {
      listRef.current.scrollTop = listRef.current.scrollHeight;
    }
  }, [messages.length, visualState]);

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
        <h2>Conversation</h2>
        <span className={`state-pill ${badge.className}`}>{badge.text}</span>
      </div>

      <div className="messages-list" ref={listRef}>
        {messages.length === 0 ? (
          <p className="muted">Type a question below to start.</p>
        ) : (
          messages.map((m) => (
            <div key={m.id} className={`msg-bubble msg-${m.role}`}>
              <div className="msg-meta">
                <strong>
                  {m.role === 'user'
                    ? 'You'
                    : m.role === 'assistant'
                      ? 'Visual Assistant'
                      : 'System'}
                </strong>
                <span>{new Date(m.created_at).toLocaleTimeString()}</span>
                {m.frame_id && <span className="frame-tag">📷 with image</span>}
              </div>
              <div className="msg-content">{m.content}</div>
            </div>
          ))
        )}
        {visualState === 'thinking' && (
          <div className="msg-bubble msg-system">
            🧠 Reviewing the frame and preparing a response...
          </div>
        )}
      </div>

      <form className="chat-form" onSubmit={handleSubmit}>
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Ask a question (an image is attached automatically when the camera is on)..."
          disabled={disabled}
        />
        <button type="submit" className="btn btn-primary" disabled={disabled || !input.trim()}>
          Send
        </button>
      </form>
    </section>
  );
};
