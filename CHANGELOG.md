# Changelog

All notable UVEO changes are documented here. Releases retain the API group `tools.kerketta.org` and GNU GPLv3.

## v1.0.0-build-0065 — OperatorHub and Release Hardening

### Added

- Release manifest validator for the required OpenShift/Kubernetes source, supported destinations, and essential release paths.
- Hardened OLM metadata, Build 0065 CSV, portable bundle-image Dockerfile, and bundle documentation.
- Explicit release-hardening checklist, implementation guide, test-status report, release manifest, and UI assets.

### External gates retained

- Git tag, GitHub Release, container build/sign/scan/publish, OLM catalog validation, GitHub Actions success, and live platform migration evidence are not marked complete.

## v1.0.0-build-0064 — Upgrade and Rollback Testing

### Added

- Sequential one-build upgrade validation and release-build parsing.
- Explicit prepared, validated, and activated checkpoints.
- Rollback guardrails: permitted before activation and source retirement; blocked after source retirement; compensation required after activation.
- Contract tests, sample configuration, OperatorHub CSV, release manifest, and UI mockup.

### Validation boundary

- No in-cluster operator upgrade, CRD conversion, controller restart, provider recovery, or source-restoration test is marked complete.

## v1.0.0-build-0063 — Full Multi-platform Migration E2E Matrix

### Added

- Deterministic acceptance-plan contract for OpenShift/Kubernetes exit migrations.
- Full destination matrix for KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, and GCP.
- Common safety-gate sequence covering inventory, security, storage, network, transfer, handoff, readiness, and approved activation.
- Matrix contract tests, sample configuration, OperatorHub CSV, release manifest, and UI mockup.

### Validation boundary

- The matrix rejects non-OpenShift sources and unsupported destinations.
- No live migration, provider credential, data-plane, boot, rollback, performance, or failover gate is marked complete.

## v1.0.0-build-0062 — Observability and Prometheus

### Added

- Provider-neutral Prometheus metric registry for preflight, transfer, byte, gate-duration, and failure telemetry.
- Deterministic metric-label canonicalization and contract tests.
- Metrics Service, optional Prometheus Operator ServiceMonitor, and observability sample.
- Build-specific implementation guide and explicit environment-dependent test status.

### Security posture

- Metrics labels must not contain credentials, provider Secret names, tokens, source payloads, or personally identifying content.
- A ServiceMonitor is configuration only; live scraping, alert delivery, retention, and access-control checks remain deployment gates.

### Validation

- Repository contract tests cover deterministic exposition and counter accumulation.
- Live Prometheus/OpenShift validation — explicit infrastructure gate, not marked complete.

## v1.0.0-build-0061 — Security/RBAC Hardening

### Added

- `pkg/security` policy validation and deterministic RBAC canonicalization.
- `SecurityProfile` `v1alpha1` CRD and sample manifest.
- Dedicated `uveo-operator` ServiceAccount and least-privilege Role/RoleBinding.
- Provider-Secret boundary, wildcard permission rejection, namespace-isolation checks.
- Restricted Pod Security and default-deny NetworkPolicy baselines.
- Credential-redaction and audit/event security gates.
- Build-specific GitHub Actions validation workflow.
- OperatorHub/OLM CSV, implementation guide, release manifest, test-status report, roadmap, and UI mockup.

### Validation

- `go test ./...` — PASS
- `go vet ./...` — PASS
- Live cluster security/E2E validation — explicit infrastructure gate, not marked complete.

## v1.0.0-build-0060 — Storage Hardening

- Storage profile compatibility, snapshot requirements, replication, IOPS/throughput policy, and deterministic disk ordering.

## v1.0.0-build-0059 — Networking Hardening

- Network capability validation, NAD mapping, MTU checks, and migration network policy planning.

## v1.0.0-build-0052–0058 — E2E and Provider Adapters

- OpenShift 4.21/4.22 E2E harness and provider-neutral adapter contracts for OpenStack, Hyper-V, Nutanix, AWS, Azure, and GCP.

## v1.0.0-build-0048–0051 — Migration Safety

- Idempotent source fencing, destination handoff, rollback compensation, and deterministic failure injection.
