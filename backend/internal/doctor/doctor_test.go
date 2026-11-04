package doctor

import (
	"context"
	"testing"
	"time"

	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/perception"
)

func TestDoctorRunWithMockOllama(t *testing.T) {
	ol := ollama.NewClient("http://127.0.0.1:11434", "qwen3-vl:4b", 2*time.Second, true)
	pc := perception.NewClient("http://127.0.0.1:8001", 500*time.Millisecond, false)

	rep := Run(context.Background(), true, ol, pc)
	if rep.Status != "ok" {
		t.Fatalf("expected status ok in mock mode, got %s", rep.Status)
	}
	if !rep.SQLiteOK || !rep.Ollama.Reachable || !rep.Ollama.ModelInstalled {
		t.Fatalf("unexpected doctor report: %+v", rep)
	}
}
