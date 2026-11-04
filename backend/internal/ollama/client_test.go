package ollama

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestMockClientAndOperationalPrompt(t *testing.T) {
	client := NewClient("http://127.0.0.1:11434", "qwen3-vl:4b", 5*time.Second, true)

	health := client.CheckHealth(context.Background())
	if !health.Reachable || !health.ModelInstalled || !health.MockMode {
		t.Fatalf("unexpected mock health status: %+v", health)
	}

	q := VisualQuery{
		SessionGoal:   "Quiero instalar una RAM DDR4",
		CurrentSteps:  []string{"[pending] Identificar ranuras DIMM A2 y B2"},
		RecentHistory: []string{"user: Hola, estoy frente a la placa"},
		Question:      "¿Qué ves en la placa?",
		ImageJPEG:     []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0xFF, 0xD9},
		Reason:        "user_question",
	}

	prompt := BuildUserPrompt(q)
	if !strings.Contains(prompt, "Quiero instalar una RAM DDR4") || !strings.Contains(prompt, "¿Qué ves en la placa?") {
		t.Fatalf("operational prompt missing goal or question: %s", prompt)
	}

	resp, err := client.Analyze(context.Background(), q)
	if err != nil {
		t.Fatalf("mock analyze failed: %v", err)
	}
	if !strings.Contains(resp.Answer, "Evidencia observada") || resp.SuggestedStep == "" {
		t.Fatalf("unexpected mock response: %+v", resp)
	}
}

func TestParseModelOutputExtractsSuggestedStepAndUncertainty(t *testing.T) {
	raw := "Evidencia observada: Los conectores se ven muy pequeños.\nTe pido un acercamiento o otra toma.\nPASO_SUGERIDO: Tomar foto de cerca del conector ATX"
	ans, step, uncertain := parseModelOutput(raw)
	if step != "Tomar foto de cerca del conector ATX" {
		t.Fatalf("expected suggested step, got %q", step)
	}
	if !uncertain {
		t.Fatalf("expected visual uncertainty to be detected")
	}
	if strings.Contains(ans, "PASO_SUGERIDO") {
		t.Fatalf("expected PASO_SUGERIDO line stripped from clean answer: %q", ans)
	}
}
