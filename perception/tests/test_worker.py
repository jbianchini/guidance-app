"""Unit tests for the GuideLocal Python perception worker (Hito 0 & Hito 1)."""

import base64
import unittest

from app.pipeline import PerceptionPipeline


class TestPerceptionWorker(unittest.TestCase):
    def setUp(self) -> None:
        self.pipeline = PerceptionPipeline()

    def test_health_reports_prepared_providers(self) -> None:
        health = self.pipeline.health()
        self.assertEqual(health["status"], "ok")
        self.assertEqual(health["milestone"], "hito_1_prepared")
        providers = health["providers"]
        self.assertFalse(providers["opencv"]["enabled"])
        self.assertFalse(providers["yolox"]["enabled"])
        self.assertFalse(providers["siglip2"]["enabled"])
        self.assertFalse(providers["whisper"]["enabled"])

    def test_analyze_frame_valid_payload(self) -> None:
        sample_jpeg = b"\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00\xff\xd9"
        encoded = base64.b64encode(sample_jpeg).decode("ascii")
        result = self.pipeline.analyze_frame(
            session_id="sess-123",
            frame_id="frame-456",
            image_base64=encoded,
            candidates=["placa madre", "memoria ram"],
        )
        self.assertEqual(result["session_id"], "sess-123")
        self.assertEqual(result["frame_id"], "frame-456")
        self.assertFalse(result["scene_changed"])
        self.assertEqual(result["change_score"], 0.0)
        self.assertTrue(result["quality_ok"])
        self.assertEqual(result["detections"], [])
        self.assertEqual(result["semantic_matches"], [])
        self.assertEqual(self.pipeline.frames_received, 1)

    def test_analyze_frame_rejects_invalid_base64(self) -> None:
        with self.assertRaises(ValueError):
            self.pipeline.analyze_frame(
                session_id="sess-123",
                frame_id="frame-456",
                image_base64="!!!not-base64!!!",
            )

    def test_analyze_frame_rejects_missing_ids(self) -> None:
        with self.assertRaises(ValueError):
            self.pipeline.analyze_frame(
                session_id="",
                frame_id="frame-456",
                image_base64="aGVsbG8=",
            )


if __name__ == "__main__":
    unittest.main()
