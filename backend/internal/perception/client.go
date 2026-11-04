package perception

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type HealthResponse struct {
	Reachable bool                   `json:"reachable"`
	BaseURL   string                 `json:"base_url"`
	Enabled   bool                   `json:"enabled"`
	Status    string                 `json:"status,omitempty"`
	Milestone string                 `json:"milestone,omitempty"`
	Providers map[string]interface{} `json:"providers,omitempty"`
	Error     string                 `json:"error,omitempty"`
}

type FrameAnalysis struct {
	SessionID       string                   `json:"session_id"`
	FrameID         string                   `json:"frame_id"`
	SceneChanged    bool                     `json:"scene_changed"`
	ChangeScore     float64                  `json:"change_score"`
	QualityOK       bool                     `json:"quality_ok"`
	Detections      []map[string]interface{} `json:"detections"`
	SemanticMatches []map[string]interface{} `json:"semantic_matches"`
	ProviderMode    string                   `json:"provider_mode"`
	LatencyMs       float64                  `json:"latency_ms"`
}

type Client struct {
	baseURL    string
	enabled    bool
	httpClient *http.Client
}

func NewClient(baseURL string, timeout time.Duration, enabled bool) *Client {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8001"
	}
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		enabled: enabled,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) SetHTTPClient(hc *http.Client) {
	if hc != nil {
		c.httpClient = hc
	}
}

func (c *Client) CheckHealth(ctx context.Context) HealthResponse {
	res := HealthResponse{
		BaseURL: c.baseURL,
		Enabled: c.enabled,
	}
	if !c.enabled {
		res.Status = "disabled_by_config"
		return res
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		res.Error = fmt.Sprintf("Worker Python no disponible en %s (opcional en Hito 1)", c.baseURL)
		return res
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		res.Error = fmt.Sprintf("Worker Python respondió HTTP %d", resp.StatusCode)
		return res
	}

	var parsed struct {
		Status    string                 `json:"status"`
		Milestone string                 `json:"milestone"`
		Providers map[string]interface{} `json:"providers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		res.Error = err.Error()
		return res
	}

	res.Reachable = true
	res.Status = parsed.Status
	res.Milestone = parsed.Milestone
	res.Providers = parsed.Providers
	return res
}

func (c *Client) AnalyzeFrame(ctx context.Context, sessionID, frameID string, jpegData []byte) (FrameAnalysis, error) {
	if !c.enabled {
		return FrameAnalysis{
			SessionID:    sessionID,
			FrameID:      frameID,
			QualityOK:    true,
			ProviderMode: "disabled_hito1",
		}, nil
	}

	payload := map[string]interface{}{
		"session_id":   sessionID,
		"frame_id":     frameID,
		"image_base64": base64.StdEncoding.EncodeToString(jpegData),
	}
	raw, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/analyze/frame", bytes.NewReader(raw))
	if err != nil {
		return FrameAnalysis{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return FrameAnalysis{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return FrameAnalysis{}, fmt.Errorf("worker returned status %d", resp.StatusCode)
	}
	var out FrameAnalysis
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return FrameAnalysis{}, err
	}
	return out, nil
}
