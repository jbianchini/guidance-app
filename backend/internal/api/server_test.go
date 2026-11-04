package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"guidelocal/backend/internal/config"
	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/orchestrator"
	"guidelocal/backend/internal/perception"
	"guidelocal/backend/internal/policy"
	"guidelocal/backend/internal/session"
	"guidelocal/backend/internal/store"
)

func setupTestHandler(t *testing.T) http.Handler {
	t.Helper()
	cfg := config.Config{
		BackendHost:     "127.0.0.1",
		BackendPort:     8080,
		SQLitePath:      ":memory:",
		FrameBufferSize: 5,
		MaxFrameBytes:   1024 * 1024,
		OllamaBaseURL:   "http://127.0.0.1:11434",
		OllamaModel:     "qwen3-vl:4b",
		OllamaTimeout:   5 * time.Second,
		OllamaMock:      true,
	}
	st, err := store.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("sqlite err: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	fb := store.NewFrameRingBuffer(cfg.FrameBufferSize, cfg.MaxFrameBytes)
	pol := policy.NewEngine(45 * time.Second)
	ol := ollama.NewClient(cfg.OllamaBaseURL, cfg.OllamaModel, cfg.OllamaTimeout, true)
	pc := perception.NewClient("http://127.0.0.1:8001", time.Second, false)
	orch := orchestrator.New(st, fb, pol, ol, pc)
	srv := NewServer(cfg, st, orch, ol, pc)
	return srv.Handler()
}

func doRequest(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPISmokeFlowWithoutRealModels(t *testing.T) {
	h := setupTestHandler(t)

	// 1. GET /api/health
	rec := doRequest(h, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health check failed: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. POST /api/sessions
	createBody := `{"goal":"Instalar memoria RAM en motherboard ATX","mode":"on_demand"}`
	rec = doRequest(h, http.MethodPost, "/api/sessions", createBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create session failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created session.SessionDetail
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode session detail failed: %v", err)
	}
	sessID := created.Session.ID

	// 3. POST /api/sessions/{id}/frames
	sampleJPEG := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0xFF, 0xD9}
	framePayloadBytes, _ := json.Marshal(map[string]string{
		"image_base64":      base64.StdEncoding.EncodeToString(sampleJPEG),
		"capture_timestamp": time.Now().UTC().Format(time.RFC3339Nano),
	})
	rec = doRequest(h, http.MethodPost, "/api/sessions/"+sessID+"/frames", string(framePayloadBytes))
	if rec.Code != http.StatusCreated {
		t.Fatalf("post frame failed: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 4. POST /api/sessions/{id}/ask
	askPayload := `{"question":"¿Qué ranuras ves libres en la placa?","analyze_now":true}`
	rec = doRequest(h, http.MethodPost, "/api/sessions/"+sessID+"/ask", askPayload)
	if rec.Code != http.StatusOK {
		t.Fatalf("post ask failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var askResp orchestrator.AskResponse
	if err := json.NewDecoder(rec.Body).Decode(&askResp); err != nil {
		t.Fatalf("decode ask response failed: %v", err)
	}
	if askResp.AssistantMessage.Content == "" || askResp.Telemetry.VLMCallsTotal != 1 {
		t.Fatalf("unexpected ask response: %+v", askResp)
	}

	// 5. Confirm step
	stepID := created.Steps[0].ID
	rec = doRequest(h, http.MethodPost, "/api/sessions/"+sessID+"/steps/"+stepID+"/confirm", `{"status":"confirmed"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("confirm step failed: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 6. Pause session and verify frame upload returns 409 Conflict
	rec = doRequest(h, http.MethodPatch, "/api/sessions/"+sessID, `{"mode":"paused"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch pause failed: status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = doRequest(h, http.MethodPost, "/api/sessions/"+sessID+"/frames", string(framePayloadBytes))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when uploading frame to paused session, got %d (%s)", rec.Code, rec.Body.String())
	}
}
