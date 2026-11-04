"""SigLIP2 / semantic embedding adapter stub (prepared for Hito 2)."""

from typing import Dict, Any, List


class SigLIP2Provider:
    """Adapter for zero-shot image-text matching (SigLIP2 primary, CLIP optional adapter)."""

    def __init__(self, enabled: bool = False, backend: str = "siglip2") -> None:
        self.enabled = enabled
        self.backend = backend

    def status(self) -> Dict[str, Any]:
        return {
            "name": self.backend,
            "enabled": self.enabled,
            "stage": "hito_2_pending",
            "description": "Comparación imagen-descripción candidata SigLIP2 (no instalado en Hito 1)",
        }

    def match_candidates(self, frame_bytes: bytes, candidates: List[str]) -> List[Dict[str, Any]]:
        return []
