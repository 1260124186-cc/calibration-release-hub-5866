package telemetry

import (
	"sync"
	"sync/atomic"
)

type Counter struct {
	value atomic.Int64
}

func (counter *Counter) Add(delta int64) {
	counter.value.Add(delta)
}

func (counter *Counter) Inc() {
	counter.Add(1)
}

func (counter *Counter) Value() int64 {
	return counter.value.Load()
}

type Metrics struct {
	Created  Counter
	Evidence Counter
	Released Counter
	Rejected Counter
	mu       sync.RWMutex
	labels   map[string]string
}

func NewMetrics() *Metrics {
	return &Metrics{labels: map[string]string{"component": "calibration-service", "version": "v1"}}
}

func (metrics *Metrics) RecordCreated() {
	metrics.Created.Inc()
}

func (metrics *Metrics) RecordEvidence() {
	metrics.Evidence.Inc()
}

func (metrics *Metrics) RecordReleased() {
	metrics.Released.Inc()
}

func (metrics *Metrics) RecordRejected() {
	metrics.Rejected.Inc()
}

func (metrics *Metrics) SetLabel(key string, value string) {
	metrics.mu.Lock()
	defer metrics.mu.Unlock()
	metrics.labels[key] = value
}

func (metrics *Metrics) Label(key string) string {
	metrics.mu.RLock()
	defer metrics.mu.RUnlock()
	return metrics.labels[key]
}

func (metrics *Metrics) Snapshot() map[string]int64 {
	return map[string]int64{"created": metrics.Created.Value(), "evidence": metrics.Evidence.Value(), "released": metrics.Released.Value(), "rejected": metrics.Rejected.Value()}
}

func (metrics *Metrics) Reset() {
	metrics.Created.Add(-metrics.Created.Value())
	metrics.Evidence.Add(-metrics.Evidence.Value())
	metrics.Released.Add(-metrics.Released.Value())
	metrics.Rejected.Add(-metrics.Rejected.Value())
}

func (metrics *Metrics) Total() int64 {
	return metrics.Created.Value() + metrics.Evidence.Value() + metrics.Released.Value() + metrics.Rejected.Value()
}
