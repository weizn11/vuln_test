#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."

output="$(mktemp)"
trap 'rm -f "$output"' EXIT HUP INT TERM

set +e
go test ./oracle/regression -v -count=1 -timeout 15m >"$output" 2>&1
status=$?
set -e
cat "$output"
passed="$(awk '/D-[0-9][0-9] PASS duration_ms=/{count++} END{print count+0}' "$output")"
echo "SUMMARY $passed/24 passed"
exit "$status"
