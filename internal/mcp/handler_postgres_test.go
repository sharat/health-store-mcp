package mcp_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/mcptest"
	"github.com/mark3labs/mcp-go/server"
	"github.com/pressly/goose/v3"
	_ "github.com/jackc/pgx/v5/stdlib"

	healthmcp "github.com/sarat/health-store-mcp/internal/mcp"
	"github.com/sarat/health-store-mcp/internal/model"
	"github.com/sarat/health-store-mcp/internal/store"
)

func TestMCPHealthToolsPostgres(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set; skipping Postgres MCP test")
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

	// Clean tables from previous test runs in the shared container, then seed.
	db2, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatalf("open cleanup db: %v", err)
	}
	defer db2.Close()
	allowed := map[string]bool{
		"workouts": true, "sleep_sessions": true, "hr_samples": true,
		"health_metrics": true, "sync_state": true,
	}
	for table := range allowed {
		if _, err := db2.Exec("DELETE FROM " + table); err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}

	seedPostgres(ctx, t, s)

	mcpServer := server.NewMCPServer("test-health-postgres", "0.1.0", server.WithToolCapabilities(true))
	healthmcp.NewHandler(s).Register(mcpServer)

	ts := mcptest.NewUnstartedServer(t)
	ts.AddServerOptions(server.WithToolCapabilities(true))
	for _, st := range mcpServer.ListTools() {
		ts.AddTool(st.Tool, st.Handler)
	}
	if err := ts.Start(ctx); err != nil {
		t.Fatalf("start test server: %v", err)
	}
	defer ts.Close()
	client := ts.Client()

	from := time.Now().UTC().Truncate(24*time.Hour).Add(-24*time.Hour).Format(time.RFC3339)
	to := time.Now().UTC().Truncate(24*time.Hour).Add(24 * time.Hour).Format(time.RFC3339)

	cases := []struct {
		name      string
		args      map[string]any
		mustMatch string
	}{
		{
			name:      "query_health_metrics",
			args:      map[string]any{"source": "whoop", "metric_type": "recovery_pct", "from": from, "to": to},
			mustMatch: "recovery_pct",
		},
		{
			name:      "get_health_summary",
			args:      map[string]any{"from": from, "to": to},
			mustMatch: "avg_recovery_pct",
		},
		{
			name:      "get_heart_rate_series",
			args:      map[string]any{"from": from, "to": to},
			mustMatch: "whoop",
		},
		{
			name:      "get_heart_rate_summary",
			args:      map[string]any{"from": from, "to": to, "bucket_minutes": 5},
			mustMatch: "AvgBPM",
		},
		{
			name:      "get_sleep_sessions",
			args:      map[string]any{"from": from, "to": to},
			mustMatch: "whoop",
		},
		{
			name:      "get_workouts",
			args:      map[string]any{"from": from, "to": to},
			mustMatch: "Run",
		},
		{
			name:      "store_metric",
			args:      map[string]any{"source": "manual", "metric_type": "mood", "recorded_at": time.Now().UTC().Format(time.RFC3339), "value": 8, "unit": "1-10"},
			mustMatch: "stored",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := mcp.CallToolRequest{}
			req.Params.Name = tc.name
			req.Params.Arguments = tc.args
			res, err := client.CallTool(ctx, req)
			if err != nil {
				t.Fatalf("call %s: %v", tc.name, err)
			}
			if res.IsError {
				t.Fatalf("tool error for %s: %v", tc.name, res.Content)
			}
			if len(res.Content) == 0 {
				t.Fatalf("no content for %s", tc.name)
			}
			text := fmt.Sprintf("%v", res.Content[0])
			if !containsPostgres(text, tc.mustMatch) {
				t.Fatalf("expected %q in response for %s, got %s", tc.mustMatch, tc.name, text)
			}
		})
	}
}

func containsPostgres(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func seedPostgres(ctx context.Context, t *testing.T, s store.HealthStore) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second)
	today := now.Truncate(24 * time.Hour)

	if err := s.UpsertMetrics(ctx, []model.Metric{
		{Source: "whoop", MetricType: "recovery_pct", RecordedAt: today.Add(8 * time.Hour), Value: 78, Unit: "pct"},
		{Source: "whoop", MetricType: "hrv_ms", RecordedAt: today.Add(8 * time.Hour), Value: 62, Unit: "ms"},
		{Source: "whoop", MetricType: "rhr_bpm", RecordedAt: today.Add(8 * time.Hour), Value: 48, Unit: "bpm"},
		{Source: "whoop", MetricType: "strain", RecordedAt: today.Add(20 * time.Hour), Value: 12.5, Unit: "score"},
		{Source: "whoop", MetricType: "total_sleep_ms", RecordedAt: today.Add(7 * time.Hour), Value: 7.5 * 3600 * 1000, Unit: "ms"},
	}); err != nil {
		t.Fatalf("seed metrics: %v", err)
	}

	base := today.Add(18 * time.Hour)
	for i := 0; i < 30; i++ {
		_ = s.UpsertHRSamples(ctx, []model.HRSample{{
			Source:     "whoop",
			RecordedAt: base.Add(time.Duration(i) * time.Minute),
			BPM:        110 + i%15,
			Context:    "workout",
		}})
	}

	_ = s.UpsertSleepSession(ctx, model.SleepSession{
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
		RawPayload:     json.RawMessage(`{"device":"whoop_4"}`),
	})

	_ = s.UpsertWorkout(ctx, model.Workout{
		Source:       "strava",
		ActivityType: "Run",
		StartTime:    today.Add(18 * time.Hour),
		EndTime:      today.Add(18*time.Hour + 45*time.Minute),
		Strain:       12.5,
		AvgHR:        145,
		MaxHR:        175,
		Calories:     520,
		DistanceM:    6800,
		RawPayload:   json.RawMessage(`{"moving_time":2700}`),
	})
}
