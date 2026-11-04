#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "==> 1. Tests unitarios Backend (Go)..."
(cd "$ROOT_DIR/backend" && go test ./... -v)

echo "==> 2. Smoke Test E2E con fixture JPEG (Modo Mock)..."
(cd "$ROOT_DIR/backend" && go run ./cmd/smoke -mock=true)

echo "==> 3. Tests unitarios Worker Percepcion (Python)..."
(cd "$ROOT_DIR/perception" && python3 -m unittest discover -s tests -v)

echo "==> 4. Tests unitarios Frontend (Node/TS)..."
(cd "$ROOT_DIR/frontend" && npm test)
