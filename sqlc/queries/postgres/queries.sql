-- name: UpsertMetric :exec
INSERT INTO health_metrics (source, metric_type, recorded_at, value, unit, metadata)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (source, metric_type, recorded_at) DO UPDATE
SET value = EXCLUDED.value,
    unit = EXCLUDED.unit,
    metadata = EXCLUDED.metadata;

-- name: QueryMetrics :many
SELECT id, source, metric_type, recorded_at, value, unit, metadata
FROM health_metrics
WHERE recorded_at >= $1 AND recorded_at <= $2
  AND ($3::text = '' OR source = $3)
  AND ($4::text = '' OR metric_type = $4)
ORDER BY recorded_at;

-- name: UpsertHRSample :exec
INSERT INTO hr_samples (source, recorded_at, bpm, context)
VALUES ($1, $2, $3, $4)
ON CONFLICT (source, recorded_at) DO UPDATE
SET bpm = EXCLUDED.bpm,
    context = EXCLUDED.context;

-- name: GetHRSeries :many
SELECT source, recorded_at, bpm, context
FROM hr_samples
WHERE recorded_at >= $1 AND recorded_at <= $2
  AND ($3::text = '' OR source = $3)
ORDER BY recorded_at;

-- name: UpsertSleepSession :exec
INSERT INTO sleep_sessions (
    source, start_time, end_time, total_sleep_ms, sws_ms, rem_ms, light_ms,
    awake_ms, performance_pct, efficiency_pct, consistency_pct, cycles, raw_payload
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (source, start_time) DO UPDATE
SET end_time = EXCLUDED.end_time,
    total_sleep_ms = EXCLUDED.total_sleep_ms,
    sws_ms = EXCLUDED.sws_ms,
    rem_ms = EXCLUDED.rem_ms,
    light_ms = EXCLUDED.light_ms,
    awake_ms = EXCLUDED.awake_ms,
    performance_pct = EXCLUDED.performance_pct,
    efficiency_pct = EXCLUDED.efficiency_pct,
    consistency_pct = EXCLUDED.consistency_pct,
    cycles = EXCLUDED.cycles,
    raw_payload = EXCLUDED.raw_payload;

-- name: GetSleepSessions :many
SELECT id, source, start_time, end_time, total_sleep_ms, sws_ms, rem_ms, light_ms,
       awake_ms, performance_pct, efficiency_pct, consistency_pct, cycles, raw_payload
FROM sleep_sessions
WHERE start_time >= $1 AND start_time <= $2
ORDER BY start_time;

-- name: UpsertWorkout :exec
INSERT INTO workouts (
    source, activity_type, start_time, end_time, strain, avg_hr, max_hr, calories, distance_m, raw_payload
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (source, start_time) DO UPDATE
SET activity_type = EXCLUDED.activity_type,
    end_time = EXCLUDED.end_time,
    strain = EXCLUDED.strain,
    avg_hr = EXCLUDED.avg_hr,
    max_hr = EXCLUDED.max_hr,
    calories = EXCLUDED.calories,
    distance_m = EXCLUDED.distance_m,
    raw_payload = EXCLUDED.raw_payload;

-- name: GetWorkouts :many
SELECT id, source, activity_type, start_time, end_time, strain, avg_hr, max_hr, calories, distance_m, raw_payload
FROM workouts
WHERE start_time >= $1 AND start_time <= $2
ORDER BY start_time;

-- name: GetSyncCursor :one
SELECT last_cursor FROM sync_state WHERE source = $1;

-- name: SetSyncCursor :exec
INSERT INTO sync_state (source, last_cursor, last_synced_at)
VALUES ($1, $2, $3)
ON CONFLICT (source) DO UPDATE
SET last_cursor = EXCLUDED.last_cursor,
    last_synced_at = EXCLUDED.last_synced_at;

-- name: GetHealthSummary :many
SELECT
    date_trunc('day', recorded_at)::date::text AS day,
    AVG(CASE WHEN metric_type = 'recovery_pct' THEN value END) AS avg_recovery,
    AVG(CASE WHEN metric_type = 'hrv_ms' THEN value END) AS avg_hrv,
    AVG(CASE WHEN metric_type = 'rhr_bpm' THEN value END) AS avg_rhr,
    SUM(CASE WHEN metric_type = 'strain' THEN value ELSE 0 END) AS total_strain,
    SUM(CASE WHEN metric_type = 'total_sleep_ms' THEN value ELSE 0 END) AS total_sleep_ms
FROM health_metrics
WHERE recorded_at >= $1 AND recorded_at <= $2
GROUP BY day
ORDER BY day;
