package store_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/sarat/health-store-mcp/internal/model"
	"github.com/sarat/health-store-mcp/internal/store"
)

func TestPostgresStore(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set; skipping Postgres test")
	}

	ctx := context.Background()
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("dialect: %v", err)
	}
	if err := goose.Up(db, "../../migrations/postgres"); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	s, err := store.NewPostgresStore(databaseURL)
	if err != nil {
		t.Fatalf("new postgres store: %v", err)
	}

	// Clean tables from previous test runs in the shared container.
	allowed := map[string]bool{
		"workouts": true, "sleep_sessions": true, "hr_samples": true,
		"health_metrics": true, "sync_state": true,
	}
	for table := range allowed {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}

	now := time.Now().UTC().Truncate(time.Second)
	today := now.Truncate(24 * time.Hour)

	metric := model.Metric{
		Source:     "whoop",
		MetricType: "recovery_pct",
		RecordedAt: today.Add(8 * time.Hour),
		Value:      82,
		Unit:       "pct",
		Metadata:   map[string]any{"quality": "excellent"},
	}
	if err := s.UpsertMetrics(ctx, []model.Metric{metric}); err != nil {
		t.Fatalf("upsert metrics: %v", err)
	}
	metrics, err := s.QueryMetrics(ctx, model.MetricFilter{From: today, To: today.Add(24 * time.Hour)})
	if err != nil {
		t.Fatalf("query metrics: %v", err)
	}
	if len(metrics) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(metrics))
	}
	if metrics[0].Value != 82 {
		t.Fatalf("expected value 82, got %f", metrics[0].Value)
	}
	if len(metrics[0].Metadata) == 0 {
		t.Fatalf("expected metadata to round-trip")
	}

	var hrs []model.HRSample
	base := today.Add(18 * time.Hour)
	for i := 0; i < 6; i++ {
		hrs = append(hrs, model.HRSample{
			Source:     "whoop",
			RecordedAt: base.Add(time.Duration(i) * time.Minute),
			BPM:        110 + i,
			Context:    "workout",
		})
	}
	if err := s.UpsertHRSamples(ctx, hrs); err != nil {
		t.Fatalf("upsert hr: %v", err)
	}
	series, err := s.GetHRSeries(ctx, base, base.Add(6*time.Minute), "")
	if err != nil {
		t.Fatalf("hr series: %v", err)
	}
	if len(series) != 6 {
		t.Fatalf("expected 6 hr samples, got %d", len(series))
	}

	sleep := model.SleepSession{
		Source:         "whoop",
		StartTime:      today,
		EndTime:        today.Add(8 * time.Hour),
		TotalSleepMs:   7 * 3600 * 1000,
		SWSMs:          90 * 60 * 1000,
		REMMs:          120 * 60 * 1000,
		LightMs:        270 * 60 * 1000,
		AwakeMs:        30 * 60 * 1000,
		PerformancePct: 88,
		EfficiencyPct:  92,
		ConsistencyPct: 80,
		Cycles:         5,
	}
	if err := s.UpsertSleepSession(ctx, sleep); err != nil {
		t.Fatalf("upsert sleep: %v", err)
	}
	sleeps, err := s.GetSleepSessions(ctx, today, today.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("sleep sessions: %v", err)
	}
	if len(sleeps) != 1 {
		t.Fatalf("expected 1 sleep session, got %d", len(sleeps))
	}

	workout := model.Workout{
		Source:       "strava",
		ActivityType: "Run",
		StartTime:    today.Add(18 * time.Hour),
		EndTime:      today.Add(18*time.Hour + 45*time.Minute),
		Strain:       12.5,
		AvgHR:        145,
		MaxHR:        175,
		Calories:     520,
		DistanceM:    6800,
	}
	if err := s.UpsertWorkout(ctx, workout); err != nil {
		t.Fatalf("upsert workout: %v", err)
	}
	workouts, err := s.GetWorkouts(ctx, today, today.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("workouts: %v", err)
	}
	if len(workouts) != 1 {
		t.Fatalf("expected 1 workout, got %d", len(workouts))
	}

	if err := s.SetSyncCursor(ctx, "whoop", "cursor-123"); err != nil {
		t.Fatalf("set cursor: %v", err)
	}
	cursor, err := s.GetSyncCursor(ctx, "whoop")
	if err != nil {
		t.Fatalf("get cursor: %v", err)
	}
	if cursor != "cursor-123" {
		t.Fatalf("expected cursor-123, got %q", cursor)
	}

	t.Log(fmt.Sprintf("Postgres store test passed; created %d metric(s), %d hr sample(s), %d sleep session(s), %d workout(s)",
		len(metrics), len(series), len(sleeps), len(workouts)))
}
