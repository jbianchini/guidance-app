package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"guidelocal/backend/internal/config"
	"guidelocal/backend/internal/doctor"
	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/perception"
	"guidelocal/backend/internal/store"
)

func main() {
	jsonFlag := flag.Bool("json", false, "Output diagnostic report as JSON")
	flag.Parse()

	cfg := config.Load()

	sqliteOK := false
	if st, err := store.NewSQLiteStore(cfg.SQLitePath); err == nil {
		if st.Ping() == nil {
			sqliteOK = true
		}
		_ = st.Close()
	}

	ol := ollama.NewClient(cfg.OllamaBaseURL, cfg.OllamaModel, 5*time.Second, cfg.OllamaMock)
	pc := perception.NewClient(cfg.PerceptionBaseURL, 2*time.Second, cfg.PerceptionEnabled)

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	rep := doctor.Run(ctx, sqliteOK, ol, pc)

	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
		return
	}

	fmt.Println("====================================================")
	fmt.Println(" GuideLocal — Environment and Dependency Diagnostics (Milestone 0)")
	fmt.Println("====================================================")
	fmt.Printf("Overall status : %s\n", rep.Status)
	fmt.Printf("System / Arch : %s / %s (%d CPUs, %s)\n", rep.OS, rep.Arch, rep.NumCPU, rep.GoVersion)
	fmt.Printf("GPU detected  : %v (%s — %s)\n", rep.GPU.Detected, rep.GPU.Vendor, rep.GPU.Name)
	if rep.GPU.VRAMTotal != "" {
		fmt.Printf("VRAM Total/Free: %s / %s (Driver: %s)\n", rep.GPU.VRAMTotal, rep.GPU.VRAMFree, rep.GPU.DriverVersion)
	}
	if rep.GPU.Notes != "" {
		fmt.Printf("GPU note       : %s\n", rep.GPU.Notes)
	}
	fmt.Printf("Local SQLite   : ok=%v (%s)\n", rep.SQLiteOK, cfg.SQLitePath)
	fmt.Printf("Local Ollama   : reachable=%v url=%s mock=%v\n", rep.Ollama.Reachable, rep.Ollama.BaseURL, rep.Ollama.MockMode)
	fmt.Printf("VLM model     : %s (installed=%v)\n", rep.Ollama.ConfiguredModel, rep.Ollama.ModelInstalled)
	if len(rep.Ollama.VisionModelsFound) > 0 {
		fmt.Printf("Vision models : %v\n", rep.Ollama.VisionModelsFound)
	}
	if rep.Ollama.InstallCommandHint != "" {
		fmt.Printf("Suggested action: run '%s' to download the target VLM.\n", rep.Ollama.InstallCommandHint)
	}
	if rep.Ollama.Error != "" {
		fmt.Printf("Ollama warning   : %s\n", rep.Ollama.Error)
	}
	fmt.Printf("Worker Python  : reachable=%v url=%s status=%s\n", rep.Perception.Reachable, rep.Perception.BaseURL, rep.Perception.Status)
	if rep.Perception.Error != "" {
		fmt.Printf("Worker note    : %s\n", rep.Perception.Error)
	}
	fmt.Println("====================================================")
}
