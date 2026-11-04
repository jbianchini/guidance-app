package policy

import (
	"testing"
	"time"

	"guidelocal/backend/internal/session"
)

func TestPolicyConcurrencyAndPauseGuards(t *testing.T) {
	eng := NewEngine(45 * time.Second)
	now := time.Now().UTC()

	// Paused session rejects frames and AnalyzeNow
	if err := eng.CanAcceptFrame(session.ModePaused); err != ErrSessionPaused {
		t.Fatalf("expected ErrSessionPaused for frame in paused mode, got %v", err)
	}
	if err := eng.TryAcquireVLM("s1", session.ModePaused, TriggerAnalyzeNow, now); err != ErrSessionPaused {
		t.Fatalf("expected ErrSessionPaused for analyze_now in paused mode, got %v", err)
	}

	// Acquire single VLM slot in on_demand mode
	if err := eng.TryAcquireVLM("s1", session.ModeOnDemand, TriggerUserQuestion, now); err != nil {
		t.Fatalf("expected acquire to succeed, got %v", err)
	}
	if !eng.IsVLMActive("s1") {
		t.Fatalf("expected VLM to be active")
	}

	// Second concurrent VLM call on same session must fail with ErrVLMBusy
	if err := eng.TryAcquireVLM("s1", session.ModeOnDemand, TriggerAnalyzeNow, now); err != ErrVLMBusy {
		t.Fatalf("expected ErrVLMBusy, got %v", err)
	}

	eng.ReleaseVLM("s1")
	if eng.IsVLMActive("s1") {
		t.Fatalf("expected VLM to be inactive after release")
	}

	// Proactive trigger blocked in on_demand mode
	if err := eng.TryAcquireVLM("s1", session.ModeOnDemand, TriggerProactive, now); err != ErrProactiveDisabled {
		t.Fatalf("expected ErrProactiveDisabled in on_demand mode, got %v", err)
	}

	// Proactive trigger succeeds in assisted mode, then respects 45s cooldown
	if err := eng.TryAcquireVLM("s1", session.ModeAssisted, TriggerProactive, now); err != nil {
		t.Fatalf("expected first proactive acquire to succeed, got %v", err)
	}
	eng.ReleaseVLM("s1")

	if err := eng.TryAcquireVLM("s1", session.ModeAssisted, TriggerProactive, now.Add(10*time.Second)); err != ErrProactiveCooldown {
		t.Fatalf("expected ErrProactiveCooldown at +10s, got %v", err)
	}
	if err := eng.TryAcquireVLM("s1", session.ModeAssisted, TriggerProactive, now.Add(46*time.Second)); err != nil {
		t.Fatalf("expected proactive acquire to succeed after 46s cooldown, got %v", err)
	}
	eng.ReleaseVLM("s1")
}
