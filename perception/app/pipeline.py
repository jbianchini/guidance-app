"""Perception pipeline coordinator for GuideLocal (prepared for Hito 2/4)."""

import base64
import time
from typing import Dict, Any, List, Optional

from app.providers.opencv import OpenCVProvider
from app.providers.yolox import YOLOXProvider
from app.providers.siglip2 import SigLIP2Provider
from app.providers.whisper import WhisperProvider

MAX_FRAME_BYTES = 5 * 1024 * 1024  # 5 MB limit


class PerceptionPipeline:
    def __init__(
        self,
        enable_opencv: bool = False,
        enable_yolox: bool = False,
        enable_siglip2: bool = False,
        enable_whisper: bool = False,
    ) -> None:
        self.opencv = OpenCVProvider(enabled=enable_opencv)
        self.yolox = YOLOXProvider(enabled=enable_yolox)
        self.siglip2 = SigLIP2Provider(enabled=enable_siglip2)
        self.whisper = WhisperProvider(enabled=enable_whisper)
        self.frames_received = 0

    def health(self) -> Dict[str, Any]:
        return {
            "status": "ok",
            "service": "guidelocal-perception-worker",
            "milestone": "hito_1_prepared",
            "frames_received": self.frames_received,
            "providers": {
                "opencv": self.opencv.status(),
                "yolox": self.yolox.status(),
                "siglip2": self.siglip2.status(),
                "whisper": self.whisper.status(),
            },
        }

    def analyze_frame(
        self,
        session_id: str,
        frame_id: str,
        image_base64: str,
        candidates: Optional[List[str]] = None,
    ) -> Dict[str, Any]:
        start_time = time.time()
        if not session_id or not frame_id:
            raise ValueError("session_id and frame_id are required")
        if not image_base64:
            raise ValueError("image_base64 is required")

        try:
            frame_bytes = base64.b64decode(image_base64, validate=True)
        except Exception as exc:
            raise ValueError(f"invalid base64 image payload: {exc}") from exc

        if len(frame_bytes) == 0:
            raise ValueError("empty image payload")
        if len(frame_bytes) > MAX_FRAME_BYTES:
            raise ValueError(f"frame exceeds maximum allowed size ({MAX_FRAME_BYTES} bytes)")

        self.frames_received += 1
        cv_result = self.opencv.analyze_change(frame_bytes)
        detections = self.yolox.detect(frame_bytes)
        semantic_matches = self.siglip2.match_candidates(frame_bytes, candidates or [])
        elapsed_ms = round((time.time() - start_time) * 1000.0, 2)

        return {
            "session_id": session_id,
            "frame_id": frame_id,
            "scene_changed": cv_result["scene_changed"],
            "change_score": cv_result["change_score"],
            "quality_ok": cv_result["quality_ok"],
            "detections": detections,
            "semantic_matches": semantic_matches,
            "provider_mode": cv_result["mode"],
            "latency_ms": elapsed_ms,
        }
