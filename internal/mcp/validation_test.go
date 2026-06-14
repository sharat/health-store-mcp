package mcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	mcppkg "github.com/mark3labs/mcp-go/mcp"

	"github.com/sarat/health-store-mcp/internal/mcp"
	"github.com/sarat/health-store-mcp/internal/model"
	"github.com/sarat/health-store-mcp/internal/store"
)

type dummyStore struct{}

func (dummyStore) UpsertMetrics(context.Context, []model.Metric) error { return nil }
func (dummyStore) QueryMetrics(context.Context, model.MetricFilter) ([]model.Metric, error) {
	return nil, nil
}
func (dummyStore) UpsertHRSamples(context.Context, []model.HRSample) error { return nil }
func (dummyStore) GetHRSeries(context.Context, time.Time, time.Time, string) ([]model.HRSample, error) {
	return nil, nil
}
func (dummyStore) GetHRSeriesAggregated(context.Context, time.Time, time.Time, time.Duration) ([]model.HRBucket, error) {
	return nil, nil
}
func (dummyStore) UpsertSleepSession(context.Context, model.SleepSession) error { return nil }
func (dummyStore) GetSleepSessions(context.Context, time.Time, time.Time) ([]model.SleepSession, error) {
	return nil, nil
}
func (dummyStore) UpsertWorkout(context.Context, model.Workout) error { return nil }
func (dummyStore) GetWorkouts(context.Context, time.Time, time.Time) ([]model.Workout, error) {
	return nil, nil
}
func (dummyStore) GetSyncCursor(context.Context, string) (string, error) { return "", nil }
func (dummyStore) SetSyncCursor(context.Context, string, string) error { return nil }

func contentString(c mcppkg.Content) string {
	b, _ := json.Marshal(c)
	return string(b)
}

func TestRangeBoundsValidation(t *testing.T) {
	h := mcp.NewHandler(store.HealthStore(dummyStore{}))

	// HR query > 90 days should fail.
	res, err := h.GetHeartRateSeries(context.Background(), mcppkg.CallToolRequest{}, struct {
		From   string `json:"from"`
		To     string `json:"to"`
		Source string `json:"source"`
	}{
		From: "2026-01-01T00:00:00Z",
		To:   "2026-12-31T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if !strings.Contains(contentString(res.Content[0]), "90 days") {
		t.Fatalf("expected 90-day limit error, got: %v", res.Content[0])
	}

	// Long-range query > 366 days should fail.
	res2, err := h.QueryHealthMetrics(context.Background(), mcppkg.CallToolRequest{}, struct {
		Source     string `json:"source"`
		MetricType string `json:"metric_type"`
		From       string `json:"from"`
		To         string `json:"to"`
	}{
		From: "2025-01-01T00:00:00Z",
		To:   "2026-06-14T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if !strings.Contains(contentString(res2.Content[0]), "366 days") {
		t.Fatalf("expected 366-day limit error, got: %v", res2.Content[0])
	}
}

func TestReversedRangeRejected(t *testing.T) {
	h := mcp.NewHandler(store.HealthStore(dummyStore{}))
	res, err := h.GetHealthSummary(context.Background(), mcppkg.CallToolRequest{}, struct {
		From string `json:"from"`
		To   string `json:"to"`
	}{
		From: "2026-06-14T00:00:00Z",
		To:   "2026-06-01T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if !strings.Contains(contentString(res.Content[0]), "after") {
		t.Fatalf("expected reversed range error, got: %v", res.Content[0])
	}
}
