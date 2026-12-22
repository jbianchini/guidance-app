package store

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"guidelocal/backend/internal/session"
)

var (
	ErrEmptyFrame   = errors.New("frame payload cannot be empty")
	ErrFrameTooBig  = errors.New("frame exceeds maximum allowed size")
	ErrInvalidJPEG  = errors.New("frame payload is not a valid JPEG image (missing SOI marker 0xFFD8)")
	ErrNoFrameInRAM = errors.New("no frame available in memory for this session")
)

// MemoryFrame represents a single JPEG capture stored strictly in volatile RAM.
type MemoryFrame struct {
	FrameID    string
	SessionID  string
	Data       []byte
	CapturedAt time.Time
}

type sessionRing struct {
	frames               []MemoryFrame
	framesReceived       int
	framesDiscarded      int
	staticFramesSkipped  int
	sceneChangesDetected int
}

// FrameRingBuffer manages bounded in-memory JPEG ring buffers per session.
// By design (SPEC.md section 7 & 11), frames are never persisted to disk automatically.
type FrameRingBuffer struct {
	mu           sync.RWMutex
	capacity     int
	maxFrameSize int
	sessions     map[string]*sessionRing
}

func NewFrameRingBuffer(capacity, maxFrameSize int) *FrameRingBuffer {
	if capacity <= 0 {
		capacity = 10
	}
	if maxFrameSize <= 0 {
		maxFrameSize = 5 * 1024 * 1024
	}
	return &FrameRingBuffer{
		capacity:     capacity,
		maxFrameSize: maxFrameSize,
		sessions:     make(map[string]*sessionRing),
	}
}

// ValidateJPEG verifies size limits and JPEG SOI magic bytes (0xFF, 0xD8).
func (b *FrameRingBuffer) ValidateJPEG(data []byte) error {
	if len(data) == 0 {
		return ErrEmptyFrame
	}
	if len(data) > b.maxFrameSize {
		return ErrFrameTooBig
	}
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return ErrInvalidJPEG
	}
	return nil
}

// Push stores a validated JPEG capture in the session's volatile ring buffer.
func (b *FrameRingBuffer) Push(sessionID string, data []byte, capturedAt time.Time) (MemoryFrame, error) {
	if err := b.ValidateJPEG(data); err != nil {
		return MemoryFrame{}, err
	}
	if capturedAt.IsZero() {
		capturedAt = time.Now().UTC()
	}

	copied := make([]byte, len(data))
	copy(copied, data)

	frame := MemoryFrame{
		FrameID:    uuid.NewString(),
		SessionID:  sessionID,
		Data:       copied,
		CapturedAt: capturedAt,
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	ring, ok := b.sessions[sessionID]
	if !ok {
		ring = &sessionRing{
			frames: make([]MemoryFrame, 0, b.capacity),
		}
		b.sessions[sessionID] = ring
	}

	ring.framesReceived++
	if len(ring.frames) >= b.capacity {
		// Drop oldest frame in RAM
		ring.frames = ring.frames[1:]
		ring.framesDiscarded++
	}
	ring.frames = append(ring.frames, frame)
	return frame, nil
}

// Latest returns the most recent JPEG frame for the given session from RAM.
func (b *FrameRingBuffer) Latest(sessionID string) (MemoryFrame, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	ring, ok := b.sessions[sessionID]
	if !ok || len(ring.frames) == 0 {
		return MemoryFrame{}, ErrNoFrameInRAM
	}
	last := ring.frames[len(ring.frames)-1]
	copied := make([]byte, len(last.Data))
	copy(copied, last.Data)
	last.Data = copied
	return last, nil
}

// Stats returns non-sensitive statistics about the session's in-memory buffer.
func (b *FrameRingBuffer) Stats(sessionID string) session.FrameBufferStats {
	b.mu.RLock()
	defer b.mu.RUnlock()

	stats := session.FrameBufferStats{
		Capacity:        b.capacity,
		PersistedToDisk: false,
	}
	ring, ok := b.sessions[sessionID]
	if !ok {
		return stats
	}
	stats.CurrentFrames = len(ring.frames)
	stats.FramesReceived = ring.framesReceived
	stats.FramesDiscarded = ring.framesDiscarded
	stats.StaticFramesSkipped = ring.staticFramesSkipped
	stats.SceneChangesDetected = ring.sceneChangesDetected
	if len(ring.frames) > 0 {
		last := ring.frames[len(ring.frames)-1]
		stats.LatestFrameID = last.FrameID
		ts := last.CapturedAt
		stats.LatestCapturedAt = &ts
		stats.LatestSizeBytes = len(last.Data)
	}
	return stats
}

// Clear removes all in-memory frames for a session.
func (b *FrameRingBuffer) Clear(sessionID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.sessions, sessionID)
}

// RecordStaticSkip increments the counter of static/duplicate frames filtered out in Milestone 2.
func (b *FrameRingBuffer) RecordStaticSkip(sessionID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ring, ok := b.sessions[sessionID]
	if !ok {
		ring = &sessionRing{frames: make([]MemoryFrame, 0, b.capacity)}
		b.sessions[sessionID] = ring
	}
	ring.framesReceived++
	ring.staticFramesSkipped++
}

// RecordSceneChange increments the counter of scene changes detected for a session in Milestone 2.
func (b *FrameRingBuffer) RecordSceneChange(sessionID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ring, ok := b.sessions[sessionID]; ok {
		ring.sceneChangesDetected++
	}
}
