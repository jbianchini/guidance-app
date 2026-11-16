package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"guidelocal/backend/internal/api"
	"guidelocal/backend/internal/config"
	"guidelocal/backend/internal/mobile"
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

	var mobileServer *http.Server
	if listen := os.Getenv("GUIDELOCAL_MOBILE_LISTEN"); listen != "" {
		listener, err := net.Listen("tcp", listen)
		if err != nil {
			slog.Error("mobile listener", "error", err)
			os.Exit(1)
		}
		gateway, err := mobile.Open(filepath.Join(filepath.Dir(cfg.SQLitePath), "mobile"), os.Getenv("GUIDELOCAL_MOBILE_ORIGIN"))
		if err != nil {
			slog.Error("mobile identity", "error", err)
			os.Exit(1)
		}
		httpServer.Handler = gateway.Local(httpServer.Handler)
		mobileServer = &http.Server{Handler: gateway.Remote(srv.Handler()), TLSConfig: gateway.TLS, ReadHeaderTimeout: 10 * time.Second}
		go func() {
			if err := mobileServer.ServeTLS(listener, "", ""); err != nil && err != http.ErrServerClosed {
				slog.Error("mobile HTTPS server", "error", err)
			}
		}()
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
		if mobileServer != nil {
			_ = mobileServer.Shutdown(ctx)
		}
	}()

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("http server error", "error", err)
		os.Exit(1)
	}
}
