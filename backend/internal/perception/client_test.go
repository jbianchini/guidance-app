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
				"milestone": "hito_1_prepared",
				"providers": map[string]interface{}{"opencv": map[string]interface{}{"enabled": false}},
			})
		case "/analyze/frame":
			_ = json.NewEncoder(w).Encode(FrameAnalysis{
				SessionID:    "s1",
				FrameID:      "f1",
				SceneChanged: false,
				ChangeScore:  0.0,
				QualityOK:    true,
				ProviderMode: "stub_hito1",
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
	if !h.Reachable || h.Status != "ok" {
		t.Fatalf("unexpected health response: %+v", h)
	}

	res, err := client.AnalyzeFrame(context.Background(), "s1", "f1", []byte{0xFF, 0xD8, 0xFF, 0xD9})
	if err != nil {
		t.Fatalf("unexpected analyze error: %v", err)
	}
	if !res.QualityOK || res.ProviderMode != "stub_hito1" {
		t.Fatalf("unexpected frame analysis: %+v", res)
	}
}
