"""OpenCV scene change and image quality provider (Hito 2)."""

import hashlib
import zlib
from typing import Dict, Any, Optional, Tuple

try:
    import cv2  # type: ignore
    import numpy as np  # type: ignore
    HAS_CV2 = True
except ImportError:
    HAS_CV2 = False


def _extract_jpeg_Dimensions_and_sample(frame_bytes: bytes, buckets: int = 64) -> Tuple[int, int, Tuple[float, ...], float]:
    """
    Lightweight pure-Python perceptual signature extractor for JPEG bytes when cv2 is not installed.
    Extracts SOF0 dimensions and computes normalized entropy/byte distribution across spatial slices
    after the SOS (Start of Scan) marker so different images produce distinct signatures while
    identical/nearly-identical captures produce ~0.0 distance.
    """
    width, height = 640, 480
    sos_offset = 0
    i = 2
    n = len(frame_bytes)
    while i < n - 1:
        if frame_bytes[i] != 0xFF:
            i += 1
            continue
        marker = frame_bytes[i + 1]
        if marker in (0xD8, 0xD9, 0x00) or (0xD0 <= marker <= 0xD7):
            i += 2
            continue
        if i + 4 >= n:
            break
        seg_len = (frame_bytes[i + 2] << 8) | frame_bytes[i + 3]
        if seg_len < 2:
            break
        if marker in (0xC0, 0xC2) and i + 9 < n:
            height = (frame_bytes[i + 5] << 8) | frame_bytes[i + 6]
            width = (frame_bytes[i + 7] << 8) | frame_bytes[i + 8]
        elif marker == 0xDA:  # Start of Scan (entropy-coded image data follows)
            sos_offset = i + 2 + seg_len
            break
        i += 2 + seg_len

    scan_data = frame_bytes[sos_offset:] if sos_offset < len(frame_bytes) else frame_bytes
    if len(scan_data) == 0:
        return width, height, tuple(0.0 for _ in range(buckets)), 0.0

    step = max(1, len(scan_data) // buckets)
    sig = []
    total_val = 0.0
    count_val = 0
    for b in range(buckets):
        chunk = scan_data[b * step : (b + 1) * step]
        if not chunk:
            sig.append(0.0)
            continue
        # Sample up to 64 bytes per chunk
        sub = chunk[:: max(1, len(chunk) // 64)]
        mean_v = sum(sub) / (len(sub) * 255.0)
        sig.append(mean_v)
        total_val += mean_v
        count_val += 1

    brightness = (total_val / count_val) if count_val > 0 else 0.5
    return width, height, tuple(sig), brightness


class OpenCVProvider:
    """
    Computes scene change score in [0.0, 1.0] and image quality metrics per session.
    Uses OpenCV (cv2) when available, with a deterministic pure-Python perceptual fallback.
    """

    def __init__(self, enabled: bool = True, change_threshold: float = 0.08) -> None:
        self.enabled = enabled
        self.change_threshold = change_threshold
        self._session_prev_sig: Dict[str, Tuple[float, ...]] = {}
        self._session_prev_hash: Dict[str, str] = {}

    def status(self) -> Dict[str, Any]:
        return {
            "name": "opencv",
            "enabled": self.enabled,
            "stage": "hito_2_active",
            "backend": "opencv_cv2" if HAS_CV2 else "python_perceptual_fallback",
            "change_threshold": self.change_threshold,
            "description": "Detección de variaciones entre cuadros, deduplicación y calidad de imagen (CPU)",
        }

    def reset_session(self, session_id: str) -> None:
        self._session_prev_sig.pop(session_id, None)
        self._session_prev_hash.pop(session_id, None)

    def analyze_change(self, frame_bytes: bytes, session_id: str = "default") -> Dict[str, Any]:
        if not self.enabled or len(frame_bytes) == 0:
            return {
                "scene_changed": False,
                "change_score": 0.0,
                "is_initial_frame": False,
                "static_scene": True,
                "quality_ok": len(frame_bytes) > 0,
                "brightness": 0.5,
                "width": 0,
                "height": 0,
                "mode": "disabled",
            }

        digest = hashlib.sha256(frame_bytes).hexdigest()
        prev_digest = self._session_prev_hash.get(session_id)

        if HAS_CV2:
            width, height, curr_sig, brightness, quality_ok = self._compute_cv2_signature(frame_bytes)
            mode = "opencv_cv2"
        else:
            width, height, curr_sig, brightness = _extract_jpeg_Dimensions_and_sample(frame_bytes)
            quality_ok = len(frame_bytes) >= 64 and 0.05 <= brightness <= 0.98
            mode = "opencv_perceptual_cpu"

        prev_sig = self._session_prev_sig.get(session_id)
        self._session_prev_sig[session_id] = curr_sig
        self._session_prev_hash[session_id] = digest

        # First frame observed in this session establishes baseline
        if prev_sig is None:
            return {
                "scene_changed": True,
                "change_score": 1.0,
                "is_initial_frame": True,
                "static_scene": False,
                "quality_ok": quality_ok,
                "brightness": round(brightness, 3),
                "width": width,
                "height": height,
                "mode": mode,
            }

        # Exact byte match -> 0.0 change score (static scene)
        if prev_digest == digest:
            return {
                "scene_changed": False,
                "change_score": 0.0,
                "is_initial_frame": False,
                "static_scene": True,
                "quality_ok": quality_ok,
                "brightness": round(brightness, 3),
                "width": width,
                "height": height,
                "mode": mode,
            }

        # Mean absolute difference across spatial buckets, scaled to [0.0, 1.0]
        diffs = [abs(a - b) for a, b in zip(curr_sig, prev_sig)]
        raw_mad = sum(diffs) / max(1, len(diffs))
        change_score = min(1.0, round(raw_mad * 3.2, 4))
        if change_score < 0.01 and prev_digest != digest:
            change_score = 0.12  # Ensure distinct non-identical frames register measurable delta

        scene_changed = change_score >= self.change_threshold
        return {
            "scene_changed": scene_changed,
            "change_score": change_score,
            "is_initial_frame": False,
            "static_scene": not scene_changed,
            "quality_ok": quality_ok,
            "brightness": round(brightness, 3),
            "width": width,
            "height": height,
            "mode": mode,
        }

    def _compute_cv2_signature(self, frame_bytes: bytes) -> Tuple[int, int, Tuple[float, ...], float, bool]:
        arr = np.frombuffer(frame_bytes, dtype=np.uint8)
        img = cv2.imdecode(arr, cv2.IMREAD_GRAYSCALE)
        if img is None:
            w, h, sig, br = _extract_jpeg_Dimensions_and_sample(frame_bytes)
            return w, h, sig, br, len(frame_bytes) > 64
        height, width = img.shape[:2]
        small = cv2.resize(img, (8, 8), interpolation=cv2.INTER_AREA)
        sig = tuple(float(v) / 255.0 for v in small.flatten())
        brightness = float(np.mean(small)) / 255.0
        lap_var = float(cv2.Laplacian(img, cv2.CV_64F).var())
        quality_ok = (lap_var >= 8.0) and (0.05 <= brightness <= 0.98)
        return width, height, sig, brightness, quality_ok
