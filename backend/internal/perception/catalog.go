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
	if strings.Contains(lowerGoal, "ram") || strings.Contains(lowerGoal, "dimm") || strings.Contains(lowerGoal, "memoria") {
		add("placa madre con ranuras DIMM de memoria RAM visibles")
		add("mano sosteniendo o acercando un módulo de memoria RAM")
		add("módulo de memoria RAM alineado sobre la ranura DIMM")
	}

	if strings.Contains(lowerGoal, "ssd") || strings.Contains(lowerGoal, "m.2") || strings.Contains(lowerGoal, "nvme") || strings.Contains(lowerGoal, "disco") {
		add("conector M.2 NVMe visible sobre la placa madre")
		add("mano sosteniendo unidad SSD M.2 o tornillo de fijación")
		add("unidad SSD insertada en el zócalo M.2")
	}

	if strings.Contains(lowerGoal, "fuente") || strings.Contains(lowerGoal, "cable") || strings.Contains(lowerGoal, "atx") || strings.Contains(lowerGoal, "conector") {
		add("conector de alimentación ATX de 24 pines o EPS en placa madre")
		add("mano acercando cable de alimentación a un conector")
	}

	if strings.Contains(lowerGoal, "gpu") || strings.Contains(lowerGoal, "placa de video") || strings.Contains(lowerGoal, "pcie") || strings.Contains(lowerGoal, "gráfica") {
		add("ranura PCIe x16 visible en la placa madre")
		add("tarjeta gráfica alineada con la ranura PCIe")
	}

	// 2. Dynamic candidate from the first active (in_progress or pending) task step
	for _, st := range steps {
		if st.Status == session.StepInProgress || st.Status == session.StepPending {
			add("acción en curso: " + st.Title)
			break
		}
	}

	// 3. General workspace baseline candidates (always included for contrast)
	add("vista general de placa electrónica o componente sobre la mesa de trabajo")
	add("mano sosteniendo una herramienta o componente frente a la cámara")
	add("imagen lejana, borrosa o sin detalle suficiente de los conectores")

	return candidates
}
