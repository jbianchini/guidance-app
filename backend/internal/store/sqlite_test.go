package store

import (
	"testing"

	"guidelocal/backend/internal/session"
)

func TestSQLiteStoreSessionLifecycleAndHumanConfirmationGuard(t *testing.T) {
	st, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("failed to create in-memory sqlite store: %v", err)
	}
	defer st.Close()

	sess, err := st.CreateSession("Instalar memoria RAM DDR4", session.ModeOnDemand)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}
	if sess.Mode != session.ModeOnDemand || sess.Status != session.StatusActive {
		t.Fatalf("unexpected initial session state: %+v", sess)
	}

	// Verify assistant-suggested steps cannot be auto-confirmed on creation
	step1, err := st.AddStep(sess.ID, "Identificar ranuras DIMM A2 y B2", session.StepSourceAssistant, session.StepConfirmed)
	if err != nil {
		t.Fatalf("add step failed: %v", err)
	}
	if step1.Status != session.StepPending || step1.ConfirmedByUser {
		t.Fatalf("assistant step must not start as confirmed: %+v", step1)
	}

	// Explicit human confirmation must succeed
	confirmed, err := st.ConfirmStep(sess.ID, step1.ID, session.StepConfirmed)
	if err != nil {
		t.Fatalf("confirm step failed: %v", err)
	}
	if confirmed.Status != session.StepConfirmed || !confirmed.ConfirmedByUser || confirmed.ConfirmedAt == nil {
		t.Fatalf("expected confirmed step with timestamp, got: %+v", confirmed)
	}

	// Persist conversation messages and model runs
	run, err := st.AddModelRun(session.ModelRun{
		SessionID:        sess.ID,
		Model:            "qwen3-vl:4b",
		Reason:           "user_question",
		DurationMs:       840,
		PromptTokens:     210,
		CompletionTokens: 95,
		Status:           "success",
	})
	if err != nil {
		t.Fatalf("add model run failed: %v", err)
	}

	_, err = st.AddMessage(sess.ID, "user", "¿En qué ranura coloco el primer módulo?", "", "frame-1")
	if err != nil {
		t.Fatalf("add user message failed: %v", err)
	}
	_, err = st.AddMessage(sess.ID, "assistant", "En la imagen se ven 4 ranuras DDR4; te sugiero usar DIMM A2 primero.", run.ID, "frame-1")
	if err != nil {
		t.Fatalf("add assistant message failed: %v", err)
	}

	msgs, err := st.ListMessages(sess.ID)
	if err != nil || len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d (err=%v)", len(msgs), err)
	}

	tel, err := st.ComputeTelemetry(sess.ID, false, session.FrameBufferStats{Capacity: 10})
	if err != nil {
		t.Fatalf("compute telemetry failed: %v", err)
	}
	if tel.VLMCallsTotal != 1 || tel.VLMCallsSuccess != 1 || tel.VLMAvgLatencyMs != 840 {
		t.Fatalf("unexpected telemetry: %+v", tel)
	}
}
