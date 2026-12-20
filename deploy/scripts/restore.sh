#!/usr/bin/env bash
# Restores db.dump from a backup folder into an EMPTY database. It refuses to touch a database that already has tables.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

backup=${1:?usage: restore.sh BACKUP_DIR --yes}
[ "${2:-}" = "--yes" ] || { echo "pass --yes to confirm the restore" >&2; exit 1; }
[ -s "$backup/db.dump" ] && [ -f "$backup/complete" ] || { echo "Missing or incomplete backup: $backup" >&2; exit 1; }

dc up -d db
for attempt in {1..60}; do
    if dc exec -T db pg_isready -h 127.0.0.1 -U saki -d saki >/dev/null; then
        break
    fi
    if [ "$attempt" -eq 60 ]; then
        echo "Database did not become ready within 60 attempts." >&2
        exit 1
    fi
    sleep 1
done

tables=$(dc exec -T db psql -U saki -d saki -Atc "select count(*) from information_schema.tables where table_schema = 'public'")
if [ "$tables" != "0" ]; then
    cat >&2 <<EOF
Database "saki" already has $tables tables, so nothing was restored.
Use a fresh Compose project with empty volumes and a different host port.
EOF
    exit 1
fi

containers=$(dc ps -q)
if [ "$(printf '%s\n' "$containers" | wc -l)" -ne 1 ] || [ -z "$containers" ]; then
    echo "Restore requires a fresh Compose project with only the database running." >&2
    exit 1
fi
dc exec -T db pg_restore -U saki -d saki --no-owner --single-transaction --exit-on-error <"$backup/db.dump"
dc up -d
echo "Restored $backup. The storage.tar in the backup is not applied automatically; it only holds sessions and logs."
