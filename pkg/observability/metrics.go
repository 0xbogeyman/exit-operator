// Package observability exposes provider-neutral migration metrics.
package observability

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

const (
	MetricPreflightTotal    = "uveo_migration_preflight_total"
	MetricTransfersTotal    = "uveo_migration_transfers_total"
	MetricTransferBytes     = "uveo_migration_transfer_bytes_total"
	MetricGateDuration      = "uveo_migration_gate_duration_seconds"
	MetricMigrationFailures = "uveo_migration_failures_total"
)

// Registry is a small, concurrency-safe Prometheus text exposition registry.
// Labels are canonicalized to keep metric output deterministic.
type Registry struct {
	mu      sync.Mutex
	counter map[string]uint64
	gauge   map[string]float64
}

func NewRegistry() *Registry {
	return &Registry{counter: map[string]uint64{}, gauge: map[string]float64{}}
}

func (r *Registry) Inc(name string, labels map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counter[seriesKey(name, labels)]++
}

func (r *Registry) Add(name string, labels map[string]string, value uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counter[seriesKey(name, labels)] += value
}

func (r *Registry) Set(name string, labels map[string]string, value float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gauge[seriesKey(name, labels)] = value
}

func (r *Registry) RenderPrometheus() string {
	r.mu.Lock()
	defer r.mu.Unlock()

	keys := make([]string, 0, len(r.counter)+len(r.gauge))
	for key := range r.counter {
		keys = append(keys, key)
	}
	for key := range r.gauge {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, key := range keys {
		if value, ok := r.counter[key]; ok {
			fmt.Fprintf(&b, "%s %d\n", key, value)
			continue
		}
		fmt.Fprintf(&b, "%s %g\n", key, r.gauge[key])
	}
	return b.String()
}

func seriesKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf(`%s="%s"`, key, escapeLabelValue(labels[key])))
	}
	return name + "{" + strings.Join(parts, ",") + "}"
}

func escapeLabelValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return value
}
