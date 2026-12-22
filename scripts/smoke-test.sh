#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "==> 1. Backend unit tests (Go)..."
(cd "$ROOT_DIR/backend" && go test ./... -v)

echo "==> 2. E2E smoke test with a JPEG fixture (Mock mode)..."
(cd "$ROOT_DIR/backend" && go run ./cmd/smoke -mock=true)

echo "==> 3. Perception worker unit tests (Python)..."
(cd "$ROOT_DIR/perception" && python3 -m unittest discover -s tests -v)

echo "==> 4. Frontend unit tests (Node/TS)..."
(cd "$ROOT_DIR/frontend" && npm test)
