package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"guidelocal/backend/internal/session"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrStepNotFound    = errors.New("task step not found")
)

// SQLiteStore persists sessions, task steps, observations, messages, and model runs.
// Binary frames are NEVER stored in SQLite (SPEC.md section 7 & 11).
type SQLiteStore struct {
	db   *sql.DB
	path string
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &SQLiteStore{db: db, path: dbPath}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) Ping() error {
	return s.db.Ping()
}

func (s *SQLiteStore) migrate() error {
	schema := `
	PRAGMA journal_mode = WAL;
	PRAGMA foreign_keys = ON;

	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		goal TEXT NOT NULL,
		mode TEXT NOT NULL,
		status TEXT NOT NULL,
		started_at TEXT NOT NULL,
		ended_at TEXT,
		updated_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS task_steps (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		step_order INTEGER NOT NULL,
		title TEXT NOT NULL,
		status TEXT NOT NULL,
		source TEXT NOT NULL,
		confirmed_by_user INTEGER NOT NULL DEFAULT 0,
		confirmed_at TEXT,
		created_at TEXT NOT NULL,
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS observations (
		event_id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		timestamp TEXT NOT NULL,
		kind TEXT NOT NULL,
		source TEXT NOT NULL,
		confidence REAL NOT NULL,
		summary TEXT NOT NULL,
		evidence_frame_id TEXT,
		metadata_json TEXT,
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS conversation_messages (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at TEXT NOT NULL,
		model_run_id TEXT,
		frame_id TEXT,
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS model_runs (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		model TEXT NOT NULL,
		reason TEXT NOT NULL,
		duration_ms INTEGER NOT NULL,
		prompt_tokens INTEGER NOT NULL DEFAULT 0,
		completion_tokens INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL,
		error_message TEXT,
		created_at TEXT NOT NULL,
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

func (s *SQLiteStore) CreateSession(goal string, mode session.SessionMode) (session.Session, error) {
	now := time.Now().UTC()
	status := session.StatusActive
	if mode == session.ModePaused {
		status = session.StatusPaused
	}
	sess := session.Session{
		ID:        uuid.NewString(),
		Goal:      goal,
		Mode:      mode,
		Status:    status,
		StartedAt: now,
		UpdatedAt: now,
	}

	_, err := s.db.Exec(
		`INSERT INTO sessions (id, goal, mode, status, started_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		sess.ID, sess.Goal, string(sess.Mode), string(sess.Status),
		sess.StartedAt.Format(time.RFC3339Nano), sess.UpdatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return session.Session{}, err
	}
	return sess, nil
}

func (s *SQLiteStore) GetSession(id string) (session.Session, error) {
	var sess session.Session
	var mode, status, startedStr, updatedStr string
	var endedStr sql.NullString

	err := s.db.QueryRow(
		`SELECT id, goal, mode, status, started_at, ended_at, updated_at FROM sessions WHERE id = ?`,
		id,
	).Scan(&sess.ID, &sess.Goal, &mode, &status, &startedStr, &endedStr, &updatedStr)
	if errors.Is(err, sql.ErrNoRows) {
		return session.Session{}, ErrSessionNotFound
	}
	if err != nil {
		return session.Session{}, err
	}

	sess.Mode = session.SessionMode(mode)
	sess.Status = session.SessionStatus(status)
	sess.StartedAt, _ = time.Parse(time.RFC3339Nano, startedStr)
	sess.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	if endedStr.Valid && endedStr.String != "" {
		t, _ := time.Parse(time.RFC3339Nano, endedStr.String)
		sess.EndedAt = &t
	}
	return sess, nil
}

func (s *SQLiteStore) ListSessions(limit int) ([]session.Session, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(
		`SELECT id, goal, mode, status, started_at, ended_at, updated_at FROM sessions ORDER BY updated_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []session.Session
	for rows.Next() {
		var sess session.Session
		var mode, status, startedStr, updatedStr string
		var endedStr sql.NullString
		if err := rows.Scan(&sess.ID, &sess.Goal, &mode, &status, &startedStr, &endedStr, &updatedStr); err != nil {
			return nil, err
		}
		sess.Mode = session.SessionMode(mode)
		sess.Status = session.SessionStatus(status)
		sess.StartedAt, _ = time.Parse(time.RFC3339Nano, startedStr)
		sess.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
		if endedStr.Valid && endedStr.String != "" {
			t, _ := time.Parse(time.RFC3339Nano, endedStr.String)
			sess.EndedAt = &t
		}
		list = append(list, sess)
	}
	if list == nil {
		list = []session.Session{}
	}
	return list, nil
}

func (s *SQLiteStore) UpdateSession(id string, goal *string, mode *session.SessionMode, status *session.SessionStatus) (session.Session, error) {
	curr, err := s.GetSession(id)
	if err != nil {
		return session.Session{}, err
	}

	if goal != nil && *goal != "" {
		curr.Goal = *goal
	}
	if mode != nil {
		curr.Mode = *mode
		if *mode == session.ModePaused && status == nil {
			curr.Status = session.StatusPaused
		} else if *mode != session.ModePaused && curr.Status == session.StatusPaused && status == nil {
			curr.Status = session.StatusActive
		}
	}
	if status != nil {
		curr.Status = *status
		if *status == session.StatusCompleted {
			now := time.Now().UTC()
			curr.EndedAt = &now
		}
	}
	curr.UpdatedAt = time.Now().UTC()

	var endedStr interface{}
	if curr.EndedAt != nil {
		endedStr = curr.EndedAt.Format(time.RFC3339Nano)
	}

	_, err = s.db.Exec(
		`UPDATE sessions SET goal = ?, mode = ?, status = ?, ended_at = ?, updated_at = ? WHERE id = ?`,
		curr.Goal, string(curr.Mode), string(curr.Status), endedStr, curr.UpdatedAt.Format(time.RFC3339Nano), id,
	)
	if err != nil {
		return session.Session{}, err
	}
	return curr, nil
}

func (s *SQLiteStore) AddStep(sessionID, title string, source session.StepSource, status session.StepStatus) (session.TaskStep, error) {
	var maxOrder sql.NullInt64
	_ = s.db.QueryRow(`SELECT MAX(step_order) FROM task_steps WHERE session_id = ?`, sessionID).Scan(&maxOrder)
	nextOrder := int(maxOrder.Int64) + 1

	// Safety rule from SPEC.md section 5 & 9: Assistant-suggested steps can NEVER start as confirmed.
	if source == session.StepSourceAssistant && status == session.StepConfirmed {
		status = session.StepPending
	}
	if status == "" {
		status = session.StepPending
	}

	step := session.TaskStep{
		ID:              uuid.NewString(),
		SessionID:       sessionID,
		StepOrder:       nextOrder,
		Title:           title,
		Status:          status,
		Source:          source,
		ConfirmedByUser: false,
		CreatedAt:       time.Now().UTC(),
	}

	_, err := s.db.Exec(
		`INSERT INTO task_steps (id, session_id, step_order, title, status, source, confirmed_by_user, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, 0, ?)`,
		step.ID, step.SessionID, step.StepOrder, step.Title, string(step.Status), string(step.Source),
		step.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return session.TaskStep{}, err
	}
	return step, nil
}

func (s *SQLiteStore) ConfirmStep(sessionID, stepID string, newStatus session.StepStatus) (session.TaskStep, error) {
	if newStatus == "" {
		newStatus = session.StepConfirmed
	}
	now := time.Now().UTC()
	confirmedInt := 0
	var confirmedAtStr interface{}
	if newStatus == session.StepConfirmed {
		confirmedInt = 1
		confirmedAtStr = now.Format(time.RFC3339Nano)
	}

	res, err := s.db.Exec(
		`UPDATE task_steps SET status = ?, confirmed_by_user = ?, confirmed_at = ? WHERE id = ? AND session_id = ?`,
		string(newStatus), confirmedInt, confirmedAtStr, stepID, sessionID,
	)
	if err != nil {
		return session.TaskStep{}, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return session.TaskStep{}, ErrStepNotFound
	}

	steps, err := s.ListSteps(sessionID)
	if err != nil {
		return session.TaskStep{}, err
	}
	for _, st := range steps {
		if st.ID == stepID {
			return st, nil
		}
	}
	return session.TaskStep{}, ErrStepNotFound
}

func (s *SQLiteStore) ListSteps(sessionID string) ([]session.TaskStep, error) {
	rows, err := s.db.Query(
		`SELECT id, session_id, step_order, title, status, source, confirmed_by_user, confirmed_at, created_at
		 FROM task_steps WHERE session_id = ? ORDER BY step_order ASC`,
		sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var steps []session.TaskStep
	for rows.Next() {
		var st session.TaskStep
		var statusStr, sourceStr, createdStr string
		var confirmedInt int
		var confirmedAtStr sql.NullString
		if err := rows.Scan(&st.ID, &st.SessionID, &st.StepOrder, &st.Title, &statusStr, &sourceStr, &confirmedInt, &confirmedAtStr, &createdStr); err != nil {
			return nil, err
		}
		st.Status = session.StepStatus(statusStr)
		st.Source = session.StepSource(sourceStr)
		st.ConfirmedByUser = confirmedInt == 1
		st.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
		if confirmedAtStr.Valid && confirmedAtStr.String != "" {
			t, _ := time.Parse(time.RFC3339Nano, confirmedAtStr.String)
			st.ConfirmedAt = &t
		}
		steps = append(steps, st)
	}
	if steps == nil {
		steps = []session.TaskStep{}
	}
	return steps, nil
}

func (s *SQLiteStore) AddMessage(sessionID, role, content, modelRunID, frameID string) (session.ConversationMessage, error) {
	msg := session.ConversationMessage{
		ID:         uuid.NewString(),
		SessionID:  sessionID,
		Role:       role,
		Content:    content,
		CreatedAt:  time.Now().UTC(),
		ModelRunID: modelRunID,
		FrameID:    frameID,
	}
	_, err := s.db.Exec(
		`INSERT INTO conversation_messages (id, session_id, role, content, created_at, model_run_id, frame_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		msg.ID, msg.SessionID, msg.Role, msg.Content, msg.CreatedAt.Format(time.RFC3339Nano), msg.ModelRunID, msg.FrameID,
	)
	if err != nil {
		return session.ConversationMessage{}, err
	}
	return msg, nil
}

func (s *SQLiteStore) ListMessages(sessionID string) ([]session.ConversationMessage, error) {
	rows, err := s.db.Query(
		`SELECT id, session_id, role, content, created_at, model_run_id, frame_id
		 FROM conversation_messages WHERE session_id = ? ORDER BY created_at ASC`,
		sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []session.ConversationMessage
	for rows.Next() {
		var m session.ConversationMessage
		var createdStr string
		var runID, frameID sql.NullString
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &createdStr, &runID, &frameID); err != nil {
			return nil, err
		}
		m.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
		m.ModelRunID = runID.String
		m.FrameID = frameID.String
		msgs = append(msgs, m)
	}
	if msgs == nil {
		msgs = []session.ConversationMessage{}
	}
	return msgs, nil
}

func (s *SQLiteStore) AddObservation(obs session.Observation) (session.Observation, error) {
	if obs.EventID == "" {
		obs.EventID = uuid.NewString()
	}
	if obs.Timestamp.IsZero() {
		obs.Timestamp = time.Now().UTC()
	}
	metaBytes, _ := json.Marshal(obs.Metadata)
	_, err := s.db.Exec(
		`INSERT INTO observations (event_id, session_id, timestamp, kind, source, confidence, summary, evidence_frame_id, metadata_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		obs.EventID, obs.SessionID, obs.Timestamp.Format(time.RFC3339Nano),
		string(obs.Kind), obs.Source, obs.Confidence, obs.Summary, obs.EvidenceFrameID, string(metaBytes),
	)
	if err != nil {
		return session.Observation{}, err
	}
	return obs, nil
}

func (s *SQLiteStore) ListObservations(sessionID string, limit, offset int) ([]session.Observation, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.Query(
		`SELECT event_id, session_id, timestamp, kind, source, confidence, summary, evidence_frame_id, metadata_json
		 FROM observations WHERE session_id = ? ORDER BY timestamp DESC LIMIT ? OFFSET ?`,
		sessionID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []session.Observation
	for rows.Next() {
		var o session.Observation
		var tsStr, kindStr string
		var frameID, metaStr sql.NullString
		if err := rows.Scan(&o.EventID, &o.SessionID, &tsStr, &kindStr, &o.Source, &o.Confidence, &o.Summary, &frameID, &metaStr); err != nil {
			return nil, err
		}
		o.Timestamp, _ = time.Parse(time.RFC3339Nano, tsStr)
		o.Kind = session.EventKind(kindStr)
		o.EvidenceFrameID = frameID.String
		if metaStr.Valid && metaStr.String != "" && metaStr.String != "null" {
			_ = json.Unmarshal([]byte(metaStr.String), &o.Metadata)
		}
		list = append(list, o)
	}
	if list == nil {
		list = []session.Observation{}
	}
	return list, nil
}

func (s *SQLiteStore) AddModelRun(run session.ModelRun) (session.ModelRun, error) {
	if run.ID == "" {
		run.ID = uuid.NewString()
	}
	if run.CreatedAt.IsZero() {
		run.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(
		`INSERT INTO model_runs (id, session_id, model, reason, duration_ms, prompt_tokens, completion_tokens, status, error_message, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.SessionID, run.Model, run.Reason, run.DurationMs,
		run.PromptTokens, run.CompletionTokens, run.Status, run.ErrorMessage, run.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return session.ModelRun{}, err
	}
	return run, nil
}

func (s *SQLiteStore) ListModelRuns(sessionID string) ([]session.ModelRun, error) {
	rows, err := s.db.Query(
		`SELECT id, session_id, model, reason, duration_ms, prompt_tokens, completion_tokens, status, error_message, created_at
		 FROM model_runs WHERE session_id = ? ORDER BY created_at DESC`,
		sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []session.ModelRun
	for rows.Next() {
		var r session.ModelRun
		var createdStr string
		var errMsg sql.NullString
		if err := rows.Scan(&r.ID, &r.SessionID, &r.Model, &r.Reason, &r.DurationMs, &r.PromptTokens, &r.CompletionTokens, &r.Status, &errMsg, &createdStr); err != nil {
			return nil, err
		}
		r.ErrorMessage = errMsg.String
		r.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
		runs = append(runs, r)
	}
	if runs == nil {
		runs = []session.ModelRun{}
	}
	return runs, nil
}

func (s *SQLiteStore) ComputeTelemetry(sessionID string, activeVLM bool, fbStats session.FrameBufferStats) (session.SessionTelemetry, error) {
	runs, err := s.ListModelRuns(sessionID)
	if err != nil {
		return session.SessionTelemetry{}, err
	}
	tel := session.SessionTelemetry{
		VLMCallsTotal:      len(runs),
		ActiveVLMInference: activeVLM,
		FrameBuffer:        fbStats,
	}
	var durations []int64
	var sum int64
	for i, r := range runs {
		if i == 0 {
			tel.LastModelUsed = r.Model
		}
		if r.Status == "success" {
			tel.VLMCallsSuccess++
			durations = append(durations, r.DurationMs)
			sum += r.DurationMs
		} else {
			tel.VLMCallsError++
		}
	}
	if len(durations) > 0 {
		tel.VLMAvgLatencyMs = sum / int64(len(durations))
		sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
		idx95 := int(float64(len(durations)-1) * 0.95)
		tel.VLMP95LatencyMs = durations[idx95]
	}
	return tel, nil
}
