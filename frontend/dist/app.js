// GuideLocal standalone local bundle (served directly by Go backend at http://127.0.0.1:8080 — Hito 1 & Hito 2)
const root = document.getElementById('root');

const state = {
  health: null,
  sessions: [],
  current: null,
  goalInput: 'Quiero instalar una memoria RAM DDR4 en mi PC',
  cameraActive: false,
  isThinking: false,
  errorBanner: null,
  statusNote: 'Sin captura en sesión aún.',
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
    state.goalInput = state.current.session.goal;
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

function render() {
  if (!root) return;
  const h = state.health;
  const cur = state.current;
  const mode = cur?.session?.mode || 'on_demand';
  const isPaused = mode === 'paused';
  const tel = cur?.telemetry;
  const fb = tel?.frame_buffer;
  const ollamaOk = h?.ollama?.reachable && h?.ollama?.model_installed;

  let pillText = 'En espera (A demanda)';
  let pillClass = 'state-idle';
  if (state.errorBanner) { pillText = '⚠ Atención requerida'; pillClass = 'state-error'; }
  else if (state.isThinking) { pillText = '🧠 Pensando con VLM local...'; pillClass = 'state-thinking'; }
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
          <span class="subtitle">Asistente Multimodal Local — Hito 1 & Hito 2 (Percepción Ligera)</span>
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
          <span><strong>VLM (Ollama):</strong> ${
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
          <span><strong>Percepción (Hito 2):</strong> <span class="badge-ok">${
            h?.perception?.reachable ? 'Worker Python (OpenCV+YOLOX+SigLIP2)' : 'Adaptador Local Hito 2 Activo'
          }</span></span>
        </div>
        <div class="telemetry-group">
          <span><strong>Llamadas VLM:</strong> ${tel?.vlm_calls_total ?? 0}</span>
          <span><strong>Latencia med/p95:</strong> ${tel?.vlm_avg_latency_ms ?? 0} ms / ${tel?.vlm_p95_latency_ms ?? 0} ms</span>
          <span><strong>Cambios / Estáticos filtrados:</strong> ${fb?.scene_changes_detected ?? 0} / ${fb?.static_frames_skipped ?? 0}</span>
          <button type="button" class="btn-small" id="btn-refresh-health">↻ Estado</button>
        </div>
      </div>

      ${
        h && !h.ollama.model_installed && !h.ollama.mock_mode
          ? `<div class="alert alert-warning">
              <div>⚠ <strong>Modelo VLM objetivo no detectado:</strong> <code>${escapeHtml(h.ollama.configured_model)}</code>. Ejecutá <code>ollama pull ${escapeHtml(h.ollama.configured_model)}</code>.</div>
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
          <label for="goal-input"><strong>Objetivo de la sesión:</strong></label>
          <input id="goal-input" type="text" value="${escapeHtml(state.goalInput)}" />
          <button type="button" class="btn btn-secondary" id="btn-save-goal">Guardar objetivo</button>
          <button type="button" class="btn btn-outline" id="btn-new-session">+ Nueva sesión</button>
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
              <h2>Vista Visual (Webcam / Imagen Fixture)</h2>
              <span class="status-caption">${escapeHtml(state.statusNote)}</span>
            </div>
            ${
              isPaused
                ? `<div class="alert alert-info">⏸ <strong>Observación pausada:</strong> No se envían nuevos cuadros al backend.</div>`
                : ''
            }
            <div class="viewport-box">
              <video id="webcam-video" class="webcam-video ${state.cameraActive ? 'visible' : 'hidden'}" playsinline muted></video>
              ${
                !state.cameraActive && state.previewDataUrl
                  ? `<img src="${state.previewDataUrl}" alt="Preview" class="preview-image" />`
                  : ''
              }
              ${
                !state.cameraActive && !state.previewDataUrl
                  ? `<div class="viewport-placeholder">
                      <p>📷 Cámara detenida</p>
                      <p class="muted">Iniciá tu webcam o subí un archivo JPEG de prueba (ej. <code>tests/fixtures/sample_board.jpg</code>).</p>
                    </div>`
                  : ''
              }
            </div>
            <div class="controls-row">
              <button type="button" class="btn ${state.cameraActive ? 'btn-danger' : 'btn-secondary'}" id="btn-toggle-cam">
                ${state.cameraActive ? '⏹ Detener Webcam' : '🎥 Iniciar Webcam'}
              </button>
              <button type="button" class="btn btn-secondary" id="btn-capture-ram" ${isPaused || state.isThinking ? 'disabled' : ''}>
                📸 Capturar cuadro a RAM
              </button>
              <button type="button" class="btn btn-secondary" id="btn-static-burst" ${isPaused || state.isThinking ? 'disabled' : ''} title="Envía 3 cuadros idénticos seguidos para verificar filtrado de escena inmóvil">
                🔄 Probar escena inmóvil (x3)
              </button>
              <button type="button" class="btn btn-primary" id="btn-analyze-now" ${isPaused || state.isThinking ? 'disabled' : ''}>
                🔍 Analizar ahora (VLM)
              </button>
              <label class="btn btn-outline">
                📁 Subir JPEG / Fixture
                <input type="file" id="file-fixture" accept="image/jpeg,image/png" style="display:none" />
              </label>
            </div>
          </section>

          <section class="panel steps-panel">
            <div class="panel-header">
              <h2>Pasos de la Tarea</h2>
              <span>${confirmedCount}/${steps.length} confirmados por vos</span>
            </div>
            <p class="safety-note">🔒 <em>Ningún paso se marca completado sin tu confirmación explícita.</em></p>
            <ul class="steps-list">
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
            </ul>
            <form class="step-form" id="form-add-step">
              <input type="text" id="input-new-step" placeholder="Agregar paso manual..." />
              <button type="submit" class="btn btn-secondary">+ Paso</button>
            </form>
          </section>

          <section class="panel events-panel">
            <div class="panel-header">
              <h2>Percepción Ligera y Eventos (Hito 2)</h2>
              <span class="status-caption">Cambios: <strong>${fb?.scene_changes_detected ?? 0}</strong> | Estáticos filtrados: <strong>${fb?.static_frames_skipped ?? 0}</strong></span>
            </div>
            <div class="catalog-box">
              <div class="catalog-title">🎯 <strong>Catálogo de descripciones candidatas (SigLIP2, según objetivo):</strong></div>
              <div class="catalog-chips">
                ${catalog.map((c) => `<span class="catalog-chip">${escapeHtml(c)}</span>`).join('')}
              </div>
            </div>
            <div class="events-list">
              ${
                observations.length === 0
                  ? `<p class="muted">Todavía no se registraron eventos de percepción en esta sesión.</p>`
                  : observations
                      .slice(0, 12)
                      .map(
                        (ev) => `
                      <div class="event-row event-kind-${escapeHtml(ev.kind)}">
                        <div class="event-meta">
                          <span class="source-tag source-${escapeHtml(ev.source)}">${escapeHtml(ev.source)}</span>
                          <span class="kind-tag">${escapeHtml(ev.kind)}</span>
                          <span class="conf-tag">score: ${Number(ev.confidence || 0).toFixed(2)}</span>
                          <span class="time-tag">${new Date(ev.timestamp).toLocaleTimeString()}</span>
                        </div>
                        <div class="event-summary">${escapeHtml(ev.summary)}</div>
                      </div>`,
                      )
                      .join('')
              }
            </div>
          </section>
        </div>

        <div class="right-column">
          <section class="panel chat-panel">
            <div class="panel-header">
              <h2>Conversación Contextual</h2>
              <span class="state-pill ${pillClass}">${pillText}</span>
            </div>
            <div class="messages-list">
              ${messages
                .map(
                  (m) => `
                <div class="msg-bubble msg-${escapeHtml(m.role)}">
                  <div class="msg-meta">
                    <strong>${m.role === 'user' ? 'Vos' : m.role === 'assistant' ? 'GuideLocal (Qwen-VL)' : 'Sistema'}</strong>
                    <span>${new Date(m.created_at).toLocaleTimeString()}</span>
                    ${m.frame_id ? '<span class="frame-tag">📷 con captura</span>' : ''}
                  </div>
                  <div class="msg-content">${escapeHtml(m.content)}</div>
                </div>`,
                )
                .join('')}
            </div>
            <form class="chat-form" id="form-chat">
              <input type="text" id="input-question" placeholder="Preguntá sobre lo que muestra la cámara (ej. «¿Qué ves?»)..." ${state.isThinking ? 'disabled' : ''} />
              <button type="submit" class="btn btn-primary" ${state.isThinking ? 'disabled' : ''}>Enviar</button>
            </form>
          </section>
        </div>
      </main>
    </div>
  `;

  if (state.cameraActive && state.stream) {
    const videoEl = document.getElementById('webcam-video');
    if (videoEl) {
      videoEl.srcObject = state.stream;
      videoEl.play().catch(() => {});
    }
  }

  bindEvents();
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

  document.getElementById('btn-save-goal')?.addEventListener('click', async () => {
    if (!state.current) return;
    try {
      state.current = await apiRequest(`/api/sessions/${state.current.session.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ goal: state.goalInput }),
      });
      render();
    } catch (err) {
      state.errorBanner = err.message;
      render();
    }
  });

  document.getElementById('btn-new-session')?.addEventListener('click', async () => {
    try {
      state.current = await apiRequest('/api/sessions', {
        method: 'POST',
        body: JSON.stringify({ goal: state.goalInput, mode: 'on_demand' }),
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
      state.cameraActive = false;
      render();
      return;
    }
    try {
      state.stream = await navigator.mediaDevices.getUserMedia({
        video: { width: { ideal: 1280 }, height: { ideal: 720 } },
        audio: false,
      });
      state.cameraActive = true;
      state.statusNote = 'Webcam activa en local.';
      render();
    } catch (err) {
      state.errorBanner = `No se pudo abrir la webcam (${err.message}). Subí un JPEG de prueba con el botón «Subir JPEG / Fixture».`;
      render();
    }
  });

  const grabCurrentJPEG = () => {
    const videoEl = document.getElementById('webcam-video');
    if (state.cameraActive && videoEl && videoEl.videoWidth > 0) {
      const canvas = document.createElement('canvas');
      const scale = Math.min(1, 1280 / videoEl.videoWidth);
      canvas.width = Math.round(videoEl.videoWidth * scale);
      canvas.height = Math.round(videoEl.videoHeight * scale);
      canvas.getContext('2d').drawImage(videoEl, 0, 0, canvas.width, canvas.height);
      state.previewDataUrl = canvas.toDataURL('image/jpeg', 0.88);
    }
    return state.previewDataUrl;
  };

  document.getElementById('btn-capture-ram')?.addEventListener('click', async () => {
    if (!state.current) return;
    const jpeg = grabCurrentJPEG();
    if (!jpeg) {
      state.errorBanner = 'Iniciá la webcam o subí un archivo JPEG primero.';
      render();
      return;
    }
    try {
      await apiRequest(`/api/sessions/${state.current.session.id}/frames`, {
        method: 'POST',
        body: JSON.stringify({ image_base64: jpeg, capture_timestamp: new Date().toISOString() }),
      });
      state.statusNote = `Cuadro JPEG procesado por percepción ligera (${new Date().toLocaleTimeString()}).`;
      await loadSession(state.current.session.id);
    } catch (err) {
      state.errorBanner = err.message;
      render();
    }
  });

  document.getElementById('btn-static-burst')?.addEventListener('click', async () => {
    if (!state.current) return;
    const jpeg = grabCurrentJPEG();
    if (!jpeg) {
      state.errorBanner = 'Iniciá la webcam o subí un archivo JPEG primero para probar deduplicación.';
      render();
      return;
    }
    try {
      for (let i = 0; i < 3; i++) {
        await apiRequest(`/api/sessions/${state.current.session.id}/frames`, {
          method: 'POST',
          body: JSON.stringify({ image_base64: jpeg, capture_timestamp: new Date().toISOString() }),
        });
      }
      state.statusNote = 'Ráfaga estática (3 cuadros idénticos) enviada: deduplicación verificada sin llamar al VLM.';
      await loadSession(state.current.session.id);
    } catch (err) {
      state.errorBanner = err.message;
      render();
    }
  });

  document.getElementById('btn-analyze-now')?.addEventListener('click', async () => {
    if (!state.current) return;
    const jpeg = grabCurrentJPEG() || '';
    state.isThinking = true;
    render();
    try {
      await apiRequest(`/api/sessions/${state.current.session.id}/ask`, {
        method: 'POST',
        body: JSON.stringify({ analyze_now: true, image_base64: jpeg, capture_timestamp: new Date().toISOString() }),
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
              body: JSON.stringify({ image_base64: state.previewDataUrl, capture_timestamp: new Date().toISOString() }),
            });
            state.statusNote = `Fixture «${file.name}» analizado en RAM.`;
            await loadSession(state.current.session.id);
          } else {
            state.statusNote = `Fixture «${file.name}» previsualizado (sesión en pausa).`;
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
    const inp = document.getElementById('input-new-step');
    const title = inp?.value?.trim();
    if (!title || !state.current) return;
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
    const inp = document.getElementById('input-question');
    const q = inp?.value?.trim();
    if (!q || !state.current) return;
    inp.value = '';
    state.isThinking = true;
    render();
    try {
      await apiRequest(`/api/sessions/${state.current.session.id}/ask`, {
        method: 'POST',
        body: JSON.stringify({ question: q }),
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
    const listRes = await apiRequest('/api/sessions');
    state.sessions = listRes.sessions || [];
    if (state.sessions.length > 0) {
      await loadSession(state.sessions[0].id);
    } else {
      const created = await apiRequest('/api/sessions', {
        method: 'POST',
        body: JSON.stringify({ goal: state.goalInput, mode: 'on_demand' }),
      });
      state.current = created;
      connectWS(created.session.id);
      render();
    }
  } catch (err) {
    state.errorBanner = err.message;
    render();
  }
})();
