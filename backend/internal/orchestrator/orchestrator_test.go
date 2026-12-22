package orchestrator

import (
	"context"
	"net/http"
	"net/http/httptest"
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

	detail, err := orch.CreateSession("Install an M.2 SSD in my PC", session.ModeOnDemand, nil)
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

	// Verify Milestone 2 events were persisted (frame_observed, scene_changed, object_detected, semantic_match)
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
		Question: "Is this the right M.2 connector?",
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

func TestFramesContinueDuringProactiveInference(t *testing.T) {
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":{"content":"SIN_AVISO"},"done":true}`))
	}))
	defer model.Close()
	st, err := store.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pol := policy.NewEngine(time.Second)
	orch := New(st, store.NewFrameRingBuffer(5, 1024*1024), pol,
		ollama.NewClient(model.URL, "test", 5*time.Second, false),
		perception.NewClient("", time.Millisecond, false))
	detail, err := orch.CreateSession("Avisame cuando se abra", session.ModeAssisted, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := detail.Session.ID
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		close(release)
		<-finished
		deadline := time.Now().Add(5 * time.Second)
		for pol.IsVLMActive(id) && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
	}()
	go func() {
		defer close(finished)
		orch.guideProactively(ctx, id, nil, nil, store.MemoryFrame{SessionID: id, Data: jpeg})
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("Ollama did not receive the request")
	}
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("frame request waited for Ollama")
	}
	cancel()
	if _, _, err := orch.IngestFrame(context.Background(), id, jpeg, time.Now()); err != nil {
		t.Fatalf("cannot ingest while Ollama is running: %v", err)
	}
	if !pol.IsVLMActive(id) {
		t.Fatal("inference stopped before the model responded")
	}
}
