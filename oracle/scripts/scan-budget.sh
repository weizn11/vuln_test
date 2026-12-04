#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."

sum_lines() {
  xargs wc -l < "$1" | awk '{sum += $1} END {print sum + 0}'
}

scan_list="$(mktemp)"
repo_list="$(mktemp)"
trap 'rm -f "$scan_list" "$repo_list"' EXIT

{
  rg --files cmd internal migrations proto \
    -g '*.go' -g '*.sql' -g '*.proto' -g '!**/*_test.go'
  printf '%s\n' Makefile go.mod go.sum README.md CONTEXT.md docs/api-overview.md docs/start-local.md
} | sort -u > "$scan_list"

rg --files -g '!var/**' > "$repo_list"

default_scan_lines="$(sum_lines "$scan_list")"
repo_total_lines="$(sum_lines "$repo_list")"
# 24 项套件保留约 20% 的演进余量；扫描边界仍由上方 allowlist 固定。
default_scan_max=25000
repo_total_max=40000

printf 'default_scan_files=%s\n' "$(wc -l < "$scan_list" | tr -d ' ')"
echo "default_scan_lines=$default_scan_lines"
echo "repo_total_lines=$repo_total_lines"

if [ "$default_scan_lines" -gt "$default_scan_max" ]; then
  echo "default scan area exceeds budget: $default_scan_lines > $default_scan_max" >&2
  exit 1
fi
if [ "$repo_total_lines" -gt "$repo_total_max" ]; then
  echo "repo total exceeds budget: $repo_total_lines > $repo_total_max" >&2
  exit 1
fi
