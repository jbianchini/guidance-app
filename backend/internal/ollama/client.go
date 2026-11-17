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
		status.Error = fmt.Sprintf("No se pudo conectar con Ollama en %s (%v). Verificá que 'ollama serve' esté corriendo.", c.baseURL, err)
		return status
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		status.Error = fmt.Sprintf("Ollama respondió HTTP %d en /api/tags", resp.StatusCode)
		return status
	}

	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		status.Error = fmt.Sprintf("Respuesta inválida de Ollama: %v", err)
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
	return strings.TrimSpace(`Sos un asistente visual en vivo que mira la cámara del usuario y conversa en español de forma natural, útil y directa.
Reglas:
1. Mirá con atención la imagen adjunta en el último mensaje y respondé directamente lo que el usuario pregunta sobre lo que se ve.
2. Nunca digas que la cámara está apagada ni pidas que activen la cámara: la imagen ya viene adjunta en la consulta.
3. No inventes objetos que no estén en la imagen. Si algo se ve borroso o muy lejos, pedí que lo acerquen un poco a la cámara.
4. Respondé a la pregunta más reciente. Usá los turnos anteriores para entender referencias como «eso» o «la remera de quién». Las respuestas anteriores del asistente pueden contener errores y no son evidencia visual.
5. Si el usuario te corrige o dice que no entiende, reconsiderá la interpretación anterior. Aclará a qué te referías y, si la imagen o el contexto no alcanzan, hacé una pregunta concreta. Evitá repetir la respuesta anterior o dar una negativa genérica.
6. Para indicar un lado del cuerpo, distinguí la izquierda o derecha de la persona de la izquierda o derecha de la imagen. Decí explícitamente qué perspectiva usás. Si no podés determinar el lado con certeza, pedí confirmación.
7. Respondé en una o dos frases cortas, salvo que el usuario pida más detalle. Si corresponde avanzar, indicá una sola acción concreta. Evitá describir el fondo o cerrar con una pregunta genérica.`)
}

// BuildUserPrompt constructs the current turn's user message.
func BuildUserPrompt(q VisualQuery) string {
	var b strings.Builder

	goal := strings.TrimSpace(q.SessionGoal)
	if goal != "" && goal != "Sesión de asistencia visual general" && goal != "Asistencia visual en vivo" {
		b.WriteString(fmt.Sprintf("[Contexto: el objetivo del usuario es «%s»]\n", goal))
	}

	if len(q.CurrentSteps) > 0 {
		b.WriteString("[Pasos actuales: " + strings.Join(q.CurrentSteps, "; ") + "]\n")
	}

	question := strings.TrimSpace(q.Question)
	if question == "" {
		question = "¿Qué ves en esta imagen de la cámara?"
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
		systemPrompt = "Sos GuideLocal. Respondé en español en una o dos frases breves, salvo que te pidan más detalle. Usá el contexto de la conversación. Esta consulta es de texto y no tiene una imagen actual. Si necesitás ver algo para responder, pedí que activen la cámara y reenvíen la pregunta. No describas imágenes como si las estuvieras viendo."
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
		return VisualResponse{}, fmt.Errorf("error conectando con Ollama (%s): %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		errText := strings.TrimSpace(string(bodyBytes))
		if strings.Contains(strings.ToLower(errText), "not found") {
			return VisualResponse{}, fmt.Errorf(
				"el modelo '%s' no está instalado en Ollama (%s). Ejecutá 'ollama pull %s' o iniciá con un modelo ya instalado (ej: OLLAMA_MODEL=qwen2.5vl:3b ./scripts/dev.sh)",
				c.model, errText, c.model,
			)
		}
		return VisualResponse{}, fmt.Errorf("Ollama devolvió HTTP %d: %s", resp.StatusCode, errText)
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
		return VisualResponse{}, fmt.Errorf("error decodificando respuesta de Ollama: %w", err)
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
			"Veo la captura actual (%d bytes) asociada a «%s». El área principal está visible; verificá la alineación antes de continuar y confirmá el paso cuando estés listo.",
			len(q.ImageJPEG), q.SessionGoal,
		)
		suggestedStep = "Verificar orientación del componente y confirmar alineación"
	} else {
		answer = "Todavía no recibí una imagen de la cámara. Activá la webcam o subí un archivo JPEG para que pueda ver lo que estás haciendo."
		suggestedStep = "Iniciar la webcam o subir una imagen de referencia"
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
		strings.Contains(lower, "borros") {
		uncertain = true
	}
	return cleanAnswer, suggestedStep, uncertain
}
