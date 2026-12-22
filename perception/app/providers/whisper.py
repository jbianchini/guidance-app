"""Whisper local STT provider stub (prepared for Milestone 4)."""

from typing import Dict, Any


class WhisperProvider:
    def __init__(self, enabled: bool = False) -> None:
        self.enabled = enabled

    def status(self) -> Dict[str, Any]:
        return {
            "name": "whisper",
            "enabled": self.enabled,
            "stage": "hito_4_pending",
            "description": "Offline faster-whisper/whisper.cpp transcription (not installed in Milestone 1)",
        }

    def transcribe(self, audio_bytes: bytes, language: str = "es") -> Dict[str, Any]:
        raise NotImplementedError("Local STT (Whisper) is planned for Milestone 4.")
