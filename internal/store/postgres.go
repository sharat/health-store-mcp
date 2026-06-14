package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sarat/health-store-mcp/internal/model"
	"github.com/sarat/health-store-mcp/internal/store/pgstore"
)

type postgresStore struct {
	q *pgstore.Queries
}

// NewPostgresStore returns a Postgres-backed HealthStore from a DATABASE_URL.
func NewPostgresStore(databaseURL string) (HealthStore, error) {
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, err
	}
	return newPostgresStore(pool), nil
}

func newPostgresStore(pool *pgxpool.Pool) *postgresStore {
	return &postgresStore{q: pgstore.New(pool)}
}

func (s *postgresStore) UpsertMetrics(ctx context.Context, metrics []model.Metric) error {
	for _, m := range metrics {
		meta, err := json.Marshal(m.Metadata)
		if err != nil {
			return fmt.Errorf("marshal metadata: %w", err)
		}
		if err := s.q.UpsertMetric(ctx, pgstore.UpsertMetricParams{
			Source:     m.Source,
			MetricType: m.MetricType,
			RecordedAt: pgtype.Timestamp{Time: m.RecordedAt, Valid: true},
			Value:      m.Value,
			Unit:       pgtype.Text{String: m.Unit, Valid: m.Unit != ""},
			Metadata:   meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *postgresStore) QueryMetrics(ctx context.Context, f model.MetricFilter) ([]model.Metric, error) {
	rows, err := s.q.QueryMetrics(ctx, pgstore.QueryMetricsParams{
		RecordedAt:   pgtype.Timestamp{Time: f.From, Valid: true},
		RecordedAt_2: pgtype.Timestamp{Time: f.To, Valid: true},
		Column3:      f.Source,
		Column4:      f.MetricType,
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.Metric, len(rows))
	for i, r := range rows {
		out[i] = model.Metric{
			ID:         r.ID,
			Source:     r.Source,
			MetricType: r.MetricType,
			RecordedAt: r.RecordedAt.Time,
			Value:      r.Value,
			Unit:       r.Unit.String,
		}
		if len(r.Metadata) > 0 {
			_ = json.Unmarshal(r.Metadata, &out[i].Metadata)
		}
	}
	return out, nil
}

func (s *postgresStore) UpsertHRSamples(ctx context.Context, samples []model.HRSample) error {
	for _, sample := range samples {
		if err := s.q.UpsertHRSample(ctx, pgstore.UpsertHRSampleParams{
			Source:     sample.Source,
			RecordedAt: pgtype.Timestamp{Time: sample.RecordedAt, Valid: true},
			Bpm:        int16(sample.BPM),
			Context:    pgtype.Text{String: sample.Context, Valid: sample.Context != ""},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *postgresStore) GetHRSeries(ctx context.Context, from, to time.Time, source string) ([]model.HRSample, error) {
	rows, err := s.q.GetHRSeries(ctx, pgstore.GetHRSeriesParams{
		RecordedAt:   pgtype.Timestamp{Time: from, Valid: true},
		RecordedAt_2: pgtype.Timestamp{Time: to, Valid: true},
		Column3:      source,
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.HRSample, len(rows))
	for i, r := range rows {
		out[i] = model.HRSample{
			Source:     r.Source,
			RecordedAt: r.RecordedAt.Time,
			BPM:        int(r.Bpm),
			Context:    r.Context.String,
		}
	}
	return out, nil
}

func (s *postgresStore) GetHRSeriesAggregated(ctx context.Context, from, to time.Time, bucket time.Duration) ([]model.HRBucket, error) {
	rows, err := s.GetHRSeries(ctx, from, to, "")
	if err != nil {
		return nil, err
	}
	return bucketHR(rows, bucket), nil
}

func (s *postgresStore) UpsertSleepSession(ctx context.Context, sess model.SleepSession) error {
	return s.q.UpsertSleepSession(ctx, pgstore.UpsertSleepSessionParams{
		Source:         sess.Source,
		StartTime:      pgtype.Timestamp{Time: sess.StartTime, Valid: true},
		EndTime:        pgtype.Timestamp{Time: sess.EndTime, Valid: true},
		TotalSleepMs:   pgtype.Int4{Int32: int32(sess.TotalSleepMs), Valid: true},
		SwsMs:          pgtype.Int4{Int32: int32(sess.SWSMs), Valid: true},
		RemMs:          pgtype.Int4{Int32: int32(sess.REMMs), Valid: true},
		LightMs:        pgtype.Int4{Int32: int32(sess.LightMs), Valid: true},
		AwakeMs:        pgtype.Int4{Int32: int32(sess.AwakeMs), Valid: true},
		PerformancePct: pgtype.Float8{Float64: sess.PerformancePct, Valid: true},
		EfficiencyPct:  pgtype.Float8{Float64: sess.EfficiencyPct, Valid: true},
		ConsistencyPct: pgtype.Float8{Float64: sess.ConsistencyPct, Valid: true},
		Cycles:         pgtype.Int4{Int32: int32(sess.Cycles), Valid: true},
		RawPayload:     []byte(sess.RawPayload),
	})
}

func (s *postgresStore) GetSleepSessions(ctx context.Context, from, to time.Time) ([]model.SleepSession, error) {
	rows, err := s.q.GetSleepSessions(ctx, pgstore.GetSleepSessionsParams{
		StartTime:   pgtype.Timestamp{Time: from, Valid: true},
		StartTime_2: pgtype.Timestamp{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.SleepSession, len(rows))
	for i, r := range rows {
		out[i] = model.SleepSession{
			ID:             r.ID,
			Source:         r.Source,
			StartTime:      r.StartTime.Time,
			EndTime:        r.EndTime.Time,
			TotalSleepMs:   int(r.TotalSleepMs.Int32),
			SWSMs:          int(r.SwsMs.Int32),
			REMMs:          int(r.RemMs.Int32),
			LightMs:        int(r.LightMs.Int32),
			AwakeMs:        int(r.AwakeMs.Int32),
			PerformancePct: r.PerformancePct.Float64,
			EfficiencyPct:  r.EfficiencyPct.Float64,
			ConsistencyPct: r.ConsistencyPct.Float64,
			Cycles:         int(r.Cycles.Int32),
			RawPayload:     r.RawPayload,
		}
	}
	return out, nil
}

func (s *postgresStore) UpsertWorkout(ctx context.Context, w model.Workout) error {
	return s.q.UpsertWorkout(ctx, pgstore.UpsertWorkoutParams{
		Source:       w.Source,
		ActivityType: pgtype.Text{String: w.ActivityType, Valid: w.ActivityType != ""},
		StartTime:    pgtype.Timestamp{Time: w.StartTime, Valid: true},
		EndTime:      pgtype.Timestamp{Time: w.EndTime, Valid: true},
		Strain:       pgtype.Float8{Float64: w.Strain, Valid: true},
		AvgHr:        pgtype.Int2{Int16: int16(w.AvgHR), Valid: true},
		MaxHr:        pgtype.Int2{Int16: int16(w.MaxHR), Valid: true},
		Calories:     pgtype.Float8{Float64: w.Calories, Valid: true},
		DistanceM:    pgtype.Float8{Float64: w.DistanceM, Valid: true},
		RawPayload:   []byte(w.RawPayload),
	})
}

func (s *postgresStore) GetWorkouts(ctx context.Context, from, to time.Time) ([]model.Workout, error) {
	rows, err := s.q.GetWorkouts(ctx, pgstore.GetWorkoutsParams{
		StartTime:   pgtype.Timestamp{Time: from, Valid: true},
		StartTime_2: pgtype.Timestamp{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.Workout, len(rows))
	for i, r := range rows {
		out[i] = model.Workout{
			ID:           r.ID,
			Source:       r.Source,
			ActivityType: r.ActivityType.String,
			StartTime:    r.StartTime.Time,
			EndTime:      r.EndTime.Time,
			Strain:       r.Strain.Float64,
			AvgHR:        int(r.AvgHr.Int16),
			MaxHR:        int(r.MaxHr.Int16),
			Calories:     r.Calories.Float64,
			DistanceM:    r.DistanceM.Float64,
			RawPayload:   r.RawPayload,
		}
	}
	return out, nil
}

func (s *postgresStore) GetSyncCursor(ctx context.Context, source string) (string, error) {
	row, err := s.q.GetSyncCursor(ctx, source)
	if err != nil {
		return "", err
	}
	return row.String, nil
}

func (s *postgresStore) SetSyncCursor(ctx context.Context, source, cursor string) error {
	return s.q.SetSyncCursor(ctx, pgstore.SetSyncCursorParams{
		Source:       source,
		LastCursor:   pgtype.Text{String: cursor, Valid: cursor != ""},
		LastSyncedAt: pgtype.Timestamp{Time: time.Now().UTC(), Valid: true},
	})
}
