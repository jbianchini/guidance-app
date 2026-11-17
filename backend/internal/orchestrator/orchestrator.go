package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/perception"
	"guidelocal/backend/internal/policy"
	"guidelocal/backend/internal/session"
	"guidelocal/backend/internal/store"
)

// WSMessage represents a real-time message sent to subscribed WebSocket clients (SPEC.md section 8).
type WSMessage struct {
	Type      string      `json:"type"` // "status", "observation", "assistant_delta", "assistant_final", "error"
	SessionID string      `json:"session_id"`
	Timestamp time.Time   `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

// Subscriber receives asynchronous session updates.
type Subscriber chan WSMessage

// AskRequest represents a user question or "Analizar ahora" action.
type AskRequest struct {
	Question   string
	AnalyzeNow bool
	TextOnly   bool
	InlineJPEG []byte
	CapturedAt time.Time
}

// AskResponse returns the assistant reply, updated telemetry, and any suggested step.
type AskResponse struct {
	UserMessage      *session.ConversationMessage `json:"user_message,omitempty"`
	AssistantMessage session.ConversationMessage  `json:"assistant_message"`
	ModelRun         session.ModelRun             `json:"model_run"`
	SuggestedStep    *session.TaskStep            `json:"suggested_step,omitempty"`
	FrameID          string                       `json:"frame_id,omitempty"`
	VisualUncertain  bool                         `json:"visual_uncertain"`
	Telemetry        session.SessionTelemetry     `json:"telemetry"`
}

// Orchestrator coordinates SQLite persistence, RAM ring buffer, policy, Ollama VLM, and Python perception.
type Orchestrator struct {
	store      *store.SQLiteStore
	frames     *store.FrameRingBuffer
	policy     *policy.Engine
	ollama     *ollama.Client
	perception *perception.Client

	referenceMu sync.Mutex
	references  map[string]*sessionReference

	subMu       sync.RWMutex
	subscribers map[string]map[Subscriber]struct{}
}

func New(
	st *store.SQLiteStore,
	fb *store.FrameRingBuffer,
	pol *policy.Engine,
	ol *ollama.Client,
	pc *perception.Client,
) *Orchestrator {
	return &Orchestrator{
		store:       st,
		frames:      fb,
		policy:      pol,
		ollama:      ol,
		perception:  pc,
		references:  make(map[string]*sessionReference),
		subscribers: make(map[string]map[Subscriber]struct{}),
	}
}

func (o *Orchestrator) Subscribe(sessionID string) Subscriber {
	ch := make(Subscriber, 32)
	o.subMu.Lock()
	defer o.subMu.Unlock()
	if _, ok := o.subscribers[sessionID]; !ok {
		o.subscribers[sessionID] = make(map[Subscriber]struct{})
	}
	o.subscribers[sessionID][ch] = struct{}{}
	return ch
}

func (o *Orchestrator) Unsubscribe(sessionID string, ch Subscriber) {
	o.subMu.Lock()
	defer o.subMu.Unlock()
	if subs, ok := o.subscribers[sessionID]; ok {
		delete(subs, ch)
		close(ch)
	}
}

func (o *Orchestrator) broadcast(sessionID, msgType string, payload interface{}) {
	msg := WSMessage{
		Type:      msgType,
		SessionID: sessionID,
		Timestamp: time.Now().UTC(),
		Payload:   payload,
	}
	o.subMu.RLock()
	defer o.subMu.RUnlock()
	for ch := range o.subscribers[sessionID] {
		select {
		case ch <- msg:
		default:
			// Drop if slow consumer
		}
	}
}

func (o *Orchestrator) CreateSession(goal string, mode session.SessionMode, initialSteps []string) (session.SessionDetail, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		goal = "Asistencia visual en vivo"
	}
	if mode == "" {
		mode = session.ModeOnDemand
	}
	if !session.ValidMode(mode) {
		return session.SessionDetail{}, fmt.Errorf("modo de sesión inválido: %s", mode)
	}

	sess, err := o.store.CreateSession(goal, mode)
	if err != nil {
		return session.SessionDetail{}, err
	}

	if len(initialSteps) == 0 && goal != "Asistencia visual en vivo" && goal != "Sesión de asistencia visual general" {
		initialSteps = []string{
			"Mostrar el área de trabajo o componente ante la cámara",
		}
	}
	for _, title := range initialSteps {
		if strings.TrimSpace(title) != "" {
			_, _ = o.store.AddStep(sess.ID, strings.TrimSpace(title), session.StepSourceUser, session.StepPending)
		}
	}

	welcomeMsg := "Escribime para empezar. Al enviar un mensaje se enciende la cámara, salvo que hayas subido una imagen."
	if goal != "Asistencia visual en vivo" {
		welcomeMsg = fmt.Sprintf("Sesión iniciada con objetivo: «%s». Activá la webcam o subí una imagen para empezar.", sess.Goal)
	}
	_, _ = o.store.AddMessage(
		sess.ID,
		"system",
		welcomeMsg,
		"",
		"",
	)

	return o.GetSessionDetail(sess.ID)
}

func (o *Orchestrator) ListSessions(limit int) ([]session.Session, error) {
	return o.store.ListSessions(limit)
}

func (o *Orchestrator) GetSessionDetail(sessionID string) (session.SessionDetail, error) {
	sess, err := o.store.GetSession(sessionID)
	if err != nil {
		return session.SessionDetail{}, err
	}
	steps, err := o.store.ListSteps(sessionID)
	if err != nil {
		return session.SessionDetail{}, err
	}
	msgs, err := o.store.ListMessages(sessionID)
	if err != nil {
		return session.SessionDetail{}, err
	}
	obs, err := o.store.ListObservations(sessionID, 30, 0)
	if err != nil {
		return session.SessionDetail{}, err
	}
	runs, err := o.store.ListModelRuns(sessionID)
	if err != nil {
		return session.SessionDetail{}, err
	}
	fbStats := o.frames.Stats(sessionID)
	tel, err := o.store.ComputeTelemetry(sessionID, o.policy.IsVLMActive(sessionID), fbStats)
	if err != nil {
		return session.SessionDetail{}, err
	}

	return session.SessionDetail{
		Session:          sess,
		Steps:            steps,
		Messages:         msgs,
		Observations:     obs,
		ModelRuns:        runs,
		CandidateCatalog: perception.BuildCandidateCatalog(sess.Goal, steps),
		Telemetry:        tel,
	}, nil
}

func (o *Orchestrator) UpdateSession(sessionID string, goal *string, mode *session.SessionMode, status *session.SessionStatus) (session.SessionDetail, error) {
	if mode != nil && !session.ValidMode(*mode) {
		return session.SessionDetail{}, fmt.Errorf("modo de sesión inválido: %s", *mode)
	}
	sess, err := o.store.UpdateSession(sessionID, goal, mode, status)
	if err != nil {
		return session.SessionDetail{}, err
	}

	o.broadcast(sessionID, "status", map[string]interface{}{
		"state":  "idle",
		"mode":   sess.Mode,
		"status": sess.Status,
		"goal":   sess.Goal,
	})
	return o.GetSessionDetail(sessionID)
}

// IngestFrame validates a JPEG capture, runs the Hito 2 lightweight perception pipeline
// (OpenCV -> YOLOX -> SigLIP2), filters out static/duplicate frames without triggering
// repetitive events or VLM calls, and stores changed frames in the volatile RAM ring buffer.
func (o *Orchestrator) IngestFrame(ctx context.Context, sessionID string, jpegData []byte, capturedAt time.Time) (store.MemoryFrame, session.FrameBufferStats, error) {
	return o.ingestFrame(ctx, sessionID, jpegData, capturedAt, false)
}

func (o *Orchestrator) IngestAssistedFrame(ctx context.Context, sessionID string, jpegData []byte, capturedAt time.Time, earlier ...[]byte) (store.MemoryFrame, session.FrameBufferStats, error) {
	for _, data := range earlier {
		if err := o.frames.ValidateJPEG(data); err != nil {
			return store.MemoryFrame{}, o.frames.Stats(sessionID), err
		}
	}
	return o.ingestFrame(ctx, sessionID, jpegData, capturedAt, true, earlier...)
}

type sessionReference struct {
	tracker  perception.ReferenceTracker
	lastUsed time.Time
}

func (o *Orchestrator) referenceVisibility(sessionID string, reference, frame []byte) (bool, int, bool) {
	o.referenceMu.Lock()
	defer o.referenceMu.Unlock()
	now := time.Now()
	for id, state := range o.references {
		if now.Sub(state.lastUsed) > 5*time.Minute {
			delete(o.references, id)
		}
	}
	state := o.references[sessionID]
	if state == nil {
		const maxSessions = 16
		if len(o.references) >= maxSessions {
			var oldestID string
			var oldest time.Time
			for id, existing := range o.references {
				if oldest.IsZero() || existing.lastUsed.Before(oldest) {
					oldestID, oldest = id, existing.lastUsed
				}
			}
			delete(o.references, oldestID)
		}
		state = &sessionReference{}
		o.references[sessionID] = state
	}
	state.lastUsed = now
	visible, count := state.tracker.Observe(reference, frame, now)
	return visible, count, state.tracker.AddedView()
}

// IngestReferencedFrame only enables automatic reasoning when the marked object is visible.
func (o *Orchestrator) IngestReferencedFrame(ctx context.Context, sessionID string, jpegData []byte, capturedAt time.Time, reference []byte, earlier [][]byte, observeOnly bool) (store.MemoryFrame, session.FrameBufferStats, bool, bool, error) {
	if err := o.frames.ValidateJPEG(jpegData); err != nil {
		return store.MemoryFrame{}, o.frames.Stats(sessionID), false, false, err
	}
	visible, learned, added := o.referenceVisibility(sessionID, reference, jpegData)
	var frame store.MemoryFrame
	var stats session.FrameBufferStats
	var err error
	if visible && !observeOnly {
		frame, stats, err = o.IngestAssistedFrame(ctx, sessionID, jpegData, capturedAt, earlier...)
	} else {
		frame, stats, err = o.IngestFrame(ctx, sessionID, jpegData, capturedAt)
	}
	if err == nil {
		slog.Info("reference_checked", "session_id", sessionID, "frame_id", frame.FrameID, "visible", visible, "learned_views", learned, "learned_new_view", added)
	}
	return frame, stats, visible, added, err
}

func (o *Orchestrator) ingestFrame(ctx context.Context, sessionID string, jpegData []byte, capturedAt time.Time, assisted bool, earlier ...[]byte) (store.MemoryFrame, session.FrameBufferStats, error) {
	sess, err := o.store.GetSession(sessionID)
	if err != nil {
		return store.MemoryFrame{}, session.FrameBufferStats{}, err
	}
	if err := o.policy.CanAcceptFrame(sess.Mode); err != nil {
		return store.MemoryFrame{}, o.frames.Stats(sessionID), err
	}
	if err := o.frames.ValidateJPEG(jpegData); err != nil {
		return store.MemoryFrame{}, o.frames.Stats(sessionID), err
	}

	steps, _ := o.store.ListSteps(sessionID)
	candidates := perception.BuildCandidateCatalog(sess.Goal, steps)

	provisionalID := uuid.NewString()
	analysis, _ := o.perception.AnalyzeFrame(ctx, sessionID, provisionalID, jpegData, candidates)

	// Hito 2 deduplication: if scene is static (and we already have a baseline frame in RAM),
	// skip storing redundant frames and do NOT emit repetitive events or VLM calls.
	if analysis.StaticScene && !analysis.IsInitialFrame {
		if latest, err := o.frames.Latest(sessionID); err == nil {
			o.frames.RecordStaticSkip(sessionID)
			return latest, o.frames.Stats(sessionID), nil
		}
	}

	previous, _ := o.frames.Latest(sessionID)
	frame, err := o.frames.Push(sessionID, jpegData, capturedAt)
	if err != nil {
		return store.MemoryFrame{}, o.frames.Stats(sessionID), err
	}

	obsFrame, _ := o.store.AddObservation(session.Observation{
		SessionID:       sessionID,
		Timestamp:       frame.CapturedAt,
		Kind:            session.EventFrameObserved,
		Source:          "browser_capture",
		Confidence:      1.0,
		Summary:         fmt.Sprintf("Captura JPEG recibida en memoria RAM (%d bytes)", len(jpegData)),
		EvidenceFrameID: frame.FrameID,
		Metadata: map[string]interface{}{
			"size_bytes":        len(jpegData),
			"persisted_to_disk": false,
			"change_score":      analysis.ChangeScore,
		},
	})
	o.broadcast(sessionID, "observation", obsFrame)

	if analysis.SceneChanged {
		o.frames.RecordSceneChange(sessionID)

		summary := fmt.Sprintf("Cambio visual detectado (score=%.2f)", analysis.ChangeScore)
		if analysis.IsInitialFrame {
			summary = "Escena inicial establecida en memoria visual"
		}
		obsScene, _ := o.store.AddObservation(session.Observation{
			SessionID:       sessionID,
			Timestamp:       frame.CapturedAt,
			Kind:            session.EventSceneChanged,
			Source:          "opencv",
			Confidence:      analysis.ChangeScore,
			Summary:         summary,
			EvidenceFrameID: frame.FrameID,
			Metadata: map[string]interface{}{
				"change_score":     analysis.ChangeScore,
				"is_initial_frame": analysis.IsInitialFrame,
				"provider_mode":    analysis.ProviderMode,
			},
		})
		o.broadcast(sessionID, "observation", obsScene)

		for _, det := range analysis.Detections {
			obsDet, _ := o.store.AddObservation(session.Observation{
				SessionID:       sessionID,
				Timestamp:       frame.CapturedAt,
				Kind:            session.EventObjectDetected,
				Source:          "yolox",
				Confidence:      det.Confidence,
				Summary:         fmt.Sprintf("Objeto detectado: %s (score=%.2f)", det.Label, det.Confidence),
				EvidenceFrameID: frame.FrameID,
				Metadata: map[string]interface{}{
					"label":  det.Label,
					"bbox":   det.BBox,
					"source": det.Source,
				},
			})
			o.broadcast(sessionID, "observation", obsDet)
		}

		for _, match := range analysis.SemanticMatches {
			obsMatch, _ := o.store.AddObservation(session.Observation{
				SessionID:       sessionID,
				Timestamp:       frame.CapturedAt,
				Kind:            session.EventSemanticMatch,
				Source:          "siglip2",
				Confidence:      match.Confidence,
				Summary:         fmt.Sprintf("Hipótesis visual coincidente: «%s» (score=%.2f)", match.Candidate, match.Confidence),
				EvidenceFrameID: frame.FrameID,
				Metadata: map[string]interface{}{
					"candidate": match.Candidate,
					"backend":   match.Backend,
				},
			})
			o.broadcast(sessionID, "observation", obsMatch)
		}
	}

	if !analysis.QualityOK {
		obsQual, _ := o.store.AddObservation(session.Observation{
			SessionID:       sessionID,
			Timestamp:       frame.CapturedAt,
			Kind:            session.EventVisualUncertain,
			Source:          "opencv",
			Confidence:      0.35,
			Summary:         "Calidad de imagen baja detectada (posible desenfoque o baja iluminación)",
			EvidenceFrameID: frame.FrameID,
		})
		o.broadcast(sessionID, "observation", obsQual)
	}

	if assisted {
		slog.Info("proactive_frame_checked", "session_id", sessionID, "frame_id", frame.FrameID,
			"mode", sess.Mode, "scene_changed", analysis.SceneChanged, "initial_frame", analysis.IsInitialFrame,
			"quality_ok", analysis.QualityOK, "has_previous", len(previous.Data) != 0)
	}
	if assisted && sess.Mode == session.ModeAssisted && analysis.SceneChanged &&
		!analysis.IsInitialFrame && analysis.QualityOK && len(previous.Data) != 0 {
		if len(earlier) == 0 {
			earlier = [][]byte{previous.Data}
		}
		o.guideProactively(ctx, sessionID, steps, earlier, frame)
	}
	return frame, o.frames.Stats(sessionID), nil
}

// guideProactively evaluates a changed scene against the current task.
func (o *Orchestrator) guideProactively(ctx context.Context, sessionID string, steps []session.TaskStep, earlier [][]byte, after store.MemoryFrame) {
	if o.ollama.IsMock() || ctx.Err() != nil {
		return
	}
	current, err := o.store.GetSession(sessionID)
	if err != nil || current.Mode != session.ModeAssisted {
		return
	}
	messages, err := o.store.ListMessages(sessionID)
	if err != nil {
		return
	}

	var activeStep []string
	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i].Status == session.StepPending {
			activeStep = []string{steps[i].Title}
			break
		}
	}

	var history []ollama.HistoryTurn
	for _, msg := range messages[max(0, len(messages)-6):] {
		if msg.Role == "user" || msg.Role == "assistant" {
			history = append(history, ollama.HistoryTurn{Role: msg.Role, Content: truncateSummary(msg.Content, 280)})
		}
	}
	goal := strings.TrimSpace(current.Goal)
	if (goal == "" || goal == "Asistencia visual en vivo" || goal == "Sesión de asistencia visual general") &&
		len(activeStep) == 0 {
		return
	}

	if err := o.policy.TryAcquireVLM(sessionID, current.Mode, policy.TriggerProactive, time.Now()); err != nil {
		slog.Info("proactive_skipped", "session_id", sessionID, "frame_id", after.FrameID, "reason", err.Error())
		return
	}
	// Reserve the slot before returning the frame response. Frames that arrive
	// during inference can still be tracked, and never queue more inference.
	go func() {
		defer o.policy.ReleaseVLM(sessionID)
		o.evaluateProactively(context.WithoutCancel(ctx), messages, goal, activeStep, history, earlier, after)
	}()
}

func (o *Orchestrator) evaluateProactively(ctx context.Context, messages []session.ConversationMessage, goal string, activeStep []string, history []ollama.HistoryTurn, earlier [][]byte, after store.MemoryFrame) {
	sessionID := after.SessionID

	const instruction = "Las capturas están en orden temporal. Primero comprobá si los elementos necesarios para evaluar el objetivo y el paso actual se ven con claridad en las últimas capturas. Si el objeto está fuera de cuadro, tapado o no se distingue, respondé SIN_AVISO. Si se ve pero el usuario todavía no hizo el movimiento, también respondé SIN_AVISO. Solo si observás evidencia nueva de progreso verificable o un error concreto que podés corregir, devolvé dos líneas: EVIDENCIA: el cambio directamente visible en la secuencia; AVISO: una frase corta para el usuario. Para confirmar una acción observá el resultado o el movimiento completo: sostener o inclinar una pava no demuestra que entró agua al mate. No inventes estados, no repitas avisos y no describas tu razonamiento."
	started := time.Now()
	result, err := o.ollama.Analyze(ctx, ollama.VisualQuery{
		SessionGoal:  goal,
		CurrentSteps: activeStep,
		HistoryTurns: history,
		EarlierJPEGs: earlier,
		ImageJPEG:    after.Data,
		Reason:       string(policy.TriggerProactive),
		Question:     instruction,
	})
	run := session.ModelRun{
		SessionID: sessionID, Model: o.ollama.Model(), Reason: string(policy.TriggerProactive),
		DurationMs: time.Since(started).Milliseconds(), Status: "success",
		PromptTokens: result.PromptTokens, CompletionTokens: result.CompletionTokens,
	}
	if err != nil {
		run.Status = "error"
		run.ErrorMessage = err.Error()
	}
	savedRun, _ := o.store.AddModelRun(run)
	if err != nil || ctx.Err() != nil {
		return
	}

	answer := proactiveNotice(result.Answer)
	slog.Info("proactive_evaluated", "session_id", sessionID, "frame_id", after.FrameID, "has_notice", answer != "")
	if answer == "" || result.VisualUncertain {
		return
	}
	for _, msg := range messages {
		if msg.Role == "assistant" && strings.EqualFold(strings.TrimSpace(msg.Content), answer) {
			return
		}
	}
	latest, err := o.store.GetSession(sessionID)
	if err != nil || latest.Mode != session.ModeAssisted || strings.TrimSpace(latest.Goal) != goal || ctx.Err() != nil {
		return
	}
	message, err := o.store.AddMessage(sessionID, "assistant", answer, savedRun.ID, after.FrameID)
	if err == nil {
		o.broadcast(sessionID, "assistant_final", map[string]interface{}{"message": message})
	}
}

func proactiveNotice(raw string) string {
	if strings.Contains(strings.ToUpper(raw), "SIN_AVISO") {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) != 2 {
		return ""
	}
	evidence, ok := strings.CutPrefix(lines[0], "EVIDENCIA:")
	if !ok || strings.TrimSpace(evidence) == "" {
		return ""
	}
	notice, ok := strings.CutPrefix(strings.TrimSpace(lines[1]), "AVISO:")
	if !ok {
		return ""
	}
	return strings.TrimSpace(notice)
}

func (o *Orchestrator) AddStep(sessionID, title string, source session.StepSource) (session.TaskStep, error) {
	if _, err := o.store.GetSession(sessionID); err != nil {
		return session.TaskStep{}, err
	}
	return o.store.AddStep(sessionID, title, source, session.StepPending)
}

func (o *Orchestrator) ConfirmStep(sessionID, stepID string, status session.StepStatus) (session.TaskStep, error) {
	step, err := o.store.ConfirmStep(sessionID, stepID, status)
	if err != nil {
		return session.TaskStep{}, err
	}
	_, _ = o.store.AddObservation(session.Observation{
		SessionID:  sessionID,
		Timestamp:  time.Now().UTC(),
		Kind:       session.EventStepCandidate,
		Source:     "user",
		Confidence: 1.0,
		Summary:    fmt.Sprintf("Paso actualizado por el usuario a '%s': %s", step.Status, step.Title),
		Metadata: map[string]interface{}{
			"step_id": step.ID,
			"status":  step.Status,
		},
	})
	return step, nil
}

func (o *Orchestrator) ListEvents(sessionID string, limit, offset int) ([]session.Observation, error) {
	if _, err := o.store.GetSession(sessionID); err != nil {
		return nil, err
	}
	return o.store.ListObservations(sessionID, limit, offset)
}

// Ask executes multimodal reasoning over the latest (or inline) JPEG capture + compact operational memory.
func (o *Orchestrator) Ask(ctx context.Context, sessionID string, req AskRequest) (AskResponse, error) {
	sess, err := o.store.GetSession(sessionID)
	if err != nil {
		return AskResponse{}, err
	}

	reason := policy.TriggerUserQuestion
	if req.AnalyzeNow && strings.TrimSpace(req.Question) == "" {
		reason = policy.TriggerAnalyzeNow
	}

	if err := o.policy.TryAcquireVLM(sessionID, sess.Mode, reason, time.Now().UTC()); err != nil {
		o.broadcast(sessionID, "error", map[string]interface{}{"error": err.Error()})
		return AskResponse{}, err
	}
	defer o.policy.ReleaseVLM(sessionID)

	var frameID string
	var frameBytes []byte
	if !req.TextOnly && len(req.InlineJPEG) > 0 {
		f, _, err := o.IngestFrame(ctx, sessionID, req.InlineJPEG, req.CapturedAt)
		if err != nil {
			return AskResponse{}, err
		}
		frameID = f.FrameID
		frameBytes = f.Data
	} else if latest, err := o.frames.Latest(sessionID); !req.TextOnly && err == nil {
		frameID = latest.FrameID
		frameBytes = latest.Data
	}

	// If running against a real VLM (not mock unit tests) and no frame is available yet,
	// fail fast with a clear message instead of calling the VLM blind and polluting chat history.
	if !req.TextOnly && len(frameBytes) == 0 && !o.ollama.IsMock() {
		errNoCam := fmt.Errorf("no se recibió imagen de la cámara. Tocá «🎥 Iniciar Webcam» (o «📁 Subir JPEG») y esperá un segundo a que se vea el video antes de preguntar")
		o.broadcast(sessionID, "error", map[string]interface{}{"error": errNoCam.Error()})
		return AskResponse{}, errNoCam
	}

	o.broadcast(sessionID, "status", map[string]interface{}{
		"state":    "thinking",
		"model":    o.ollama.Model(),
		"frame_id": frameID,
	})

	questionText := strings.TrimSpace(req.Question)
	displayQuestion := questionText
	if displayQuestion == "" {
		displayQuestion = "🔍 Analizar ahora (evaluar captura actual respecto al objetivo)"
	}

	userMsg, err := o.store.AddMessage(sessionID, "user", displayQuestion, "", frameID)
	if err != nil {
		return AskResponse{}, err
	}

	_, _ = o.store.AddObservation(session.Observation{
		SessionID:       sessionID,
		Timestamp:       time.Now().UTC(),
		Kind:            session.EventUserQuestion,
		Source:          "user",
		Confidence:      1.0,
		Summary:         displayQuestion,
		EvidenceFrameID: frameID,
	})

	// Build compact operational memory (SPEC.md section 7)
	steps, _ := o.store.ListSteps(sessionID)
	var stepSummaries []string
	for _, st := range steps {
		confirmedTag := ""
		if st.ConfirmedByUser {
			confirmedTag = " (confirmado por usuario)"
		}
		stepSummaries = append(stepSummaries, fmt.Sprintf("[%s] %s%s", st.Status, st.Title, confirmedTag))
	}

	allMsgs, _ := o.store.ListMessages(sessionID)
	var recentHistory []string
	var historyTurns []ollama.HistoryTurn
	startIdx := 0
	if len(allMsgs) > 7 {
		startIdx = len(allMsgs) - 7
	}
	for i := startIdx; i < len(allMsgs)-1 && i < len(allMsgs); i++ {
		m := allMsgs[i]
		if m.Role == "system" {
			continue
		}
		// Skip turns where the model complained about missing camera so they never poison subsequent visual turns
		lower := strings.ToLower(m.Content)
		if strings.Contains(lower, "actives la cámara") || strings.Contains(lower, "no veo nada en la imagen") {
			continue
		}
		snippet := m.Content
		if len(snippet) > 220 {
			snippet = snippet[:220] + "..."
		}
		recentHistory = append(recentHistory, fmt.Sprintf("%s: %s", m.Role, snippet))
		historyTurns = append(historyTurns, ollama.HistoryTurn{
			Role:    m.Role,
			Content: snippet,
		})
	}

	vlmRes, vlmErr := o.ollama.Analyze(ctx, ollama.VisualQuery{
		SessionGoal:   sess.Goal,
		CurrentSteps:  stepSummaries,
		RecentHistory: recentHistory,
		HistoryTurns:  historyTurns,
		Question:      questionText,
		TextOnly:      req.TextOnly,
		ImageJPEG:     frameBytes,
		Reason:        string(reason),
	})

	if vlmErr != nil {
		failedRun, _ := o.store.AddModelRun(session.ModelRun{
			SessionID:    sessionID,
			Model:        o.ollama.Model(),
			Reason:       string(reason),
			DurationMs:   0,
			Status:       "error",
			ErrorMessage: vlmErr.Error(),
		})
		o.broadcast(sessionID, "error", map[string]interface{}{
			"error":        vlmErr.Error(),
			"model_run_id": failedRun.ID,
		})
		o.broadcast(sessionID, "status", map[string]interface{}{"state": "idle"})
		return AskResponse{}, vlmErr
	}

	run, _ := o.store.AddModelRun(session.ModelRun{
		SessionID:        sessionID,
		Model:            vlmRes.Model,
		Reason:           string(reason),
		DurationMs:       vlmRes.DurationMs,
		PromptTokens:     vlmRes.PromptTokens,
		CompletionTokens: vlmRes.CompletionTokens,
		Status:           "success",
	})

	assistantMsg, err := o.store.AddMessage(sessionID, "assistant", vlmRes.Answer, run.ID, frameID)
	if err != nil {
		return AskResponse{}, err
	}

	confidence := 0.85
	if vlmRes.VisualUncertain {
		confidence = 0.40
		_, _ = o.store.AddObservation(session.Observation{
			SessionID:       sessionID,
			Timestamp:       time.Now().UTC(),
			Kind:            session.EventVisualUncertain,
			Source:          "vlm",
			Confidence:      confidence,
			Summary:         "El VLM indicó incertidumbre visual o solicitó otra toma más cercana.",
			EvidenceFrameID: frameID,
		})
	}

	_, _ = o.store.AddObservation(session.Observation{
		SessionID:       sessionID,
		Timestamp:       time.Now().UTC(),
		Kind:            session.EventAssistantMessage,
		Source:          "vlm",
		Confidence:      confidence,
		Summary:         truncateSummary(vlmRes.Answer, 140),
		EvidenceFrameID: frameID,
		Metadata: map[string]interface{}{
			"model":       vlmRes.Model,
			"duration_ms": vlmRes.DurationMs,
		},
	})

	var suggestedStep *session.TaskStep
	if vlmRes.SuggestedStep != "" {
		st, err := o.store.AddStep(sessionID, vlmRes.SuggestedStep, session.StepSourceAssistant, session.StepPending)
		if err == nil {
			suggestedStep = &st
			_, _ = o.store.AddObservation(session.Observation{
				SessionID:       sessionID,
				Timestamp:       time.Now().UTC(),
				Kind:            session.EventStepCandidate,
				Source:          "vlm",
				Confidence:      confidence,
				Summary:         "Paso sugerido por asistente (requiere confirmación humana): " + st.Title,
				EvidenceFrameID: frameID,
			})
		}
	}

	tel, _ := o.store.ComputeTelemetry(sessionID, false, o.frames.Stats(sessionID))

	o.broadcast(sessionID, "assistant_final", map[string]interface{}{
		"message":        assistantMsg,
		"model_run":      run,
		"suggested_step": suggestedStep,
		"telemetry":      tel,
	})
	o.broadcast(sessionID, "status", map[string]interface{}{"state": "idle"})

	return AskResponse{
		UserMessage:      &userMsg,
		AssistantMessage: assistantMsg,
		ModelRun:         run,
		SuggestedStep:    suggestedStep,
		FrameID:          frameID,
		VisualUncertain:  vlmRes.VisualUncertain,
		Telemetry:        tel,
	}, nil
}

func truncateSummary(s string, max int) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
