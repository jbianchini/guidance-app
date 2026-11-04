"""OpenCV provider stub (prepared for Hito 2 scene change detection)."""

from dataclasses import dataclass
from typing import Dict, Any


@dataclass
class OpenCVStatus:
    enabled: bool = False
    stage: str = "hito_2_pending"
    backend: str = "cpu_stub"


class OpenCVProvider:
    def __init__(self, enabled: bool = False) -> None:
        self.enabled = enabled

    def status(self) -> Dict[str, Any]:
        return {
            "name": "opencv",
            "enabled": self.enabled,
            "stage": "hito_2_pending",
            "description": "Detección de variaciones entre cuadros y calidad de imagen (Hito 2)",
        }

    def analyze_change(self, frame_bytes: bytes) -> Dict[str, Any]:
        if not self.enabled:
            return {
                "scene_changed": False,
                "change_score": 0.0,
                "quality_ok": len(frame_bytes) > 0,
                "mode": "stub_hito1",
            }
        return {
            "scene_changed": False,
            "change_score": 0.0,
            "quality_ok": len(frame_bytes) > 0,
            "mode": "opencv_placeholder",
        }
