#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

cleanup() {
  if [[ -n "${PY_PID:-}" ]]; then
    kill "${PY_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT INT TERM

echo "Iniciando Worker Python en http://127.0.0.1:8001 ..."
(cd "$ROOT_DIR/perception" && python3 -m app.main) &
PY_PID=$!

echo "Iniciando Backend Go en http://127.0.0.1:8080 ..."
cd "$ROOT_DIR/backend"
go run ./cmd/server
