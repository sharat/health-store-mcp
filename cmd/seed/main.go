package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pressly/goose/v3"

	"github.com/sarat/health-store-mcp/internal/model"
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
		if err := goose.SetDialect("sqlite3"); err != nil {
			log.Fatalf("dialect: %v", err)
		}
		if err := goose.Up(db, "migrations/sqlite"); err != nil {
			log.Fatalf("migrate: %v", err)
		}
	}

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	today := now.Truncate(24 * time.Hour)

	// Metrics: two days of recovery, HRV, RHR, strain, sleep.
	metrics := []model.Metric{
		{Source: "whoop", MetricType: "recovery_pct", RecordedAt: today.Add(8 * time.Hour), Value: 78, Unit: "pct"},
		{Source: "whoop", MetricType: "hrv_ms", RecordedAt: today.Add(8 * time.Hour), Value: 62, Unit: "ms"},
		{Source: "whoop", MetricType: "rhr_bpm", RecordedAt: today.Add(8 * time.Hour), Value: 48, Unit: "bpm"},
		{Source: "whoop", MetricType: "strain", RecordedAt: today.Add(20 * time.Hour), Value: 12.5, Unit: "score"},
		{Source: "whoop", MetricType: "total_sleep_ms", RecordedAt: today.Add(7 * time.Hour), Value: 7.5 * 3600 * 1000, Unit: "ms"},

		{Source: "whoop", MetricType: "recovery_pct", RecordedAt: today.Add(-24*time.Hour).Add(8 * time.Hour), Value: 65, Unit: "pct"},
		{Source: "whoop", MetricType: "hrv_ms", RecordedAt: today.Add(-24*time.Hour).Add(8 * time.Hour), Value: 55, Unit: "ms"},
		{Source: "whoop", MetricType: "rhr_bpm", RecordedAt: today.Add(-24*time.Hour).Add(8 * time.Hour), Value: 52, Unit: "bpm"},
		{Source: "whoop", MetricType: "strain", RecordedAt: today.Add(-24*time.Hour).Add(20 * time.Hour), Value: 15.2, Unit: "score"},
		{Source: "whoop", MetricType: "total_sleep_ms", RecordedAt: today.Add(-24*time.Hour).Add(7 * time.Hour), Value: 6.5 * 3600 * 1000, Unit: "ms"},
	}
	if err := s.UpsertMetrics(ctx, metrics); err != nil {
		log.Fatalf("seed metrics: %v", err)
	}

	// Heart-rate samples every minute for 30 minutes.
	var hrSamples []model.HRSample
	base := today.Add(18 * time.Hour)
	for i := 0; i < 30; i++ {
		hrSamples = append(hrSamples, model.HRSample{
			Source:     "whoop",
			RecordedAt: base.Add(time.Duration(i) * time.Minute),
			BPM:        110 + i%15,
			Context:    "workout",
		})
	}
	if err := s.UpsertHRSamples(ctx, hrSamples); err != nil {
		log.Fatalf("seed hr: %v", err)
	}

	// Sleep session.
	sleep := model.SleepSession{
		Source:         "whoop",
		StartTime:      today.Add(-24 * time.Hour),
		EndTime:        today.Add(-24*time.Hour + 7*time.Hour + 30*time.Minute),
		TotalSleepMs:   7 * 3600 * 1000,
		SWSMs:          90 * 60 * 1000,
		REMMs:          120 * 60 * 1000,
		LightMs:        270 * 60 * 1000,
		AwakeMs:        30 * 60 * 1000,
		PerformancePct: 88,
		EfficiencyPct:  92,
		ConsistencyPct: 80,
		Cycles:         5,
		RawPayload:     json.RawMessage(`{"device":"whoop_4"}`),
	}
	if err := s.UpsertSleepSession(ctx, sleep); err != nil {
		log.Fatalf("seed sleep: %v", err)
	}

	// Workout.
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
		RawPayload:   json.RawMessage(`{"moving_time":2700,"elapsed_time":3000}`),
	}
	if err := s.UpsertWorkout(ctx, workout); err != nil {
		log.Fatalf("seed workout: %v", err)
	}

	fmt.Println("seeded sample health data")
}
