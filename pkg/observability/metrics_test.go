package observability

import (
	"strings"
	"testing"
)

func TestRegistryRendersDeterministically(t *testing.T) {
	r := NewRegistry()
	r.Inc(MetricPreflightTotal, map[string]string{"result": "pass", "destination": "aws"})
	r.Add(MetricTransferBytes, map[string]string{"destination": "aws"}, 512)
	r.Set(MetricGateDuration, map[string]string{"gate": "security"}, 2.5)

	got := r.RenderPrometheus()
	for _, want := range []string{
		`uveo_migration_gate_duration_seconds{gate="security"} 2.5`,
		`uveo_migration_preflight_total{destination="aws",result="pass"} 1`,
		`uveo_migration_transfer_bytes_total{destination="aws"} 512`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func TestRegistryAccumulatesCounters(t *testing.T) {
	r := NewRegistry()
	r.Inc(MetricTransfersTotal, map[string]string{"result": "completed"})
	r.Inc(MetricTransfersTotal, map[string]string{"result": "completed"})
	if got := r.RenderPrometheus(); !strings.Contains(got, " 2\n") {
		t.Fatalf("expected accumulated counter, got %q", got)
	}
}

func TestRegistryEscapesLabelValues(t *testing.T) {
	r := NewRegistry()
	r.Set(MetricGateDuration, map[string]string{"gate": "security\\review\n\"primary\""}, 1)

	want := `uveo_migration_gate_duration_seconds{gate="security\\review\n\"primary\""} 1`
	if got := r.RenderPrometheus(); got != want+"\n" {
		t.Fatalf("escaped output = %q, want %q", got, want)
	}
}
