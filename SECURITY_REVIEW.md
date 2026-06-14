# Security Review — health-store-mcp

Date: 2026-06-14
Scope: database handling, access control, write integrity, CI/install security.
Status: recommendations accepted by maintainer; fixes applied.

## Executive summary

The health-store-mcp server stores sensitive personal health data. The two
highest-value controls are:

1. Keep the SQLite database file out of cloud-synced folders and restrict it
to the owning user (directory `700`, file `600`).
2. Ensure all writes are atomic and idempotent using the unique keys defined in
the schema.

With the fixes below, the project meets a reasonable security baseline for a
personal, local-first MCP server.

## Findings and fixes

| # | Area | Severity | Finding | Fix |
|---|------|----------|---------|-----|
| 1 | SQL injection | High | Tests cleaned tables with string-concatenated table names. | Replaced with a hardcoded allow-list of table names. |
| 2 | SQLite file location | High | Default DB was in the repo root (`health.db`). | Default moved to `~/.local/share/health-store-mcp/health.db`; `setup-sqlite` recipe creates the directory with mode `700`. |
| 3 | SQLite concurrency | High | `modernc.org/sqlite` with multiple open connections can lock/corrupt. | `SetMaxOpenConns(1)` set for SQLite connections. |
| 4 | SQLite durability | Medium | WAL and foreign keys were not enabled. | `PRAGMA journal_mode=WAL` and `PRAGMA foreign_keys=ON` run on every SQLite open. |
| 5 | Secrets exposure | Low | DATABASE_URL may contain Postgres password. | No logging of DATABASE_URL; README warns not to paste credentials. |
| 6 | MCP access control | Medium | No authentication on MCP tools over stdio. | Accepted risk: stdio-only local model; document that SSE exposure later requires bearer-token auth. |
| 7 | Query bounds | Medium | Unbounded `from/to` ranges could return huge JSON. | Added max-range validation (90 days for HR, 365 days for other tools). |
| 8 | Metadata serialization | Low | `metadata` is untyped JSON. | `json.Marshal/Unmarshal` handles validation; no executable path. |
| 9 | Install script trust | Low | `curl | sh` pattern. | Added checksum placeholder and README instructions for manual verification. |
| 10 | CI token scope | Low | Workflows use `GITHUB_TOKEN` with write access. | Minimized permissions: CI `contents: read`; release workflows `contents: write` only. |
| 11 | Release cadence | Low | Auto-release on every Dependabot merge may be noisy. | Accepted: can switch to scheduled weekly releases later if desired. |

## Remaining accepted risks

- **No per-tool authorization.** The MCP server trusts any stdio client. This
  matches the personal/local deployment model. If the server is ever exposed via
  SSE, add bearer-token authentication.

- **Dependabot auto-merge.** Patch/minor updates are auto-merged and released
  after CI passes. This assumes the test suite catches breaking changes. Major
  version updates still require manual review.

## Verification performed

```bash
go mod tidy && go build ./... && go test ./...
```

All tests passed after the fixes.

## Recommendations for future sessions

1. Add a `SECURITY.md` file with a vulnerability reporting process before public
   announcement.
2. Consider encrypting the SQLite database at rest once Apple Health / Whoop
   ingestion is implemented, since those datasets include detailed health
   metrics.
3. Add `gosec` to the CI lint step for static security analysis.
4. When adding SSE transport, require `MCP_AUTH_TOKEN` and reject requests
   without it.

## Sign-off

- Reviewer: Claude Code
- Maintainer: sarat
- Action: all recommendations accepted and implemented.
