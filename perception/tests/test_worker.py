"""Unit tests for the GuideLocal Python perception worker (Hito 2)."""

import base64
import unittest

from app.pipeline import PerceptionPipeline


def _make_fake_jpeg(fill_byte: int, length: int = 2048) -> str:
    payload = b"\xff\xd8\xff\xda\x00\x08\x01\x01\x00\x00?\x00" + bytes([fill_byte]) * length + b"\xff\xd9"
    return base64.b64encode(payload).decode("ascii")


class TestPerceptionWorkerHito2(unittest.TestCase):
    def setUp(self) -> None:
        self.pipeline = PerceptionPipeline(
            enable_opencv=True,
            enable_yolox=True,
            enable_siglip2=True,
            enable_whisper=False,
        )

    def test_health_reports_hito2_active_providers(self) -> None:
        health = self.pipeline.health()
        self.assertEqual(health["status"], "ok")
        self.assertEqual(health["milestone"], "hito_2_active")
        providers = health["providers"]
        self.assertTrue(providers["opencv"]["enabled"])
        self.assertTrue(providers["yolox"]["enabled"])
        self.assertTrue(providers["siglip2"]["enabled"])
        self.assertFalse(providers["whisper"]["enabled"])

    def test_initial_frame_triggers_yolox_and_siglip2_then_static_scene_is_skipped(self) -> None:
        encoded_a = _make_fake_jpeg(120)
        candidates = [
            "placa madre con ranuras DIMM de memoria RAM visibles",
            "mano sosteniendo un módulo de memoria RAM",
            "herramienta sobre la mesa",
        ]

        # 1. First frame of session: baseline scene change -> triggers YOLOX & SigLIP2
        res1 = self.pipeline.analyze_frame(
            session_id="sess-hito2",
            frame_id="frame-1",
            image_base64=encoded_a,
            candidates=candidates,
        )
        self.assertTrue(res1["scene_changed"])
        self.assertTrue(res1["is_initial_frame"])
        self.assertFalse(res1["static_scene"])
        self.assertEqual(len(res1["detections"]), 1)
        self.assertGreaterEqual(len(res1["semantic_matches"]), 1)

        # 2. Second identical frame on same session: static scene -> skips YOLOX & SigLIP2!
        res2 = self.pipeline.analyze_frame(
            session_id="sess-hito2",
            frame_id="frame-2",
            image_base64=encoded_a,
            candidates=candidates,
        )
        self.assertFalse(res2["scene_changed"])
        self.assertEqual(res2["change_score"], 0.0)
        self.assertTrue(res2["static_scene"])
        self.assertEqual(res2["detections"], [])
        self.assertEqual(res2["semantic_matches"], [])
        self.assertEqual(self.pipeline.static_frames_skipped, 1)

        # 3. Third frame with visually different content -> triggers scene_changed again!
        encoded_b = _make_fake_jpeg(240)
        res3 = self.pipeline.analyze_frame(
            session_id="sess-hito2",
            frame_id="frame-3",
            image_base64=encoded_b,
            candidates=candidates,
        )
        self.assertTrue(res3["scene_changed"])
        self.assertGreaterEqual(res3["change_score"], 0.08)
        self.assertFalse(res3["static_scene"])
        self.assertEqual(len(res3["detections"]), 1)
        self.assertGreaterEqual(len(res3["semantic_matches"]), 1)

    def test_providers_can_be_disabled_independently(self) -> None:
        custom = PerceptionPipeline(
            enable_opencv=True,
            enable_yolox=False,
            enable_siglip2=False,
            enable_whisper=False,
        )
        res = custom.analyze_frame(
            session_id="sess-disabled",
            frame_id="frame-1",
            image_base64=_make_fake_jpeg(90),
            candidates=["placa madre"],
        )
        self.assertTrue(res["scene_changed"])
        self.assertEqual(res["detections"], [])
        self.assertEqual(res["semantic_matches"], [])

    def test_analyze_frame_rejects_invalid_base64(self) -> None:
        with self.assertRaises(ValueError):
            self.pipeline.analyze_frame(
                session_id="sess-123",
                frame_id="frame-456",
                image_base64="!!!not-base64!!!",
            )


if __name__ == "__main__":
    unittest.main()
