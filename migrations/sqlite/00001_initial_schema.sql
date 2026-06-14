-- +goose Up
-- +goose StatementBegin
CREATE TABLE health_metrics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source TEXT NOT NULL,
    metric_type TEXT NOT NULL,
    recorded_at TIMESTAMP NOT NULL,
    value REAL NOT NULL,
    unit TEXT,
    metadata TEXT,
    UNIQUE (source, metric_type, recorded_at)
);
CREATE INDEX idx_health_metrics_lookup ON health_metrics (metric_type, recorded_at);

CREATE TABLE hr_samples (
    source TEXT NOT NULL,
    recorded_at TIMESTAMP NOT NULL,
    bpm INTEGER NOT NULL,
    context TEXT,
    PRIMARY KEY (source, recorded_at)
);
CREATE INDEX idx_hr_samples_time ON hr_samples (recorded_at);

CREATE TABLE sleep_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source TEXT NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    total_sleep_ms INTEGER,
    sws_ms INTEGER,
    rem_ms INTEGER,
    light_ms INTEGER,
    awake_ms INTEGER,
    performance_pct REAL,
    efficiency_pct REAL,
    consistency_pct REAL,
    cycles INTEGER,
    raw_payload TEXT,
    UNIQUE (source, start_time)
);

CREATE TABLE workouts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source TEXT NOT NULL,
    activity_type TEXT,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    strain REAL,
    avg_hr INTEGER,
    max_hr INTEGER,
    calories REAL,
    distance_m REAL,
    raw_payload TEXT,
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
