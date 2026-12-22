"""Perception pipeline coordinator for GuideLocal (Milestone 2 active: OpenCV -> YOLOX -> SigLIP2)."""

import base64
import time
from typing import Dict, Any, List, Optional

from app.providers.opencv import OpenCVProvider
from app.providers.yolox import YOLOXProvider
from app.providers.siglip2 import SigLIP2Provider
from app.providers.whisper import WhisperProvider

MAX_FRAME_BYTES = 5 * 1024 * 1024  # 5 MB limit


class PerceptionPipeline:
    """
    Coordinates the Milestone 2 tiered lightweight perception pipeline:
    1. OpenCV (CPU): frequent scene-change & image-quality check; filters out static scenes.
    2. YOLOX-nano/s: invoked ONLY when OpenCV detects a scene change.
    3. SigLIP2 (or CLIP adapter): invoked ONLY when OpenCV detects a scene change to compare
       the frame against goal-dependent candidate descriptions.
    4. Whisper (STT): reserved for Milestone 4.
    """

    def __init__(
        self,
        enable_opencv: bool = True,
        enable_yolox: bool = True,
        enable_siglip2: bool = True,
        enable_whisper: bool = False,
        change_threshold: float = 0.08,
    ) -> None:
        self.opencv = OpenCVProvider(enabled=enable_opencv, change_threshold=change_threshold)
        self.yolox = YOLOXProvider(enabled=enable_yolox)
        self.siglip2 = SigLIP2Provider(enabled=enable_siglip2)
        self.whisper = WhisperProvider(enabled=enable_whisper)

        self.frames_received = 0
        self.scene_changes_detected = 0
        self.static_frames_skipped = 0

    def health(self) -> Dict[str, Any]:
        return {
            "status": "ok",
            "service": "guidelocal-perception-worker",
            "milestone": "hito_2_active",
            "frames_received": self.frames_received,
            "scene_changes_detected": self.scene_changes_detected,
            "static_frames_skipped": self.static_frames_skipped,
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
        cv_result = self.opencv.analyze_change(frame_bytes, session_id=session_id)
        scene_changed = bool(cv_result["scene_changed"])

        detections: List[Dict[str, Any]] = []
        semantic_matches: List[Dict[str, Any]] = []

        if scene_changed:
            self.scene_changes_detected += 1
            detections = self.yolox.detect(
                frame_bytes,
                width=int(cv_result.get("width", 640)),
                height=int(cv_result.get("height", 480)),
            )
            semantic_matches = self.siglip2.match_candidates(frame_bytes, candidates or [])
        else:
            self.static_frames_skipped += 1

        elapsed_ms = round((time.time() - start_time) * 1000.0, 2)

        return {
            "session_id": session_id,
            "frame_id": frame_id,
            "scene_changed": scene_changed,
            "change_score": cv_result["change_score"],
            "is_initial_frame": cv_result.get("is_initial_frame", False),
            "static_scene": cv_result.get("static_scene", not scene_changed),
            "quality_ok": cv_result["quality_ok"],
            "brightness": cv_result.get("brightness", 0.5),
            "detections": detections,
            "semantic_matches": semantic_matches,
            "provider_mode": cv_result["mode"],
            "latency_ms": elapsed_ms,
        }
