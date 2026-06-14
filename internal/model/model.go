package model

import (
	"encoding/json"
	"time"
)

type Metric struct {
	ID         int64
	Source     string
	MetricType string
	RecordedAt time.Time
	Value      float64
	Unit       string
	Metadata   map[string]any
}

type HRSample struct {
	Source     string
	RecordedAt time.Time
	BPM        int
	Context    string
}

type SleepSession struct {
	ID             int64
	Source         string
	StartTime      time.Time
	EndTime        time.Time
	TotalSleepMs   int
	SWSMs          int
	REMMs          int
	LightMs        int
	AwakeMs        int
	PerformancePct float64
	EfficiencyPct  float64
	ConsistencyPct float64
	Cycles         int
	RawPayload     json.RawMessage
}

type Workout struct {
	ID           int64
	Source       string
	ActivityType string
	StartTime    time.Time
	EndTime      time.Time
	Strain       float64
	AvgHR        int
	MaxHR        int
	Calories     float64
	DistanceM    float64
	RawPayload   json.RawMessage
}

type HRBucket struct {
	BucketStart time.Time
	AvgBPM      float64
	MinBPM      int
	MaxBPM      int
	SampleCount int
}

type MetricFilter struct {
	Source     string
	MetricType string
	From       time.Time
	To         time.Time
}
