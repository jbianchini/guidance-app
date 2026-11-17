package perception

import (
	"crypto/sha256"
	"image"
	"time"
)

// ReferenceTracker keeps a bounded gallery of sampled patches in RAM.
type ReferenceTracker struct {
	seed       [sha256.Size]byte
	original   []float64
	views      [][]float64
	last       []float64
	position   image.Rectangle
	seenAt     time.Time
	addedView  bool
	continuous int
}

func (t *ReferenceTracker) Observe(reference, jpeg []byte, now time.Time) (visible bool, learned int) {
	t.addedView = false
	seed := sha256.Sum256(reference)
	if seed != t.seed {
		*t = ReferenceTracker{seed: seed}
		ref, err := decodeMatchJPEG(reference)
		if err != nil {
			return false, 0
		}
		t.original = samplePatch(ref, ref.Bounds(), referenceGrid)
	}
	scene, err := decodeMatchJPEG(jpeg)
	if err != nil || t.original == nil {
		t.loseTrack()
		return false, len(t.views)
	}
	if t.last != nil && now.Sub(t.seenAt) <= 3*time.Second {
		if rect, patch, found := matchReference(t.last, scene, t.position, 0.91); found {
			t.position, t.last, t.seenAt = rect, patch, now
			t.continuous++
			if t.continuous >= 3 && t.isNewView(patch) {
				const maxViews = 3
				if len(t.views) == maxViews {
					t.views = t.views[1:]
				}
				t.views = append(t.views, patch)
				t.addedView = true
				t.continuous = 0
			}
			return true, len(t.views)
		}
	}
	t.loseTrack()
	if t.reacquire(t.original, scene, now) {
		return true, len(t.views)
	}
	for _, view := range t.views {
		if t.reacquire(view, scene, now) {
			return true, len(t.views)
		}
	}
	return false, len(t.views)
}

func (t *ReferenceTracker) reacquire(view []float64, scene image.Image, now time.Time) bool {
	rect, patch, ok := matchReference(view, scene, image.Rectangle{}, 0.88)
	if ok {
		t.position, t.last, t.seenAt = rect, patch, now
	}
	return ok
}

func (t *ReferenceTracker) loseTrack() {
	t.last = nil
	t.position = image.Rectangle{}
	t.continuous = 0
}

func (t *ReferenceTracker) isNewView(patch []float64) bool {
	mean, energy := patchStats(patch)
	if patchSimilarity(patch, mean, energy, t.original) >= 0.85 {
		return false
	}
	for _, view := range t.views {
		if patchSimilarity(patch, mean, energy, view) >= 0.85 {
			return false
		}
	}
	return true
}

// AddedView reports whether the latest observation saved a new view.
func (t *ReferenceTracker) AddedView() bool {
	return t.addedView
}
