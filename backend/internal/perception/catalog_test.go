package perception

import (
	"strings"
	"testing"

	"guidelocal/backend/internal/session"
)

func TestBuildCandidateCatalogAdaptsToGoalAndActiveStep(t *testing.T) {
	steps := []session.TaskStep{
		{Title: "Open the side latches on DIMM slot A2", Status: session.StepInProgress},
	}
	ramCatalog := BuildCandidateCatalog("I want to install DDR4 RAM in my PC", steps)
	if len(ramCatalog) < 4 {
		t.Fatalf("expected at least 4 candidates, got %v", ramCatalog)
	}

	joined := strings.Join(ramCatalog, " | ")
	if !strings.Contains(joined, "RAM DIMM slots") {
		t.Fatalf("expected RAM-specific candidate in catalog, got: %s", joined)
	}
	if !strings.Contains(joined, "Open the side latches on DIMM slot A2") {
		t.Fatalf("expected active step candidate in catalog, got: %s", joined)
	}

	ssdCatalog := BuildCandidateCatalog("Install an M.2 NVMe SSD", nil)
	joinedSSD := strings.Join(ssdCatalog, " | ")
	if !strings.Contains(joinedSSD, "M.2 NVMe") {
		t.Fatalf("expected SSD M.2 candidate in catalog, got: %s", joinedSSD)
	}
}
