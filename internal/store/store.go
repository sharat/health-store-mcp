package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "modernc.org/sqlite"

	"github.com/sarat/health-store-mcp/internal/model"
)

// MaxSQLiteOpenConns forces SQLite to use a single writer connection,
// avoiding "database is locked" errors with modernc.org/sqlite.
const MaxSQLiteOpenConns = 1

// HealthStore defines all data access for the health MCP server.
type HealthStore interface {
	// health_metrics
	UpsertMetrics(ctx context.Context, metrics []model.Metric) error
	QueryMetrics(ctx context.Context, f model.MetricFilter) ([]model.Metric, error)

	// hr_samples
	UpsertHRSamples(ctx context.Context, samples []model.HRSample) error
	GetHRSeries(ctx context.Context, from, to time.Time, source string) ([]model.HRSample, error)
	GetHRSeriesAggregated(ctx context.Context, from, to time.Time, bucket time.Duration) ([]model.HRBucket, error)

	// sleep_sessions
	UpsertSleepSession(ctx context.Context, s model.SleepSession) error
	GetSleepSessions(ctx context.Context, from, to time.Time) ([]model.SleepSession, error)

	// workouts
	UpsertWorkout(ctx context.Context, w model.Workout) error
	GetWorkouts(ctx context.Context, from, to time.Time) ([]model.Workout, error)

	// sync_state
	GetSyncCursor(ctx context.Context, source string) (string, error)
	SetSyncCursor(ctx context.Context, source, cursor string) error
}

// New parses DATABASE_URL and returns the matching store implementation.
func New(databaseURL string) (HealthStore, *sql.DB, error) {
	if strings.HasPrefix(databaseURL, "postgres://") || strings.HasPrefix(databaseURL, "postgresql://") {
		pool, err := pgxpool.New(context.Background(), databaseURL)
		if err != nil {
			return nil, nil, fmt.Errorf("connect postgres: %w", err)
		}
		return newPostgresStore(pool), nil, nil
	}

	u, err := url.Parse(databaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("parse database url: %w", err)
	}
	if u.Scheme != "" && u.Scheme != "file" {
		return nil, nil, fmt.Errorf("unsupported database scheme: %s", u.Scheme)
	}

	db, err := sql.Open("sqlite", databaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(MaxSQLiteOpenConns)
	return newSQLiteStore(db), db, nil
}
