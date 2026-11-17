package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"guidelocal/backend/internal/config"
	"guidelocal/backend/internal/doctor"
	"guidelocal/backend/internal/ollama"
	"guidelocal/backend/internal/orchestrator"
	"guidelocal/backend/internal/perception"
	"guidelocal/backend/internal/policy"
	"guidelocal/backend/internal/session"
	"guidelocal/backend/internal/store"
)

type Server struct {
	cfg        config.Config
	store      *store.SQLiteStore
	orch       *orchestrator.Orchestrator
	ollama     *ollama.Client
	perception *perception.Client
	mux        *http.ServeMux
}

func NewServer(
	cfg config.Config,
	st *store.SQLiteStore,
	orch *orchestrator.Orchestrator,
	ol *ollama.Client,
	pc *perception.Client,
) *Server {
	s := &Server{
		cfg:        cfg,
		store:      st,
		orch:       orch,
		ollama:     ol,
		perception: pc,
		mux:        http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) Handler() http.Handler {
	return corsMiddleware(loggingMiddleware(s.mux))
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/sessions", s.handleListSessions)
	s.mux.HandleFunc("POST /api/sessions", s.handleCreateSession)
	s.mux.HandleFunc("GET /api/sessions/{id}", s.handleGetSession)
	s.mux.HandleFunc("PATCH /api/sessions/{id}", s.handleUpdateSession)
	s.mux.HandleFunc("POST /api/sessions/{id}/frames", s.handlePostFrame)
	s.mux.HandleFunc("POST /api/sessions/{id}/ask", s.handleAsk)
	s.mux.HandleFunc("POST /api/sessions/{id}/steps", s.handleAddStep)
	s.mux.HandleFunc("POST /api/sessions/{id}/steps/{step_id}/confirm", s.handleConfirmStep)
	s.mux.HandleFunc("GET /api/sessions/{id}/events", s.handleGetEvents)
	s.mux.HandleFunc("GET /ws/sessions/{id}", s.handleSessionWebSocket)

	// Optional static frontend serving if built (with no-store cache header for development)
	if s.cfg.StaticDir != "" {
		if info, err := os.Stat(s.cfg.StaticDir); err == nil && info.IsDir() {
			fs := http.FileServer(http.Dir(s.cfg.StaticDir))
			s.mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
				fs.ServeHTTP(w, r)
			}))
		}
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	sqliteOK := s.store.Ping() == nil
	rep := doctor.Run(r.Context(), sqliteOK, s.ollama, s.perception)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":     rep.Status,
		"timestamp":  rep.Timestamp,
		"os":         rep.OS,
		"arch":       rep.Arch,
		"num_cpu":    rep.NumCPU,
		"go_version": rep.GoVersion,
		"gpu":        rep.GPU,
		"sqlite_ok":  rep.SQLiteOK,
		"ollama":     rep.Ollama,
		"perception": rep.Perception,
		"privacy": map[string]interface{}{
			"persists_frames_to_disk": false,
			"frame_ring_buffer_size":  s.cfg.FrameBufferSize,
			"local_only":              true,
		},
	})
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	list, err := s.orch.ListSessions(25)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"sessions": list})
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Goal  string              `json:"goal"`
		Mode  session.SessionMode `json:"mode"`
		Steps []string            `json:"steps"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	detail, err := s.orch.CreateSession(body.Goal, body.Mode, body.Steps)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, detail)
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	detail, err := s.orch.GetSessionDetail(id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleUpdateSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Goal   *string                `json:"goal"`
		Mode   *session.SessionMode   `json:"mode"`
		Status *session.SessionStatus `json:"status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	detail, err := s.orch.UpdateSession(id, body.Goal, body.Mode, body.Status)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handlePostFrame(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	maxBytes := int64(s.cfg.MaxFrameBytes * 2)
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	var jpegBytes []byte
	var capturedAt time.Time

	contentType := r.Header.Get("Content-Type")
	var sequence [][]byte
	var reference []byte
	switch {
	case strings.HasPrefix(contentType, "multipart/form-data"):
		if err := r.ParseMultipartForm(maxBytes); err != nil {
			writeError(w, http.StatusBadRequest, "invalid multipart form: "+err.Error())
			return
		}
		file, _, err := r.FormFile("frame")
		if err != nil {
			file, _, err = r.FormFile("file")
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "missing 'frame' file field in multipart form")
			return
		}
		defer file.Close()
		jpegBytes, err = io.ReadAll(file)
		if err != nil {
			writeError(w, http.StatusBadRequest, "failed reading uploaded frame")
			return
		}
		if tsStr := r.FormValue("capture_timestamp"); tsStr != "" {
			capturedAt, _ = time.Parse(time.RFC3339Nano, tsStr)
		}

	case strings.HasPrefix(contentType, "image/jpeg"):
		var err error
		jpegBytes, err = io.ReadAll(r.Body)
		if err != nil {
			writeError(w, http.StatusBadRequest, "failed reading image/jpeg body")
			return
		}
		if tsStr := r.Header.Get("X-Capture-Timestamp"); tsStr != "" {
			capturedAt, _ = time.Parse(time.RFC3339Nano, tsStr)
		}

	default:
		var body struct {
			ImageBase64      string   `json:"image_base64"`
			CaptureTimestamp string   `json:"capture_timestamp"`
			EarlierFrames    []string `json:"earlier_frames"`
			ReferenceBase64  string   `json:"reference_base64"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if len(body.EarlierFrames) > 3 || (len(body.EarlierFrames) > 0 && r.URL.Query().Get("assisted") != "true") {
			writeError(w, http.StatusBadRequest, "expected at most three earlier frames in assisted mode")
			return
		}
		if body.ReferenceBase64 != "" {
			if r.URL.Query().Get("assisted") != "true" || len(body.ReferenceBase64) > 1<<18 {
				writeError(w, http.StatusBadRequest, "invalid assisted reference")
				return
			}
			var err error
			reference, err = base64.StdEncoding.DecodeString(body.ReferenceBase64)
			if err != nil || len(reference) == 0 {
				writeError(w, http.StatusBadRequest, "invalid reference image")
				return
			}
		}

		for _, encoded := range body.EarlierFrames {
			frame, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid earlier frame")
				return
			}
			sequence = append(sequence, frame)
		}

		rawB64 := stripDataURLPrefix(body.ImageBase64)
		decoded, err := base64.StdEncoding.DecodeString(rawB64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid base64 image payload: "+err.Error())
			return
		}
		jpegBytes = decoded
		if body.CaptureTimestamp != "" {
			capturedAt, _ = time.Parse(time.RFC3339Nano, body.CaptureTimestamp)
		}
	}

	var referenceVisible *bool
	var learnedNewView bool
	ingest := s.orch.IngestFrame
	observeOnly := r.URL.Query().Get("observe_only") == "true"
	if r.URL.Query().Get("assisted") == "true" {
		ingest = func(ctx context.Context, id string, jpeg []byte, capturedAt time.Time) (store.MemoryFrame, session.FrameBufferStats, error) {
			if len(reference) != 0 {
				frame, stats, visible, added, err := s.orch.IngestReferencedFrame(ctx, id, jpeg, capturedAt, reference, sequence, observeOnly)
				referenceVisible = &visible
				learnedNewView = added
				return frame, stats, err
			}
			if observeOnly {
				return s.orch.IngestFrame(ctx, id, jpeg, capturedAt)
			}
			return s.orch.IngestAssistedFrame(ctx, id, jpeg, capturedAt, sequence...)
		}
	}
	frame, stats, err := ingest(r.Context(), id, jpegBytes, capturedAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := map[string]interface{}{
		"frame_id":          frame.FrameID,
		"session_id":        frame.SessionID,
		"capture_timestamp": frame.CapturedAt,
		"size_bytes":        len(frame.Data),
		"persisted_to_disk": false,
		"buffer_stats":      stats,
	}
	if referenceVisible != nil {
		response["reference_visible"] = *referenceVisible
		response["learned_new_view"] = learnedNewView
	}
	writeJSON(w, http.StatusCreated, response)
}

func (s *Server) handleAsk(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	maxBytes := int64(s.cfg.MaxFrameBytes * 2)
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	var body struct {
		Question         string `json:"question"`
		TextOnly         bool   `json:"text_only"`
		AnalyzeNow       bool   `json:"analyze_now"`
		ImageBase64      string `json:"image_base64"`
		CaptureTimestamp string `json:"capture_timestamp"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if body.TextOnly && (body.AnalyzeNow || strings.TrimSpace(body.ImageBase64) != "" || strings.TrimSpace(body.Question) == "") {
		writeError(w, http.StatusBadRequest, "text_only requires a question without an image")
		return
	}

	var inlineJPEG []byte
	if strings.TrimSpace(body.ImageBase64) != "" {
		rawB64 := stripDataURLPrefix(body.ImageBase64)
		decoded, err := base64.StdEncoding.DecodeString(rawB64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid base64 image payload: "+err.Error())
			return
		}
		inlineJPEG = decoded
	}

	var capturedAt time.Time
	if body.CaptureTimestamp != "" {
		capturedAt, _ = time.Parse(time.RFC3339Nano, body.CaptureTimestamp)
	}

	resp, err := s.orch.Ask(r.Context(), id, orchestrator.AskRequest{
		Question:   body.Question,
		AnalyzeNow: body.AnalyzeNow,
		TextOnly:   body.TextOnly,
		InlineJPEG: inlineJPEG,
		CapturedAt: capturedAt,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleAddStep(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Title) == "" {
		writeError(w, http.StatusBadRequest, "step title is required")
		return
	}
	st, err := s.orch.AddStep(id, strings.TrimSpace(body.Title), session.StepSourceManual)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (s *Server) handleConfirmStep(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	stepID := r.PathValue("step_id")

	var body struct {
		Status session.StepStatus `json:"status"`
	}
	_ = decodeJSON(r, &body)
	if body.Status == "" {
		body.Status = session.StepConfirmed
	}

	step, err := s.orch.ConfirmStep(sessionID, stepID, body.Status)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, step)
}

func (s *Server) handleGetEvents(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 50
	}

	events, err := s.orch.ListEvents(id, limit, offset)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session_id": id,
		"limit":      limit,
		"offset":     offset,
		"events":     events,
	})
}

func stripDataURLPrefix(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, ","); idx != -1 && strings.HasPrefix(s[:idx], "data:") {
		return s[idx+1:]
	}
	return s
}

func decodeJSON(r *http.Request, dst interface{}) error {
	if r.Body == nil {
		return errors.New("empty request body")
	}
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]interface{}{
		"error":  msg,
		"status": status,
	})
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrSessionNotFound), errors.Is(err, store.ErrStepNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, policy.ErrSessionPaused), errors.Is(err, policy.ErrVLMBusy), errors.Is(err, policy.ErrProactiveCooldown):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrEmptyFrame), errors.Is(err, store.ErrInvalidJPEG):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrFrameTooBig):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
	default:
		writeError(w, http.StatusBadGateway, err.Error())
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Capture-Timestamp")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if !strings.HasPrefix(r.URL.Path, "/api/health") {
			slog.Info("http_request",
				"method", r.Method,
				"path", filepath.Clean(r.URL.Path),
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}
	})
}
