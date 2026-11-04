"""Whisper local STT provider stub (prepared for Hito 4)."""

from typing import Dict, Any


class WhisperProvider:
    def __init__(self, enabled: bool = False) -> None:
        self.enabled = enabled

    def status(self) -> Dict[str, Any]:
        return {
            "name": "whisper",
            "enabled": self.enabled,
            "stage": "hito_4_pending",
            "description": "Transcripción de voz offline faster-whisper/whisper.cpp (no instalado en Hito 1)",
        }

    def transcribe(self, audio_bytes: bytes, language: str = "es") -> Dict[str, Any]:
        raise NotImplementedError("STT local (Whisper) se implementará en el Hito 4.")
