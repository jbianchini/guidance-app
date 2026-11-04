package policy

import (
	"errors"
	"sync"
	"time"

	"guidelocal/backend/internal/session"
)

var (
	ErrSessionPaused     = errors.New("la sesión está en modo pausado; reanudá la observación para capturar nuevos cuadros o analizar")
	ErrVLMBusy           = errors.New("ya hay una consulta visual al modelo en curso para esta sesión; esperá a que termine")
	ErrProactiveDisabled = errors.New("las intervenciones proactivas solo están permitidas en modo asistido")
	ErrProactiveCooldown = errors.New("intervención proactiva descartada por cooldown activo")
)

type TriggerReason string

const (
	TriggerUserQuestion TriggerReason = "user_question"
	TriggerAnalyzeNow   TriggerReason = "analyze_now"
	TriggerProactive    TriggerReason = "proactive"
)

// Engine enforces activation policies, concurrency limits, and cooldowns (SPEC.md section 6).
type Engine struct {
	mu               sync.Mutex
	cooldown         time.Duration
	activeVLM        map[string]bool
	lastProactiveAt  map[string]time.Time
}

func NewEngine(proactiveCooldown time.Duration) *Engine {
	if proactiveCooldown <= 0 {
		proactiveCooldown = 45 * time.Second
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
