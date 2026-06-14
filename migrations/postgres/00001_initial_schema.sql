-- +goose Up
-- +goose StatementBegin
CREATE TABLE health_metrics (
    id BIGSERIAL PRIMARY KEY,
    source TEXT NOT NULL,
    metric_type TEXT NOT NULL,
    recorded_at TIMESTAMP NOT NULL,
    value DOUBLE PRECISION NOT NULL,
    unit TEXT,
    metadata JSONB,
    UNIQUE (source, metric_type, recorded_at)
);
CREATE INDEX idx_health_metrics_lookup ON health_metrics (metric_type, recorded_at);

CREATE TABLE hr_samples (
    source TEXT NOT NULL,
    recorded_at TIMESTAMP NOT NULL,
    bpm SMALLINT NOT NULL,
    context TEXT,
    PRIMARY KEY (source, recorded_at)
);
CREATE INDEX idx_hr_samples_time ON hr_samples (recorded_at);

CREATE TABLE sleep_sessions (
    id BIGSERIAL PRIMARY KEY,
    source TEXT NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    total_sleep_ms INTEGER,
    sws_ms INTEGER,
    rem_ms INTEGER,
    light_ms INTEGER,
    awake_ms INTEGER,
    performance_pct DOUBLE PRECISION,
    efficiency_pct DOUBLE PRECISION,
    consistency_pct DOUBLE PRECISION,
    cycles INTEGER,
    raw_payload JSONB,
    UNIQUE (source, start_time)
);

CREATE TABLE workouts (
    id BIGSERIAL PRIMARY KEY,
    source TEXT NOT NULL,
    activity_type TEXT,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    strain DOUBLE PRECISION,
    avg_hr SMALLINT,
    max_hr SMALLINT,
    calories DOUBLE PRECISION,
    distance_m DOUBLE PRECISION,
    raw_payload JSONB,
    UNIQUE (source, start_time)
);

CREATE TABLE sync_state (
    source TEXT PRIMARY KEY,
    last_cursor TEXT,
    last_synced_at TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS sync_state;
DROP TABLE IF EXISTS workouts;
DROP TABLE IF EXISTS sleep_sessions;
DROP TABLE IF EXISTS hr_samples;
DROP TABLE IF EXISTS health_metrics;
-- +goose StatementEnd
