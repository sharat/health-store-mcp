package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/sarat/health-store-mcp/internal/model"
	"github.com/sarat/health-store-mcp/internal/store"
)

// Handler holds dependencies for MCP tool handlers.
type Handler struct {
	store store.HealthStore
}

// NewHandler creates an MCP handler backed by the given store.
func NewHandler(s store.HealthStore) *Handler {
	return &Handler{store: s}
}

// Register wires all health tools into an MCP server.
func (h *Handler) Register(s *server.MCPServer) {
	// 1. query_health_metrics
	s.AddTool(
		mcp.NewTool("query_health_metrics",
			mcp.WithDescription("Query normalized health metrics by source, type, and time range."),
			mcp.WithString("source", mcp.Description("Optional data source filter (whoop, apple_health, strava)")),
			mcp.WithString("metric_type", mcp.Description("Optional metric type filter (recovery_pct, hrv_ms, rhr_bpm, spo2_pct, strain, etc.)")),
			mcp.WithString("from", mcp.Required(), mcp.Description("Start ISO-8601 timestamp")),
			mcp.WithString("to", mcp.Required(), mcp.Description("End ISO-8601 timestamp")),
		),
		mcp.NewTypedToolHandler(h.QueryHealthMetrics),
	)

	// 2. get_health_summary
	s.AddTool(
		mcp.NewTool("get_health_summary",
			mcp.WithDescription("Daily health summary: avg recovery, HRV, RHR, total strain, total sleep."),
			mcp.WithString("from", mcp.Required(), mcp.Description("Start ISO-8601 timestamp")),
			mcp.WithString("to", mcp.Required(), mcp.Description("End ISO-8601 timestamp")),
		),
		mcp.NewTypedToolHandler(h.GetHealthSummary),
	)

	// 3. get_heart_rate_series
	s.AddTool(
		mcp.NewTool("get_heart_rate_series",
			mcp.WithDescription("Raw heart-rate samples for a short time window."),
			mcp.WithString("from", mcp.Required(), mcp.Description("Start ISO-8601 timestamp")),
			mcp.WithString("to", mcp.Required(), mcp.Description("End ISO-8601 timestamp")),
			mcp.WithString("source", mcp.Description("Optional source filter")),
		),
		mcp.NewTypedToolHandler(h.GetHeartRateSeries),
	)

	// 4. get_heart_rate_summary
	s.AddTool(
		mcp.NewTool("get_heart_rate_summary",
			mcp.WithDescription("Bucketed heart-rate statistics over a time range."),
			mcp.WithString("from", mcp.Required(), mcp.Description("Start ISO-8601 timestamp")),
			mcp.WithString("to", mcp.Required(), mcp.Description("End ISO-8601 timestamp")),
			mcp.WithNumber("bucket_minutes", mcp.Description("Bucket size in minutes"), mcp.DefaultNumber(5)),
		),
		mcp.NewTypedToolHandler(h.GetHeartRateSummary),
	)

	// 5. get_sleep_sessions
	s.AddTool(
		mcp.NewTool("get_sleep_sessions",
			mcp.WithDescription("Sleep sessions in the requested time range."),
			mcp.WithString("from", mcp.Required(), mcp.Description("Start ISO-8601 timestamp")),
			mcp.WithString("to", mcp.Required(), mcp.Description("End ISO-8601 timestamp")),
		),
		mcp.NewTypedToolHandler(h.GetSleepSessions),
	)

	// 6. get_workouts
	s.AddTool(
		mcp.NewTool("get_workouts",
			mcp.WithDescription("Workouts / activities in the requested time range."),
			mcp.WithString("from", mcp.Required(), mcp.Description("Start ISO-8601 timestamp")),
			mcp.WithString("to", mcp.Required(), mcp.Description("End ISO-8601 timestamp")),
		),
		mcp.NewTypedToolHandler(h.GetWorkouts),
	)

	// 7. store_metric
	s.AddTool(
		mcp.NewTool("store_metric",
			mcp.WithDescription("Store a single health metric (subjective or device-derived)."),
			mcp.WithString("source", mcp.Required(), mcp.Description("Data source (e.g. 'manual', 'whoop')")),
			mcp.WithString("metric_type", mcp.Required(), mcp.Description("Metric type (e.g. 'mood', 'soreness', 'recovery_pct')")),
			mcp.WithString("recorded_at", mcp.Required(), mcp.Description("ISO-8601 timestamp")),
			mcp.WithNumber("value", mcp.Required(), mcp.Description("Numeric value")),
			mcp.WithString("unit", mcp.Description("Unit of measurement")),
			mcp.WithObject("metadata", mcp.Description("Optional key/value metadata")),
		),
		mcp.NewTypedToolHandler(h.StoreMetric),
	)
}

type rangeArgs struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func parseRange(r rangeArgs) (time.Time, time.Time, error) {
	from, err := time.Parse(time.RFC3339, r.From)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parsing 'from': %w", err)
	}
	to, err := time.Parse(time.RFC3339, r.To)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parsing 'to': %w", err)
	}
	if to.Before(from) {
		return time.Time{}, time.Time{}, fmt.Errorf("'to' must be after 'from'")
	}
	return from, to, nil
}

func parseHRRange(r rangeArgs) (time.Time, time.Time, error) {
	from, to, err := parseRange(r)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if to.Sub(from) > 90*24*time.Hour {
		return time.Time{}, time.Time{}, fmt.Errorf("heart-rate queries are limited to 90 days")
	}
	return from, to, nil
}

func parseLongRange(r rangeArgs) (time.Time, time.Time, error) {
	from, to, err := parseRange(r)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if to.Sub(from) > 366*24*time.Hour {
		return time.Time{}, time.Time{}, fmt.Errorf("time range is limited to 366 days")
	}
	return from, to, nil
}

func (h *Handler) QueryHealthMetrics(ctx context.Context, req mcp.CallToolRequest, args struct {
	Source     string `json:"source"`
	MetricType string `json:"metric_type"`
	From       string `json:"from"`
	To         string `json:"to"`
}) (*mcp.CallToolResult, error) {
	from, to, err := parseLongRange(rangeArgs{From: args.From, To: args.To})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	metrics, err := h.store.QueryMetrics(ctx, model.MetricFilter{
		Source:     args.Source,
		MetricType: args.MetricType,
		From:       from,
		To:         to,
	})
	if err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(metrics, "", "  ")
	return mcp.NewToolResultText(string(b)), nil
}

func (h *Handler) GetHealthSummary(ctx context.Context, req mcp.CallToolRequest, args struct {
	From string `json:"from"`
	To   string `json:"to"`
}) (*mcp.CallToolResult, error) {
	from, to, err := parseLongRange(rangeArgs{From: args.From, To: args.To})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	metrics, err := h.store.QueryMetrics(ctx, model.MetricFilter{From: from, To: to})
	if err != nil {
		return nil, err
	}

	type daySummary struct {
		Day            string  `json:"day"`
		AvgRecoveryPct float64 `json:"avg_recovery_pct"`
		AvgHRV         float64 `json:"avg_hrv_ms"`
		AvgRHR         float64 `json:"avg_rhr_bpm"`
		TotalStrain    float64 `json:"total_strain"`
		TotalSleepMs   float64 `json:"total_sleep_ms"`
	}

	days := make(map[string]*daySummary)
	for _, m := range metrics {
		day := m.RecordedAt.UTC().Format("2006-01-02")
		d, ok := days[day]
		if !ok {
			d = &daySummary{Day: day}
			days[day] = d
		}
		switch m.MetricType {
		case "recovery_pct":
			d.AvgRecoveryPct = m.Value
		case "hrv_ms":
			d.AvgHRV = m.Value
		case "rhr_bpm":
			d.AvgRHR = m.Value
		case "strain":
			d.TotalStrain += m.Value
		case "total_sleep_ms":
			d.TotalSleepMs += m.Value
		}
	}

	result := make([]*daySummary, 0, len(days))
	for _, d := range days {
		result = append(result, d)
	}
	b, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(b)), nil
}

func (h *Handler) GetHeartRateSeries(ctx context.Context, req mcp.CallToolRequest, args struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Source string `json:"source"`
}) (*mcp.CallToolResult, error) {
	from, to, err := parseHRRange(rangeArgs{From: args.From, To: args.To})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	rows, err := h.store.GetHRSeries(ctx, from, to, args.Source)
	if err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(rows, "", "  ")
	return mcp.NewToolResultText(string(b)), nil
}

func (h *Handler) GetHeartRateSummary(ctx context.Context, req mcp.CallToolRequest, args struct {
	From          string  `json:"from"`
	To            string  `json:"to"`
	BucketMinutes float64 `json:"bucket_minutes"`
}) (*mcp.CallToolResult, error) {
	from, to, err := parseHRRange(rangeArgs{From: args.From, To: args.To})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	bucket := time.Duration(args.BucketMinutes) * time.Minute
	if bucket <= 0 {
		bucket = 5 * time.Minute
	}
	buckets, err := h.store.GetHRSeriesAggregated(ctx, from, to, bucket)
	if err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(buckets, "", "  ")
	return mcp.NewToolResultText(string(b)), nil
}

func (h *Handler) GetSleepSessions(ctx context.Context, req mcp.CallToolRequest, args struct {
	From string `json:"from"`
	To   string `json:"to"`
}) (*mcp.CallToolResult, error) {
	from, to, err := parseLongRange(rangeArgs{From: args.From, To: args.To})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	rows, err := h.store.GetSleepSessions(ctx, from, to)
	if err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(rows, "", "  ")
	return mcp.NewToolResultText(string(b)), nil
}

func (h *Handler) GetWorkouts(ctx context.Context, req mcp.CallToolRequest, args struct {
	From string `json:"from"`
	To   string `json:"to"`
}) (*mcp.CallToolResult, error) {
	from, to, err := parseLongRange(rangeArgs{From: args.From, To: args.To})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	rows, err := h.store.GetWorkouts(ctx, from, to)
	if err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(rows, "", "  ")
	return mcp.NewToolResultText(string(b)), nil
}

func (h *Handler) StoreMetric(ctx context.Context, req mcp.CallToolRequest, args struct {
	Source     string         `json:"source"`
	MetricType string         `json:"metric_type"`
	RecordedAt string         `json:"recorded_at"`
	Value      float64        `json:"value"`
	Unit       string         `json:"unit"`
	Metadata   map[string]any `json:"metadata"`
}) (*mcp.CallToolResult, error) {
	ts, err := time.Parse(time.RFC3339, args.RecordedAt)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("parsing recorded_at: %v", err)), nil
	}
	if err := h.store.UpsertMetrics(ctx, []model.Metric{{
		Source:     args.Source,
		MetricType: args.MetricType,
		RecordedAt: ts,
		Value:      args.Value,
		Unit:       args.Unit,
		Metadata:   args.Metadata,
	}}); err != nil {
		return nil, err
	}
	return mcp.NewToolResultText("stored"), nil
}
