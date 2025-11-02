#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET_DIR="${ROOT_DIR}/target"
OUTPUT="${TARGET_DIR}/mem-mcp"

mkdir -p "${TARGET_DIR}"

echo "Building mem-mcp -> ${OUTPUT}" >&2
go build -o "${OUTPUT}" "$@" "${ROOT_DIR}"
