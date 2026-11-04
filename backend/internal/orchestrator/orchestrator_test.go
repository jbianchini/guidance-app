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

func TestOrchestratorEndToEndFlowAndHito2StaticDeduplication(t *testing.T) {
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
	if len(detail.CandidateCatalog) == 0 {
		t.Fatalf("expected non-empty candidate catalog for session")
	}

	sampleJPEG := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0xFF, 0xD9}
	frame, stats, err := orch.IngestFrame(context.Background(), sessID, sampleJPEG, time.Now().UTC())
	if err != nil {
		t.Fatalf("ingest frame failed: %v", err)
	}
	if frame.FrameID == "" || stats.CurrentFrames != 1 || stats.SceneChangesDetected != 1 || stats.PersistedToDisk {
		t.Fatalf("unexpected frame buffer stats after first frame: %+v", stats)
	}

	// Verify Hito 2 events were persisted (frame_observed, scene_changed, object_detected, semantic_match)
	eventsBefore, err := orch.ListEvents(sessID, 50, 0)
	if err != nil || len(eventsBefore) < 3 {
		t.Fatalf("expected perception events after initial scene change, got %d (err=%v)", len(eventsBefore), err)
	}

	// Send 5 identical static frames in a row: verify deduplication (no new events, 0 VLM calls!)
	for i := 0; i < 5; i++ {
		fStatic, stStatic, err := orch.IngestFrame(context.Background(), sessID, sampleJPEG, time.Now().UTC())
		if err != nil {
			t.Fatalf("ingest static frame %d failed: %v", i, err)
		}
		if fStatic.FrameID != frame.FrameID {
			t.Fatalf("expected static frame to return existing frame ID %s, got %s", frame.FrameID, fStatic.FrameID)
		}
		if stStatic.CurrentFrames != 1 {
			t.Fatalf("expected ring buffer to stay at 1 frame during static scene, got %d", stStatic.CurrentFrames)
		}
	}

	afterStaticDetail, _ := orch.GetSessionDetail(sessID)
	if afterStaticDetail.Telemetry.FrameBuffer.StaticFramesSkipped != 5 {
		t.Fatalf("expected 5 static frames skipped, got %d", afterStaticDetail.Telemetry.FrameBuffer.StaticFramesSkipped)
	}
	if afterStaticDetail.Telemetry.VLMCallsTotal != 0 {
		t.Fatalf("static scene must never trigger VLM calls, got %d", afterStaticDetail.Telemetry.VLMCallsTotal)
	}
	eventsAfterStatic, _ := orch.ListEvents(sessID, 50, 0)
	if len(eventsAfterStatic) != len(eventsBefore) {
		t.Fatalf("static scene must not emit repetitive perception events: before=%d after=%d", len(eventsBefore), len(eventsAfterStatic))
	}

	// Ask question on demand with frame in RAM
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
