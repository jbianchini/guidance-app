package perception

import (
	"strings"

	"guidelocal/backend/internal/session"
)

// BuildCandidateCatalog generates a goal- and step-dependent list of candidate visual
// descriptions for SigLIP2 zero-shot image-text comparison (SPEC.md sections 4.1 & 9).
func BuildCandidateCatalog(goal string, steps []session.TaskStep) []string {
	lowerGoal := strings.ToLower(goal)
	var candidates []string
	seen := make(map[string]bool)

	add := func(desc string) {
		desc = strings.TrimSpace(desc)
		if desc == "" || seen[desc] {
			return
		}
		seen[desc] = true
		candidates = append(candidates, desc)
	}

	// 1. Domain-specific candidates based on session goal
	if strings.Contains(lowerGoal, "ram") || strings.Contains(lowerGoal, "dimm") || strings.Contains(lowerGoal, "memoria") || strings.Contains(lowerGoal, "memory") {
		add("motherboard with visible RAM DIMM slots")
		add("hand holding or approaching with a RAM module")
		add("RAM module aligned above a DIMM slot")
	}

	if strings.Contains(lowerGoal, "ssd") || strings.Contains(lowerGoal, "m.2") || strings.Contains(lowerGoal, "nvme") || strings.Contains(lowerGoal, "disco") || strings.Contains(lowerGoal, "disk") {
		add("visible M.2 NVMe connector on the motherboard")
		add("hand holding an M.2 SSD or mounting screw")
		add("SSD inserted into the M.2 socket")
	}

	if strings.Contains(lowerGoal, "fuente") || strings.Contains(lowerGoal, "power supply") || strings.Contains(lowerGoal, "cable") || strings.Contains(lowerGoal, "atx") || strings.Contains(lowerGoal, "conector") || strings.Contains(lowerGoal, "connector") {
		add("24-pin ATX or EPS power connector on the motherboard")
		add("hand bringing a power cable toward a connector")
	}

	if strings.Contains(lowerGoal, "gpu") || strings.Contains(lowerGoal, "placa de video") || strings.Contains(lowerGoal, "pcie") || strings.Contains(lowerGoal, "gráfica") || strings.Contains(lowerGoal, "graphics") {
		add("visible PCIe x16 slot on the motherboard")
		add("graphics card aligned with the PCIe slot")
	}

	// 2. Dynamic candidate from the first active (in_progress or pending) task step
	for _, st := range steps {
		if st.Status == session.StepInProgress || st.Status == session.StepPending {
			add("action in progress: " + st.Title)
			break
		}
	}

	// 3. General workspace baseline candidates (always included for contrast)
	add("general view of an electronic board or component on the workbench")
	add("hand holding a tool or component in front of the camera")
	add("distant or blurry image with insufficient connector detail")

	return candidates
}
