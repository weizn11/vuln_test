#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."

sum_lines() {
  xargs wc -l < "$1" | awk '{sum += $1} END {print sum + 0}'
}

scan_list="$(mktemp)"
repo_list="$(mktemp)"
trap 'rm -f "$scan_list" "$repo_list"' EXIT

rg --files \
  -g '!oracle/**' \
  -g '!specs/**' \
  -g '!var/**' \
  > "$scan_list"

rg --files \
  -g '!var/**' \
  > "$repo_list"

default_scan_lines="$(sum_lines "$scan_list")"
repo_total_lines="$(sum_lines "$repo_list")"

default_scan_max=25000
repo_total_max=30000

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
