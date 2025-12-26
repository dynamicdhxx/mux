#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

if ! command -v protoc >/dev/null 2>&1; then
  echo "protoc not found; install protobuf compiler" >&2
  exit 1
fi

protoc --go_out=. --go-grpc_out=. api/proto/workflow.proto


