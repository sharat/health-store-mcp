set dotenv-load
set fallback

export DATABASE_URL := env_var_or_default("DATABASE_URL", "file:" + home_dir() / ".local/share/health-store-mcp/health.db?_fk=1")

# Show available recipes.
default:
    @just --list

# Build the MCP server binary.
build:
    go build -o bin/mcp-server ./cmd/mcp-server

# Run all tests.
test:
    go test -race ./...

# Run all tests including Postgres (requires DATABASE_URL pointing at Postgres).
test-postgres:
    #!/usr/bin/env bash
    if [[ "${DATABASE_URL}" != postgres://* ]]; then
        echo "DATABASE_URL must point at Postgres to run test-postgres" >&2
        exit 1
    fi
    go test -race ./...

# Tidy Go modules.
tidy:
    go mod tidy

# Create the secure SQLite directory with restricted permissions.
setup-sqlite:
    #!/usr/bin/env bash
    DB_DIR="{{ home_dir() }}/.local/share/health-store-mcp"
    mkdir -p "$DB_DIR"
    chmod 700 "$DB_DIR"
    # Ensure an existing DB file is also owner-only.
    if [ -f "$DB_DIR/health.db" ]; then
        chmod 600 "$DB_DIR/health.db"
    fi
    echo "SQLite directory ready: $DB_DIR"
    echo "Default DATABASE_URL: {{ DATABASE_URL }}"

# Run goose migrations for SQLite.
migrate-up-sqlite:
    goose -dir migrations/sqlite sqlite3 "{{ DATABASE_URL }}" up

# Run goose migrations for Postgres.
migrate-up-postgres:
    goose -dir migrations/postgres postgres "{{ DATABASE_URL }}" up

# Seed sample data into SQLite.
seed:
    go run ./cmd/seed

# Build and run the MCP server against SQLite.
run-sqlite: setup-sqlite migrate-up-sqlite build
    DATABASE_URL="{{ DATABASE_URL }}" ./bin/mcp-server

# Build and run the MCP server against the configured DATABASE_URL.
run: build
    DATABASE_URL="{{ DATABASE_URL }}" ./bin/mcp-server

# Regenerate sqlc code for both dialects.
sqlc:
    sqlc generate -f sqlc/sqlc.sqlite.yaml
    sqlc generate -f sqlc/sqlc.postgres.yaml

# Full local-first setup: create directory, migrate, seed.
setup: setup-sqlite migrate-up-sqlite seed
