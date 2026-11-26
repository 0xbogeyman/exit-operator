package observability

import ("strings";"testing")

func TestRegistryRendersDeterministically(t *testing.T) {
 r:=NewRegistry()
 r.Inc(MetricPreflightTotal,map[string]string{"result":"pass","destination":"aws"})
 r.Add(MetricTransferBytes,map[string]string{"destination":"aws"},512)
 r.Set(MetricGateDuration,map[string]string{"gate":"security"},2.5)
 got:=r.RenderPrometheus()
 for _,want:=range []string{
  `exit_operator_migration_gate_duration_seconds{gate="security"} 2.5`,
  `exit_operator_migration_preflight_total{destination="aws",result="pass"} 1`,
  `exit_operator_migration_transfer_bytes_total{destination="aws"} 512`,
 } { if !strings.Contains(got,want){t.Fatalf("missing %q in %q",want,got)} }
}
func TestRegistryAccumulatesCounters(t *testing.T) {
 r:=NewRegistry();r.Inc(MetricTransfersTotal,map[string]string{"result":"completed"});r.Inc(MetricTransfersTotal,map[string]string{"result":"completed"})
 if got:=r.RenderPrometheus();!strings.Contains(got," 2\n"){t.Fatalf("expected accumulated counter, got %q",got)}
}
