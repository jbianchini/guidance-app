package session

import "time"

// SessionMode defines how GuideLocal observes and intervenes.
type SessionMode string

const (
	ModeOnDemand SessionMode = "on_demand" // Default: VLM only when user asks or clicks "Analizar ahora"
	ModeAssisted SessionMode = "assisted"  // Periodic lightweight perception + controlled proactive policy (Hito 2/3)
	ModePaused   SessionMode = "paused"    // No new frames or audio accepted
)

// ValidMode checks if a SessionMode value is allowed.
func ValidMode(m SessionMode) bool {
	return m == ModeOnDemand || m == ModeAssisted || m == ModePaused
}

// SessionStatus defines lifecycle states of a user session.
type SessionStatus string

const (
	StatusActive    SessionStatus = "active"
	StatusPaused    SessionStatus = "paused"
	StatusCompleted SessionStatus = "completed"
)

// StepStatus defines progress states of a task step.
// Steps can NEVER be marked StepConfirmed automatically by an uncertain model inference.
type StepStatus string

const (
	StepPending    StepStatus = "pending"
	StepInProgress StepStatus = "in_progress"
	StepConfirmed  StepStatus = "confirmed"
)

// StepSource identifies who originated a task step.
type StepSource string

const (
	StepSourceUser      StepSource = "user"
	StepSourceAssistant StepSource = "assistant"
	StepSourceManual    StepSource = "manual"
)

// EventKind defines strict normalized event types from SPEC.md section 6.
type EventKind string

const (
	EventFrameObserved    EventKind = "frame_observed"
	EventSceneChanged     EventKind = "scene_changed"
	EventObjectDetected   EventKind = "object_detected"
	EventSemanticMatch    EventKind = "semantic_match"
	EventUserQuestion     EventKind = "user_question"
	EventStepCandidate    EventKind = "step_candidate"
	EventVisualUncertain  EventKind = "visual_uncertain"
	EventAssistantMessage EventKind = "assistant_message"
)

// Session represents a guided work session.
type Session struct {
	ID        string        `json:"id"`
	Goal      string        `json:"goal"`
	Mode      SessionMode   `json:"mode"`
	Status    SessionStatus `json:"status"`
	StartedAt time.Time     `json:"started_at"`
	EndedAt   *time.Time    `json:"ended_at,omitempty"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// TaskStep represents a single step toward the session's goal.
type TaskStep struct {
	ID              string     `json:"id"`
	SessionID       string     `json:"session_id"`
	StepOrder       int        `json:"step_order"`
	Title           string     `json:"title"`
	Status          StepStatus `json:"status"`
	Source          StepSource `json:"source"`
	ConfirmedByUser bool       `json:"confirmed_by_user"`
	ConfirmedAt     *time.Time `json:"confirmed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// NormalizedEvent / Observation represents a perception or orchestration event.
// Note on Confidence semantics (SPEC.md section 6):
// Confidence is a source-specific indicator in [0.0, 1.0], NOT a calibrated probability across models:
// - source="user" / "orchestrator": 1.0 for explicit deterministic user actions.
// - source="opencv": normalized scene-change magnitude in [0.0, 1.0].
// - source="yolox": detector objectness * class score in [0.0, 1.0].
// - source="siglip2": cosine similarity scaled score in [0.0, 1.0].
// - source="vlm": self-reported visual certainty heuristic (0.85 clear view, 0.40 uncertain/needs closer view).
type Observation struct {
	EventID         string                 `json:"event_id"`
	SessionID       string                 `json:"session_id"`
	Timestamp       time.Time              `json:"timestamp"`
	Kind            EventKind              `json:"kind"`
	Source          string                 `json:"source"`
	Confidence      float64                `json:"confidence"`
	Summary         string                 `json:"summary"`
	EvidenceFrameID string                 `json:"evidence_frame_id,omitempty"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

// ConversationMessage represents a single turn in the session chat history.
type ConversationMessage struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id"`
	Role       string    `json:"role"` // "user", "assistant", "system"
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
	ModelRunID string    `json:"model_run_id,omitempty"`
	FrameID    string    `json:"frame_id,omitempty"`
}

// ModelRun tracks an invocation of a local VLM or perception model for observability.
type ModelRun struct {
	ID               string    `json:"id"`
	SessionID        string    `json:"session_id"`
	Model            string    `json:"model"`
	Reason           string    `json:"reason"` // "user_question", "analyze_now", "proactive"
	DurationMs       int64     `json:"duration_ms"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	Status           string    `json:"status"` // "success", "error"
	ErrorMessage     string    `json:"error_message,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// FrameBufferStats reports non-sensitive metadata about the in-memory JPEG ring buffer.
type FrameBufferStats struct {
	Capacity             int        `json:"capacity"`
	CurrentFrames        int        `json:"current_frames"`
	FramesReceived       int        `json:"frames_received"`
	FramesDiscarded      int        `json:"frames_discarded"`
	StaticFramesSkipped  int        `json:"static_frames_skipped"`
	SceneChangesDetected int        `json:"scene_changes_detected"`
	LatestFrameID        string     `json:"latest_frame_id,omitempty"`
	LatestCapturedAt     *time.Time `json:"latest_captured_at,omitempty"`
	LatestSizeBytes      int        `json:"latest_size_bytes"`
	PersistedToDisk      bool       `json:"persisted_to_disk"`
}

// SessionTelemetry aggregates performance and observability metrics for a session.
type SessionTelemetry struct {
	VLMCallsTotal       int              `json:"vlm_calls_total"`
	VLMCallsSuccess     int              `json:"vlm_calls_success"`
	VLMCallsError       int              `json:"vlm_calls_error"`
	VLMAvgLatencyMs     int64            `json:"vlm_avg_latency_ms"`
	VLMP95LatencyMs     int64            `json:"vlm_p95_latency_ms"`
	LastModelUsed       string           `json:"last_model_used,omitempty"`
	ActiveVLMInference  bool             `json:"active_vlm_inference"`
	FrameBuffer         FrameBufferStats `json:"frame_buffer"`
}

// SessionDetail bundles a session with its steps, messages, recent events, and telemetry.
type SessionDetail struct {
	Session          Session               `json:"session"`
	Steps            []TaskStep            `json:"steps"`
	Messages         []ConversationMessage `json:"messages"`
	Observations     []Observation         `json:"observations"`
	ModelRuns        []ModelRun            `json:"model_runs"`
	CandidateCatalog []string              `json:"candidate_catalog"`
	Telemetry        SessionTelemetry      `json:"telemetry"`
}
