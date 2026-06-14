package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/sarat/health-store-mcp/internal/model"
	"github.com/sarat/health-store-mcp/internal/store/litestore"
)

type sqliteStore struct {
	db *sql.DB
	q  *litestore.Queries
}

func newSQLiteStore(db *sql.DB) *sqliteStore {
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		log.Printf("sqlite: could not enable WAL mode: %v", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		log.Printf("sqlite: could not enable foreign keys: %v", err)
	}
	return &sqliteStore{db: db, q: litestore.New(db)}
}

// NewSQLiteStore returns an SQLite-backed HealthStore for tests.
func NewSQLiteStore(db *sql.DB) HealthStore {
	return newSQLiteStore(db)
}

func (s *sqliteStore) UpsertMetrics(ctx context.Context, metrics []model.Metric) error {
	for _, m := range metrics {
		meta, err := json.Marshal(m.Metadata)
		if err != nil {
			return fmt.Errorf("marshal metadata: %w", err)
		}
		if err := s.q.UpsertMetric(ctx, litestore.UpsertMetricParams{
			Source:     m.Source,
			MetricType: m.MetricType,
			RecordedAt: m.RecordedAt,
			Value:      m.Value,
			Unit:       sql.NullString{String: m.Unit, Valid: m.Unit != ""},
			Metadata:   sql.NullString{String: string(meta), Valid: len(meta) > 0},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *sqliteStore) QueryMetrics(ctx context.Context, f model.MetricFilter) ([]model.Metric, error) {
	rows, err := s.q.QueryMetrics(ctx, litestore.QueryMetricsParams{
		RecordedAt:   f.From,
		RecordedAt_2: f.To,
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
			RecordedAt: r.RecordedAt,
			Value:      r.Value,
			Unit:       r.Unit.String,
		}
		if r.Metadata.Valid {
			_ = json.Unmarshal([]byte(r.Metadata.String), &out[i].Metadata)
		}
	}
	return out, nil
}

func (s *sqliteStore) UpsertHRSamples(ctx context.Context, samples []model.HRSample) error {
	for _, sample := range samples {
		if err := s.q.UpsertHRSample(ctx, litestore.UpsertHRSampleParams{
			Source:     sample.Source,
			RecordedAt: sample.RecordedAt,
			Bpm:        int64(sample.BPM),
			Context:    sql.NullString{String: sample.Context, Valid: sample.Context != ""},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *sqliteStore) GetHRSeries(ctx context.Context, from, to time.Time, source string) ([]model.HRSample, error) {
	rows, err := s.q.GetHRSeries(ctx, litestore.GetHRSeriesParams{
		RecordedAt:   from,
		RecordedAt_2: to,
		Column3:      source,
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.HRSample, len(rows))
	for i, r := range rows {
		out[i] = model.HRSample{
			Source:     r.Source,
			RecordedAt: r.RecordedAt,
			BPM:        int(r.Bpm),
			Context:    r.Context.String,
		}
	}
	return out, nil
}

func (s *sqliteStore) GetHRSeriesAggregated(ctx context.Context, from, to time.Time, bucket time.Duration) ([]model.HRBucket, error) {
	rows, err := s.GetHRSeries(ctx, from, to, "")
	if err != nil {
		return nil, err
	}
	return bucketHR(rows, bucket), nil
}

func (s *sqliteStore) UpsertSleepSession(ctx context.Context, sess model.SleepSession) error {
	return s.q.UpsertSleepSession(ctx, litestore.UpsertSleepSessionParams{
		Source:         sess.Source,
		StartTime:      sess.StartTime,
		EndTime:        sess.EndTime,
		TotalSleepMs:   sql.NullInt64{Int64: int64(sess.TotalSleepMs), Valid: true},
		SwsMs:          sql.NullInt64{Int64: int64(sess.SWSMs), Valid: true},
		RemMs:          sql.NullInt64{Int64: int64(sess.REMMs), Valid: true},
		LightMs:        sql.NullInt64{Int64: int64(sess.LightMs), Valid: true},
		AwakeMs:        sql.NullInt64{Int64: int64(sess.AwakeMs), Valid: true},
		PerformancePct: sql.NullFloat64{Float64: sess.PerformancePct, Valid: true},
		EfficiencyPct:  sql.NullFloat64{Float64: sess.EfficiencyPct, Valid: true},
		ConsistencyPct: sql.NullFloat64{Float64: sess.ConsistencyPct, Valid: true},
		Cycles:         sql.NullInt64{Int64: int64(sess.Cycles), Valid: true},
		RawPayload:     sql.NullString{String: string(sess.RawPayload), Valid: len(sess.RawPayload) > 0},
	})
}

func (s *sqliteStore) GetSleepSessions(ctx context.Context, from, to time.Time) ([]model.SleepSession, error) {
	rows, err := s.q.GetSleepSessions(ctx, litestore.GetSleepSessionsParams{
		StartTime:   from,
		StartTime_2: to,
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.SleepSession, len(rows))
	for i, r := range rows {
		out[i] = model.SleepSession{
			ID:             r.ID,
			Source:         r.Source,
			StartTime:      r.StartTime,
			EndTime:        r.EndTime,
			TotalSleepMs:   int(r.TotalSleepMs.Int64),
			SWSMs:          int(r.SwsMs.Int64),
			REMMs:          int(r.RemMs.Int64),
			LightMs:        int(r.LightMs.Int64),
			AwakeMs:        int(r.AwakeMs.Int64),
			PerformancePct: r.PerformancePct.Float64,
			EfficiencyPct:  r.EfficiencyPct.Float64,
			ConsistencyPct: r.ConsistencyPct.Float64,
			Cycles:         int(r.Cycles.Int64),
			RawPayload:     json.RawMessage(r.RawPayload.String),
		}
	}
	return out, nil
}

func (s *sqliteStore) UpsertWorkout(ctx context.Context, w model.Workout) error {
	return s.q.UpsertWorkout(ctx, litestore.UpsertWorkoutParams{
		Source:       w.Source,
		ActivityType: sql.NullString{String: w.ActivityType, Valid: w.ActivityType != ""},
		StartTime:    w.StartTime,
		EndTime:      w.EndTime,
		Strain:       sql.NullFloat64{Float64: w.Strain, Valid: true},
		AvgHr:        sql.NullInt64{Int64: int64(w.AvgHR), Valid: true},
		MaxHr:        sql.NullInt64{Int64: int64(w.MaxHR), Valid: true},
		Calories:     sql.NullFloat64{Float64: w.Calories, Valid: true},
		DistanceM:    sql.NullFloat64{Float64: w.DistanceM, Valid: true},
		RawPayload:   sql.NullString{String: string(w.RawPayload), Valid: len(w.RawPayload) > 0},
	})
}

func (s *sqliteStore) GetWorkouts(ctx context.Context, from, to time.Time) ([]model.Workout, error) {
	rows, err := s.q.GetWorkouts(ctx, litestore.GetWorkoutsParams{
		StartTime:   from,
		StartTime_2: to,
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
			StartTime:    r.StartTime,
			EndTime:      r.EndTime,
			Strain:       r.Strain.Float64,
			AvgHR:        int(r.AvgHr.Int64),
			MaxHR:        int(r.MaxHr.Int64),
			Calories:     r.Calories.Float64,
			DistanceM:    r.DistanceM.Float64,
			RawPayload:   json.RawMessage(r.RawPayload.String),
		}
	}
	return out, nil
}

func (s *sqliteStore) GetSyncCursor(ctx context.Context, source string) (string, error) {
	row, err := s.q.GetSyncCursor(ctx, source)
	if err != nil {
		return "", err
	}
	return row.String, nil
}

func (s *sqliteStore) SetSyncCursor(ctx context.Context, source, cursor string) error {
	return s.q.SetSyncCursor(ctx, litestore.SetSyncCursorParams{
		Source:       source,
		LastCursor:   sql.NullString{String: cursor, Valid: cursor != ""},
		LastSyncedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
	})
}
