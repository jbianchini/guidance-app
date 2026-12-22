package ollama

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HistoryTurn represents a single clean prior turn in the conversation.
type HistoryTurn struct {
	Role    string
	Content string
}

// VisualQuery encapsulates the compact operational memory sent to the local VLM.
type VisualQuery struct {
	TextOnly          bool
	SessionGoal       string
	CurrentSteps      []string
	RecentHistory     []string
	HistoryTurns      []HistoryTurn
	Question          string
	ImageJPEG         []byte
	PreviousImageJPEG []byte
	EarlierJPEGs      [][]byte
	Reason            string
}

// VisualResponse holds the parsed response from Ollama (or Mock).
type VisualResponse struct {
	Answer           string
	SuggestedStep    string
	VisualUncertain  bool
	Model            string
	DurationMs       int64
	PromptTokens     int
	CompletionTokens int
}

// HealthStatus describes local Ollama availability and installed models.
type HealthStatus struct {
	Reachable          bool     `json:"reachable"`
	BaseURL            string   `json:"base_url"`
	ConfiguredModel    string   `json:"configured_model"`
	ModelInstalled     bool     `json:"model_installed"`
	MockMode           bool     `json:"mock_mode"`
	InstalledModels    []string `json:"installed_models"`
	VisionModelsFound  []string `json:"vision_models_found"`
	InstallCommandHint string   `json:"install_command_hint,omitempty"`
	Error              string   `json:"error,omitempty"`
}

// Client communicates with the local Ollama HTTP API (or runs in deterministic mock mode).
type Client struct {
	baseURL    string
	model      string
	mock       bool
	httpClient *http.Client
}

func NewClient(baseURL, model string, timeout time.Duration, mock bool) *Client {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	if model == "" {
		model = "qwen3-vl:4b"
	}
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		mock:    mock,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) Model() string {
	if c.mock {
		return c.model + " (mock)"
	}
	return c.model
}

func (c *Client) IsMock() bool {
	return c.mock
}

// CheckHealth queries GET /api/tags on local Ollama and verifies whether the configured VLM is installed.
func (c *Client) CheckHealth(ctx context.Context) HealthStatus {
	status := HealthStatus{
		BaseURL:            c.baseURL,
		ConfiguredModel:    c.model,
		MockMode:           c.mock,
		InstalledModels:    []string{},
		VisionModelsFound:  []string{},
		InstallCommandHint: fmt.Sprintf("ollama pull %s", c.model),
	}

	if c.mock {
		status.Reachable = true
		status.ModelInstalled = true
		status.InstalledModels = []string{c.model + " (mock)"}
		status.VisionModelsFound = []string{c.model + " (mock)"}
		status.InstallCommandHint = ""
		return status
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/tags", nil)
	if err != nil {
		status.Error = err.Error()
		return status
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		status.Error = fmt.Sprintf("Could not connect to Ollama at %s (%v). Check that 'ollama serve' is running.", c.baseURL, err)
		return status
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		status.Error = fmt.Sprintf("Ollama returned HTTP %d at /api/tags", resp.StatusCode)
		return status
	}

	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		status.Error = fmt.Sprintf("Invalid Ollama response: %v", err)
		return status
	}

	status.Reachable = true
	targetLower := strings.ToLower(c.model)
	for _, m := range payload.Models {
		status.InstalledModels = append(status.InstalledModels, m.Name)
		nameLower := strings.ToLower(m.Name)
		if nameLower == targetLower || strings.HasPrefix(nameLower, targetLower+":") {
			status.ModelInstalled = true
		}
		if strings.Contains(nameLower, "vl") || strings.Contains(nameLower, "vision") || strings.Contains(nameLower, "moondream") || strings.Contains(nameLower, "llava") {
			status.VisionModelsFound = append(status.VisionModelsFound, m.Name)
		}
	}

	if status.ModelInstalled {
		status.InstallCommandHint = ""
	}
	return status
}

// BuildSystemPrompt constructs clear, natural instructions so VLMs describe what they see accurately.
func BuildSystemPrompt() string {
	return strings.TrimSpace(`You are a live visual assistant looking at the user's camera and speaking natural, helpful, direct Spanish.
Rules:
1. Carefully inspect the image attached to the latest message and directly answer the user's question about what is visible.
2. Never say the camera is off or ask the user to enable it: the current query already includes an image.
3. Do not invent objects that are absent. If a detail is blurry or distant, ask for a closer view.
4. Answer the latest question. Use previous turns to resolve references such as "that" or "whose shirt". Earlier assistant answers can be wrong and are not visual evidence.
5. If the user corrects you or is confused, reconsider your interpretation. Clarify what you meant and ask one specific question if the image or context is insufficient. Avoid repeating a previous answer or a generic refusal.
6. Distinguish the person's left/right from image left/right. State the perspective explicitly; ask for confirmation if uncertain.
7. Use one or two short sentences unless more detail is requested. When advancing, give one concrete action. Avoid background descriptions and generic closing questions.`)
}

// BuildUserPrompt constructs the current turn's user message.
func BuildUserPrompt(q VisualQuery) string {
	var b strings.Builder

	goal := strings.TrimSpace(q.SessionGoal)
	if goal != "" && goal != "Sesión de asistencia visual general" && goal != "Asistencia visual en vivo" {
		b.WriteString(fmt.Sprintf("[Context: the user's goal is «%s»]\n", goal))
	}

	if len(q.CurrentSteps) > 0 {
		b.WriteString("[Current steps: " + strings.Join(q.CurrentSteps, "; ") + "]\n")
	}

	question := strings.TrimSpace(q.Question)
	if question == "" {
		question = "What do you see in this camera image?"
	}
	b.WriteString(question)
	return b.String()
}

// Analyze performs multimodal reasoning via Ollama (or Mock).
func (c *Client) Analyze(ctx context.Context, q VisualQuery) (VisualResponse, error) {
	start := time.Now()
	if c.mock {
		return c.mockAnalyze(q, start), nil
	}

	type chatMessage struct {
		Role    string   `json:"role"`
		Content string   `json:"content"`
		Images  []string `json:"images,omitempty"`
	}

	systemPrompt := BuildSystemPrompt()
	if q.TextOnly {
		systemPrompt = "You are GuideLocal. Reply in Spanish in one or two short sentences unless more detail is requested. Use conversation context. This is a text-only query without a current image. If you need visual evidence, ask the user to enable the camera and resend the question. Do not describe images as if you can currently see them."
	}
	messages := []chatMessage{
		{Role: "system", Content: systemPrompt},
	}

	// Include clean multi-turn history (skipping any stale refusal turns)
	for _, turn := range q.HistoryTurns {
		lower := strings.ToLower(turn.Content)
		if strings.Contains(lower, "actives la cámara") || strings.Contains(lower, "no veo nada en la imagen") {
			continue
		}
		if turn.Role == "user" || turn.Role == "assistant" {
			messages = append(messages, chatMessage{
				Role:    turn.Role,
				Content: turn.Content,
			})
		}
	}

	userMsg := chatMessage{
		Role:    "user",
		Content: BuildUserPrompt(q),
	}
	if len(q.ImageJPEG) > 0 {
		for _, image := range q.EarlierJPEGs {
			userMsg.Images = append(userMsg.Images, base64.StdEncoding.EncodeToString(image))
		}
		if len(q.PreviousImageJPEG) > 0 {
			userMsg.Images = append(userMsg.Images, base64.StdEncoding.EncodeToString(q.PreviousImageJPEG))
		}
		userMsg.Images = append(userMsg.Images, base64.StdEncoding.EncodeToString(q.ImageJPEG))
	}
	messages = append(messages, userMsg)

	options := map[string]interface{}{"temperature": 0.3}
	if len(q.EarlierJPEGs) > 1 {
		options["num_ctx"] = 8192
	}

	reqBody := map[string]interface{}{
		"model":    c.model,
		"messages": messages,
		"stream":   false,
		"options":  options,
	}

	rawReq, err := json.Marshal(reqBody)
	if err != nil {
		return VisualResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(rawReq))
	if err != nil {
		return VisualResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return VisualResponse{}, fmt.Errorf("error connecting to Ollama (%s): %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		errText := strings.TrimSpace(string(bodyBytes))
		if strings.Contains(strings.ToLower(errText), "not found") {
			return VisualResponse{}, fmt.Errorf(
				"model '%s' is not installed in Ollama (%s). Run 'ollama pull %s' or start with an installed model (e.g. OLLAMA_MODEL=qwen2.5vl:3b ./scripts/dev.sh)",
				c.model, errText, c.model,
			)
		}
		return VisualResponse{}, fmt.Errorf("Ollama returned HTTP %d: %s", resp.StatusCode, errText)
	}

	var parsed struct {
		Model   string `json:"model"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		PromptEvalCount int `json:"prompt_eval_count"`
		EvalCount       int `json:"eval_count"`
	}
	if err := json.Unmarshal(bodyBytes, &parsed); err != nil {
		return VisualResponse{}, fmt.Errorf("error decoding Ollama response: %w", err)
	}

	cleanAnswer, suggestedStep, uncertain := parseModelOutput(parsed.Message.Content)
	return VisualResponse{
		Answer:           cleanAnswer,
		SuggestedStep:    suggestedStep,
		VisualUncertain:  uncertain,
		Model:            parsed.Model,
		DurationMs:       time.Since(start).Milliseconds(),
		PromptTokens:     parsed.PromptEvalCount,
		CompletionTokens: parsed.EvalCount,
	}, nil
}

func (c *Client) mockAnalyze(q VisualQuery, start time.Time) VisualResponse {
	hasImage := len(q.ImageJPEG) > 0
	var answer string
	var suggestedStep string
	uncertain := false

	if hasImage {
		answer = fmt.Sprintf(
			"I see the current frame (%d bytes) for «%s». The main area is visible; check alignment before continuing and confirm the step when ready.",
			len(q.ImageJPEG), q.SessionGoal,
		)
		suggestedStep = "Check component orientation and confirm alignment"
	} else {
		answer = "No camera image has arrived yet. Start the webcam or upload a JPEG so I can see what you are doing."
		suggestedStep = "Start the webcam or upload a reference image"
		uncertain = true
	}

	return VisualResponse{
		Answer:           answer,
		SuggestedStep:    suggestedStep,
		VisualUncertain:  uncertain,
		Model:            c.model + " (mock)",
		DurationMs:       time.Since(start).Milliseconds() + 12,
		PromptTokens:     120,
		CompletionTokens: 64,
	}
}

// Legacy Spanish output markers and uncertainty phrases remain accepted.
func parseModelOutput(raw string) (cleanAnswer string, suggestedStep string, uncertain bool) {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	var kept []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(trimmed), "PASO_SUGERIDO:") {
			step := strings.TrimSpace(trimmed[len("PASO_SUGERIDO:"):])
			step = strings.Trim(step, "-* \"'")
			if step != "" {
				suggestedStep = step
			}
			continue
		}
		kept = append(kept, line)
	}
	cleanAnswer = strings.TrimSpace(strings.Join(kept, "\n"))
	lower := strings.ToLower(cleanAnswer)
	if strings.Contains(lower, "acercamiento") ||
		strings.Contains(lower, "acercar") ||
		strings.Contains(lower, "otra toma") ||
		strings.Contains(lower, "no se distingue") ||
		strings.Contains(lower, "borros") ||
		strings.Contains(lower, "closer view") ||
		strings.Contains(lower, "close-up") ||
		strings.Contains(lower, "another shot") ||
		strings.Contains(lower, "cannot distinguish") ||
		strings.Contains(lower, "blurry") {
		uncertain = true
	}
	return cleanAnswer, suggestedStep, uncertain
}
