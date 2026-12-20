#!/usr/bin/env bash
# Backs up, rebuilds the image from the current checkout, runs migrations, then recreates the services.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

deploy/scripts/backup.sh
if [ -z "${SAKI_IMAGE:-}" ]; then
    dc build app
fi
dc stop app worker scheduler
dc run --rm --no-deps migrate
dc up -d
dc ps
