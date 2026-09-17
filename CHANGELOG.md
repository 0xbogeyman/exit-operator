# Changelog

All notable UVEO changes are documented here. Releases retain the API group `tools.kerketta.org` and GNU GPLv3.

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
