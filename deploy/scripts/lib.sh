#!/usr/bin/env bash
cd "$(dirname "${BASH_SOURCE[0]}")/../.." || exit 1

ENGINE=${SAKI_ENGINE:-docker}
[ -f deploy/.env ] || { echo "deploy/.env is missing; copy deploy/env.example first" >&2; exit 1; }

compose_files=(-f compose.yaml)
if [ -n "${SAKI_PRODUCTION:-}" ]; then
    compose_files+=(-f deploy/compose.production.yaml)
fi

dc() {
    "$ENGINE" compose -p "${COMPOSE_PROJECT_NAME:-saki}" --env-file deploy/.env "${compose_files[@]}" "$@"
}
