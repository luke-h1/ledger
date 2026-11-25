#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

all=(auth accounts ledger prices chainsim chainwatcher withdrawals notifier documents gateway)
services=("${@:-${all[@]}}")

set -a
source .env
set +a

for svc in "${services[@]}"; do
  [[ " ${all[*]} " == *" ${svc} "* ]] || { echo "unknown service: ${svc}" >&2; exit 1; }
done

go build -o bin/ ./cmd/...

trap 'trap - EXIT INT TERM; kill 0' EXIT INT TERM

for svc in "${services[@]}"; do
  p=$(tr '[:lower:]' '[:upper:]' <<<"$svc")
  http_var="${p}_HTTP_ADDR"
  grpc_var="${p}_GRPC_ADDR"
  grpc_addr="${!grpc_var:-}"
  (
    export HTTP_ADDR="${!http_var}"
    [[ -n "$grpc_addr" ]] && export GRPC_ADDR=":${grpc_addr##*:}"
    "bin/${svc}" 2>&1 | sed -u "s/^/[${svc}] /"
  ) &
done

wait
