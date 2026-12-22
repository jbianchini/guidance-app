package doctor

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/perception"
)

// GPUInfo reports detected GPU hardware (NVIDIA on Windows/Linux or Apple Silicon/other fallback).
type GPUInfo struct {
	Detected      bool   `json:"detected"`
	Vendor        string `json:"vendor"`
	Name          string `json:"name"`
	VRAMTotal     string `json:"vram_total,omitempty"`
	VRAMFree      string `json:"vram_free,omitempty"`
	DriverVersion string `json:"driver_version,omitempty"`
	Notes         string `json:"notes,omitempty"`
}

// Report aggregates the full environment, hardware, and service readiness diagnostic (Milestone 0).
type Report struct {
	Status     string                    `json:"status"` // "ok", "degraded"
	Timestamp  time.Time                 `json:"timestamp"`
	OS         string                    `json:"os"`
	Arch       string                    `json:"arch"`
	NumCPU     int                       `json:"num_cpu"`
	GoVersion  string                    `json:"go_version"`
	GPU        GPUInfo                   `json:"gpu"`
	SQLiteOK   bool                      `json:"sqlite_ok"`
	Ollama     ollama.HealthStatus       `json:"ollama"`
	Perception perception.HealthResponse `json:"perception"`
}

// DetectGPU probes nvidia-smi first (target Windows RTX 2060 12GB rig) and falls back gracefully.
func DetectGPU() GPUInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 1. Try nvidia-smi (Windows / Linux NVIDIA GPUs)
	if path, err := exec.LookPath("nvidia-smi"); err == nil && path != "" {
		cmd := exec.CommandContext(ctx, path, "--query-gpu=name,memory.total,memory.free,driver_version", "--format=csv,noheader")
		if out, err := cmd.Output(); err == nil {
			line := strings.TrimSpace(string(out))
			if idx := strings.IndexByte(line, '\n'); idx >= 0 {
				line = strings.TrimSpace(line[:idx])
			}
			parts := strings.Split(line, ",")
			if len(parts) >= 4 {
				return GPUInfo{
					Detected:      true,
					Vendor:        "NVIDIA",
					Name:          strings.TrimSpace(parts[0]),
					VRAMTotal:     strings.TrimSpace(parts[1]),
					VRAMFree:      strings.TrimSpace(parts[2]),
					DriverVersion: strings.TrimSpace(parts[3]),
				}
			}
		}
	}

	// 2. Fallback on macOS (Apple Silicon Metal test client mentioned in SPEC.md section 3)
	if runtime.GOOS == "darwin" {
		cmd := exec.CommandContext(ctx, "sysctl", "-n", "machdep.cpu.brand_string")
		if out, err := cmd.Output(); err == nil {
			brand := strings.TrimSpace(string(out))
			if brand != "" {
				return GPUInfo{
					Detected: true,
					Vendor:   "Apple",
					Name:     brand + " (Metal / Unified Memory)",
					Notes:    "macOS detected (secondary development/client machine); nvidia-smi does not apply on macOS.",
				}
			}
		}
	}

	return GPUInfo{
		Detected: false,
		Vendor:   "unknown",
		Name:     "No NVIDIA GPU detected through nvidia-smi",
		Notes:    "On Windows with an RTX 2060, check that NVIDIA drivers are installed and nvidia-smi is on PATH.",
	}
}

// Run executes all Milestone 0 health and dependency checks.
func Run(ctx context.Context, sqliteOK bool, ollamaClient *ollama.Client, perceptionClient *perception.Client) Report {
	ollamaHealth := ollamaClient.CheckHealth(ctx)
	perceptionHealth := perceptionClient.CheckHealth(ctx)
	gpu := DetectGPU()

	status := "ok"
	if !sqliteOK || !ollamaHealth.Reachable || !ollamaHealth.ModelInstalled {
		status = "degraded"
	}

	return Report{
		Status:     status,
		Timestamp:  time.Now().UTC(),
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		NumCPU:     runtime.NumCPU(),
		GoVersion:  runtime.Version(),
		GPU:        gpu,
		SQLiteOK:   sqliteOK,
		Ollama:     ollamaHealth,
		Perception: perceptionHealth,
	}
}
