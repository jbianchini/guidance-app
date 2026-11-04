// GuideLocal standalone local bundle (served directly by Go backend at http://127.0.0.1:8080)
const root = document.getElementById('root');

// Persistent video element so re-rendering the UI never interrupts or flickers the webcam stream
const persistentVideoEl = document.createElement('video');
persistentVideoEl.id = 'webcam-video';
persistentVideoEl.playsInline = true;
persistentVideoEl.muted = true;
persistentVideoEl.autoplay = true;

const state = {
  health: null,
  sessions: [],
  current: null,
  goalInput: '',
  draftQuestion: '',
  draftStep: '',
  cameraActive: false,
  isThinking: false,
  errorBanner: null,
  statusNote: 'Iniciá la webcam o subí una imagen para empezar.',
  previewDataUrl: null,
  stream: null,
  ws: null,
};

async function apiRequest(path, options = {}) {
  const res = await fetch(path, {
    ...options,
    headers: { 'Content-Type': 'application/json', ...(options.headers || {}) },
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Error HTTP ${res.status}`);
  }
  return data;
}

async function refreshHealth() {
  try {
    state.health = await apiRequest('/api/health');
    render();
  } catch (err) {
    state.errorBanner = err.message;
    render();
  }
}

async function loadSession(id) {
  try {
    state.current = await apiRequest(`/api/sessions/${encodeURIComponent(id)}`);
    const g = state.current.session.goal;
    state.goalInput = g === 'Asistencia visual en vivo' || g === 'Sesión de asistencia visual general' ? '' : g;
    connectWS(id);
    render();
  } catch (err) {
    state.errorBanner = err.message;
    render();
  }
}

function connectWS(sessionId) {
  if (state.ws) {
    try { state.ws.close(); } catch {}
  }
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
  const ws = new WebSocket(`${proto}//${location.host}/ws/sessions/${encodeURIComponent(sessionId)}`);
  ws.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data);
      if (msg.type === 'status' && msg.payload) {
        state.isThinking = msg.payload.state === 'thinking';
        render();
      } else if (msg.type === 'observation' && msg.payload) {
        if (state.current && state.current.session.id === sessionId) {
          const exists = (state.current.observations || []).some((o) => o.event_id === msg.payload.event_id);
          if (!exists) {
            state.current.observations = [msg.payload, ...(state.current.observations || [])].slice(0, 30);
            render();
          }
        }
      } else if (msg.type === 'assistant_final') {
        state.isThinking = false;
        loadSession(sessionId);
      } else if (msg.type === 'error' && msg.payload?.error) {
        state.isThinking = false;
        state.errorBanner = msg.payload.error;
        render();
      }
    } catch {}
  };
  state.ws = ws;
}

function escapeHtml(str) {
  return String(str ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function scrollChatToBottom() {
  const listEl = document.getElementById('messages-list');
  if (listEl) {
    listEl.scrollTop = listEl.scrollHeight;
  }
}

function render() {
  if (!root) return;

  // Preserve current draft text before re-rendering
  const activeId = document.activeElement?.id;
  const qEl = document.getElementById('input-question');
  if (qEl) state.draftQuestion = qEl.value;
  const sEl = document.getElementById('input-new-step');
  if (sEl) state.draftStep = sEl.value;

  const h = state.health;
  const cur = state.current;
  const mode = cur?.session?.mode || 'on_demand';
  const isPaused = mode === 'paused';
  const tel = cur?.telemetry;
  const fb = tel?.frame_buffer;
  const ollamaOk = h?.ollama?.reachable && h?.ollama?.model_installed;

  let pillText = 'En espera';
  let pillClass = 'state-idle';
  if (state.errorBanner) { pillText = '⚠ Atención requerida'; pillClass = 'state-error'; }
  else if (state.isThinking) { pillText = '🧠 Analizando imagen...'; pillClass = 'state-thinking'; }
  else if (isPaused) { pillText = '⏸ Observación pausada'; pillClass = 'state-paused'; }
  else if (state.cameraActive) { pillText = '👁 Viendo cámara'; pillClass = 'state-watching'; }

  const steps = cur?.steps || [];
  const confirmedCount = steps.filter((s) => s.status === 'confirmed' && s.confirmed_by_user).length;
  const messages = cur?.messages || [];
  const observations = cur?.observations || [];
  const catalog = cur?.candidate_catalog || [];

  root.innerHTML = `
    <div class="app-shell">
      <header class="top-bar">
        <div class="brand-block">
          <h1>GuideLocal</h1>
          <span class="subtitle">Asistente Visual Local</span>
        </div>
        <div class="privacy-badge">
          <span class="dot ${state.cameraActive && !isPaused ? 'dot-live' : 'dot-off'}"></span>
          <span>Cámara: <strong>${state.cameraActive ? (isPaused ? 'Pausada' : 'Activa') : 'Apagada'}</strong></span>
          <span class="sep">|</span>
          <span>Privacidad: <strong>Solo RAM (${fb?.current_frames ?? 0}/${fb?.capacity ?? 10} cuadros, 0 en disco)</strong></span>
          <span class="sep">|</span>
          <span>100% Localhost</span>
        </div>
      </header>

      <div class="telemetry-bar">
        <div class="telemetry-group">
          <span><strong>Modelo Visual (Ollama):</strong> ${
            h
              ? `<span class="${ollamaOk ? 'badge-ok' : 'badge-warn'}">${escapeHtml(h.ollama.configured_model)} ${
                  h.ollama.mock_mode ? '(Mock)' : ollamaOk ? '✓ Listo' : '⚠ No instalado / Offline'
                }</span>`
              : 'Verificando...'
          }</span>
          <span><strong>GPU:</strong> ${
            h?.gpu?.detected
              ? `${escapeHtml(h.gpu.name)}${h.gpu.vram_total ? ` (${escapeHtml(h.gpu.vram_total)})` : ''}`
              : 'CPU / No detectada'
          }</span>
        </div>
        <div class="telemetry-group">
          <span><strong>Consultas al modelo:</strong> ${tel?.vlm_calls_total ?? 0}</span>
          <span><strong>Tiempo medio:</strong> ${tel?.vlm_avg_latency_ms ?? 0} ms</span>
          <span><strong>Escenas nuevas / Repetidas ignoradas:</strong> ${fb?.scene_changes_detected ?? 0} / ${fb?.static_frames_skipped ?? 0}</span>
          <button type="button" class="btn-small" id="btn-refresh-health">↻ Estado</button>
        </div>
      </div>

      ${
        h && !h.ollama.model_installed && !h.ollama.mock_mode
          ? `<div class="alert alert-warning">
              <div>⚠ <strong>Modelo <code>${escapeHtml(h.ollama.configured_model)}</code> no está descargado en Ollama.</strong> Ejecutá <code>ollama pull ${escapeHtml(h.ollama.configured_model)}</code> o iniciá con el modelo que ya tenés: <code>OLLAMA_MODEL=${escapeHtml((h.ollama.vision_models_found && h.ollama.vision_models_found[0]) || 'qwen2.5vl:3b')} ./scripts/dev.sh</code></div>
            </div>`
          : ''
      }

      ${
        state.errorBanner
          ? `<div class="alert alert-error">
              <div><strong>Error:</strong> ${escapeHtml(state.errorBanner)}</div>
              <button type="button" class="btn-small" id="btn-close-err">Cerrar</button>
            </div>`
          : ''
      }

      <section class="session-bar">
        <div class="goal-form">
          <label for="goal-input"><strong>¿Qué estás haciendo? (opcional):</strong></label>
          <input
            id="goal-input"
            type="text"
            value="${escapeHtml(state.goalInput)}"
            placeholder="Escribí tu objetivo (ej: conectar un equipo, revisar un objeto) o dejalo libre..."
          />
          <button type="button" class="btn btn-secondary" id="btn-save-goal">Definir objetivo</button>
          <button type="button" class="btn btn-outline" id="btn-new-session">+ Limpiar / Nueva sesión</button>
        </div>
        <div class="mode-controls">
          <span><strong>Modo:</strong></span>
          <div class="btn-group">
            <button type="button" class="btn-mode ${mode === 'on_demand' ? 'active' : ''}" data-mode="on_demand">A demanda</button>
            <button type="button" class="btn-mode ${mode === 'assisted' ? 'active' : ''}" data-mode="assisted">Asistido (1 FPS)</button>
            <button type="button" class="btn-mode btn-pause ${mode === 'paused' ? 'active' : ''}" data-mode="${mode === 'paused' ? 'on_demand' : 'paused'}">
              ${mode === 'paused' ? '▶ Reanudar observación' : '⏸ Pausar observación'}
            </button>
          </div>
        </div>
      </section>

      <main class="workspace-grid">
        <div class="left-column">
          <section class="panel webcam-panel">
            <div class="panel-header">
              <h2>Cámara / Imagen</h2>
              <span class="status-caption">${escapeHtml(state.statusNote)}</span>
            </div>
            ${
              isPaused
                ? `<div class="alert alert-info">⏸ <strong>Observación pausada:</strong> No se envían nuevos cuadros al backend.</div>`
                : ''
            }
            <div class="viewport-box" id="viewport-box">
              ${
                !state.cameraActive && state.previewDataUrl
                  ? `<img src="${state.previewDataUrl}" alt="Preview" class="preview-image" />`
                  : ''
              }
              ${
                !state.cameraActive && !state.previewDataUrl
                  ? `<div class="viewport-placeholder">
                      <p>📷 Cámara apagada</p>
                      <p class="muted">Tocá <strong>«🎥 Iniciar Webcam»</strong> o <strong>«📁 Subir JPEG»</strong> para mostrarle algo al asistente.</p>
                    </div>`
                  : ''
              }
            </div>
            <div class="controls-row">
              <button type="button" class="btn ${state.cameraActive ? 'btn-danger' : 'btn-secondary'}" id="btn-toggle-cam">
                ${state.cameraActive ? '⏹ Detener Webcam' : '🎥 Iniciar Webcam'}
              </button>
              <button type="button" class="btn btn-primary" id="btn-analyze-now" ${isPaused || state.isThinking ? 'disabled' : ''}>
                🔍 Analizar ahora lo que ve la cámara
              </button>
              <label class="btn btn-outline">
                📁 Subir JPEG
                <input type="file" id="file-fixture" accept="image/jpeg,image/png" style="display:none" />
              </label>
            </div>
          </section>

          <section class="panel steps-panel">
            <div class="panel-header">
              <h2>Pasos de tu Tarea</h2>
              <span>${confirmedCount}/${steps.length} confirmados</span>
            </div>
            ${
              steps.length === 0
                ? `<p class="muted">Aún no hay pasos cargados. Podés agregarlos abajo o pedirle al asistente que te arme una guía paso a paso.</p>`
                : `<ul class="steps-list">
                    ${steps
                      .map(
                        (st) => `
                      <li class="step-item step-${escapeHtml(st.status)}">
                        <div class="step-info">
                          <span class="step-order">#${st.step_order}</span>
                          <span class="step-title">${escapeHtml(st.title)}</span>
                          <span class="step-origin">(${escapeHtml(st.source)})</span>
                        </div>
                        <div class="step-actions">
                          ${
                            st.status !== 'confirmed'
                              ? `<button type="button" class="btn-small btn-confirm" data-confirm-step="${escapeHtml(st.id)}">✓ Confirmar</button>`
                              : `<span class="confirmed-label">✓ Confirmado</span>`
                          }
                        </div>
                      </li>`,
                      )
                      .join('')}
                  </ul>`
            }
            <form class="step-form" id="form-add-step">
              <input type="text" id="input-new-step" value="${escapeHtml(state.draftStep)}" placeholder="Agregar un paso a tu lista..." />
              <button type="submit" class="btn btn-secondary">+ Paso</button>
            </form>
          </section>

          <section class="panel events-panel">
            <div class="panel-header">
              <h2>Monitor Automático de Escena (Filtro de movimiento)</h2>
              <span class="status-caption">Escenas nuevas: <strong>${fb?.scene_changes_detected ?? 0}</strong> | Repetidas ignoradas: <strong>${fb?.static_frames_skipped ?? 0}</strong></span>
            </div>
            <p class="safety-note">💡 <em>Compara cuadros en CPU: si la cámara ve siempre la misma escena quieta, ignora los cuadros repetidos para no saturar tu GPU.</em></p>
            <details class="tech-details">
              <summary style="cursor:pointer;font-size:0.8rem;color:#58a6ff;">Ver registro técnico de eventos (${observations.length})</summary>
              <div class="events-list" style="margin-top:8px;">
                ${
                  observations.length === 0
                    ? `<p class="muted">Sin eventos todavía.</p>`
                    : observations
                        .slice(0, 10)
                        .map(
                          (ev) => `
                        <div class="event-row event-kind-${escapeHtml(ev.kind)}">
                          <div class="event-meta">
                            <span class="source-tag source-${escapeHtml(ev.source)}">${escapeHtml(ev.source)}</span>
                            <span class="kind-tag">${escapeHtml(ev.kind)}</span>
                            <span class="time-tag">${new Date(ev.timestamp).toLocaleTimeString()}</span>
                          </div>
                          <div class="event-summary">${escapeHtml(ev.summary)}</div>
                        </div>`,
                        )
                        .join('')
                }
              </div>
            </details>
          </section>
        </div>

        <div class="right-column">
          <section class="panel chat-panel">
            <div class="panel-header">
              <h2>Conversación</h2>
              <span class="state-pill ${pillClass}">${pillText}</span>
            </div>
            <div class="messages-list" id="messages-list">
              ${messages
                .map(
                  (m) => `
                <div class="msg-bubble msg-${escapeHtml(m.role)}">
                  <div class="msg-meta">
                    <strong>${m.role === 'user' ? 'Vos' : m.role === 'assistant' ? 'Asistente Visual' : 'Sistema'}</strong>
                    <span>${new Date(m.created_at).toLocaleTimeString()}</span>
                    ${m.frame_id ? '<span class="frame-tag">📷 con foto</span>' : ''}
                  </div>
                  <div class="msg-content">${escapeHtml(m.content)}</div>
                </div>`,
                )
                .join('')}
              ${
                state.isThinking
                  ? `<div class="msg-bubble msg-system">🧠 Mirando la captura de la cámara y preparando respuesta...</div>`
                  : ''
              }
            </div>
            <form class="chat-form" id="form-chat">
              <input
                type="text"
                id="input-question"
                value="${escapeHtml(state.draftQuestion)}"
                placeholder="Escribí tu pregunta (adjunta foto de la cámara automáticamente)..."
                ${state.isThinking ? 'disabled' : ''}
              />
              <button type="submit" class="btn btn-primary" ${state.isThinking ? 'disabled' : ''}>Enviar</button>
            </form>
          </section>
        </div>
      </main>
    </div>
  `;

  if (state.cameraActive && state.stream) {
    const viewport = document.getElementById('viewport-box');
    if (viewport) {
      persistentVideoEl.className = 'webcam-video visible';
      viewport.prepend(persistentVideoEl);
      if (persistentVideoEl.srcObject !== state.stream) {
        persistentVideoEl.srcObject = state.stream;
      }
      if (persistentVideoEl.paused) {
        persistentVideoEl.play().catch(() => {});
      }
    }
  }

  bindEvents();
  scrollChatToBottom();

  if (activeId) {
    const el = document.getElementById(activeId);
    if (el && typeof el.focus === 'function') {
      el.focus();
    }
  }
}

function grabCurrentJPEG() {
  if (state.cameraActive && persistentVideoEl && persistentVideoEl.videoWidth > 0) {
    const canvas = document.createElement('canvas');
    const scale = Math.min(1, 1280 / persistentVideoEl.videoWidth);
    canvas.width = Math.round(persistentVideoEl.videoWidth * scale);
    canvas.height = Math.round(persistentVideoEl.videoHeight * scale);
    canvas.getContext('2d').drawImage(persistentVideoEl, 0, 0, canvas.width, canvas.height);
    state.previewDataUrl = canvas.toDataURL('image/jpeg', 0.88);
  }
  return state.previewDataUrl;
}

function bindEvents() {
  document.getElementById('btn-refresh-health')?.addEventListener('click', refreshHealth);
  document.getElementById('btn-close-err')?.addEventListener('click', () => {
    state.errorBanner = null;
    render();
  });

  const goalInput = document.getElementById('goal-input');
  goalInput?.addEventListener('input', (e) => {
    state.goalInput = e.target.value;
  });

  const qInput = document.getElementById('input-question');
  qInput?.addEventListener('input', (e) => {
    state.draftQuestion = e.target.value;
  });

  const sInput = document.getElementById('input-new-step');
  sInput?.addEventListener('input', (e) => {
    state.draftStep = e.target.value;
  });

  document.getElementById('btn-save-goal')?.addEventListener('click', async () => {
    if (!state.current) return;
    try {
      const targetGoal = state.goalInput.trim() || 'Asistencia visual en vivo';
      state.current = await apiRequest(`/api/sessions/${state.current.session.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ goal: targetGoal }),
      });
      state.statusNote = `Objetivo actualizado: «${targetGoal}»`;
      render();
    } catch (err) {
      state.errorBanner = err.message;
      render();
    }
  });

  document.getElementById('btn-new-session')?.addEventListener('click', async () => {
    try {
      state.goalInput = '';
      state.draftQuestion = '';
      state.current = await apiRequest('/api/sessions', {
        method: 'POST',
        body: JSON.stringify({ goal: 'Asistencia visual en vivo', mode: 'on_demand' }),
      });
      connectWS(state.current.session.id);
      render();
    } catch (err) {
      state.errorBanner = err.message;
      render();
    }
  });

  document.querySelectorAll('[data-mode]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!state.current) return;
      const mode = btn.getAttribute('data-mode');
      try {
        state.current = await apiRequest(`/api/sessions/${state.current.session.id}`, {
          method: 'PATCH',
          body: JSON.stringify({ mode }),
        });
        render();
      } catch (err) {
        state.errorBanner = err.message;
        render();
      }
    });
  });

  document.getElementById('btn-toggle-cam')?.addEventListener('click', async () => {
    if (state.cameraActive) {
      state.stream?.getTracks().forEach((t) => t.stop());
      state.stream = null;
      persistentVideoEl.srcObject = null;
      state.cameraActive = false;
      state.statusNote = 'Webcam detenida.';
      render();
      return;
    }
    try {
      state.stream = await navigator.mediaDevices.getUserMedia({
        video: { width: { ideal: 1280 }, height: { ideal: 720 } },
        audio: false,
      });
      persistentVideoEl.srcObject = state.stream;
      await persistentVideoEl.play().catch(() => {});
      state.cameraActive = true;
      state.errorBanner = null;
      state.statusNote = 'Webcam activa: al enviar un mensaje se adjunta foto automáticamente.';
      render();
      // Capture an initial baseline frame once the video stream dimensions are ready
      setTimeout(async () => {
        const initialJpeg = grabCurrentJPEG();
        if (initialJpeg && state.current && state.current.session.mode !== 'paused') {
          try {
            await apiRequest(`/api/sessions/${state.current.session.id}/frames`, {
              method: 'POST',
              body: JSON.stringify({
                image_base64: initialJpeg,
                capture_timestamp: new Date().toISOString(),
              }),
            });
            await loadSession(state.current.session.id);
          } catch {}
        }
      }, 300);
    } catch (err) {
      state.errorBanner = `No se pudo abrir la webcam (${err.message}). Podés subir un JPEG con «📁 Subir JPEG».`;
      render();
    }
  });

  document.getElementById('btn-analyze-now')?.addEventListener('click', async () => {
    if (!state.current) return;
    const jpeg = grabCurrentJPEG() || '';
    if (!jpeg) {
      state.errorBanner = 'Primero iniciá la webcam o subí una imagen con «📁 Subir JPEG».';
      render();
      return;
    }
    state.isThinking = true;
    render();
    try {
      await apiRequest(`/api/sessions/${state.current.session.id}/ask`, {
        method: 'POST',
        body: JSON.stringify({
          analyze_now: true,
          image_base64: jpeg,
          capture_timestamp: new Date().toISOString(),
        }),
      });
      await loadSession(state.current.session.id);
    } catch (err) {
      state.errorBanner = err.message;
    } finally {
      state.isThinking = false;
      render();
    }
  });

  document.getElementById('file-fixture')?.addEventListener('change', (e) => {
    const file = e.target.files?.[0];
    if (!file || !state.current) return;
    const reader = new FileReader();
    reader.onload = () => {
      const img = new Image();
      img.onload = async () => {
        const canvas = document.createElement('canvas');
        const scale = Math.min(1, 1280 / img.width);
        canvas.width = Math.max(1, Math.round(img.width * scale));
        canvas.height = Math.max(1, Math.round(img.height * scale));
        canvas.getContext('2d').drawImage(img, 0, 0, canvas.width, canvas.height);
        state.previewDataUrl = canvas.toDataURL('image/jpeg', 0.9);
        try {
          if (state.current.session.mode !== 'paused') {
            await apiRequest(`/api/sessions/${state.current.session.id}/frames`, {
              method: 'POST',
              body: JSON.stringify({
                image_base64: state.previewDataUrl,
                capture_timestamp: new Date().toISOString(),
              }),
            });
            state.statusNote = `Imagen «${file.name}» lista para consultar.`;
            await loadSession(state.current.session.id);
          } else {
            state.statusNote = `Imagen «${file.name}» previsualizada (sesión en pausa).`;
            render();
          }
        } catch (err) {
          state.errorBanner = err.message;
          render();
        }
      };
      img.src = String(reader.result);
    };
    reader.readAsDataURL(file);
  });

  document.querySelectorAll('[data-confirm-step]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!state.current) return;
      const stepId = btn.getAttribute('data-confirm-step');
      try {
        await apiRequest(`/api/sessions/${state.current.session.id}/steps/${stepId}/confirm`, {
          method: 'POST',
          body: JSON.stringify({ status: 'confirmed' }),
        });
        await loadSession(state.current.session.id);
      } catch (err) {
        state.errorBanner = err.message;
        render();
      }
    });
  });

  document.getElementById('form-add-step')?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const title = state.draftStep.trim();
    if (!title || !state.current) return;
    state.draftStep = '';
    try {
      await apiRequest(`/api/sessions/${state.current.session.id}/steps`, {
        method: 'POST',
        body: JSON.stringify({ title }),
      });
      await loadSession(state.current.session.id);
    } catch (err) {
      state.errorBanner = err.message;
      render();
    }
  });

  document.getElementById('form-chat')?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const q = state.draftQuestion.trim();
    if (!q || !state.current) return;

    // If camera was just turned on milliseconds ago, wait briefly for first video frame
    if (state.cameraActive && persistentVideoEl.videoWidth === 0) {
      await new Promise((r) => setTimeout(r, 300));
    }

    // Automatically grab current frame from webcam (or loaded image) when sending a chat message!
    const freshFrame = grabCurrentJPEG() || '';
    if (!freshFrame) {
      state.errorBanner = 'Primero encendé la cámara («🎥 Iniciar Webcam») o subí una foto con «📁 Subir JPEG» para que el asistente pueda ver.';
      render();
      return;
    }

    state.draftQuestion = '';
    state.errorBanner = null;
    state.isThinking = true;
    render();
    try {
      await apiRequest(`/api/sessions/${state.current.session.id}/ask`, {
        method: 'POST',
        body: JSON.stringify({
          question: q,
          image_base64: freshFrame,
          capture_timestamp: new Date().toISOString(),
        }),
      });
      await loadSession(state.current.session.id);
    } catch (err) {
      state.errorBanner = err.message;
    } finally {
      state.isThinking = false;
      render();
    }
  });
}

(async function init() {
  await refreshHealth();
  try {
    // Always start with a clean, neutral session so no pre-defined goal is imposed on the user
    const created = await apiRequest('/api/sessions', {
      method: 'POST',
      body: JSON.stringify({ goal: 'Asistencia visual en vivo', mode: 'on_demand' }),
    });
    state.current = created;
    state.goalInput = '';
    connectWS(created.session.id);
    render();
  } catch (err) {
    state.errorBanner = err.message;
    render();
  }
})();
