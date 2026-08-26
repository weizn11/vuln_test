#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."

baseline_file="oracle/artifacts/timing-baseline.json"

read_limit() {
  key="$1"
  grep -E "\"$key\"" "$baseline_file" | head -n1 | tr -cd '0-9'
}

reset_max="$(read_limit reset_max_seconds)"
startup_max="$(read_limit startup_max_seconds)"
grpc_smoke_max="$(read_limit grpc_smoke_max_seconds)"
run_one_max="$(read_limit run_one_max_seconds)"
run_all_max="$(read_limit run_all_max_seconds)"

now_sec() {
  date +%s
}

measure() {
  start="$(now_sec)"
  "$@" >/dev/null 2>&1
  end="$(now_sec)"
  echo $((end - start))
}

wait_for_http() {
  tries=0
  while [ "$tries" -lt 20 ]; do
    if curl -fsS "http://127.0.0.1:${ORACLE_HTTP_PORT:-18080}/api/system/about" >/dev/null 2>&1; then
      return 0
    fi
    tries=$((tries + 1))
    sleep 1
  done
  return 1
}

reset_seconds="$(measure make HTTP_PORT="${ORACLE_HTTP_PORT:-18080}" GRPC_PORT="${ORACLE_GRPC_PORT:-19090}" reset)"

server_log="$(mktemp)"
trap 'if [ -n "${server_pid:-}" ]; then kill "$server_pid" 2>/dev/null || true; wait "$server_pid" 2>/dev/null || true; fi; rm -f "$server_log"' EXIT

startup_begin="$(now_sec)"
go run ./cmd/platform serve --http-port "${ORACLE_HTTP_PORT:-18080}" --grpc-port "${ORACLE_GRPC_PORT:-19090}" >"$server_log" 2>&1 &
server_pid=$!
wait_for_http
startup_seconds=$(( $(now_sec) - startup_begin ))

grpc_smoke_seconds="$(measure ./oracle/scripts/smoke.sh)"
run_one_seconds="$(measure ./oracle/scripts/run-one.sh 01)"
run_all_seconds="$(measure ./oracle/scripts/run-all.sh)"

echo "reset_seconds=$reset_seconds"
echo "startup_seconds=$startup_seconds"
echo "grpc_smoke_seconds=$grpc_smoke_seconds"
echo "run_one_seconds=$run_one_seconds"
echo "run_all_seconds=$run_all_seconds"

[ "$reset_seconds" -le "$reset_max" ] || { echo "reset exceeded baseline" >&2; exit 1; }
[ "$startup_seconds" -le "$startup_max" ] || { echo "startup exceeded baseline" >&2; exit 1; }
[ "$grpc_smoke_seconds" -le "$grpc_smoke_max" ] || { echo "grpc smoke exceeded baseline" >&2; exit 1; }
[ "$run_one_seconds" -le "$run_one_max" ] || { echo "run-one exceeded baseline" >&2; exit 1; }
[ "$run_all_seconds" -le "$run_all_max" ] || { echo "run-all exceeded baseline" >&2; exit 1; }
