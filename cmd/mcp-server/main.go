package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/pressly/goose/v3"

	healthmcp "github.com/sarat/health-store-mcp/internal/mcp"
	"github.com/sarat/health-store-mcp/internal/store"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "file:health.db"
	}

	s, db, err := store.New(databaseURL)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	if db != nil {
		defer db.Close()
	}

	// Auto-migrate SQLite so the server works out of the box locally.
	// For Postgres, run migrations manually before starting the server.
	if db != nil {
		if err := goose.SetDialect("sqlite3"); err != nil {
			log.Fatalf("set dialect: %v", err)
		}
		if err := goose.Up(db, "migrations/sqlite"); err != nil {
			log.Fatalf("migrate: %v", err)
		}
	}

	mcpServer := server.NewMCPServer(
		"health-store-mcp",
		"0.1.0",
		server.WithToolCapabilities(true),
	)
	healthmcp.NewHandler(s).Register(mcpServer)

	log.Println("starting health-store-mcp server on stdio")
	if err := server.ServeStdio(mcpServer); err != nil {
		log.Fatalf("serve stdio: %v", err)
	}
}

//nolint:unused
func runMigrations(_ context.Context, db *sql.DB, dir string) error {
	if err := goose.SetDialect("sqlite3"); err != nil {
		return err
	}
	return goose.Up(db, dir)
}
