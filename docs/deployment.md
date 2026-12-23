# Deploying Saki with containers

This guide runs Saki on one machine with Docker or Podman Compose. Saki is built for your own machine or LAN, so none of this hardens it for the open Internet.

## What runs

| Service | Command | Health check |
| --- | --- | --- |
| `db` | PostgreSQL 17 | `pg_isready` |
| `migrate` | `migrate --force`, then exits | must exit 0 before the others start |
| `app` | web server on port 8000 | HTTP `GET /up` |
| `worker` | `queue:work` | process check (`pgrep`) |
| `scheduler` | `schedule:work` | process check (`pgrep`) |

`app`, `worker` and `scheduler` start only after `db` is healthy and `migrate` has succeeded. The worker and scheduler serve no HTTP, so their check only proves the process is alive.

Live job updates over WebSockets (`reverb:start`) are not containerized. The jobs page polls without them. Reverb's key is compiled into the frontend, so enabling it means rebuilding the assets with those values.

## First start

```shell
cp deploy/env.example deploy/.env
```

Edit `deploy/.env`:

- `POSTGRES_PASSWORD`: use a strong URL-safe password, for example the output of `openssl rand -hex 32`.
- `SAKI_LIBRARY_DIR`: absolute path of your manga folder on the host.
- `APP_KEY`: generate once with `printf 'base64:'; openssl rand -base64 32` and paste the full output including `base64:`. Protect `deploy/.env` and keep the key for recovery.
- `SAKI_UID` / `SAKI_GID`: the owner of the library folder (`id -u`, `id -g`). They are baked into the image, so rebuild after changing them.

```shell
docker compose -p saki --env-file deploy/.env build
docker compose -p saki --env-file deploy/.env up -d
docker compose -p saki --env-file deploy/.env ps
```

Open http://127.0.0.1:8000 and finish the setup wizard. Use `podman compose` the same way, or set `SAKI_ENGINE=podman` for the scripts.

The first build downloads the Node, Go, Alpine and PostgreSQL images. `compose.yaml` sets `pull_policy: never` for the Saki image, so it is only ever built locally.

## Mounts

| Container path | Host source | Notes |
| --- | --- | --- |
| `/library` | `SAKI_LIBRARY_DIR` | Your media. Register libraries in the wizard as `/library/<folder>`. |
| `/app/storage` | volume `storage` | Sessions and logs. Safe to lose, but included in backups. |
| `/var/lib/postgresql/data` | volume `pgdata` | The catalog, reading progress and settings. The one thing that matters. |

The library mount is read-write on purpose: organize plans and quarantine move files, and quarantined releases live in `.saki-quarantine/` inside each library folder. Scanning, hashing, matching and reading never write. If you only want to browse, append `:ro` to the library mount in a compose override; the organize and quarantine actions will then fail instead of moving anything.

The worker, scheduler and web server all see the library at the same `/library` path, which is required because release paths are resolved against the registered library path.

## Production example

`deploy/compose.production.yaml` layers on top of `compose.yaml`: always-restart policies, read-only root filesystems, dropped capabilities, `no-new-privileges`, memory limits and rotated logs.

```shell
export SAKI_PRODUCTION=1   # makes the helper scripts use the override too
docker compose -p saki --env-file deploy/.env -f compose.yaml -f deploy/compose.production.yaml up -d
```

To reach Saki from other machines on a trusted LAN, set `SAKI_BIND` to the host's LAN address in `deploy/.env`. Put a TLS reverse proxy in front of it if the network is not fully trusted.

When the proxy terminates TLS, set `APP_URL` to the external HTTPS URL and `TRUSTED_PROXIES` to the proxy IP address as seen by the app (or a comma-separated list of trusted IPs or CIDRs). Have the proxy set `X-Forwarded-Proto` to the original request scheme. Without proxy trust, the app can save an onboarding form but redirect the browser back to HTTP. Don't trust addresses that untrusted clients can connect from.

## Backups

```shell
deploy/scripts/backup.sh
```

This writes `backups/<UTC timestamp>/` containing:

- `db.dump`: a PostgreSQL custom-format dump. This is the real backup.
- `catalog.json`: the logical catalog export (no secrets, media, custom covers or field locks), importable with `catalog:import`. Keep the database dump for full recovery.
- `storage.tar`: the storage volume.

Set `BACKUP_DIR` to write elsewhere. Backups are never rotated or pruned automatically; remove old ones yourself. Your media folder is not copied, so back it up with your usual tool. Keep `APP_KEY` with the backups: provider API keys in the database are encrypted with it.

## Restore

```shell
deploy/scripts/restore.sh backups/<timestamp> --yes
```

The script requires the `complete` marker and restores `db.dump` only into an **empty** database in a fresh project. It starts the database first and refuses to restore alongside other containers. If tables already exist it exits without replacing them. For a recovery rehearsal use a distinct `COMPOSE_PROJECT_NAME`, `SAKI_PORT` and a separate copy of your media. Use the same `APP_KEY`. The script does not unpack `storage.tar` or restore media.

## Upgrade

```shell
git pull
deploy/scripts/upgrade.sh
```

It takes a backup, rebuilds the image, stops the app processes, runs `migrate --force` (forward-only migrations), then starts the services. Check `ps` and `/up`. For rollback, restore the pre-upgrade backup into a separate empty project running the previous release. Do not run old binaries against a newly migrated database.

To use a prebuilt local image instead, export `SAKI_IMAGE` with its full local tag before running the script. This skips the build. The image must already be available on the host.

## What never happens automatically

- No script runs `down -v`, `volume rm`, `system prune` or deletes backups.
- Migrations only move forward; `migrate:fresh` is never run.
- Files in the library are deleted only by purging a quarantined release in the UI and typing its file name.

## Troubleshooting

- `docker compose -p saki --env-file deploy/.env ps` shows health per service. Use `logs migrate` with the same options to explain a failed start.
- `permission denied` on the library: rebuild with `SAKI_UID`/`SAKI_GID` matching the folder owner. For rootless Podman, check the user namespace mapping (`keep-id`) rather than recursively changing ownership of media.
- `set APP_KEY in deploy/.env` or similar: compose refuses to start with required values missing.
