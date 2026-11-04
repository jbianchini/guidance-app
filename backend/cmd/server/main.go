package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"guidelocal/backend/internal/api"
	"guidelocal/backend/internal/config"
	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/orchestrator"
	"guidelocal/backend/internal/perception"
	"guidelocal/backend/internal/policy"
	"guidelocal/backend/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()

	st, err := store.NewSQLiteStore(cfg.SQLitePath)
	if err != nil {
		slog.Error("failed to initialize sqlite store", "path", cfg.SQLitePath, "error", err)
		os.Exit(1)
	}
	defer st.Close()

	fb := store.NewFrameRingBuffer(cfg.FrameBufferSize, cfg.MaxFrameBytes)
	pol := policy.NewEngine(time.Duration(cfg.ProactiveCooldownSeconds) * time.Second)
	ol := ollama.NewClient(cfg.OllamaBaseURL, cfg.OllamaModel, cfg.OllamaTimeout, cfg.OllamaMock)
	pc := perception.NewClient(cfg.PerceptionBaseURL, cfg.PerceptionTimeout, cfg.PerceptionEnabled)

	orch := orchestrator.New(st, fb, pol, ol, pc)
	srv := api.NewServer(cfg, st, orch, ol, pc)

	addr := fmt.Sprintf("%s:%d", cfg.BackendHost, cfg.BackendPort)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	slog.Info("starting GuideLocal backend server",
		"addr", "http://"+addr,
		"sqlite_path", cfg.SQLitePath,
		"ollama_url", cfg.OllamaBaseURL,
		"ollama_model", cfg.OllamaModel,
		"ollama_mock", cfg.OllamaMock,
		"frame_buffer_ram_only", true,
	)

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		slog.Info("shutting down GuideLocal backend server")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}()

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("http server error", "error", err)
		os.Exit(1)
	}
}
