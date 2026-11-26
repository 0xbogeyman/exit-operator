# Exit Operator Build 0062 — Observability and Prometheus

Build 0062 adds a provider-neutral observability contract to the OpenShift/Kubernetes exit-migration path.

## Metrics

Exit Operator exposes deterministic Prometheus text metrics for:

- security and compatibility preflight results;
- completed migration transfers;
- transferred bytes;
- migration-gate duration; and
- migration failures.

Metric labels must describe operational context only. Provider credentials, secret names, tokens, source object payloads, and personally identifying content are prohibited.

## Cluster integration

Apply `config/metrics/service.yaml` to publish the operator metrics endpoint. Apply `config/metrics/servicemonitor.yaml` only on clusters that provide the Prometheus Operator CRD.

The ServiceMonitor is a discovery configuration, not evidence that Prometheus is running or that alert delivery is configured. Validate scraping, retention, access controls, and alerts in the target OpenShift/Kubernetes environment before a migration.
