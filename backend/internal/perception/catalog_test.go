package perception

import (
	"strings"
	"testing"

	"guidelocal/backend/internal/session"
)

func TestBuildCandidateCatalogAdaptsToGoalAndActiveStep(t *testing.T) {
	steps := []session.TaskStep{
		{Title: "Abrir pestillos laterales del slot DIMM A2", Status: session.StepInProgress},
	}
	ramCatalog := BuildCandidateCatalog("Quiero instalar una memoria RAM DDR4 en mi PC", steps)
	if len(ramCatalog) < 4 {
		t.Fatalf("expected at least 4 candidates, got %v", ramCatalog)
	}

	joined := strings.Join(ramCatalog, " | ")
	if !strings.Contains(joined, "ranuras DIMM de memoria RAM") {
		t.Fatalf("expected RAM-specific candidate in catalog, got: %s", joined)
	}
	if !strings.Contains(joined, "Abrir pestillos laterales del slot DIMM A2") {
		t.Fatalf("expected active step candidate in catalog, got: %s", joined)
	}

	ssdCatalog := BuildCandidateCatalog("Instalar un SSD M.2 NVMe", nil)
	joinedSSD := strings.Join(ssdCatalog, " | ")
	if !strings.Contains(joinedSSD, "M.2 NVMe") {
		t.Fatalf("expected SSD M.2 candidate in catalog, got: %s", joinedSSD)
	}
}
