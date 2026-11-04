package orchestrator

import (
	"context"
	"testing"
	"time"

	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/perception"
	"guidelocal/backend/internal/policy"
	"guidelocal/backend/internal/session"
	"guidelocal/backend/internal/store"
)

func TestOrchestratorEndToEndFlowInMockMode(t *testing.T) {
	st, err := store.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("sqlite init failed: %v", err)
	}
	defer st.Close()

	fb := store.NewFrameRingBuffer(5, 1024*1024)
	pol := policy.NewEngine(45 * time.Second)
	ol := ollama.NewClient("http://127.0.0.1:11434", "qwen3-vl:4b", 5*time.Second, true)
	pc := perception.NewClient("http://127.0.0.1:8001", 500*time.Millisecond, false)

	orch := New(st, fb, pol, ol, pc)

	detail, err := orch.CreateSession("Instalar un SSD M.2 en mi PC", session.ModeOnDemand, nil)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}
	sessID := detail.Session.ID

	sampleJPEG := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0xFF, 0xD9}
	frame, stats, err := orch.IngestFrame(context.Background(), sessID, sampleJPEG, time.Now().UTC())
	if err != nil {
		t.Fatalf("ingest frame failed: %v", err)
	}
	if frame.FrameID == "" || stats.CurrentFrames != 1 || stats.PersistedToDisk {
		t.Fatalf("unexpected frame buffer stats: %+v", stats)
	}

	// Ask question with frame in RAM
	resp, err := orch.Ask(context.Background(), sessID, AskRequest{
		Question: "¿Este conector M.2 es el adecuado?",
	})
	if err != nil {
		t.Fatalf("ask failed: %v", err)
	}
	if resp.FrameID != frame.FrameID {
		t.Fatalf("expected frame_id %s, got %s", frame.FrameID, resp.FrameID)
	}
	if resp.SuggestedStep == nil || resp.SuggestedStep.Status != session.StepPending {
		t.Fatalf("expected pending suggested step, got %+v", resp.SuggestedStep)
	}

	// Pause session and verify new frames are rejected
	pausedMode := session.ModePaused
	if _, err := orch.UpdateSession(sessID, nil, &pausedMode, nil); err != nil {
		t.Fatalf("pause session failed: %v", err)
	}
	if _, _, err := orch.IngestFrame(context.Background(), sessID, sampleJPEG, time.Now().UTC()); err != policy.ErrSessionPaused {
		t.Fatalf("expected ErrSessionPaused when ingesting frame in paused mode, got %v", err)
	}
}
