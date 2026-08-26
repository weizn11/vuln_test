#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."
go run ./oracle/cmd/runone "$1"
