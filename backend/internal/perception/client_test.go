package perception

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestPerceptionClientHealthAndAnalyze(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status":    "ok",
				"milestone": "hito_2_active",
				"providers": map[string]interface{}{"opencv": map[string]interface{}{"enabled": true}},
			})
		case "/analyze/frame":
			_ = json.NewEncoder(w).Encode(FrameAnalysis{
				SessionID:    "s1",
				FrameID:      "f1",
				SceneChanged: true,
				ChangeScore:  0.84,
				QualityOK:    true,
				ProviderMode: "opencv_perceptual_cpu",
				Detections: []DetectionItem{
					{Label: "workspace_object", Confidence: 0.78},
				},
				SemanticMatches: []SemanticMatchItem{
					{Candidate: "placa madre con ranuras DIMM", Confidence: 0.81},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	client := NewClient("http://127.0.0.1:8001", 2*time.Second, true)
	client.SetHTTPClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			return rec.Result(), nil
		}),
	})

	h := client.CheckHealth(context.Background())
	if !h.Reachable || h.Status != "ok" || h.Milestone != "hito_2_active" {
		t.Fatalf("unexpected health response: %+v", h)
	}

	res, err := client.AnalyzeFrame(
		context.Background(),
		"s1",
		"f1",
		[]byte{0xFF, 0xD8, 0xFF, 0xD9},
		[]string{"placa madre con ranuras DIMM"},
	)
	if err != nil {
		t.Fatalf("unexpected analyze error: %v", err)
	}
	if !res.SceneChanged || len(res.Detections) != 1 || len(res.SemanticMatches) != 1 {
		t.Fatalf("unexpected frame analysis: %+v", res)
	}
}

func TestPerceptionLocalFallbackDeduplicatesStaticFrames(t *testing.T) {
	client := NewClient("http://127.0.0.1:8001", 100*time.Millisecond, false)
	frameA := []byte{0xFF, 0xD8, 0xFF, 0xE0, 10, 20, 30, 40, 50, 60, 0xFF, 0xD9}
	candidates := []string{"placa madre con ranuras DIMM de memoria RAM visibles"}

	// 1. Initial frame -> scene_changed = true
	res1, err := client.AnalyzeFrame(context.Background(), "s-local", "f-1", frameA, candidates)
	if err != nil || !res1.SceneChanged || len(res1.SemanticMatches) == 0 {
		t.Fatalf("expected initial frame to trigger scene_changed and semantic matches: %+v", res1)
	}

	// 2. Identical frame -> static_scene = true, scene_changed = false, 0 detections/matches
	res2, err := client.AnalyzeFrame(context.Background(), "s-local", "f-2", frameA, candidates)
	if err != nil || res2.SceneChanged || !res2.StaticScene || len(res2.Detections) != 0 {
		t.Fatalf("expected identical frame to be marked static and skip detectors: %+v", res2)
	}
}
