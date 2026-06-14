package store

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"

	"github.com/sarat/health-store-mcp/internal/model"
)

func TestSQLiteStore(t *testing.T) {
	ctx := context.Background()
	dbPath := "/tmp/health_store_test.db"
	_ = os.Remove(dbPath)

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatalf("dialect: %v", err)
	}
	if err := goose.Up(db, "../../migrations/sqlite"); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	s := newSQLiteStore(db)

	now := time.Now().UTC().Truncate(time.Second)
	today := now.Truncate(24 * time.Hour)

	metric := model.Metric{
		Source:     "whoop",
		MetricType: "recovery_pct",
		RecordedAt: today.Add(8 * time.Hour),
		Value:      78,
		Unit:       "pct",
		Metadata:   map[string]any{"quality": "good"},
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
	if metrics[0].Value != 78 {
		t.Fatalf("expected value 78, got %f", metrics[0].Value)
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
	buckets, err := s.GetHRSeriesAggregated(ctx, base, base.Add(6*time.Minute), 2*time.Minute)
	if err != nil {
		t.Fatalf("hr buckets: %v", err)
	}
	if len(buckets) != 3 {
		t.Fatalf("expected 3 buckets, got %d", len(buckets))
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
}

func TestBucketHR(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)
	samples := []model.HRSample{
		{RecordedAt: now, BPM: 100},
		{RecordedAt: now.Add(30 * time.Second), BPM: 110},
		{RecordedAt: now.Add(time.Minute), BPM: 120},
		{RecordedAt: now.Add(2 * time.Minute), BPM: 130},
	}
	buckets := bucketHR(samples, time.Minute)
	if len(buckets) != 3 {
		t.Fatalf("expected 3 buckets, got %d", len(buckets))
	}
	if buckets[0].SampleCount != 2 {
		t.Fatalf("expected first bucket count 2, got %d", buckets[0].SampleCount)
	}
	if buckets[0].AvgBPM != 105 {
		t.Fatalf("expected first bucket avg 105, got %f", buckets[0].AvgBPM)
	}
	if buckets[0].MinBPM != 100 {
		t.Fatalf("expected first bucket min 100, got %d", buckets[0].MinBPM)
	}
	if buckets[0].MaxBPM != 110 {
		t.Fatalf("expected first bucket max 110, got %d", buckets[0].MaxBPM)
	}
}
