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
		SessionGoal:   "I want to install DDR4 RAM",
		CurrentSteps:  []string{"[pending] Identify DIMM slots A2 and B2"},
		RecentHistory: []string{"user: Hello, I am in front of the board"},
		Question:      "What do you see on the board?",
		ImageJPEG:     []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0xFF, 0xD9},
		Reason:        "user_question",
	}

	prompt := BuildUserPrompt(q)
	if !strings.Contains(prompt, "I want to install DDR4 RAM") || !strings.Contains(prompt, "What do you see on the board?") {
		t.Fatalf("operational prompt missing goal or question: %s", prompt)
	}

	resp, err := client.Analyze(context.Background(), q)
	if err != nil {
		t.Fatalf("mock analyze failed: %v", err)
	}
	if !strings.Contains(resp.Answer, "I want to install DDR4 RAM") || resp.SuggestedStep == "" {
		t.Fatalf("unexpected mock response: %+v", resp)
	}
}

func TestParseModelOutputExtractsSuggestedStepAndUncertainty(t *testing.T) {
	raw := "The connectors look very small.\nPlease show a closer view or another shot.\nPASO_SUGERIDO: Take a close-up photo of the ATX connector"
	ans, step, uncertain := parseModelOutput(raw)
	if step != "Take a close-up photo of the ATX connector" {
		t.Fatalf("expected suggested step, got %q", step)
	}
	if !uncertain {
		t.Fatalf("expected visual uncertainty to be detected")
	}
	if strings.Contains(ans, "PASO_SUGERIDO") {
		t.Fatalf("expected PASO_SUGERIDO line stripped from clean answer: %q", ans)
	}
}

// Spanish content is intentional: replies and old model markers remain compatible.
func TestLegacySpanishOutputRemainsSupported(t *testing.T) {
	answer, step, uncertain := parseModelOutput("No se distingue el conector.\nPASO_SUGERIDO: Acercar la cámara")
	if answer != "No se distingue el conector." || step != "Acercar la cámara" || !uncertain {
		t.Fatalf("legacy Spanish output changed: answer=%q step=%q uncertain=%v", answer, step, uncertain)
	}
}
