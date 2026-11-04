"""YOLOX provider stub (prepared for Hito 2 object detection)."""

from typing import Dict, Any, List


class YOLOXProvider:
    def __init__(self, enabled: bool = False) -> None:
        self.enabled = enabled

    def status(self) -> Dict[str, Any]:
        return {
            "name": "yolox",
            "enabled": self.enabled,
            "stage": "hito_2_pending",
            "description": "Detección de objetos conocidos YOLOX-nano/s (no instalado en Hito 1)",
        }

    def detect(self, frame_bytes: bytes) -> List[Dict[str, Any]]:
        return []
