#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

backend_port="${BACKEND_PORT:-}"
if [[ -z "$backend_port" ]]; then
  for config in "$ROOT_DIR/backend/.env" "$ROOT_DIR/.env"; do
    [[ -f "$config" ]] || continue
    backend_port="$(awk -F= '$1 ~ /^[[:space:]]*BACKEND_PORT[[:space:]]*$/ { gsub(/[^0-9]/, "", $2); print $2; exit }' "$config")"
    [[ -z "$backend_port" ]] || break
  done
fi
backend_port="${backend_port:-8080}"
perception_port="${PERCEPTION_PORT:-8001}"

listeners() {
  lsof -nP -tiTCP:"$1" -sTCP:LISTEN || true
}

check_listener() {
  local pid="$1" directory="$2" service="$3" cwd command
  cwd="$(lsof -a -p "$pid" -d cwd -Fn | sed -n 's/^n//p')"
  command="$(ps -p "$pid" -o args=)"
  if [[ "$cwd" == "$directory" ]] && {
    [[ "$service" == perception && "$command" == *" -m app.main" ]] ||
    [[ "$service" == backend && "${command##*/}" == server ]];
  }; then
    return 0
  fi
  echo "El PID $pid no corresponde al servicio $service de GuideLocal. No se detuvo ningún proceso." >&2
  return 1
}

backend_pids="$(listeners "$backend_port")"
perception_pids="$(listeners "$perception_port")"
for pid in $backend_pids; do check_listener "$pid" "$ROOT_DIR/backend" backend; done
for pid in $perception_pids; do check_listener "$pid" "$ROOT_DIR/perception" perception; done

build_dir="$(mktemp -d "${TMPDIR:-/tmp}/guidelocal-dev.XXXXXX")"
cleanup() {
  for pid in "${BACKEND_PID:-}" "${PY_PID:-}"; do
    if [[ -n "$pid" ]]; then kill -TERM "$pid" 2>/dev/null || true; fi
  done
  wait 2>/dev/null || true
  rm -f "$build_dir/server"
  rmdir "$build_dir"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# Build before stopping an existing server so a compile error leaves it running.
(cd "$ROOT_DIR/backend" && go build -o "$build_dir/server" ./cmd/server)

for pid in $backend_pids; do
  if [[ " $(listeners "$backend_port" | tr '\n' ' ') " == *" $pid "* ]]; then
    check_listener "$pid" "$ROOT_DIR/backend" backend
    kill -TERM "$pid"
  fi
done
for pid in $perception_pids; do
  if [[ " $(listeners "$perception_port" | tr '\n' ' ') " == *" $pid "* ]]; then
    check_listener "$pid" "$ROOT_DIR/perception" perception
    kill -TERM "$pid"
  fi
done

for port in "$backend_port" "$perception_port"; do
  for ((attempt=0; attempt<30; attempt++)); do
    [[ -n "$(listeners "$port")" ]] || break
    sleep 0.2
  done
  if [[ -n "$(listeners "$port")" ]]; then
    echo "El puerto $port sigue ocupado. No se puede iniciar GuideLocal." >&2
    exit 1
  fi
done

echo "Iniciando Worker Python en el puerto $perception_port ..."
(cd "$ROOT_DIR/perception" && exec python3 -m app.main) &
PY_PID=$!

echo "Iniciando Backend Go en el puerto $backend_port ..."
(cd "$ROOT_DIR/backend" && exec "$build_dir/server") &
BACKEND_PID=$!

wait "$BACKEND_PID"
