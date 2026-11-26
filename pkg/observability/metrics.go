// Package observability exposes provider-neutral migration metrics.
package observability

import (
 "fmt"
 "sort"
 "strings"
 "sync"
)

const (
 MetricPreflightTotal = "exit_operator_migration_preflight_total"
 MetricTransfersTotal = "exit_operator_migration_transfers_total"
 MetricTransferBytes = "exit_operator_migration_transfer_bytes_total"
 MetricGateDuration = "exit_operator_migration_gate_duration_seconds"
 MetricMigrationFailures = "exit_operator_migration_failures_total"
)

type Registry struct { mu sync.Mutex; counter map[string]uint64; gauge map[string]float64 }
func NewRegistry() *Registry { return &Registry{counter: map[string]uint64{}, gauge: map[string]float64{}} }
func (r *Registry) Inc(name string, labels map[string]string) { r.mu.Lock(); defer r.mu.Unlock(); r.counter[seriesKey(name,labels)]++ }
func (r *Registry) Add(name string, labels map[string]string, value uint64) { r.mu.Lock(); defer r.mu.Unlock(); r.counter[seriesKey(name,labels)] += value }
func (r *Registry) Set(name string, labels map[string]string, value float64) { r.mu.Lock(); defer r.mu.Unlock(); r.gauge[seriesKey(name,labels)] = value }
func (r *Registry) RenderPrometheus() string {
 r.mu.Lock(); defer r.mu.Unlock()
 keys:=make([]string,0,len(r.counter)+len(r.gauge))
 for k:=range r.counter { keys=append(keys,k) }; for k:=range r.gauge { keys=append(keys,k) }; sort.Strings(keys)
 var b strings.Builder
 for _,k:=range keys { if v,ok:=r.counter[k];ok { fmt.Fprintf(&b,"%s %d\n",k,v);continue }; fmt.Fprintf(&b,"%s %g\n",k,r.gauge[k]) }
 return b.String()
}
func seriesKey(name string, labels map[string]string) string {
 if len(labels)==0{return name}; keys:=make([]string,0,len(labels));for k:=range labels{keys=append(keys,k)};sort.Strings(keys)
 parts:=make([]string,0,len(keys));for _,k:=range keys{parts=append(parts,fmt.Sprintf(`%s=%q`,k,labels[k]))};return name+"{"+strings.Join(parts,",")+"}"
}
