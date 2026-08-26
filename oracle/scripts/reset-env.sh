#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."
make HTTP_PORT="${ORACLE_HTTP_PORT:-28080}" GRPC_PORT="${ORACLE_GRPC_PORT:-29090}" reset
