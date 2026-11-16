import { createVisualLevel } from './visual-level.js';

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
  draftQuestion: '',
  cameraActive: false,
  isThinking: false,
  pendingQuestion: null,
  errorBanner: null,
  statusNote: 'La cámara se enciende al enviar un mensaje.',
  previewDataUrl: null,
  stream: null,
  ws: null,
};

let levelActive = false;
let levelMessages = [];
const visualLevel = createVisualLevel(persistentVideoEl, (content) => {
  const message = { id: crypto.randomUUID(), role: 'assistant', content, created_at: new Date().toISOString() };
  levelMessages.push(message);
  speakReply(message);
  render();
});

function stopVisualLevel() {
  levelActive = false;
  visualLevel.stop();
}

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
    if (state.wsSessionId !== id) connectWS(id);
    render();
  } catch (err) {
    state.errorBanner = err.message;
    render();
  }
}

const spokenMessages = new Set();
const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition;
let dictation = null;

function toggleDictation() {
  if (dictation) {
    dictation.stop();
    return;
  }

  const recognition = new SpeechRecognition();
  recognition.lang = 'es-AR';
  recognition.onresult = (event) => {
    const transcript = event.results[0][0].transcript.trim();
    state.draftQuestion = [state.draftQuestion.trim(), transcript].filter(Boolean).join(' ');
  };
  recognition.onerror = ({ error }) => {
    if (error === 'aborted') return;
    state.errorBanner = error === 'not-allowed'
      ? 'Permití el acceso al micrófono para dictar.'
      : error === 'no-speech'
        ? 'No se escuchó ninguna palabra. Probá de nuevo.'
        : 'No se pudo transcribir. Revisá el micrófono y la conexión.';
    render();
  };
  recognition.onend = () => {
    dictation = null;
    render();
    document.getElementById('input-question')?.focus();
  };

  window.speechSynthesis?.cancel();
  try {
    recognition.start();
    dictation = recognition;
    state.errorBanner = null;
  } catch {
    state.errorBanner = 'No se pudo iniciar el dictado en este navegador.';
  }
  render();
}

function speakReply(message) {
  if (message?.role !== 'assistant' || !message.id || !message.content?.trim() ||
      dictation || spokenMessages.has(message.id) || !window.speechSynthesis || !window.SpeechSynthesisUtterance) return;

  const utterance = new SpeechSynthesisUtterance(message.content);
  utterance.lang = 'es-AR';
  utterance.rate = 1.3;
  window.speechSynthesis.cancel();
  window.speechSynthesis.speak(utterance);
  spokenMessages.add(message.id);
}

function connectWS(sessionId) {
  if (state.ws) {
    try { state.ws.close(); } catch {}
  }
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
  const ws = new WebSocket(`${proto}//${location.host}/ws/sessions/${encodeURIComponent(sessionId)}`);
  ws.onmessage = (ev) => {
    if (state.ws !== ws || state.current?.session.id !== sessionId) return;
    try {
      const msg = JSON.parse(ev.data);
      if (msg.type === 'status' && msg.payload) {
        state.isThinking = msg.payload.state === 'thinking';
        render();
      } else if (msg.type === 'assistant_final') {
        state.isThinking = false;
        speakReply(msg.payload?.message);
        if (!state.pendingQuestion?.sending) loadSession(sessionId);
      } else if (msg.type === 'error' && msg.payload?.error) {
        state.isThinking = false;
        state.errorBanner = msg.payload.error;
        render();
      }
    } catch {}
  };
  state.ws = ws;
  state.wsSessionId = sessionId;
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
  const selection = activeId === 'input-question'
    ? [document.activeElement.selectionStart, document.activeElement.selectionEnd, document.activeElement.selectionDirection]
    : null;

  const h = state.health;
  const cur = state.current;
  const mode = cur?.session?.mode || 'on_demand';
  const isPaused = mode === 'paused';
  const tel = cur?.telemetry;
  const fb = tel?.frame_buffer;
  const ollamaOk = h?.ollama?.reachable && h?.ollama?.model_installed;

  const thinking = state.isThinking || state.pendingQuestion?.sending;
  let pillText = 'En espera';
  let pillClass = 'state-idle';
  if (state.errorBanner) { pillText = '⚠ Atención requerida'; pillClass = 'state-error'; }
  else if (thinking) { pillText = '🧠 Analizando imagen...'; pillClass = 'state-thinking'; }
  else if (isPaused) { pillText = '⏸ Observación pausada'; pillClass = 'state-paused'; }
  else if (state.cameraActive && mode === 'assisted') { pillText = 'Observando'; pillClass = 'state-watching'; }

  const savedMessages = cur?.messages || [];
  const pending = state.pendingQuestion;
  const messages = pending && pending.sessionId === cur?.session.id &&
    !savedMessages.some((m) => m.role === 'user' && m.content === pending.content && !pending.previousIds.has(m.id))
    ? [...savedMessages, pending]
    : savedMessages;
  const chatMessages = [...messages, ...levelMessages].sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at));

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
                      <p class="muted">Enviá un mensaje para encenderla o subí una imagen.</p>
                    </div>`
                  : ''
              }
            </div>
            ${levelActive ? '<p id="visual-level-status" role="status"></p>' : ''}
            <div class="controls-row">
              <button type="button" class="btn ${state.cameraActive ? 'btn-danger' : 'btn-secondary'}" id="btn-toggle-cam">
                ${state.cameraActive ? '⏹ Detener Webcam' : '🎥 Iniciar Webcam'}
              </button>
              ${state.cameraActive ? `<button type="button" class="btn btn-secondary" id="btn-level">${levelActive ? 'Cerrar nivel' : 'Nivel visual'}</button>` : ''}
              ${levelActive ? '<button type="button" class="btn btn-outline" id="btn-calibrate-level">Volver a calibrar</button>' : ''}
              <label class="btn btn-outline">
                📁 Subir JPEG
                <input type="file" id="file-fixture" accept="image/jpeg,image/png" style="display:none" />
              </label>
            </div>
          </section>

        </div>

        <div class="right-column">
          <section class="panel chat-panel">
            <div class="panel-header">
              <h2>Conversación</h2>
              <span class="state-pill ${pillClass}">${pillText}</span>
            </div>
            <div class="messages-list" id="messages-list">
              ${chatMessages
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
                thinking
                  ? `<div class="msg-bubble msg-system">Pensando…</div>`
                  : ''
              }
            </div>
            <form class="chat-form" id="form-chat">
              <input
                type="text"
                id="input-question"
                value="${escapeHtml(state.draftQuestion)}"
                placeholder="Decime qué querés hacer…"
              />
              <button type="button" class="btn btn-secondary" id="btn-dictate"
                aria-pressed="${Boolean(dictation)}" ${SpeechRecognition ? '' : 'disabled'}
                title="${SpeechRecognition ? 'El navegador puede usar un servicio en línea para transcribir' : 'Este navegador no admite dictado'}">
                ${dictation ? 'Detener dictado' : '🎙 Dictar'}
              </button>
              <button type="submit" class="btn btn-primary" ${thinking || dictation ? 'disabled' : ''}>Enviar</button>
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
      persistentVideoEl.style.display = levelActive ? 'none' : '';
      if (levelActive) viewport.append(visualLevel.canvas);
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
      el.focus({ preventScroll: true });
      if (selection) el.setSelectionRange(...selection);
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
    return canvas.toDataURL('image/jpeg', 0.88);
  }
  return state.previewDataUrl;
}

let assistedFrameRequest = null;

async function sampleAssistedFrame() {
  const session = state.current?.session;
  if (levelActive || !session || session.mode !== 'assisted' || !state.cameraActive ||
      !persistentVideoEl.videoWidth || assistedFrameRequest ||
      state.isThinking || state.pendingQuestion?.sending) return;

  const jpeg = grabCurrentJPEG();
  if (!jpeg) return;

  const request = new AbortController();
  assistedFrameRequest = request;
  try {
    await apiRequest(`/api/sessions/${encodeURIComponent(session.id)}/frames?assisted=true`, {
      signal: request.signal,
      method: 'POST',
      body: JSON.stringify({
        image_base64: jpeg,
        capture_timestamp: new Date().toISOString(),
      }),
    });
  } catch (err) {
    if (!request.signal.aborted && state.current?.session.id === session.id &&
        state.current.session.mode === 'assisted' && state.cameraActive) {
      const message = `No se pudo enviar la captura asistida: ${err.message}`;
      if (state.errorBanner !== message) {
        state.errorBanner = message;
        render();
      }
    }
  } finally {
    assistedFrameRequest = null;
  }
}

setInterval(sampleAssistedFrame, 1000);

let cameraStartRequest = null;

function startCamera() {
  if (state.cameraActive) return Promise.resolve();
  if (!cameraStartRequest) {
    cameraStartRequest = navigator.mediaDevices.getUserMedia({
      video: { width: { ideal: 1280 }, height: { ideal: 720 } },
      audio: false,
    }).then((stream) => {
      state.stream = stream;
      persistentVideoEl.srcObject = stream;
      state.cameraActive = true;
      state.errorBanner = null;
      state.statusNote = 'Cámara activa.';
      render();
    }).finally(() => {
      cameraStartRequest = null;
    });
  }
  return cameraStartRequest;
}

async function captureForMessage() {
  if (!state.cameraActive && state.previewDataUrl) return state.previewDataUrl;
  try {
    await startCamera();
  } catch (err) {
    throw new Error(`No se pudo abrir la cámara (${err.message}). Revisá el permiso del navegador o subí una imagen.`);
  }

  const stream = state.stream;
  const deadline = performance.now() + 5000;
  while (state.stream === stream && performance.now() < deadline) {
    if (persistentVideoEl.readyState >= HTMLMediaElement.HAVE_CURRENT_DATA) {
      const frame = grabCurrentJPEG();
      if (frame) return frame;
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  throw new Error(state.stream !== stream ? 'Apagaste la cámara.' : 'La cámara no entregó una imagen a tiempo.');
}

function bindEvents() {
  document.getElementById('btn-level')?.addEventListener('click', () => {
    if (levelActive) {
      stopVisualLevel();
    } else {
      assistedFrameRequest?.abort();
      levelActive = true;
      visualLevel.start();
    }
    render();
  });
  document.getElementById('btn-calibrate-level')?.addEventListener('click', () => visualLevel.reset());
  document.getElementById('btn-dictate')?.addEventListener('click', toggleDictation);
  document.getElementById('btn-refresh-health')?.addEventListener('click', refreshHealth);
  document.getElementById('btn-close-err')?.addEventListener('click', () => {
    state.errorBanner = null;
    render();
  });

  const qInput = document.getElementById('input-question');
  qInput?.addEventListener('input', (e) => {
    state.draftQuestion = e.target.value;
  });

  document.getElementById('btn-toggle-cam')?.addEventListener('click', async () => {
    if (state.cameraActive) {
      stopVisualLevel();
      state.stream?.getTracks().forEach((t) => t.stop());
      state.stream = null;
      persistentVideoEl.srcObject = null;
      state.cameraActive = false;
      assistedFrameRequest?.abort();
      state.statusNote = 'Webcam detenida.';
      render();
      return;
    }
    try {
      await startCamera();
    } catch (err) {
      state.errorBanner = `No se pudo abrir la webcam (${err.message}). Podés subir un JPEG con «📁 Subir JPEG».`;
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

  document.getElementById('form-chat')?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const q = state.draftQuestion.trim();
    if (dictation || !q || !state.current || state.pendingQuestion?.sending || state.isThinking) return;
    const sessionId = state.current.session.id;
    const command = q.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/[.!…]+$/, '');
    const reset = /^(empecemos de nuevo|nueva sesion|limpia el chat)$/.test(command);
    const pause = /^(pausa|pausa la observacion|para de mirar|deja de mirar)$/.test(command);
    const resume = /^(segui|reanuda|reanuda la observacion|segui mirando)$/.test(command);
    if (reset || pause || resume) {
      state.draftQuestion = '';
      assistedFrameRequest?.abort();
      state.isThinking = true;
      render();
      try {
        state.current = reset
          ? await apiRequest('/api/sessions', {
              method: 'POST',
              body: JSON.stringify({ goal: 'Asistencia visual en vivo', mode: 'on_demand' }),
            })
          : await apiRequest(`/api/sessions/${sessionId}`, {
              method: 'PATCH',
              body: JSON.stringify({ mode: pause ? 'paused' : 'assisted' }),
            });
        if (pause || reset) stopVisualLevel();
        if (reset) {
          levelMessages = [];
          window.speechSynthesis?.cancel();
          spokenMessages.clear();
          state.previewDataUrl = null;
          connectWS(state.current.session.id);
        }
        state.errorBanner = null;
        state.statusNote = reset ? 'Nueva conversación.' : pause ? 'Observación pausada.' : 'Observación reanudada.';
      } catch (err) {
        state.errorBanner = err.message;
      } finally {
        state.isThinking = false;
        render();
      }
      return;
    }

    const asksForUpdates = /\b(avisame|notificame|observa|guiame|ayudame|mirame)\b/.test(command);
    if (state.current.session.mode === 'paused') {
      state.errorBanner = 'Escribí «seguí» para reanudar la observación.';
      render();
      return;
    }

    assistedFrameRequest?.abort();
    state.draftQuestion = '';
    state.errorBanner = null;
    state.pendingQuestion = {
      sessionId,
      sending: true,
      role: 'user',
      content: q,
      created_at: new Date().toISOString(),
      previousIds: new Set((state.current.messages || []).map((m) => m.id)),
    };
    render();
    let submitted = false;
    try {
      const freshFrame = await captureForMessage();
      if ((state.cameraActive && state.current.session.mode !== 'assisted') || asksForUpdates) {
        state.current = await apiRequest(`/api/sessions/${sessionId}`, {
          method: 'PATCH',
          body: JSON.stringify({ mode: 'assisted', ...(asksForUpdates ? { goal: q } : {}) }),
        });
      }
      submitted = true;
      const reply = await apiRequest(`/api/sessions/${sessionId}/ask`, {
        method: 'POST',
        body: JSON.stringify({
          question: q,
          image_base64: freshFrame,
          capture_timestamp: new Date().toISOString(),
        }),
      });
      speakReply(reply.assistant_message);
      await loadSession(sessionId);
    } catch (err) {
      if (submitted) {
        await loadSession(sessionId);
      } else {
        state.draftQuestion = [q, state.draftQuestion].filter(Boolean).join(' ');
        state.pendingQuestion = null;
      }
      state.errorBanner = err.message;
    } finally {
      if (state.pendingQuestion) state.pendingQuestion.sending = false;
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
    connectWS(created.session.id);
    render();
  } catch (err) {
    state.errorBanner = err.message;
    render();
  }
})();
