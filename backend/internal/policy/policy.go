package policy

import (
	"errors"
	"sync"
	"time"

	"guidelocal/backend/internal/session"
)

var (
	ErrSessionPaused     = errors.New("the session is paused; resume observation to capture new frames or analyze")
	ErrVLMBusy           = errors.New("a visual model query is already running for this session; wait for it to finish")
	ErrProactiveDisabled = errors.New("proactive interventions are only allowed in assisted mode")
	ErrProactiveCooldown = errors.New("proactive intervention skipped during cooldown")
)

type TriggerReason string

const (
	TriggerUserQuestion TriggerReason = "user_question"
	TriggerAnalyzeNow   TriggerReason = "analyze_now"
	TriggerProactive    TriggerReason = "proactive"
)

// Engine enforces activation policies, concurrency limits, and cooldowns (SPEC.md section 6).
type Engine struct {
	mu              sync.Mutex
	cooldown        time.Duration
	activeVLM       map[string]bool
	lastProactiveAt map[string]time.Time
}

func NewEngine(proactiveCooldown time.Duration) *Engine {
	if proactiveCooldown <= 0 {
		proactiveCooldown = 3 * time.Second
	}
	return &Engine{
		cooldown:        proactiveCooldown,
		activeVLM:       make(map[string]bool),
		lastProactiveAt: make(map[string]time.Time),
	}
}

// CanAcceptFrame verifies whether the session mode allows ingesting new camera frames.
func (e *Engine) CanAcceptFrame(mode session.SessionMode) error {
	if mode == session.ModePaused {
		return ErrSessionPaused
	}
	return nil
}

// TryAcquireVLM checks activation rules and acquires the per-session single-inference lock.
func (e *Engine) TryAcquireVLM(sessionID string, mode session.SessionMode, reason TriggerReason, now time.Time) error {
	if mode == session.ModePaused && reason != TriggerUserQuestion {
		return ErrSessionPaused
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.activeVLM[sessionID] {
		return ErrVLMBusy
	}

	if reason == TriggerProactive {
		if mode != session.ModeAssisted {
			return ErrProactiveDisabled
		}
		if last, ok := e.lastProactiveAt[sessionID]; ok && now.Sub(last) < e.cooldown {
			return ErrProactiveCooldown
		}
		e.lastProactiveAt[sessionID] = now
	}

	e.activeVLM[sessionID] = true
	return nil
}

// ReleaseVLM releases the per-session VLM inference lock.
func (e *Engine) ReleaseVLM(sessionID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.activeVLM, sessionID)
}

// IsVLMActive reports whether a VLM inference is currently running for the session.
func (e *Engine) IsVLMActive(sessionID string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.activeVLM[sessionID]
}
