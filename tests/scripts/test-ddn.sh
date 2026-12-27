#!/bin/bash
# Run unit tests and DDN integration tests against services in Docker Compose.
# The script can be called from any directory, or with make:
# make test-ddn
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

cleanup() {
    (cd "$ROOT_DIR/tests/ddn" && docker compose down --remove-orphans -v)
}

trap cleanup EXIT

(cd "$ROOT_DIR/tests/ddn" && docker compose up -d --build plugin)

export DDN_ENGINE_HOST=http://localhost:3280
export GRAPHQL_SERVER_URL=http://localhost:3280/graphql

make -C "$ROOT_DIR" test
