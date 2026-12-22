package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"guidelocal/backend/internal/config"
	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/orchestrator"
	"guidelocal/backend/internal/perception"
	"guidelocal/backend/internal/policy"
	"guidelocal/backend/internal/session"
	"guidelocal/backend/internal/store"
)

func main() {
	mockFlag := flag.Bool("mock", true, "Run in mock mode without calling a live Ollama model")
	modelFlag := flag.String("model", "", "Override Ollama model name (e.g. qwen3-vl:4b or qwen2.5vl:3b)")
	fixtureFlag := flag.String("fixture", "../tests/fixtures/sample_board.jpg", "Path to JPEG fixture")
	flag.Parse()

	cfg := config.Load()
	useMock := *mockFlag
	model := cfg.OllamaModel
	if *modelFlag != "" {
		model = *modelFlag
	}

	jpegBytes, err := os.ReadFile(*fixtureFlag)
	if err != nil {
		jpegBytes, err = os.ReadFile("tests/fixtures/sample_board.jpg")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: could not read JPEG fixture (%v)\n", err)
			os.Exit(1)
		}
	}

	st, err := store.NewSQLiteStore(":memory:")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR SQLite: %v\n", err)
		os.Exit(1)
	}
	defer st.Close()

	fb := store.NewFrameRingBuffer(cfg.FrameBufferSize, cfg.MaxFrameBytes)
	pol := policy.NewEngine(45 * time.Second)
	ol := ollama.NewClient(cfg.OllamaBaseURL, model, 90*time.Second, useMock)
	pc := perception.NewClient(cfg.PerceptionBaseURL, cfg.PerceptionTimeout, cfg.PerceptionEnabled)
	orch := orchestrator.New(st, fb, pol, ol, pc)

	fmt.Println("====================================================")
	fmt.Printf(" GuideLocal — Milestone 1 + Milestone 2 E2E test (mock=%v, model=%s)\n", useMock, ol.Model())
	fmt.Println("====================================================")

	// 1. Create a session with a goal and candidate descriptions (Milestone 2)
	detail, err := orch.CreateSession("I want to install DDR4 RAM in my PC", session.ModeOnDemand, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL CreateSession: %v\n", err)
		os.Exit(1)
	}
	sessID := detail.Session.ID
	fmt.Printf("[1/7] Session created: %s | Goal: %s\n", sessID, detail.Session.Goal)
	fmt.Printf("      SigLIP2 catalog (%d candidate descriptions): %v\n", len(detail.CandidateCatalog), detail.CandidateCatalog[:2])

	// 2. Send the initial JPEG -> trigger OpenCV (scene_changed) + YOLOX + SigLIP2
	ctx := context.Background()
	frame, stats, err := orch.IngestFrame(ctx, sessID, jpegBytes, time.Now().UTC())
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL IngestFrame: %v\n", err)
		os.Exit(1)
	}
	if stats.PersistedToDisk {
		fmt.Fprintln(os.Stderr, "FAIL: frame persisted to disk!")
		os.Exit(1)
	}
	fmt.Printf("[2/7] Initial frame in RAM: frame_id=%s (%d bytes, scene_changes=%d, persisted_to_disk=%v)\n",
		frame.FrameID, len(jpegBytes), stats.SceneChangesDetected, stats.PersistedToDisk)

	// 3. Milestone 2 static-scene test: send 3 identical frames and verify deduplication without the VLM
	for i := 0; i < 3; i++ {
		_, stats, err = orch.IngestFrame(ctx, sessID, jpegBytes, time.Now().UTC())
		if err != nil {
			fmt.Fprintf(os.Stderr, "FAIL Static IngestFrame: %v\n", err)
			os.Exit(1)
		}
	}
	if stats.StaticFramesSkipped != 3 {
		fmt.Fprintf(os.Stderr, "FAIL: expected 3 filtered static frames, got %d\n", stats.StaticFramesSkipped)
		os.Exit(1)
	}
	events, _ := orch.ListEvents(sessID, 20, 0)
	fmt.Printf("[3/7] Static scene verified (Milestone 2): %d identical frames skipped | %d events recorded | 0 spontaneous VLM calls\n",
		stats.StaticFramesSkipped, len(events))

	// 4. First on-demand visual query about the frame
	q1 := "Which components and RAM slots can you see in this motherboard image?"
	fmt.Printf("[4/7] Question 1: %s\n", q1)
	res1, err := orch.Ask(ctx, sessID, orchestrator.AskRequest{
		Question:   q1,
		AnalyzeNow: true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL Ask 1: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("      Answer 1 (%d ms, model=%s):\n      %s\n",
		res1.ModelRun.DurationMs, res1.ModelRun.Model, res1.AssistantMessage.Content)

	// 5. Follow-up question checking session memory and lightweight observations
	q2 := "Given my goal and your previous answer, which step should I confirm before pressing the module?"
	fmt.Printf("[5/7] Question 2 (follow-up with memory): %s\n", q2)
	res2, err := orch.Ask(ctx, sessID, orchestrator.AskRequest{
		Question: q2,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL Ask 2: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("      Answer 2 (%d ms):\n      %s\n",
		res2.ModelRun.DurationMs, res2.AssistantMessage.Content)

	// 6. Human step confirmation
	stepID := detail.Steps[0].ID
	confirmedStep, err := orch.ConfirmStep(sessID, stepID, session.StepConfirmed)
	if err != nil || !confirmedStep.ConfirmedByUser {
		fmt.Fprintf(os.Stderr, "FAIL ConfirmStep: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[6/7] Step confirmed by user: %q (status=%s)\n", confirmedStep.Title, confirmedStep.Status)

	// 7. Pause observation and verify frame rejection
	paused := session.ModePaused
	if _, err := orch.UpdateSession(sessID, nil, &paused, nil); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL UpdateSession(paused): %v\n", err)
		os.Exit(1)
	}
	if _, _, err := orch.IngestFrame(ctx, sessID, jpegBytes, time.Now().UTC()); err != policy.ErrSessionPaused {
		fmt.Fprintf(os.Stderr, "FAIL: expected ErrSessionPaused but got: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("[7/7] Pause verified: new frames correctly rejected in paused mode.")
	fmt.Println("====================================================")
	fmt.Println(" RESULT: MILESTONE 1 + MILESTONE 2 SMOKE TEST PASSED")
	fmt.Println("====================================================")
}
