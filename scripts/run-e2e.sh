#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

compose=(docker compose -f infrastructure/compose/docker-compose.yml --profile core --profile apps)

if [[ -z "${E2E_KEEP:-}" ]]; then
  trap '"${compose[@]}" down -v' EXIT
fi

"${compose[@]}" up -d --build --wait

make test-integration

echo "e2e passed"
