# Saki

Saki is a self-hosted manga library manager for one household on a home network. It scans your manga folders, sorts what it finds into series, volumes, chapters and releases, fetches metadata, finds duplicates, and gives you a browser reader with per-person reading progress.

It's built with [Laravel for Go](https://laravel.com/go) (`go.laravel.com`), PostgreSQL 17, and an Inertia + React + TypeScript + Tailwind frontend.

> [!WARNING]
> Saki is designed for your own machine or LAN. It has one administrator account and no hardening for the open Internet. Don't expose it publicly.

## What it does

- **Libraries.** Register any number of folders. Saki reads folders of images and ZIP/CBZ archives, hashes them with SHA-256, and rescans on a schedule or on demand. Scanning never writes to your files. **Scan now** offers an incremental run or a full scan with optional rehashing of existing releases and metadata lookup for every series.
- **Catalog.** Series, works (volumes, chapters, one-shots) and releases, with tags, creators, circles, languages, year and description. Names like `[Circle (Artist)] Title (2019) [English].cbz` and `Series v01`/`c012.5` are parsed automatically.
- **Metadata.** MangaUpdates is built in. Lookups produce review candidates with a confidence score, and nothing is linked without your say-so unless you turn on auto-linking, which only takes a clear winner above your threshold. The three highest-scoring candidates appear for each series. Optional adult sources are available after enabling NSFW features in Settings: MangaDex can match adult titles; nhentai enriches galleries by default, with an optional matching mode; E-Hentai enriches galleries when you supply a gallery URL. Adult enrichment adds tags and creators without replacing the existing canonical match.
- **Reader.** Single-page and continuous modes, right-to-left support, keyboard and click navigation, lazy loading, bookmarks, and progress that is saved as you read. Pages stream straight from the folder or archive, and nothing is extracted to disk.
- **Profiles.** Local personas for family members, each with their own progress, bookmarks, favorites and collections. They aren't separate logins.
- **Duplicates.** Exact copies share a content hash. The same pages packed differently (a folder and a CBZ, say) share a pages hash. You can mark a preferred release or move one to quarantine, and quarantine can be undone. Permanent deletion only happens when you type the file name to confirm.
- **Organize.** You can rename and move releases with a naming template. Each change is planned first, journaled, and can be reverted.
- **Background jobs.** Scans, hashing, metadata and organize run as queued jobs with progress, retries, attempt history and cancellation. A durable workflow runs the scan → hash → match pipeline, and the jobs page updates live over WebSockets.
- **Operations.** Library statistics, an integrity report, and a JSON export and import of catalog data. Exports contain no secrets and no media bytes.

## Requirements

- Go 1.27 or later
- Node.js 22.18+, 24.11+ or 26+
- PostgreSQL 17, which can run in a container as shown below

## Setup

For a container installation, see [Compose setup, backups and upgrades](docs/deployment.md).

```shell
git clone <this repo> saki && cd saki
cp .env.example .env
go run . key:generate
npm install
npm run build
```

Start PostgreSQL. With Docker or Podman:

```shell
docker run -d --name saki-pg -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=laravel \
  -p 127.0.0.1:5432:5432 docker.io/library/postgres:17
```

`DATABASE_URL` in `.env` defaults to `postgres://postgres@127.0.0.1/laravel`. Change it if your server differs. Then create the tables:

```shell
go run . migrate
```

### Live job updates (optional)

The jobs page polls while jobs are running, so live updates are optional and broadcasting is off (`BROADCAST_CONNECTION=discard`) by default. For instant updates, generate credentials, switch the connection to `reverb`, and run the built-in WebSocket server with `./saki reverb:start`. Only switch it on while that server is running, because a broadcast with nowhere to go is logged as an error on every progress update:

```ini
# .env
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=saki
REVERB_APP_KEY=<random string>
REVERB_APP_SECRET=<another random string>
REVERB_HOST=127.0.0.1
# The WebSocket server listens on every interface by default; uncomment to keep it on this machine.
# REVERB_SERVER_HOST=127.0.0.1
```

Rebuild the frontend (`npm run build`) after changing the `REVERB_*` values so that the browser picks up the key.

## Running

Saki needs three processes: the web server, a queue worker, and the scheduler for periodic scans. The WebSocket server is a fourth, optional process:

```shell
go build -o saki .
./saki                  # web server on http://127.0.0.1:8000
./saki queue:work       # runs scans, hashing, metadata and organize jobs
./saki schedule:work    # starts scheduled library scans
./saki reverb:start     # optional: live job updates
```

For development, `npm run dev` runs the server, a queue worker and Vite with hot reload. Run `go run . schedule:work` and `go run . reverb:start` next to it if you need them.

### First run

Open http://127.0.0.1:8000. The setup wizard asks for:

1. The administrator account.
2. Your library folders, as absolute paths readable by the server.
3. Metadata provider settings. MangaUpdates needs no key.

When you finish the wizard, Saki scans every library.

To create the administrator from a terminal instead:

```shell
./saki admin:create --name=Ren --email=ren@example.com   # prompts for the password
```

### Demo library

To explore the app without your own files, seed the demo:

```shell
go run . migrate:fresh
go run . db:seed demo
```

This generates a small library of placeholder pages in `storage/app/demo-library`, scans it, and creates two profiles, some reading progress, a collection, a duplicate pair and a review candidate. If no account exists yet, it also creates `admin@example.com` with the password `password`. Change that password on the Settings page before you use the app for real. Set `DEMO_LIBRARY_PATH` to put the demo files somewhere else.

## Console commands

| Command | What it does |
| --- | --- |
| `admin:create [--name --email --password]` | Create the administrator; prompts for missing values. |
| `library:add PATH [--name]` | Register a library folder. |
| `library:scan [ID] [--sync]` | Queue the scan pipeline, or scan and hash in-process with `--sync`. |
| `catalog:export [FILE]` | Write the catalog as JSON (stdout by default). |
| `catalog:import FILE [--restore-settings]` | Merge an export. Local settings are preserved unless explicitly selected. |
| `queue:work`, `schedule:work`, `reverb:start` | Background worker, scheduler and WebSocket server. |
| `workflow:list`, `queue:failed`, `queue:retry` | Inspect workflows and failed jobs. |

Run `go run . list` for everything.

## Safety rules

- Scanning, hashing, matching and reading only ever **read** your files.
- Files move only when you **apply an organize plan** or **quarantine** a release. Both are recorded and both can be undone.
- A file is deleted only by **purging a quarantined release** after you type its file name. Nothing is ever deleted automatically.
- Archives are refused when an entry escapes the archive (`..`, absolute paths, backslashes), is a symlink, is a nested archive, is encrypted, is larger than 64 MiB, compresses suspiciously well, or when there are more than 5,000 entries. A refused release shows up as unreadable in the integrity report.
- Only ZIP/CBZ archives are read. RAR/CBR and 7z files are skipped, because no MIT-compatible readers exist for them.
- Provider API keys are encrypted at rest with `APP_KEY` and are never exported.

## Metadata providers

MangaUpdates supports automatic search and manual numeric ID lookup. On a series, open **Metadata sources and field locks** to protect local fields or read `ComicInfo.xml` alongside an archive or inside a page folder. Manual lookups go to Review.

Providers implement the small `metadata.Provider` interface (`Search` and `Details`) and are registered in `services/services.go`. MangaUpdates is available without an NSFW opt-in. The [nhentai v2](https://nhentai.net/api/v2/openapi.json) provider uses the documented `Authorization: Key ...` credential and the [MangaDex](https://api.mangadex.org/docs/) provider limits searches to adult content ratings. [E-Hentai's official API](https://ehwiki.org/wiki/API) requires a gallery ID and token from an existing URL, so it does not support plain-title searches. No provider downloads gallery media.

`NHENTAI_URL`, `MANGADEX_URL` and `EHENTAI_URL` override the API endpoints for testing. `NHENTAI_URL` includes `/api/v2`; `EHENTAI_URL` points to the API endpoint. Tests always use fixtures rather than live provider calls.

## Browsing and reading

**Artists** groups credited series. **Collections** lets each profile group titles and browse automatic shelves. Completed means every readable work has a finished copy. Operations flags possible gaps in numbered volumes. Series edits, splits, merges and custom covers change the catalog, not the media files.

The reader remembers display preferences per profile and series on this device. Enable automatic continuation in Display settings. Use **U** to undo a jump. **Offline reading** requires HTTPS or localhost. Saved copies live in browser storage, not in the catalog. Profiles are not a security boundary: only save on a trusted device. Reopen the reader online to sync pending progress. Remove offline copies through the same panel.

## Tests

The tests need a PostgreSQL server where the configured user can create databases. Each test gets its own copy (`laravel_test_N`):

```shell
go test -race ./...
npm run types:check && npm run check && npm run build
```

The integration and E2E suites additionally start isolated PostgreSQL containers using [Testcontainers](https://golang.testcontainers.org/):

```shell
go test ./tests/integration ./tests/e2e
```

They need Docker or a running Podman socket and never use the application's database. Set `TESTCONTAINERS_PROVIDER=podman` to choose Podman explicitly.

## License

MIT. Every dependency is MIT-compatible, and no paid services or external accounts are needed.
