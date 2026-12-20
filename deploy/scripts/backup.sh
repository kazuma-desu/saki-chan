#!/usr/bin/env bash
# Writes a new timestamped folder under BACKUP_DIR (default ./backups). Old backups are never pruned.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

umask 077
dest="${BACKUP_DIR:-backups}/$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$(dirname "$dest")"
mkdir "$dest"

dc exec -T db pg_dump -U saki -Fc saki >"$dest/db.dump"
dc exec -T app ./app catalog:export >"$dest/catalog.json"
dc exec -T app tar -C /app/storage -cf - . >"$dest/storage.tar"
touch "$dest/complete"

echo "Backup written to $dest"
echo "Keep APP_KEY from deploy/.env with it: provider API keys cannot be decrypted without it."
