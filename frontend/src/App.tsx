import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { GuideLocalApiClient } from './api/client.ts';
import type {
  HealthReport,
  Observation,
  Session,
  SessionDetail,
  SessionMode,
  StepStatus,
} from './api/types.ts';
import { deriveVisualState, formatModeLabel } from './features/sessionLogic.ts';
import { PrivacyBadge } from './components/PrivacyBadge.tsx';
import { TelemetryBar } from './components/TelemetryBar.tsx';
import { WebcamPanel } from './components/WebcamPanel.tsx';
import { ChatPanel } from './components/ChatPanel.tsx';
import { StepsPanel } from './components/StepsPanel.tsx';
import { EventsPanel } from './components/EventsPanel.tsx';
import './App.css';

const API_BASE = (import.meta as unknown as { env?: Record<string, string> }).env?.VITE_API_BASE_URL || '';

export const App: React.FC = () => {
  const api = useMemo(() => new GuideLocalApiClient(API_BASE), []);

  const [health, setHealth] = useState<HealthReport | null>(null);
  const [sessions, setSessions] = useState<Session[]>([]);
  const [current, setCurrent] = useState<SessionDetail | null>(null);

  const [goalInput, setGoalInput] = useState('Quiero instalar una memoria RAM DDR4 en mi PC');
  const [cameraActive, setCameraActive] = useState(false);
  const [isThinking, setIsThinking] = useState(false);
  const [errorBanner, setErrorBanner] = useState<string | null>(null);

  const refreshHealth = useCallback(async () => {
    try {
      const h = await api.getHealth();
      setHealth(h);
    } catch (err) {
      setErrorBanner(
        `No se pudo contactar al backend Go (/api/health): ${err instanceof Error ? err.message : String(err)}`,
      );
    }
  }, [api]);

  const loadSession = useCallback(
    async (id: string) => {
      try {
        const detail = await api.getSession(id);
        setCurrent(detail);
        setGoalInput(detail.session.goal);
        setErrorBanner(null);
      } catch (err) {
        setErrorBanner(err instanceof Error ? err.message : String(err));
      }
    },
    [api],
  );

  useEffect(() => {
    refreshHealth();
    (async () => {
      try {
        const listRes = await api.listSessions();
        setSessions(listRes.sessions);
        if (listRes.sessions.length > 0) {
          await loadSession(listRes.sessions[0].id);
        } else {
          const created = await api.createSession(
            'Quiero instalar una memoria RAM DDR4 en mi PC',
            'on_demand',
          );
          setCurrent(created);
          setSessions([created.session]);
        }
      } catch (err) {
        setErrorBanner(err instanceof Error ? err.message : String(err));
      }
    })();
  }, [api, loadSession, refreshHealth]);

  // Connect WebSocket for real-time status & perception events on active session
  useEffect(() => {
    const sessId = current?.session.id;
    if (!sessId) return;

    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = API_BASE
      ? API_BASE.replace(/^https?:\/\//, '')
      : window.location.host;
    const wsUrl = `${wsProtocol}//${host}/ws/sessions/${encodeURIComponent(sessId)}`;

    let ws: WebSocket | null = null;
    try {
      ws = new WebSocket(wsUrl);
      ws.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data);
          if (msg.type === 'status' && msg.payload) {
            setIsThinking(msg.payload.state === 'thinking');
          } else if (msg.type === 'observation' && msg.payload) {
            const newObs = msg.payload as Observation;
            setCurrent((prev) => {
              if (!prev || prev.session.id !== sessId) return prev;
              const exists = prev.observations.some((o) => o.event_id === newObs.event_id);
              if (exists) return prev;
              return {
                ...prev,
                observations: [newObs, ...prev.observations].slice(0, 30),
              };
            });
          } else if (msg.type === 'assistant_final') {
            setIsThinking(false);
            loadSession(sessId);
          } else if (msg.type === 'error' && msg.payload?.error) {
            setIsThinking(false);
            setErrorBanner(String(msg.payload.error));
          }
        } catch {
          // ignore malformed event
        }
      };
    } catch {
      // fallback to REST updates
    }

    return () => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.close();
      }
    };
  }, [current?.session.id, loadSession]);

  const handleCreateNewSession = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorBanner(null);
    try {
      const detail = await api.createSession(
        goalInput.trim() || 'Sesión de asistencia visual',
        'on_demand',
      );
      setCurrent(detail);
      const listRes = await api.listSessions();
      setSessions(listRes.sessions);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    }
  };

  const handleUpdateGoal = async () => {
    if (!current || !goalInput.trim()) return;
    setErrorBanner(null);
    try {
      const updated = await api.updateSession(current.session.id, { goal: goalInput.trim() });
      setCurrent(updated);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    }
  };

  const handleChangeMode = async (mode: SessionMode) => {
    if (!current) return;
    setErrorBanner(null);
    try {
      const updated = await api.updateSession(current.session.id, { mode });
      setCurrent(updated);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    }
  };

  const handleCaptureFrame = async (jpegBase64: string) => {
    if (!current) return;
    setErrorBanner(null);
    try {
      await api.uploadFrame(current.session.id, jpegBase64);
      await loadSession(current.session.id);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    }
  };

  const handleAnalyzeNow = async (jpegBase64?: string) => {
    if (!current) return;
    setErrorBanner(null);
    setIsThinking(true);
    try {
      await api.ask(current.session.id, {
        analyzeNow: true,
        imageBase64: jpegBase64,
      });
      await loadSession(current.session.id);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    } finally {
      setIsThinking(false);
    }
  };

  const handleSendQuestion = async (question: string) => {
    if (!current) return;
    setErrorBanner(null);
    setIsThinking(true);
    try {
      await api.ask(current.session.id, { question });
      await loadSession(current.session.id);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    } finally {
      setIsThinking(false);
    }
  };

  const handleConfirmStep = async (stepId: string, status: StepStatus) => {
    if (!current) return;
    setErrorBanner(null);
    try {
      await api.confirmStep(current.session.id, stepId, status);
      await loadSession(current.session.id);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    }
  };

  const handleAddStep = async (title: string) => {
    if (!current) return;
    setErrorBanner(null);
    try {
      await api.addStep(current.session.id, title);
      await loadSession(current.session.id);
    } catch (err) {
      setErrorBanner(err instanceof Error ? err.message : String(err));
    }
  };

  const mode: SessionMode = current?.session.mode || 'on_demand';
  const visualState = deriveVisualState(mode, cameraActive, isThinking, Boolean(errorBanner));

  return (
    <div className="app-shell">
      <header className="top-bar">
        <div className="brand-block">
          <h1>GuideLocal</h1>
          <span className="subtitle">
            Asistente Multimodal Local — Hito 1 & Hito 2 (Percepción Ligera)
          </span>
        </div>
        <PrivacyBadge
          cameraActive={cameraActive}
          mode={mode}
          framesInRam={current?.telemetry.frame_buffer.current_frames ?? 0}
          capacity={current?.telemetry.frame_buffer.capacity ?? 10}
        />
      </header>

      <TelemetryBar
        health={health}
        telemetry={current?.telemetry ?? null}
        onRefreshHealth={refreshHealth}
      />

      {health && !health.ollama.model_installed && !health.ollama.mock_mode && (
        <div className="alert alert-warning">
          ⚠ <strong>Modelo VLM objetivo no detectado en Ollama:</strong>{' '}
          <code>{health.ollama.configured_model}</code>. Ejecutá{' '}
          <code>ollama pull {health.ollama.configured_model}</code> (o{' '}
          <code>./scripts/pull-model.sh</code> / <code>.\scripts\pull-model.ps1</code>).
          {health.ollama.vision_models_found.length > 0 && (
            <span>
              {' '}
              Modelos de visión ya disponibles localmente:{' '}
              <code>{health.ollama.vision_models_found.join(', ')}</code>.
            </span>
          )}
        </div>
      )}

      {errorBanner && (
        <div className="alert alert-error" role="alert">
          <div>
            <strong>Error:</strong> {errorBanner}
          </div>
          <button type="button" className="btn-small" onClick={() => setErrorBanner(null)}>
            Cerrar
          </button>
        </div>
      )}

      <section className="session-bar">
        <form className="goal-form" onSubmit={handleCreateNewSession}>
          <label htmlFor="goal-input">
            <strong>Objetivo de la sesión:</strong>
          </label>
          <input
            id="goal-input"
            type="text"
            value={goalInput}
            onChange={(e) => setGoalInput(e.target.value)}
            placeholder="Ej: Quiero instalar una memoria RAM DDR4 en mi PC"
          />
          <button type="button" className="btn btn-secondary" onClick={handleUpdateGoal}>
            Guardar objetivo
          </button>
          <button type="submit" className="btn btn-outline">
            + Nueva sesión
          </button>
        </form>

        <div className="mode-controls">
          <span>
            <strong>Modo ({formatModeLabel(mode)}):</strong>
          </span>
          <div className="btn-group">
            <button
              type="button"
              className={`btn-mode ${mode === 'on_demand' ? 'active' : ''}`}
              onClick={() => handleChangeMode('on_demand')}
            >
              A demanda
            </button>
            <button
              type="button"
              className={`btn-mode ${mode === 'assisted' ? 'active' : ''}`}
              onClick={() => handleChangeMode('assisted')}
            >
              Asistido (1 FPS)
            </button>
            <button
              type="button"
              className={`btn-mode btn-pause ${mode === 'paused' ? 'active' : ''}`}
              onClick={() => handleChangeMode(mode === 'paused' ? 'on_demand' : 'paused')}
            >
              {mode === 'paused' ? '▶ Reanudar observación' : '⏸ Pausar observación'}
            </button>
          </div>

          {sessions.length > 1 && (
            <select
              aria-label="Cambiar sesión"
              value={current?.session.id || ''}
              onChange={(e) => loadSession(e.target.value)}
              className="session-select"
            >
              {sessions.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.goal.slice(0, 38)} ({s.mode})
                </option>
              ))}
            </select>
          )}
        </div>
      </section>

      <main className="workspace-grid">
        <div className="left-column">
          <WebcamPanel
            mode={mode}
            disabled={isThinking}
            onCaptureFrame={handleCaptureFrame}
            onAnalyzeNow={handleAnalyzeNow}
            onCameraStateChange={setCameraActive}
          />
          <StepsPanel
            steps={current?.steps ?? []}
            disabled={isThinking}
            onConfirmStep={handleConfirmStep}
            onAddStep={handleAddStep}
          />
          <EventsPanel
            observations={current?.observations ?? []}
            candidateCatalog={current?.candidate_catalog ?? []}
            staticFramesSkipped={current?.telemetry.frame_buffer.static_frames_skipped ?? 0}
            sceneChangesDetected={current?.telemetry.frame_buffer.scene_changes_detected ?? 0}
          />
        </div>

        <div className="right-column">
          <ChatPanel
            messages={current?.messages ?? []}
            visualState={visualState}
            disabled={isThinking}
            onSendQuestion={handleSendQuestion}
          />
        </div>
      </main>
    </div>
  );
};
