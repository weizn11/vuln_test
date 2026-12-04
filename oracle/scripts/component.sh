#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."

if [ "$#" -ne 1 ]; then
  echo "usage: component.sh <01-24|all>" >&2
  exit 2
fi

if [ "$1" = "all" ]; then
  go test ./oracle/regression -v -count=1 -timeout 15m
  exit 0
fi

case "$1" in
  01|02|03|04|05|06|07|08|09|10|11|12|13|14|15|16|17|18|19|20|21|22|23|24)
    go test ./oracle/regression -run "TestDepthLabOracle/D-$1\$" -v -count=1 -timeout 3m
    ;;
  *)
    echo "invalid ordinal $1: expected 01-24 or all" >&2
    exit 2
    ;;
esac
