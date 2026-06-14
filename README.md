# health-store-mcp

A personal health-data MCP server in Go. It sits between Claude and a database
(Postgres or SQLite) storing normalized health data from Whoop, Apple Health,
and Strava.

## Quick install from GitHub

The easiest way to install the prebuilt binary:

```bash
curl -fsSL https://raw.githubusercontent.com/sarat/health-store-mcp/main/install.sh | sh
```

Supported platforms: macOS (Intel/Apple Silicon), Linux (amd64/arm64/armv7/386), FreeBSD (amd64/arm64), Windows (amd64/arm64).

Or with a specific version:

```bash
curl -fsSL https://raw.githubusercontent.com/sarat/health-store-mcp/main/install.sh | VERSION=v1.0.0 sh
```

The binary is installed to `~/.local/bin/health-store-mcp`. Add that directory
to your PATH if needed, then run:

```bash
just setup
just run-sqlite
```

If you prefer to verify the download manually, inspect the script and the
release assets at `https://github.com/sarat/health-store-mcp/releases` before
running it.

## First-time setup (SQLite)

The project uses a `justfile` instead of `Makefile`. If you don't have `just`:

```bash
brew install just        # macOS
# or: cargo install just  # any platform with Rust toolchain
```

Then run the local-first setup:

```bash
just setup
```

This will:
1. Create `~/.local/share/health-store-mcp` with `700` permissions (only your user can read it).
2. Run SQLite migrations.
3. Seed sample data.

Start the server:

```bash
just run-sqlite
```

The server speaks MCP over stdio, so connect it to Claude Desktop or any MCP client.

## Project layout

```
/cmd
  /mcp-server          -- main MCP server binary (stdio)
  /seed                -- seed script for sample SQLite data
/internal
  /model               -- canonical domain structs
  /store               -- HealthStore interface + sqlite + postgres implementations
  /mcp                 -- MCP tool handlers (7 tools)
/migrations
  /postgres            -- goose migrations for Postgres
  /sqlite              -- goose migrations for SQLite
/sqlc
  /queries/postgres    -- sqlc query file for Postgres
  /queries/sqlite      -- sqlc query file for SQLite
  sqlc.postgres.yaml   -- sqlc config for Postgres
  sqlc.sqlite.yaml     -- sqlc config for SQLite
```

## Available just recipes

```bash
just --list              # show all recipes
just build               # build bin/mcp-server
just test                # run go test -race ./...
just test-postgres       # run tests against Postgres (requires DATABASE_URL)
just tidy                # go mod tidy
just setup-sqlite        # create secure SQLite directory only
just migrate-up-sqlite   # run SQLite goose migrations
just migrate-up-postgres # run Postgres goose migrations
just seed                # seed sample data
just run-sqlite          # build + run against SQLite
just run                 # build + run against DATABASE_URL
just sqlc                # regenerate sqlc code for both dialects
```

## Backend selection

The backend is selected by the `DATABASE_URL` environment variable.

- SQLite (default): `DATABASE_URL=file:/Users/<you>/.local/share/health-store-mcp/health.db?_fk=1`
- Postgres: `DATABASE_URL=postgres://user:pass@localhost:5432/healthdb?sslmode=disable`

For Postgres you must run migrations first:

```bash
DATABASE_URL=postgres://user:pass@localhost/healthdb just migrate-up-postgres
DATABASE_URL=postgres://user:pass@localhost/healthdb just run
```

## SQLite security notes

The default SQLite database is stored under `~/.local/share/health-store-mcp/` with:

- Directory permissions `700` (owner read/write/execute only).
- Database file permissions `600` (owner read/write only), set by `just setup-sqlite`.
- WAL mode enabled for safe concurrent reads and crash resilience.
- Foreign keys enabled.

Do **not** place the database in a cloud-synced folder (Dropbox, iCloud, Google
Drive, etc.) while the MCP server is running; the file may be locked or corrupted.
Keep `*.db`, `*.db-shm`, and `*.db-wal` out of git — they are already ignored
via `.gitignore`.

Never log or paste `DATABASE_URL` if it contains a Postgres password; use
`sslmode=disable` only for local development and require TLS for remote Postgres.

## MCP tools exposed

1. `query_health_metrics(source?, metric_type?, from, to)`
   - Query normalized `health_metrics` rows.

2. `get_health_summary(from, to)`
   - Daily aggregates: avg recovery %, avg HRV, avg RHR, total strain,
     total sleep time, per day in the range.

3. `get_heart_rate_series(from, to, source?)`
   - Raw `hr_samples` for a (short) window.

4. `get_heart_rate_summary(from, to, bucket_minutes)`
   - Bucketed HR stats (avg/min/max/count) using Go-side bucketing.

5. `get_sleep_sessions(from, to)`
   - `sleep_sessions` rows.

6. `get_workouts(from, to)`
   - `workouts` rows.

7. `store_metric(source, metric_type, recorded_at, value, unit?, metadata?)`
   - Log a single metric via Claude (mood, soreness, subjective scores, etc.).

All timestamps are ISO-8601 / RFC3339 strings, e.g. `2026-06-14T08:00:00Z`.

## Testing

Run the full test suite against SQLite:

```bash
just test
```

To also run the Postgres-backed tests, start a temporary Postgres instance
and point `DATABASE_URL` at it.

### With Docker (default on most machines)

```bash
docker run -d --name health-postgres-test \
  -e POSTGRES_USER=health \
  -e POSTGRES_PASSWORD=health \
  -e POSTGRES_DB=healthdb \
  -p 5433:5432 postgres:17-alpine

export PATH="$HOME/go/bin:$PATH"
DATABASE_URL="postgres://health:health@localhost:5433/healthdb?sslmode=disable" just migrate-up-postgres
DATABASE_URL="postgres://health:health@localhost:5433/healthdb?sslmode=disable" just test-postgres

# destroy when done
docker stop health-postgres-test
docker rm health-postgres-test
docker rmi postgres:17-alpine
```

### With Podman

If Docker Desktop can't start on your machine (it is unreliable on this Mac),
use Podman instead. The binary is at `/opt/podman/bin/podman`:

```bash
export PATH="/opt/podman/bin:$PATH"
podman run -d --name health-postgres-test \
  -e POSTGRES_USER=health \
  -e POSTGRES_PASSWORD=health \
  -e POSTGRES_DB=healthdb \
  -p 5433:5432 docker.io/postgres:17-alpine

export PATH="$HOME/go/bin:$PATH"
DATABASE_URL="postgres://health:health@localhost:5433/healthdb?sslmode=disable" just migrate-up-postgres
DATABASE_URL="postgres://health:health@localhost:5433/healthdb?sslmode=disable" just test-postgres

# destroy when done
podman stop health-postgres-test
podman rm health-postgres-test
podman rmi docker.io/library/postgres:17-alpine
```

## Regenerating sqlc code

```bash
$HOME/go/bin/sqlc generate -f sqlc/sqlc.sqlite.yaml
$HOME/go/bin/sqlc generate -f sqlc/sqlc.postgres.yaml
```

Or simply:

```bash
just sqlc
```

## Releasing

GitHub Actions handle the full release pipeline.

### Manual release

Push a tag like `v1.0.0`:

```bash
git tag v1.0.0
git push origin v1.0.0
```

The `.github/workflows/release.yaml` workflow will:
1. Build binaries for macOS (Intel/Apple Silicon), Linux (amd64/arm64/armv7/386), FreeBSD (amd64/arm64), and Windows (amd64/arm64).
2. Create tarballs/zip archives.
3. Publish a GitHub release with auto-generated release notes.

### Automated releases

Dependabot opens weekly pull requests for Go module and GitHub Actions updates.
The CI workflow:
1. Runs build, test, and lint.
2. Auto-approves and merges patch/minor Dependabot PRs.
3. The `auto-release.yaml` workflow then bumps the patch version (e.g. `v1.0.0` → `v1.0.1`) and pushes a new tag, triggering the release workflow.

To enable this, make sure GitHub Actions have **Write** permissions in
Settings → Actions → General → Workflow permissions.

## Tech choices

- Go 1.22+
- MCP server: [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go) — mature,
  widely used, supports typed tool handlers.
- DB access: [sqlc](https://sqlc.dev) for type-safe queries, with separate
  query/schema sets for Postgres and SQLite dialects.
- Migrations: [goose](https://github.com/pressly/goose).
- SQLite driver: [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)
  (pure Go, no CGO).
- Postgres driver: [pgx/v5](https://github.com/jackc/pgx).
- Task runner: [just](https://github.com/casey/just).

## What's next

After this skeleton, separate prompts/sessions can add:

- `cmd/sync-whoop` — Whoop API sync
- `cmd/sync-strava` — Strava API sync
- `cmd/import-apple-health` — Apple Health export XML/zip parser
- Optional downsampling/rollup job for `hr_samples`

## License

MIT
