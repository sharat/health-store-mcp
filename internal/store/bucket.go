package store

import (
	"sort"
	"time"

	"github.com/sarat/health-store-mcp/internal/model"
)

func bucketHR(samples []model.HRSample, bucket time.Duration) []model.HRBucket {
	if bucket <= 0 {
		bucket = time.Minute
	}
	m := make(map[time.Time]*model.HRBucket)
	for _, s := range samples {
		key := s.RecordedAt.Truncate(bucket)
		b, ok := m[key]
		if !ok {
			b = &model.HRBucket{BucketStart: key, MinBPM: s.BPM}
			m[key] = b
		}
		b.SampleCount++
		b.AvgBPM += float64(s.BPM)
		if s.BPM < b.MinBPM {
			b.MinBPM = s.BPM
		}
		if s.BPM > b.MaxBPM {
			b.MaxBPM = s.BPM
		}
	}
	for _, b := range m {
		b.AvgBPM /= float64(b.SampleCount)
	}
	keys := make([]time.Time, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].Before(keys[j]) })
	out := make([]model.HRBucket, len(keys))
	for i, k := range keys {
		out[i] = *m[k]
	}
	return out
}
