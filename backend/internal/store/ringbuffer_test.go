package store

import (
	"testing"
	"time"
)

func sampleJPEGBytes() []byte {
	return []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0xFF, 0xD9}
}

func TestFrameRingBufferBoundsAndPrivacy(t *testing.T) {
	buf := NewFrameRingBuffer(3, 1024)
	sessID := "session-1"

	var lastID string
	for i := 0; i < 5; i++ {
		f, err := buf.Push(sessID, sampleJPEGBytes(), time.Now().UTC())
		if err != nil {
			t.Fatalf("unexpected push error at %d: %v", i, err)
		}
		lastID = f.FrameID
	}

	stats := buf.Stats(sessID)
	if stats.Capacity != 3 {
		t.Fatalf("expected capacity 3, got %d", stats.Capacity)
	}
	if stats.CurrentFrames != 3 {
		t.Fatalf("expected 3 frames in RAM, got %d", stats.CurrentFrames)
	}
	if stats.FramesReceived != 5 {
		t.Fatalf("expected 5 frames received, got %d", stats.FramesReceived)
	}
	if stats.FramesDiscarded != 2 {
		t.Fatalf("expected 2 frames discarded, got %d", stats.FramesDiscarded)
	}
	if stats.PersistedToDisk {
		t.Fatalf("frames must never be persisted to disk automatically")
	}

	latest, err := buf.Latest(sessID)
	if err != nil {
		t.Fatalf("expected latest frame, got error: %v", err)
	}
	if latest.FrameID != lastID {
		t.Fatalf("expected latest frame ID %s, got %s", lastID, latest.FrameID)
	}
}

func TestFrameRingBufferRejectsNonJPEGAndOversized(t *testing.T) {
	buf := NewFrameRingBuffer(2, 16)

	if _, err := buf.Push("s1", []byte("not-a-jpeg"), time.Now()); err != ErrInvalidJPEG {
		t.Fatalf("expected ErrInvalidJPEG, got %v", err)
	}

	oversized := append(sampleJPEGBytes(), make([]byte, 32)...)
	if _, err := buf.Push("s1", oversized, time.Now()); err != ErrFrameTooBig {
		t.Fatalf("expected ErrFrameTooBig, got %v", err)
	}
}
