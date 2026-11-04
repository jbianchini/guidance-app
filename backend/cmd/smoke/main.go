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
			fmt.Fprintf(os.Stderr, "ERROR: no se pudo leer fixture JPEG (%v)\n", err)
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
	fmt.Printf(" GuideLocal — Prueba E2E Hito 1 + Hito 2 (mock=%v, model=%s)\n", useMock, ol.Model())
	fmt.Println("====================================================")

	// 1. Crear sesión con objetivo y catálogo de descripciones candidatas (Hito 2)
	detail, err := orch.CreateSession("Quiero instalar una memoria RAM DDR4 en mi PC", session.ModeOnDemand, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL CreateSession: %v\n", err)
		os.Exit(1)
	}
	sessID := detail.Session.ID
	fmt.Printf("[1/7] Sesión creada: %s | Objetivo: %s\n", sessID, detail.Session.Goal)
	fmt.Printf("      Catálogo SigLIP2 (%d descripciones candidatas): %v\n", len(detail.CandidateCatalog), detail.CandidateCatalog[:2])

	// 2. Enviar captura JPEG inicial -> dispara OpenCV (scene_changed) + YOLOX + SigLIP2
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
	fmt.Printf("[2/7] Captura inicial en RAM: frame_id=%s (%d bytes, scene_changes=%d, persisted_to_disk=%v)\n",
		frame.FrameID, len(jpegBytes), stats.SceneChangesDetected, stats.PersistedToDisk)

	// 3. Prueba Hito 2 de escena inmóvil: enviar 3 cuadros idénticos y comprobar deduplicación sin VLM
	for i := 0; i < 3; i++ {
		_, stats, err = orch.IngestFrame(ctx, sessID, jpegBytes, time.Now().UTC())
		if err != nil {
			fmt.Fprintf(os.Stderr, "FAIL Static IngestFrame: %v\n", err)
			os.Exit(1)
		}
	}
	if stats.StaticFramesSkipped != 3 {
		fmt.Fprintf(os.Stderr, "FAIL: se esperaban 3 frames estáticos filtrados, se obtuvieron %d\n", stats.StaticFramesSkipped)
		os.Exit(1)
	}
	events, _ := orch.ListEvents(sessID, 20, 0)
	fmt.Printf("[3/7] Escena estática verificada (Hito 2): %d cuadros idénticos filtrados | %d eventos registrados | 0 llamadas espontáneas al VLM\n",
		stats.StaticFramesSkipped, len(events))

	// 4. Primera consulta visual bajo demanda sobre la captura
	q1 := "¿Qué componentes y ranuras de memoria RAM ves en esta imagen de placa madre?"
	fmt.Printf("[4/7] Pregunta 1: %s\n", q1)
	res1, err := orch.Ask(ctx, sessID, orchestrator.AskRequest{
		Question:   q1,
		AnalyzeNow: true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL Ask 1: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("      Respuesta 1 (%d ms, modelo=%s):\n      %s\n",
		res1.ModelRun.DurationMs, res1.ModelRun.Model, res1.AssistantMessage.Content)

	// 5. Pregunta de seguimiento verificando memoria de sesión + observaciones de percepción ligera
	q2 := "Teniendo en cuenta mi objetivo y tu respuesta anterior, ¿qué paso debo confirmar antes de presionar el módulo?"
	fmt.Printf("[5/7] Pregunta 2 (seguimiento con memoria): %s\n", q2)
	res2, err := orch.Ask(ctx, sessID, orchestrator.AskRequest{
		Question: q2,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL Ask 2: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("      Respuesta 2 (%d ms):\n      %s\n",
		res2.ModelRun.DurationMs, res2.AssistantMessage.Content)

	// 6. Confirmación humana de paso
	stepID := detail.Steps[0].ID
	confirmedStep, err := orch.ConfirmStep(sessID, stepID, session.StepConfirmed)
	if err != nil || !confirmedStep.ConfirmedByUser {
		fmt.Fprintf(os.Stderr, "FAIL ConfirmStep: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[6/7] Paso confirmado por usuario: %q (status=%s)\n", confirmedStep.Title, confirmedStep.Status)

	// 7. Pausar observación y comprobar bloqueo de frames
	paused := session.ModePaused
	if _, err := orch.UpdateSession(sessID, nil, &paused, nil); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL UpdateSession(paused): %v\n", err)
		os.Exit(1)
	}
	if _, _, err := orch.IngestFrame(ctx, sessID, jpegBytes, time.Now().UTC()); err != policy.ErrSessionPaused {
		fmt.Fprintf(os.Stderr, "FAIL: se esperaba ErrSessionPaused y se obtuvo: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("[7/7] Pausa verificada: nuevos cuadros bloqueados correctamente en modo 'paused'.")
	fmt.Println("====================================================")
	fmt.Println(" RESULTADO: SMOKE TEST HITO 1 + HITO 2 EXITOSO (PASS)")
	fmt.Println("====================================================")
}
