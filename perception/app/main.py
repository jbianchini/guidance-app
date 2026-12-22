"""HTTP server for the GuideLocal Python perception worker (127.0.0.1:8001, Milestone 2)."""

import json
import os
import sys
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from typing import Any, Dict, Tuple

from app.pipeline import PerceptionPipeline, MAX_FRAME_BYTES

MAX_BODY_BYTES = MAX_FRAME_BYTES * 2  # Allow base64 overhead


def log_json(level: str, msg: str, **fields: Any) -> None:
    record = {
        "timestamp": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "level": level,
        "service": "perception-worker",
        "message": msg,
        **fields,
    }
    sys.stdout.write(json.dumps(record, ensure_ascii=False) + "\n")
    sys.stdout.flush()


def create_handler(pipeline: PerceptionPipeline):
    class PerceptionRequestHandler(BaseHTTPRequestHandler):
        def _send_json(self, status_code: int, payload: Dict[str, Any]) -> None:
            raw = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            self.send_response(status_code)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)

        def _read_json(self) -> Tuple[Dict[str, Any], int]:
            length_str = self.headers.get("Content-Length", "0")
            try:
                length = int(length_str)
            except ValueError:
                return {"error": "Invalid Content-Length header"}, 400
            if length <= 0:
                return {"error": "Empty request body"}, 400
            if length > MAX_BODY_BYTES:
                return {"error": "Payload too large"}, 413
            raw = self.rfile.read(length)
            try:
                return json.loads(raw.decode("utf-8")), 200
            except Exception as exc:
                return {"error": f"Malformed JSON: {exc}"}, 400

        def do_GET(self) -> None:
            if self.path == "/health":
                self._send_json(200, pipeline.health())
                return
            self._send_json(404, {"error": "Not found"})

        def do_POST(self) -> None:
            if self.path == "/analyze/frame":
                body, status = self._read_json()
                if status != 200:
                    self._send_json(status, body)
                    return
                try:
                    result = pipeline.analyze_frame(
                        session_id=str(body.get("session_id", "")),
                        frame_id=str(body.get("frame_id", "")),
                        image_base64=str(body.get("image_base64", "")),
                        candidates=body.get("candidates"),
                    )
                    self._send_json(200, result)
                except ValueError as exc:
                    self._send_json(400, {"error": str(exc)})
                except Exception as exc:
                    log_json("ERROR", "Unexpected error in /analyze/frame", error=str(exc))
                    self._send_json(500, {"error": "Internal perception worker error"})
                return

            if self.path == "/transcribe":
                self._send_json(
                    501,
                    {
                        "error": "Offline transcription (Whisper) is planned for Milestone 4.",
                        "stage": "hito_4_pending",
                    },
                )
                return

            self._send_json(404, {"error": "Not found"})

        def log_message(self, fmt: str, *args: Any) -> None:
            log_json("INFO", fmt % args, client=self.client_address[0], path=self.path)

    return PerceptionRequestHandler


def build_server(host: str = "127.0.0.1", port: int = 8001) -> ThreadingHTTPServer:
    pipeline = PerceptionPipeline(
        enable_opencv=os.getenv("PERCEPTION_ENABLE_OPENCV", "true").lower() == "true",
        enable_yolox=os.getenv("PERCEPTION_ENABLE_YOLOX", "true").lower() == "true",
        enable_siglip2=os.getenv("PERCEPTION_ENABLE_SIGLIP2", "true").lower() == "true",
        enable_whisper=os.getenv("PERCEPTION_ENABLE_WHISPER", "false").lower() == "true",
        change_threshold=float(os.getenv("PERCEPTION_CHANGE_THRESHOLD", "0.08")),
    )
    handler_cls = create_handler(pipeline)
    return ThreadingHTTPServer((host, port), handler_cls)


def main() -> None:
    host = os.getenv("PERCEPTION_HOST", "127.0.0.1")
    port = int(os.getenv("PERCEPTION_PORT", "8001"))
    server = build_server(host, port)
    log_json("INFO", "Starting GuideLocal Python perception worker (Milestone 2)", host=host, port=port)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        log_json("INFO", "Shutting down GuideLocal Python perception worker")
        server.server_close()


if __name__ == "__main__":
    main()
